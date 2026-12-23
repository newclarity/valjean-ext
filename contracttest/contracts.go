//stability:spec v0.1

package contracttest

import (
	"bytes"
	"encoding/json"
	"go/ast"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"
)

// File is .go-stability/contracts.json.
//
// Contract:
// - Stability: internal
// - Since: v0.1.0 (2026-12-23)
type File struct {
	// Contract: inherit
	SpecVersion string `json:"spec_version"`
	// Contract: inherit
	Contracts []Contract `json:"contracts"`
}

// Contract is one entry of a File.
//
// Contract:
// - Stability: internal
// - Since: v0.1.0 (2026-12-23)
type Contract struct {
	// Contract: inherit
	Kind string `json:"kind"`
	// Contract: inherit
	Name string `json:"name"`
	// Contract: inherit
	Protocols []string `json:"protocols,omitempty"`
	// Contract: inherit
	Direction string `json:"direction,omitempty"`
	// Contract: inherit
	Schema string `json:"schema,omitempty"`
	// Description is the file that describes a program's commands.
	//
	// Contract: inherit
	Description string `json:"description,omitempty"`
	// Contract: inherit
	Stability string `json:"stability"`
	// Contract: inherit
	Since string `json:"since"`
	// Contract: inherit
	Note string `json:"note,omitempty"`
	// Contract: inherit
	Members map[string]string `json:"members,omitempty"`
}

var (
	levels  = []string{"stable", "provisional", "experimental", "obsolete", "deprecated", "internal"}
	reSince = regexp.MustCompile(`^v\d+\.\d+\.\d+ \(\d{4}-\d{2}-\d{2}\)$`)
	reField = regexp.MustCompile(`(?m)^ ?- (\w+): (.+)$`)
)

const contractsFile = ".go-stability/contracts.json"

// Args is what Check needs.
//
// Contract:
// - Stability: internal
// - Since: v0.1.0 (2026-12-23)
type Args struct {
	// Root is the module's directory.
	//
	// Contract: inherit
	Root string
	// Update writes the schemas, and adds an experimental contract for
	// whatever has none, instead of failing.
	//
	// Contract: inherit
	Update bool
	// Since goes into added contracts, such as "v0.1.0 (2026-12-23)".
	//
	// Contract: inherit
	Since string
	// Formats, Protocols and Env are everything of those kinds there is.
	//
	// Contract: inherit
	Formats []Format
	// Contract: inherit
	Protocols []string
	// Contract: inherit
	Env []string
	// Text is every literal text, by package, as TextOf finds it.
	//
	// Contract: inherit
	Text map[string][]string
	// More are contracts of other kinds, such as command. Only their kind, name,
	// description and members are read.
	//
	// Contract: inherit
	More []Contract
	// Files are what each file should hold, by its path relative to Root. A
	// command's description file is one.
	//
	// Contract: inherit
	Files map[string][]byte
	// GoPackages are the directories, relative to Root, whose exported symbols
	// need a contract in their comments.
	//
	// Contract: inherit
	GoPackages []string
}

// Check fails the test when the contracts and what they cover differ.
//
// Contract:
// - Stability: internal
// - Since: v0.1.0 (2026-12-23)
func Check(t *testing.T, args Args) {
	t.Helper()
	var want []Contract

	for _, name := range args.Protocols {
		want = append(want, Contract{Kind: "protocol", Name: name})
	}
	for _, f := range args.Formats {
		schema := "schemas/" + f.Name + ".schema.json"
		c := Contract{Kind: "format", Name: f.Name, Protocols: f.Protocols, Direction: f.Direction, Schema: schema, Members: map[string]string{}}
		for _, name := range pointers(reflect.TypeOf(f.Type), f.tag(), "", nil) {
			c.Members[name] = "inherit"
		}
		want = append(want, c)
		checkFile(t, args, schema, schemaOf(t, args.Root, f))
	}
	for _, name := range args.Env {
		want = append(want, Contract{Kind: "env", Name: name})
	}
	for _, pkg := range sortedKeys(args.Text) {
		c := Contract{Kind: "text", Name: pkg, Members: map[string]string{}}
		for _, text := range args.Text[pkg] {
			c.Members[text] = "inherit"
		}
		want = append(want, c)
	}
	want = append(want, args.More...)
	for _, path := range sortedKeys(args.Files) {
		checkFile(t, args, path, args.Files[path])
	}
	checkContracts(t, args, want)
	for _, dir := range args.GoPackages {
		checkGoPackage(t, filepath.Join(args.Root, dir))
	}
}

func checkContracts(t *testing.T, args Args, want []Contract) {
	t.Helper()
	var file File

	path := filepath.Join(args.Root, contractsFile)
	data, err := os.ReadFile(path)
	if err != nil && !args.Update {
		t.Fatal(err)
	}
	if err == nil {
		err = json.Unmarshal(data, &file)
		if err != nil {
			t.Fatalf("%s: %v", contractsFile, err)
		}
	}
	have := map[string]Contract{}
	for _, c := range file.Contracts {
		key := c.Kind + " " + c.Name
		_, twice := have[key]
		if twice {
			t.Errorf("%s has two contracts for %s", contractsFile, key)
		}
		have[key] = c
		if !slices.Contains(levels, c.Stability) || !reSince.MatchString(c.Since) {
			t.Errorf("%s: bad stability %q or since %q", key, c.Stability, c.Since)
		}
	}
	out := File{SpecVersion: "v0.1"}
	for _, w := range want {
		key := w.Kind + " " + w.Name
		h, ok := have[key]
		delete(have, key)
		if !ok && !args.Update {
			t.Errorf("%s has no contract in %s", key, contractsFile)
			continue
		}
		if !ok {
			h = Contract{Stability: "experimental", Since: args.Since}
		}
		for name := range w.Members {
			level, ok := h.Members[name]
			if ok {
				w.Members[name] = level
				continue
			}
			if !args.Update {
				t.Errorf("%s: %q has no contract", key, name)
			}
		}
		for name := range h.Members {
			_, ok := w.Members[name]
			if !ok && !args.Update {
				t.Errorf("%s: contract for %q, which doesn't exist", key, name)
			}
		}
		if ok && !args.Update && (!slices.Equal(h.Protocols, w.Protocols) || h.Direction != w.Direction || h.Schema != w.Schema || h.Description != w.Description) {
			t.Errorf("%s: protocols, direction, schema or description differ from the code", key)
		}
		w.Stability, w.Since, w.Note = h.Stability, h.Since, h.Note
		out.Contracts = append(out.Contracts, w)
	}
	for key := range have {
		if !args.Update {
			t.Errorf("%s has a contract for %s, which doesn't exist", contractsFile, key)
		}
	}
	if !args.Update {
		return
	}
	data, err = marshal(out)
	if err != nil {
		t.Fatal(err)
	}
	var pretty bytes.Buffer
	err = json.Indent(&pretty, data, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	pretty.WriteByte('\n')
	writeFile(t, path, pretty.Bytes())
}

func checkFile(t *testing.T, args Args, name string, want []byte) {
	t.Helper()
	path := filepath.Join(args.Root, name)
	if args.Update {
		writeFile(t, path, want)
		return
	}
	got, err := os.ReadFile(path)
	if err != nil {
		t.Error(err)
		return
	}
	if !bytes.Equal(got, want) {
		t.Errorf("%s differs from the code; if the change is meant, run: just contracts", name)
	}
}

func writeFile(t *testing.T, path string, data []byte) {
	t.Helper()
	err := os.MkdirAll(filepath.Dir(path), 0o755)
	if err != nil {
		t.Fatal(err)
	}
	err = os.WriteFile(path, data, 0o644)
	if err != nil {
		t.Fatal(err)
	}
}

// checkGoPackage reports exported symbols without a Contract block, and files
// that don't say which spec they follow.
func checkGoPackage(t *testing.T, dir string) {
	t.Helper()
	for path, file := range parseDir(t, dir) {
		var directive string

		for _, group := range file.Comments {
			for _, c := range group.List {
				if group.Pos() < file.Package && strings.HasPrefix(c.Text, "//stability:") {
					directive = c.Text
				}
			}
		}
		if directive != "//stability:spec v0.1" && directive != "//stability:none" {
			t.Errorf("%s: no //stability: line above package", path)
		}
		for name, doc := range exported(file) {
			problem := contractProblem(doc)
			switch {
			case directive == "//stability:none":
				t.Errorf("%s: %s is exported in a file marked //stability:none", path, name)
			case problem != "":
				t.Errorf("%s: %s: %s", path, name, problem)
			}
		}
	}
}

func contractProblem(doc *ast.CommentGroup) string {
	if doc == nil {
		return "no contract"
	}
	_, block, found := strings.Cut(doc.Text(), "Contract:\n")
	if !found {
		return "no contract"
	}
	fields := map[string]string{}
	for _, m := range reField.FindAllStringSubmatch(block, -1) {
		fields[m[1]] = m[2]
	}
	if !slices.Contains(levels, fields["Stability"]) {
		return "bad Stability " + fields["Stability"]
	}
	if !reSince.MatchString(fields["Since"]) {
		return "bad Since " + fields["Since"]
	}
	return ""
}

// exported returns a file's exported symbols and their comments. The members
// of a const, var or type group share the group's.
func exported(file *ast.File) map[string]*ast.CommentGroup {
	symbols := map[string]*ast.CommentGroup{}
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Name.IsExported() && (d.Recv == nil || exportedReceiver(d.Recv)) {
				symbols[d.Name.Name] = d.Doc
			}
		case *ast.GenDecl:
			if d.Tok == token.IMPORT {
				continue
			}
			for _, spec := range d.Specs {
				switch s := spec.(type) {
				case *ast.TypeSpec:
					if s.Name.IsExported() {
						symbols[s.Name.Name] = orElse(s.Doc, d.Doc)
					}
				case *ast.ValueSpec:
					for _, name := range s.Names {
						if name.IsExported() {
							symbols[name.Name] = d.Doc
						}
					}
				}
			}
		}
	}
	return symbols
}

func exportedReceiver(recv *ast.FieldList) bool {
	typ := recv.List[0].Type
	star, ok := typ.(*ast.StarExpr)
	if ok {
		typ = star.X
	}
	ident, ok := typ.(*ast.Ident)
	return ok && ident.IsExported()
}

func orElse(doc, group *ast.CommentGroup) *ast.CommentGroup {
	if doc != nil {
		return doc
	}
	return group
}

func sortedKeys[V any](m map[string]V) (keys []string) {
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

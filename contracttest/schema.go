//stability:spec v0.1

// Package contracttest checks a module's stability contracts from its tests,
// until the go-stability tool is released. It is for Valjean's own modules.
package contracttest

import (
	"bytes"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"
	"time"
)

// Format is one JSON format a module reads or writes.
//
// Contract:
// - Stability: internal
// - Since: v0.1.0 (2026-12-23)
type Format struct {
	// Name is the contract's name; the schema is schemas/<name>.schema.json.
	//
	// Contract: inherit
	Name string
	// Type is a value of the Go type the format is made from.
	//
	// Contract: inherit
	Type any
	// Direction is read or written, from the module's side.
	//
	// Contract: inherit
	Direction string
	// Protocols lists the protocols the format works over, if any.
	//
	// Contract: inherit
	Protocols []string
	// Tag is the struct tag that names the fields; empty means json.
	//
	// Contract: inherit
	Tag string
	// AllOptional means a file may leave any field out, as a config may.
	//
	// Contract: inherit
	AllOptional bool
	// OneOrMany are values of the types written as one string or a list.
	//
	// Contract: inherit
	OneOrMany []any
}

func (f Format) tag() string {
	if f.Tag == "" {
		return "json"
	}
	return f.Tag
}

// object is a JSON object that keeps its keys in order when written.
type object []member

type member struct {
	key   string
	value any
}

func (o object) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer

	b.WriteByte('{')
	for i, m := range o {
		if i > 0 {
			b.WriteByte(',')
		}
		key, err := json.Marshal(m.key)
		if err != nil {
			return nil, err
		}
		value, err := marshal(m.value)
		if err != nil {
			return nil, err
		}
		b.Write(key)
		b.WriteByte(':')
		b.Write(value)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

// marshal is json.Marshal without escaping <, > and &.
func marshal(v any) ([]byte, error) {
	var b bytes.Buffer

	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	err := enc.Encode(v)
	return bytes.TrimSpace(b.Bytes()), err
}

type schemaWriter struct {
	t    testing.TB
	defs map[string]any
	docs map[string]string // package dir's "Type.Field" and "Type" → comment
	root string
	f    Format
}

// schemaOf returns the JSON Schema of a Go type.
func schemaOf(t testing.TB, root string, f Format) []byte {
	t.Helper()
	w := &schemaWriter{t: t, defs: map[string]any{}, docs: map[string]string{}, root: root, f: f}
	typ := reflect.TypeOf(f.Type)
	var body object
	if typ.Kind() == reflect.Struct {
		body = w.structSchema(typ)
	} else {
		body = w.typeSchema(typ)
	}
	out := object{
		{"$schema", "https://json-schema.org/draft/2020-12/schema"},
		{"title", f.Name},
	}
	out = append(out, body...)
	if len(w.defs) > 0 {
		names := make([]string, 0, len(w.defs))
		for name := range w.defs {
			names = append(names, name)
		}
		sort.Strings(names)
		var defs object
		for _, name := range names {
			defs = append(defs, member{name, w.defs[name]})
		}
		out = append(out, member{"$defs", defs})
	}
	data, err := marshal(out)
	if err != nil {
		t.Fatal(err)
	}
	var pretty bytes.Buffer
	err = json.Indent(&pretty, data, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	pretty.WriteByte('\n')
	return pretty.Bytes()
}

func (w *schemaWriter) structSchema(typ reflect.Type) (out object) {
	var props object
	var required []string

	w.loadDocs(typ)
	doc := w.docs[typ.PkgPath()+"."+typ.Name()]
	if doc != "" {
		out = append(out, member{"description", doc})
	}
	for _, f := range jsonFields(typ, w.f.tag()) {
		s := w.typeSchema(f.typ)
		doc = w.docs[typ.PkgPath()+"."+typ.Name()+"."+f.goName]
		if doc != "" {
			s = append(object{{"description", doc}}, s...)
		}
		props = append(props, member{f.name, s})
		if !f.optional && !w.f.AllOptional {
			required = append(required, f.name)
		}
	}
	out = append(out, member{"type", "object"}, member{"properties", props})
	if len(required) > 0 {
		out = append(out, member{"required", required})
	}
	return out
}

func (w *schemaWriter) typeSchema(typ reflect.Type) object {
	for _, v := range w.f.OneOrMany {
		if reflect.TypeOf(v) == typ {
			list := object{{"type", "array"}, {"items", w.typeSchema(typ.Elem())}}
			return object{{"anyOf", []object{w.typeSchema(typ.Elem()), list}}}
		}
	}
	if typ == timeType {
		return object{{"type", "string"}, {"format", "date-time"}}
	}
	switch typ.Kind() {
	case reflect.Interface:
		return object{}
	case reflect.Array:
		return object{{"type", "array"}, {"items", w.typeSchema(typ.Elem())}, {"minItems", typ.Len()}, {"maxItems", typ.Len()}}
	case reflect.Pointer:
		return w.typeSchema(typ.Elem())
	case reflect.String:
		return object{{"type", "string"}}
	case reflect.Bool:
		return object{{"type", "boolean"}}
	case reflect.Int, reflect.Int64:
		return object{{"type", "integer"}}
	case reflect.Slice:
		if typ.Elem().Kind() == reflect.Uint8 {
			return object{{"type", "string"}, {"contentEncoding", "base64"}}
		}
		return object{{"type", "array"}, {"items", w.typeSchema(typ.Elem())}}
	case reflect.Map:
		return object{{"type", "object"}, {"additionalProperties", w.typeSchema(typ.Elem())}}
	case reflect.Struct:
		name := typ.Name()
		_, done := w.defs[name]
		if !done {
			w.defs[name] = nil // Stops a type that contains itself.
			w.defs[name] = w.structSchema(typ)
		}
		return object{{"$ref", "#/$defs/" + name}}
	}
	w.t.Fatalf("no JSON Schema for %s", typ)
	return nil
}

var timeType = reflect.TypeFor[time.Time]()

type jsonField struct {
	name, goName string
	typ          reflect.Type
	optional     bool
}

func jsonFields(typ reflect.Type, tag string) (fields []jsonField) {
	for i := range typ.NumField() {
		sf := typ.Field(i)
		name, opts, _ := strings.Cut(sf.Tag.Get(tag), ",")
		if !sf.IsExported() || name == "-" {
			continue
		}
		if name == "" {
			name = sf.Name
		}
		fields = append(fields, jsonField{name: name, goName: sf.Name, typ: sf.Type, optional: strings.Contains(opts, "omit")})
	}
	return fields
}

// loadDocs reads the comments of the package a type is in, when the package is
// in this module.
func (w *schemaWriter) loadDocs(typ reflect.Type) {
	pkg := typ.PkgPath()
	if w.docs[pkg] != "" {
		return
	}
	w.docs[pkg] = "read"
	for _, dir := range goDirs(w.t, w.root) {
		if importPath(w.t, w.root, dir) != pkg {
			continue
		}
		for _, file := range parseDir(w.t, dir) {
			for _, decl := range file.Decls {
				gen, ok := decl.(*ast.GenDecl)
				if !ok || gen.Tok != token.TYPE {
					continue
				}
				for _, spec := range gen.Specs {
					w.typeDocs(pkg, gen, spec.(*ast.TypeSpec))
				}
			}
		}
	}
}

func (w *schemaWriter) typeDocs(pkg string, gen *ast.GenDecl, ts *ast.TypeSpec) {
	doc := ts.Doc
	if doc == nil {
		doc = gen.Doc
	}
	w.docs[pkg+"."+ts.Name.Name] = docText(doc)
	st, ok := ts.Type.(*ast.StructType)
	if !ok {
		return
	}
	for _, f := range st.Fields.List {
		for _, name := range f.Names {
			w.docs[pkg+"."+ts.Name.Name+"."+name.Name] = docText(f.Doc)
		}
	}
}

func docText(doc *ast.CommentGroup) string {
	if doc == nil {
		return ""
	}
	text, _, _ := strings.Cut("\n"+doc.Text(), "\nContract:")
	return strings.Join(strings.Fields(text), " ")
}

// pointers names a type's fields as go-stability does: JSON Pointers, with *
// for any item or key. A type inside itself is named once.
func pointers(typ reflect.Type, tag, prefix string, inside []reflect.Type) (names []string) {
	for typ.Kind() == reflect.Pointer || typ.Kind() == reflect.Map || typ.Kind() == reflect.Slice || typ.Kind() == reflect.Array {
		if typ.Kind() != reflect.Pointer {
			if typ.Elem().Kind() == reflect.Uint8 {
				return names
			}
			prefix += "/*"
		}
		typ = typ.Elem()
	}
	if typ.Kind() != reflect.Struct || typ == timeType {
		return names
	}
	for _, t := range inside {
		if t == typ {
			return names
		}
	}
	for _, f := range jsonFields(typ, tag) {
		name := prefix + "/" + f.name
		names = append(names, name)
		names = append(names, pointers(f.typ, tag, name, append(inside, typ))...)
	}
	return names
}

func goDirs(t testing.TB, root string) (dirs []string) {
	t.Helper()
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			return nil
		}
		if path != root && (strings.HasPrefix(d.Name(), ".") || d.Name() == "testdata" || d.Name() == "bin" || d.Name() == "dist") {
			return filepath.SkipDir
		}
		found, err := filepath.Glob(filepath.Join(path, "*.go"))
		if len(found) > 0 {
			dirs = append(dirs, path)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return dirs
}

func parseDir(t testing.TB, dir string) (files map[string]*ast.File) {
	t.Helper()
	files = map[string]*ast.File{}
	paths, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		files[path], err = parser.ParseFile(token.NewFileSet(), path, nil, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
	}
	return files
}

func importPath(t testing.TB, root, dir string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	first, _, _ := strings.Cut(string(data), "\n")
	rel, err := filepath.Rel(root, dir)
	if err != nil {
		t.Fatal(err)
	}
	path := strings.TrimPrefix(first, "module ")
	if rel != "." {
		path += "/" + filepath.ToSlash(rel)
	}
	return path
}

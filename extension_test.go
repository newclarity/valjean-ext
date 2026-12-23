package vjext_test

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"io"
	"strings"
	"testing"

	vjext "github.com/newclarity/valjean-ext"
	"github.com/newclarity/valjean-ext/vjexec"
)

type sample struct{ manifest vjext.Manifest }

func (s sample) Manifest() vjext.Manifest { return s.manifest }

func (s sample) ConvertShortcode(_ context.Context, req vjext.ShortcodeRequest) (vjext.ShortcodeResponse, error) {
	if req.Content == "panic" {
		panic("boom")
	}
	return vjext.Markdown("**" + req.Content + "**"), nil
}

func (s sample) RunCommand(_ context.Context, req vjext.CommandRequest, cio vjext.CommandIO) error {
	if req.Flags.Bool("fail") {
		return errors.New("told to fail")
	}
	_, err := io.Copy(cio.Stdout, cio.Stdin)
	return err
}

func manifest() vjext.Manifest {
	return vjext.Manifest{
		Name: "sample", Version: "v1.0.0", Description: "A sample",
		Hooks: []string{vjext.ShortcodeHook}, Shortcodes: []string{"b"},
		Commands: []vjext.Command{{Name: "echo", Flags: []vjext.Flag{{Name: "fail", Type: vjext.BoolFlag}}}},
	}
}

func TestValidate(t *testing.T) {
	for _, tt := range []struct {
		name   string
		change func(*vjext.Manifest)
		ok     bool
	}{
		{"as it is", func(*vjext.Manifest) {}, true},
		{"path in the name", func(m *vjext.Manifest) { m.Name = "../x" }, false},
		{"no version", func(m *vjext.Manifest) { m.Version = "" }, false},
		{"escape codes in a reason", func(m *vjext.Manifest) { m.Needs.Network = "\x1b[2Kfine" }, false},
		{"two lines in a description", func(m *vjext.Manifest) { m.Description = "a\nb" }, false},
		{"text direction override", func(m *vjext.Manifest) { m.Description = "a\u202eb" }, false},
		{"hook without shortcodes", func(m *vjext.Manifest) { m.Shortcodes = nil }, false},
		{"unknown hook alone is not malformed", func(m *vjext.Manifest) { m.Hooks = append(m.Hooks, "later") }, true},
		{"bad variable name", func(m *vjext.Manifest) { m.Needs.Env = []vjext.EnvNeed{{Name: "A=B"}} }, false},
		{"unknown flag type", func(m *vjext.Manifest) { m.Commands[0].Flags[0].Type = "date" }, false},
		{"default that doesn't fit", func(m *vjext.Manifest) { m.Commands[0].Flags[0].Default = "7" }, false},
		{"flag twice", func(m *vjext.Manifest) {
			m.Commands[0].Flags = append(m.Commands[0].Flags, m.Commands[0].Flags[0])
		}, false},
		{"nothing to do", func(m *vjext.Manifest) { m.Hooks, m.Shortcodes, m.Commands = nil, nil, nil }, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			m := manifest()
			tt.change(&m)
			err := m.Validate()
			if (err == nil) != tt.ok || (err != nil && !errors.Is(err, vjext.ErrInvalidManifest)) {
				t.Errorf("Validate() = %v, want ok %v", err, tt.ok)
			}
		})
	}
}

func TestCheckNeedsTheMethods(t *testing.T) {
	err := vjext.Check(struct{ vjext.Extension }{sample{manifest()}})
	if err == nil || !strings.Contains(err.Error(), "ConvertShortcode") || !strings.Contains(err.Error(), "RunCommand") {
		t.Errorf("Check() = %v, want both missing methods", err)
	}
}

func TestAnswer(t *testing.T) {
	for content, want := range map[string]string{
		"hi":    `{"shortcode":{"changed":true,"output":"**hi**","format":"markdown"}}`,
		"panic": `{"error":{"code":"failed","message":"panic: boom"}}`,
	} {
		req := vjext.Request{Protocol: 1, Shortcode: &vjext.ShortcodeRequest{Name: "b", Content: content}}
		got, err := json.Marshal(vjext.Answer(t.Context(), sample{manifest()}, req, vjext.CommandIO{}))
		if err != nil || string(got) != want {
			t.Errorf("Answer(%q) = %s, %v; want %s", content, got, err, want)
		}
	}
	for name, req := range map[string]vjext.Request{
		"undeclared shortcode": {Shortcode: &vjext.ShortcodeRequest{Name: "other"}},
		"empty request":        {},
	} {
		reply := vjext.Answer(t.Context(), sample{manifest()}, req, vjext.CommandIO{})
		if reply.Error == nil || reply.Error.Code != vjext.UnsupportedCode {
			t.Errorf("%s: reply %+v, want %s", name, reply, vjext.UnsupportedCode)
		}
	}
}

func TestExec(t *testing.T) {
	for _, tt := range []struct {
		name, verb, stdin, env, stdout, stderr string
		code                                   int
	}{
		{name: "hook", verb: "hook", stdin: `{"protocol":1,"new_field":7,"shortcode":{"name":"b","content":"hi"}}`, stdout: `"**hi**"`},
		{name: "hook, wrong protocol", verb: "hook", stdin: `{"protocol":2}`, stderr: "version 2 is not supported", code: vjext.ExitUnsupportedProtocol},
		{name: "hook, not JSON", verb: "hook", stdin: `nope`, stderr: "reading the request", code: 1},
		{name: "command", verb: "command", stdin: "typed", env: `{"protocol":1,"command":{"command":["echo"]}}`, stdout: "typed"},
		{name: "command that fails", verb: "command", env: `{"protocol":1,"command":{"command":["echo"],"flags":{"fail":["true"]}}}`, stderr: "Error: told to fail\n", code: 1},
		{name: "describe", verb: "describe", stdout: `"protocols":{"valjean.exec":[1]}`},
		{name: "started by hand", stderr: "valjean plugin add", code: 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			args := vjexec.Args{
				Getenv: func(string) string { return tt.env },
				Stdin:  strings.NewReader(tt.stdin), Stdout: &stdout, Stderr: &stderr,
			}
			if tt.verb != "" {
				args.Words = []string{tt.verb}
			}
			code := vjexec.Run(t.Context(), sample{manifest()}, map[string][]int{vjext.ExecProtocol: {1}}, args)
			if code != tt.code || !strings.Contains(stdout.String(), tt.stdout) || !strings.Contains(stderr.String(), tt.stderr) {
				t.Errorf("exit %d, stdout %q, stderr %q", code, stdout.String(), stderr.String())
			}
		})
	}
}

//stability:spec v0.1

// Package vjexec runs an extension as a plain program that Valjean starts once
// for each call.
package vjexec

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"os"
	"os/signal"

	vjext "github.com/newclarity/valjean-ext"
)

// Args is what a run of the program gets.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
type Args struct {
	// Words is the command line without the program's name.
	//
	// Contract: inherit
	Words []string
	// Contract: inherit
	Getenv func(string) string
	// Contract: inherit
	Stdin io.Reader
	// Contract: inherit
	Stdout io.Writer
	// Contract: inherit
	Stderr io.Writer
}

const (
	exitOK     = 0
	exitFailed = 1
	exitUsage  = 2
)

// Serve answers the one call Valjean started the program for, then exits. Call
// it from main:
//
//	func main() { vjexec.Serve(&gallery.Extension{}) }
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
func Serve(ext vjext.Extension) {
	var ctx context.Context
	var stop context.CancelFunc
	var code int

	ctx, stop = signal.NotifyContext(context.Background(), os.Interrupt)
	code = Run(ctx, ext, map[string][]int{vjext.ExecProtocol: {vjext.ExecVersion1}}, Args{
		Words:  os.Args[1:],
		Getenv: os.Getenv,
		Stdin:  os.Stdin,
		Stdout: os.Stdout,
		Stderr: os.Stderr,
	})
	stop()
	os.Exit(code)
}

// Run is Serve without the process: it returns the exit code. The protocols go
// into the manifest it prints.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
func Run(ctx context.Context, ext vjext.Extension, protocols map[string][]int, args Args) (code int) {
	var err error
	var m vjext.Manifest
	var verb string

	err = vjext.Check(ext)
	if err != nil {
		code = fail(args, exitFailed, err.Error())
		goto end
	}
	m = ext.Manifest()
	if len(args.Words) == 1 {
		verb = args.Words[0]
	}
	switch verb {
	case vjext.DescribeVerb:
		m.Protocols = protocols
		err = json.MarshalWrite(args.Stdout, m)
		if err != nil {
			code = fail(args, exitFailed, err.Error())
		}
	case vjext.HookVerb:
		code = runHook(ctx, ext, args)
	case vjext.CommandVerb:
		code = runCommand(ctx, ext, args)
	default:
		code = fail(args, exitUsage, fmt.Sprintf(
			"%s %s is an extension for valjean. Install it with: valjean plugin add <this file>", m.Name, m.Version))
	}
end:
	return code
}

func runHook(ctx context.Context, ext vjext.Extension, args Args) (code int) {
	var req vjext.Request
	var err error

	err = json.UnmarshalRead(args.Stdin, &req)
	if err != nil {
		code = fail(args, exitFailed, "reading the request: "+err.Error())
		goto end
	}
	if req.Protocol != vjext.ExecVersion1 {
		code = wrongProtocol(args, req)
		goto end
	}
	err = json.MarshalWrite(args.Stdout, vjext.Answer(ctx, ext, req, vjext.CommandIO{}))
	if err != nil {
		code = fail(args, exitFailed, err.Error())
	}
end:
	return code
}

func runCommand(ctx context.Context, ext vjext.Extension, args Args) (code int) {
	var req vjext.Request
	var reply vjext.Reply
	var err error

	err = json.Unmarshal([]byte(args.Getenv(vjext.RequestEnv)), &req)
	if err != nil {
		code = fail(args, exitFailed, "reading "+vjext.RequestEnv+": "+err.Error())
		goto end
	}
	if req.Protocol != vjext.ExecVersion1 {
		code = wrongProtocol(args, req)
		goto end
	}
	reply = vjext.Answer(ctx, ext, req, vjext.CommandIO{Stdin: args.Stdin, Stdout: args.Stdout, Stderr: args.Stderr})
	if reply.Error != nil {
		code = fail(args, exitFailed, reply.Error.Message)
	}
end:
	return code
}

func wrongProtocol(args Args, req vjext.Request) int {
	return fail(args, vjext.ExitUnsupportedProtocol,
		fmt.Sprintf("%s version %d is not supported; this program speaks %d", vjext.ExecProtocol, req.Protocol, vjext.ExecVersion1))
}

func fail(args Args, code int, message string) int {
	var err error

	_, err = fmt.Fprintf(args.Stderr, "Error: %s\n", message)
	if err != nil && code == exitOK {
		code = exitFailed
	}
	return code
}

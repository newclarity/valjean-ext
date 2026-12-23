//stability:spec v0.1

package vjext

import (
	"context"
	"fmt"
	"slices"
)

// Answer runs one Request against an extension. All three deliveries go
// through it, so they behave the same. A command uses cio; a hook ignores it.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
func Answer(ctx context.Context, ext Extension, req Request, cio CommandIO) (reply Reply) {
	var err error
	var resp ShortcodeResponse

	// A panic in one shortcode must not end a conversion.
	defer func() {
		var r any

		r = recover()
		if r != nil {
			reply = failed(FailedCode, fmt.Sprintf("panic: %v", r))
		}
	}()
	switch {
	case req.Shortcode != nil && req.Command == nil:
		converter, ok := ext.(ShortcodeConverter)
		if !ok || !slices.Contains(ext.Manifest().Shortcodes, req.Shortcode.Name) {
			reply = failed(UnsupportedCode, "no converter for shortcode "+req.Shortcode.Name)
			goto end
		}
		resp, err = converter.ConvertShortcode(ctx, *req.Shortcode)
		if resp.Format == "" {
			resp.Format = MarkdownFormat
		}
		reply.Shortcode = &resp
	case req.Command != nil && req.Shortcode == nil:
		runner, ok := ext.(CommandRunner)
		if !ok {
			reply = failed(UnsupportedCode, "the extension has no commands")
			goto end
		}
		err = runner.RunCommand(ctx, *req.Command, cio)
	default:
		reply = failed(UnsupportedCode, "the extension doesn't know this request; it may need an update")
	}
	if err != nil {
		reply = failed(FailedCode, err.Error())
	}
end:
	return reply
}

func failed(code, message string) Reply {
	return Reply{Error: &ReplyError{Code: code, Message: message}}
}

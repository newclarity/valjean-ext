//stability:spec v0.1

package vjext

import (
	"context"
	"io"
)

// Extension is what every extension implements.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
type Extension interface {
	// Manifest says what the extension is, does and needs. It must return the
	// same value every time.
	//
	// Contract: inherit
	Manifest() Manifest
}

// ShortcodeConverter is an Extension that converts shortcodes.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
type ShortcodeConverter interface {
	Extension
	// ConvertShortcode returns new output for one shortcode, or Unchanged.
	//
	// Contract: inherit
	ConvertShortcode(context.Context, ShortcodeRequest) (ShortcodeResponse, error)
}

// CommandRunner is an Extension that adds commands to Valjean.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
type CommandRunner interface {
	Extension
	// RunCommand runs one of the commands the manifest declares. Valjean
	// prints the error it returns and exits with a failure code.
	//
	// Contract: inherit
	RunCommand(context.Context, CommandRequest, CommandIO) error
}

// CommandIO holds a running command's streams. Use these, not os.Stdin and
// os.Stdout: a plugin's own streams don't reach the user's terminal.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
type CommandIO struct {
	// Contract: inherit
	Stdin io.Reader
	// Contract: inherit
	Stdout io.Writer
	// Contract: inherit
	Stderr io.Writer
}

//stability:spec v0.1

package vjext

// Names of the protocols a program can speak, the keys of
// Manifest.Protocols.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
const (
	// Contract: inherit
	PluginProtocol = "valjean.plugin"
	// Contract: inherit
	ExecProtocol = "valjean.exec"
)

// Versions of each protocol this package speaks. A version changes only when
// the way the two programs talk breaks, never for a new optional field.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
const (
	// Contract: inherit
	PluginVersion1 = 1
	// Contract: inherit
	ExecVersion1 = 1
)

// ExitUnsupportedProtocol is the exit code of an exec program sent a protocol
// version it doesn't speak: EX_PROTOCOL in BSD's sysexits.h.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
const ExitUnsupportedProtocol = 76

// RequestEnv is the environment variable that carries the Request to an exec
// program's command, because the command's stdin belongs to the user.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
const RequestEnv = "VALJEAN_REQUEST"

// First arguments Valjean runs a program with.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
const (
	// DescribeVerb asks for the manifest: HostInfo on stdin, Manifest on
	// stdout. Plugin programs answer it too.
	//
	// Contract: inherit
	DescribeVerb = "describe"
	// HookVerb calls a hook: Request on stdin, Reply on stdout.
	//
	// Contract: inherit
	HookVerb = "hook"
	// CommandVerb runs a command: Request in RequestEnv, the user's own
	// stdin, stdout and stderr.
	//
	// Contract: inherit
	CommandVerb = "command"
)

// HostInfo is what Valjean tells a program about itself when it asks for the
// manifest.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
type HostInfo struct {
	// Version is Valjean's release, such as v0.2.0.
	//
	// Contract: inherit
	Version string `json:"version"`
	// Protocols are the versions of each protocol Valjean speaks.
	//
	// Contract: inherit
	Protocols map[string][]int `json:"protocols"`
	// Hooks are the hooks Valjean offers.
	//
	// Contract: inherit
	Hooks []string `json:"hooks"`
}

// Request is one call from Valjean to an extension. Exactly one of Shortcode
// and Command is set.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
type Request struct {
	// Protocol is the version the two sides agreed on.
	//
	// Contract: inherit
	Protocol int `json:"protocol"`
	// Shortcode is set for ShortcodeHook.
	//
	// Contract: inherit
	Shortcode *ShortcodeRequest `json:"shortcode,omitzero"`
	// Command is set when a command runs.
	//
	// Contract: inherit
	Command *CommandRequest `json:"command,omitzero"`
}

// Reply answers a Request: Error when it failed, else the response matching
// the request. A command that succeeds has an empty Reply.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
type Reply struct {
	// Contract: inherit
	Shortcode *ShortcodeResponse `json:"shortcode,omitzero"`
	// Contract: inherit
	Error *ReplyError `json:"error,omitzero"`
}

// ReplyError says why a Request failed.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
type ReplyError struct {
	// Code is one of the Code constants. More may be added.
	//
	// Contract: inherit
	Code string `json:"code"`
	// Contract: inherit
	Message string `json:"message"`
}

// Codes of a ReplyError.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
const (
	// FailedCode means the extension returned an error.
	//
	// Contract: inherit
	FailedCode = "failed"
	// BadRequestCode means the request couldn't be read.
	//
	// Contract: inherit
	BadRequestCode = "bad_request"
	// UnsupportedCode means the extension doesn't do what was asked.
	//
	// Contract: inherit
	UnsupportedCode = "unsupported"
)

// HostMessage goes from Valjean to a plugin while a command runs. The first
// one carries the Request; the rest answer the plugin's reads.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
type HostMessage struct {
	// Contract: inherit
	Request *Request `json:"request,omitzero"`
	// Stdin is what the user typed, in base64.
	//
	// Contract: inherit
	Stdin []byte `json:"stdin,omitempty"`
	// EOF means there is no more to read.
	//
	// Contract: inherit
	EOF bool `json:"eof,omitzero"`
}

// PluginMessage goes from a plugin to Valjean while a command runs. The last
// one carries the Reply.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
type PluginMessage struct {
	// Stdout and Stderr are output to print, in base64.
	//
	// Contract: inherit
	Stdout []byte `json:"stdout,omitempty"`
	// Contract: inherit
	Stderr []byte `json:"stderr,omitempty"`
	// Read asks for up to this many bytes of the user's input.
	//
	// Contract: inherit
	Read int `json:"read,omitzero"`
	// Contract: inherit
	Reply *Reply `json:"reply,omitzero"`
}

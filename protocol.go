//stability:spec v0.1

package vjext

// Names of the protocols a program can speak, the keys of
// Manifest.Protocols.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
const (
	PluginProtocol = "valjean.plugin"
	ExecProtocol   = "valjean.exec"
)

// Versions of each protocol this package speaks. A version changes only when
// the way the two programs talk breaks, never for a new optional field.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
const (
	PluginVersion1 = 1
	ExecVersion1   = 1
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
	DescribeVerb = "describe"
	// HookVerb calls a hook: Request on stdin, Reply on stdout.
	HookVerb = "hook"
	// CommandVerb runs a command: Request in RequestEnv, the user's own
	// stdin, stdout and stderr.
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
	Version string `json:"version"`
	// Protocols are the versions of each protocol Valjean speaks.
	Protocols map[string][]int `json:"protocols"`
	// Hooks are the hooks Valjean offers.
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
	Protocol int `json:"protocol"`
	// Shortcode is set for ShortcodeHook.
	Shortcode *ShortcodeRequest `json:"shortcode,omitempty"`
	// Command is set when a command runs.
	Command *CommandRequest `json:"command,omitempty"`
}

// Reply answers a Request: Error when it failed, else the response matching
// the request. A command that succeeds has an empty Reply.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
type Reply struct {
	Shortcode *ShortcodeResponse `json:"shortcode,omitempty"`
	Error     *ReplyError        `json:"error,omitempty"`
}

// ReplyError says why a Request failed.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
type ReplyError struct {
	// Code is one of the Code constants. More may be added.
	Code    string `json:"code"`
	Message string `json:"message"`
}

// Codes of a ReplyError.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
const (
	// FailedCode means the extension returned an error.
	FailedCode = "failed"
	// BadRequestCode means the request couldn't be read.
	BadRequestCode = "bad_request"
	// UnsupportedCode means the extension doesn't do what was asked.
	UnsupportedCode = "unsupported"
)

// HostMessage goes from Valjean to a plugin while a command runs. The first
// one carries the Request; the rest answer the plugin's reads.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
type HostMessage struct {
	Request *Request `json:"request,omitempty"`
	// Stdin is what the user typed, in base64.
	Stdin []byte `json:"stdin,omitempty"`
	// EOF means there is no more to read.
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
	Stdout []byte `json:"stdout,omitempty"`
	Stderr []byte `json:"stderr,omitempty"`
	// Read asks for up to this many bytes of the user's input.
	Read  int    `json:"read,omitzero"`
	Reply *Reply `json:"reply,omitempty"`
}

//stability:spec v0.1

package vjext

// Types of a command's flag.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
const (
	// Contract: inherit
	StringFlag = "string"
	// Contract: inherit
	BoolFlag = "bool"
	// Contract: inherit
	IntFlag = "int"
	// StringsFlag can be typed more than once.
	//
	// Contract: inherit
	StringsFlag = "strings"
)

// Command declares one command in a Manifest.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
type Command struct {
	// Contract: inherit
	Name string `json:"name"`
	// Contract: inherit
	Description string `json:"description"`
	// Usage is the line help shows; empty means one made from the rest.
	//
	// Contract: inherit
	Usage string `json:"usage,omitempty"`
	// Args declares the words the command takes, if any.
	//
	// Contract: inherit
	Args *Args `json:"args,omitzero"`
	// Contract: inherit
	Flags []Flag `json:"flags,omitempty"`
	// Commands are subcommands, such as plan in "tag plan". A command that has
	// them shows its help when run without any words.
	//
	// Contract: inherit
	Commands []Command `json:"commands,omitempty"`
	// Terminal means the command needs the user's own terminal, as a
	// full-screen interface does. Only an exec program can have one.
	//
	// Contract: inherit
	Terminal bool `json:"terminal,omitzero"`
}

// Args declares the words a command takes after its name.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
type Args struct {
	// Contract: inherit
	Name string `json:"name"`
	// Contract: inherit
	Description string `json:"description"`
	// Contract: inherit
	Required bool `json:"required,omitzero"`
	// Many accepts more than one word.
	//
	// Contract: inherit
	Many bool `json:"many,omitzero"`
}

// Flag declares one flag of a command.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
type Flag struct {
	// Name is the long name, without dashes.
	//
	// Contract: inherit
	Name string `json:"name"`
	// Short is one letter, or empty.
	//
	// Contract: inherit
	Short string `json:"short,omitempty"`
	// Contract: inherit
	Description string `json:"description"`
	// Type is one of the Flag constants.
	//
	// Contract: inherit
	Type string `json:"type"`
	// Default is the value when the flag isn't typed, as it would be typed.
	//
	// Contract: inherit
	Default string `json:"default,omitempty"`
	// Contract: inherit
	Required bool `json:"required,omitzero"`
}

// CommandRequest is one run of a command.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
type CommandRequest struct {
	// Command is the command's names, such as ["tag", "plan"].
	//
	// Contract: inherit
	Command []string `json:"command"`
	// Contract: inherit
	Args []string `json:"args"`
	// Flags holds every flag the command declares, typed or not.
	//
	// Contract: inherit
	Flags Flags `json:"flags"`
	// SiteDir is the Hugo site's directory, only for an extension that
	// declares SiteNeed.
	//
	// Contract: inherit
	SiteDir string `json:"site_dir,omitempty"`
	// DryRun, Force, Quiet and Verbosity are Valjean's own flags.
	//
	// Contract: inherit
	DryRun bool `json:"dry_run"`
	// Contract: inherit
	Force bool `json:"force"`
	// Contract: inherit
	Quiet bool `json:"quiet"`
	// Contract: inherit
	Verbosity int `json:"verbosity"`
}

// Flags holds a command's flags by name. A value is one string, or several for
// a StringsFlag; a BoolFlag is "true" or "false".
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
type Flags map[string][]string

// String returns a flag's value, or "".
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
func (f Flags) String(name string) (value string) {
	if len(f[name]) > 0 {
		value = f[name][0]
	}
	return value
}

// Bool returns a BoolFlag's value.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
func (f Flags) Bool(name string) bool {
	return f.String(name) == "true"
}

// Int returns an IntFlag's value, or 0.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
func (f Flags) Int(name string) int {
	return atoi(f.String(name))
}

// Strings returns a StringsFlag's values.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
func (f Flags) Strings(name string) []string {
	return f[name]
}

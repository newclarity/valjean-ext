//stability:spec v0.1

package vjext

import (
	"regexp"
	"slices"
	"strconv"

	"github.com/newclarity/valjean-ext/internal/doterr"
)

// Manifest says what an extension is, does and needs. Valjean shows it to the
// user before it installs the extension.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
type Manifest struct {
	// Name identifies the extension: lower-case letters, digits and dashes,
	// starting with a letter.
	//
	// Contract: inherit
	Name string `json:"name"`
	// Version is the extension's own release, such as v1.2.0. It has nothing
	// to do with protocol versions.
	//
	// Contract: inherit
	Version string `json:"version"`
	// Contract: inherit
	Description string `json:"description"`
	// Contract: inherit
	Author string `json:"author,omitempty"`
	// Contract: inherit
	URL string `json:"url,omitempty"`
	// Protocols are the versions of each protocol the program speaks.
	// vjplugin.Serve and vjexec.Serve fill it in; leave it empty in Go.
	//
	// Contract: inherit
	Protocols map[string][]int `json:"protocols,omitempty"`
	// Hooks names the hooks the extension implements.
	//
	// Contract: inherit
	Hooks []string `json:"hooks,omitempty"`
	// Shortcodes names the shortcodes it wants to see, for ShortcodeHook.
	//
	// Contract: inherit
	Shortcodes []string `json:"shortcodes,omitempty"`
	// Commands are the commands it adds.
	//
	// Contract: inherit
	Commands []Command `json:"commands,omitempty"`
	// Needs is what it uses beyond the data Valjean sends it.
	//
	// Contract: inherit
	Needs Needs `json:"needs,omitzero"`
}

// Needs lists what an extension uses. The text of each is the reason, shown to
// the user.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
type Needs struct {
	// Network says why the extension goes online; empty means it doesn't.
	//
	// Contract: inherit
	Network string `json:"network,omitempty"`
	// Site says why its commands read or change the Hugo site's files. Only
	// then do they learn where the site is.
	//
	// Contract: inherit
	Site string `json:"site,omitempty"`
	// Env lists the environment variables it reads. It gets no others.
	//
	// Contract: inherit
	Env []EnvNeed `json:"env,omitempty"`
}

// EnvNeed is one environment variable an extension reads.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
type EnvNeed struct {
	// Contract: inherit
	Name string `json:"name"`
	// Contract: inherit
	Reason string `json:"reason"`
}

var (
	reName      = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)
	reShortcode = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)
	reEnv       = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	reShort     = regexp.MustCompile(`^[a-z0-9]?$`)
	// rePrintable is one line of text with no control characters, so nothing
	// in a manifest can disguise what the user is asked to approve.
	rePrintable = regexp.MustCompile(`^[^\p{C}\p{Zl}\p{Zp}]*$`)

	flagTypes = []string{StringFlag, BoolFlag, IntFlag, StringsFlag}
)

// maxCommandDepth is how deep commands can nest.
const maxCommandDepth = 3

// Validate reports everything wrong with a manifest.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
func (m Manifest) Validate() (err error) {
	var errs []error

	if !reName.MatchString(m.Name) {
		errs = append(errs, invalid("name", m.Name, "use lower-case letters, digits and dashes"))
	}
	if m.Version == "" {
		errs = append(errs, invalid("version", m.Version, "must not be empty"))
	}
	for field, text := range map[string]string{
		"version": m.Version, "description": m.Description, "author": m.Author, "url": m.URL,
		"needs.network": m.Needs.Network, "needs.site": m.Needs.Site,
	} {
		errs = appendText(errs, field, text)
	}
	if slices.Contains(m.Hooks, ShortcodeHook) != (len(m.Shortcodes) > 0) {
		errs = append(errs, invalid("shortcodes", "", "the shortcode hook and the list of shortcodes go together"))
	}
	for _, name := range m.Shortcodes {
		if !reShortcode.MatchString(name) {
			errs = append(errs, invalid("shortcodes", name, "not a shortcode name"))
		}
	}
	for _, need := range m.Needs.Env {
		if !reEnv.MatchString(need.Name) {
			errs = append(errs, invalid("needs.env", need.Name, "not a variable name"))
		}
		errs = appendText(errs, "needs.env", need.Reason)
	}
	if len(m.Hooks) == 0 && len(m.Commands) == 0 {
		errs = append(errs, invalid("hooks", "", "the extension has neither hooks nor commands"))
	}
	for _, hook := range m.Hooks {
		errs = appendText(errs, "hooks", hook)
	}
	errs = append(errs, validateCommands(m.Commands, "", 1)...)
	err = doterr.CombineErrs(errs)
	return err
}

func validateCommands(cmds []Command, parent string, depth int) (errs []error) {
	var seen, flags map[string]bool

	if len(cmds) > 0 && depth > maxCommandDepth {
		errs = append(errs, invalid("commands", parent, "commands nest at most "+strconv.Itoa(maxCommandDepth)+" deep"))
		goto end
	}
	seen = map[string]bool{}
	for _, c := range cmds {
		path := parent + c.Name
		if !reName.MatchString(c.Name) || seen[c.Name] {
			errs = append(errs, invalid("commands", path, "not a command name, or used twice"))
		}
		seen[c.Name] = true
		errs = appendText(errs, "commands", c.Description)
		errs = appendText(errs, "commands", c.Usage)
		if c.Args != nil {
			errs = appendText(errs, "commands", c.Args.Name)
			errs = appendText(errs, "commands", c.Args.Description)
		}
		flags = map[string]bool{}
		for _, f := range c.Flags {
			errs = appendText(errs, "commands", f.Description)
			errs = appendText(errs, "commands", f.Default)
			switch {
			case !reName.MatchString(f.Name), flags[f.Name]:
				errs = append(errs, invalid("commands", path+" --"+f.Name, "not a flag name, or used twice"))
			case !reShort.MatchString(f.Short):
				errs = append(errs, invalid("commands", path+" -"+f.Short, "short must be one letter or digit"))
			case !slices.Contains(flagTypes, f.Type):
				errs = append(errs, invalid("commands", path+" --"+f.Name, "unknown flag type "+strconv.Quote(f.Type)))
			case !validDefault(f):
				errs = append(errs, invalid("commands", path+" --"+f.Name, "the default doesn't fit the type"))
			}
			flags[f.Name] = true
		}
		errs = append(errs, validateCommands(c.Commands, path+" ", depth+1)...)
	}
end:
	return errs
}

func validDefault(f Flag) (ok bool) {
	var err error

	ok = true
	if f.Default == "" {
		goto end
	}
	switch f.Type {
	case IntFlag:
		_, err = strconv.Atoi(f.Default)
		ok = err == nil
	case BoolFlag:
		ok = f.Default == "true" || f.Default == "false"
	}
end:
	return ok
}

func appendText(errs []error, field, text string) []error {
	if !rePrintable.MatchString(text) {
		errs = append(errs, invalid(field, strconv.Quote(text), "must be one line without control characters"))
	}
	return errs
}

func invalid(field, value, reason string) error {
	return doterr.NewErr(ErrInvalidManifest, "field", field, "value", value, "reason", reason)
}

// Check reports everything wrong with an extension: its manifest, and hooks or
// commands it declares without implementing them.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
func Check(ext Extension) (err error) {
	var m Manifest
	var errs []error
	var ok bool

	m = ext.Manifest()
	errs = doterr.AppendErr(errs, m.Validate())
	for _, hook := range m.Hooks {
		if hook != ShortcodeHook {
			errs = append(errs, invalid("hooks", hook, "no such hook"))
		}
	}
	_, ok = ext.(ShortcodeConverter)
	if len(m.Shortcodes) > 0 && !ok {
		errs = append(errs, invalid("hooks", ShortcodeHook, "the extension has no ConvertShortcode method"))
	}
	_, ok = ext.(CommandRunner)
	if len(m.Commands) > 0 && !ok {
		errs = append(errs, invalid("commands", "", "the extension has no RunCommand method"))
	}
	err = doterr.CombineErrs(errs)
	return err
}

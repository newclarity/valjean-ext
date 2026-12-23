//stability:spec v0.1

package vjext

import (
	"slices"
	"sync"
)

var (
	registered   []Extension
	registeredMu sync.Mutex
)

// Register compiles an extension into Valjean. Call it from the init function
// of the extension's package, and import that package in a custom build:
//
//	func init() { vjext.Register(&Gallery{}) }
//
// It only records the extension; Valjean reports a bad one when it starts.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
func Register(ext Extension) {
	registeredMu.Lock()
	defer registeredMu.Unlock()
	registered = append(registered, ext)
}

// Registered returns the extensions compiled in, in the order they registered.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
func Registered() []Extension {
	registeredMu.Lock()
	defer registeredMu.Unlock()
	return slices.Clone(registered)
}

//stability:spec v0.1

package vjext

import (
	"errors"
	"strconv"
)

// Errors this package reports.
//
// Contract:
// - Stability: experimental
// - Since: v0.1.0 (2026-12-23)
var (
	// Contract: inherit
	ErrInvalidManifest = errors.New("invalid extension manifest")
	// Contract: inherit
	ErrDuplicate = errors.New("two extensions have the same name")
)

// atoi reads a number Valjean has already checked.
func atoi(s string) (n int) {
	var err error

	n, err = strconv.Atoi(s)
	if err != nil {
		n = 0
	}
	return n
}

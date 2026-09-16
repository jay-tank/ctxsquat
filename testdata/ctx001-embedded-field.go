package testdata

import "context"

// Manager embeds context.Context anonymously — the field name Go assigns
// is "Context". Still a package-level singleton, still flagged.
type Manager struct {
	context.Context
	name string
}

var mgr = &Manager{}

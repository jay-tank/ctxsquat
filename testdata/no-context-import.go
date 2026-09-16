package testdata

// Plain has no context import at all, so nothing here could possibly be a
// context.Context field — an early return, not a false negative.
type Plain struct {
	name string
}

var singleton = &Plain{}

package testdata

import "context"

// noVar has a context field and a struct literal built in a function, but
// the only package-level declaration in this file is an unrelated const —
// there is no global var of any kind for the struct to be assigned into.
type noVar struct {
	ctx context.Context
}

const version = "v1"

func build(ctx context.Context) *noVar {
	return &noVar{ctx: ctx}
}

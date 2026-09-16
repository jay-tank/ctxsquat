package testdata

import ctxpkg "context"

// Broker uses an aliased import for the context package — detection must
// resolve the alias, not just match the literal identifier "context".
type Broker struct {
	ctx ctxpkg.Context
}

var broker = &Broker{}

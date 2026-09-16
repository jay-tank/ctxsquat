package testdata

import "context"

// Pool is a package-level singleton whose stored context is also used as
// the parent for freshly derived contexts — each derived context now
// silently accumulates whatever ancestor state (values, cancellation) the
// original, possibly long-dead, request context carried.
type Pool struct {
	ctx context.Context
}

var pool = &Pool{}

func (p *Pool) Borrow() context.Context {
	child, cancel := context.WithCancel(p.ctx)
	_ = cancel
	return child
}

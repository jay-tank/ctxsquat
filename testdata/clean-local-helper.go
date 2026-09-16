package testdata

import "context"

// requestScope is a short-lived helper struct: constructed fresh inside a
// single function call, used, and discarded. It is never assigned to any
// package-level identifier, so its context field is fine — this is exactly
// the shape a plain "any struct field of type context.Context" lint would
// still flag as a false positive.
type requestScope struct {
	ctx context.Context
}

func handleRequest(ctx context.Context) error {
	op := &requestScope{ctx: ctx}
	return op.run()
}

func (r *requestScope) run() error {
	<-r.ctx.Done()
	return r.ctx.Err()
}

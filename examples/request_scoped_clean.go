package examples

import "context"

// requestHandler is built fresh for each incoming request and discarded
// once the request finishes — it is never stored in a package-level var,
// map, or registry, so its context field never outlives the request that
// created it. This is the idiomatic, short-lived shape ctxsquat leaves
// alone (unlike a plain "any struct field of type context.Context" lint,
// which would flag this too and generate a false positive).
type requestHandler struct {
	ctx context.Context
}

// HandleOrder is the entrypoint: ctx is passed explicitly, a fresh
// requestHandler is built, used, and dropped before this call returns.
func HandleOrder(ctx context.Context, orderID string) error {
	h := &requestHandler{ctx: ctx}
	return h.fetch(orderID)
}

func (h *requestHandler) fetch(orderID string) error {
	select {
	case <-h.ctx.Done():
		return h.ctx.Err()
	default:
		return nil
	}
}

package testdata

import "context"

// Handler passes ctx explicitly as the first parameter of every method —
// the idiomatic Go pattern. No struct field holds a context at all.
type Handler struct {
	name string
}

func (h *Handler) Do(ctx context.Context) error {
	<-ctx.Done()
	return ctx.Err()
}

var defaultHandler = &Handler{name: "default"}

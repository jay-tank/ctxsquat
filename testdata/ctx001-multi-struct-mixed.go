package testdata

import "context"

// Two structs with a context field in the same file: one long-lived, one
// short-lived. Only the long-lived one should be flagged.
type LongLived struct {
	ctx context.Context
}

type ShortLived struct {
	ctx context.Context
}

var longLived = &LongLived{}

func useShortLived(ctx context.Context) {
	s := &ShortLived{ctx: ctx}
	_ = s
}

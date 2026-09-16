package testdata

import "context"

// batch is a short-lived struct stored into a local (function-scoped) map,
// never a package-level one — it does not outlive the enclosing call.
type batchItem struct {
	ctx context.Context
}

func processBatch(ctx context.Context, ids []string) {
	items := map[string]*batchItem{}
	for _, id := range ids {
		items[id] = &batchItem{ctx: ctx}
	}
	for _, item := range items {
		<-item.ctx.Done()
	}
}

package testdata

import "context"

// Session is cached per-connection in a global registry map, so once a
// Session is stored it outlives the request that created it — new requests
// on the same connection will keep reading the original context.
type Session struct {
	ctx context.Context
}

var sessions = map[string]*Session{}

func Register(id string, ctx context.Context) {
	sessions[id] = &Session{ctx: ctx}
}

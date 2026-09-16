package testdata

import "context"

// Worker's package-level var is declared with an explicit pointer type and
// populated later inside init(), which is still a singleton-by-declaration.
type Worker struct {
	ctx context.Context
}

var worker *Worker

func init() {
	worker = &Worker{ctx: context.Background()}
}

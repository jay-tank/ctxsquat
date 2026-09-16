package testdata

import "context"

// Service is declared as a package-level var — a singleton by construction.
// Any context stashed in it outlives every individual request.
type Service struct {
	ctx context.Context
}

var svc = &Service{}

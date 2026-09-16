package testdata

import "context"

type IgnoredService struct {
	ctx context.Context // ctxsquat:ignore
}

var ignoredSvc = &IgnoredService{}

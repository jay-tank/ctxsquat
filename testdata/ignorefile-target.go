package testdata

import "context"

type IgnoreFileService struct {
	ctx context.Context
}

var ignoreFileSvc = &IgnoreFileService{}

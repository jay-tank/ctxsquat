package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// skipDirNames are directories never descended into during a recursive scan.
var skipDirNames = map[string]bool{
	".git":         true,
	"node_modules": true,
	"vendor":       true,
	"testdata":     true,
}

// CollectFiles returns every non-test .go file under path (or path itself,
// if it names a single file), sorted for deterministic output.
func CollectFiles(path string) ([]string, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("resolving path: %w", err)
	}

	if !info.IsDir() {
		if !isScannable(path) {
			return nil, fmt.Errorf("%s is not a recognized Go source file", path)
		}
		return []string{path}, nil
	}

	var files []string
	err = filepath.WalkDir(path, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p != path && skipDirNames[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if isScannable(p) {
			files = append(files, p)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walking %s: %w", path, err)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no Go source files found under %s", path)
	}
	return files, nil
}

// isScannable reports whether p is a production (non-test) .go file.
func isScannable(p string) bool {
	base := filepath.Base(p)
	if strings.HasSuffix(base, "_test.go") {
		return false
	}
	return strings.HasSuffix(base, ".go")
}

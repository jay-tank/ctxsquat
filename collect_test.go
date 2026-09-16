package main

import "testing"

func TestCollectFiles_SingleFile(t *testing.T) {
	files, err := CollectFiles("testdata/ctx001-package-var.go")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %+v", files)
	}
}

func TestCollectFiles_RejectsNonGoFile(t *testing.T) {
	_, err := CollectFiles("testdata/not-go-source.txt")
	if err == nil {
		t.Fatal("expected an error for a non-.go file")
	}
}

func TestCollectFiles_Directory_SkipsTestFiles(t *testing.T) {
	files, err := CollectFiles("testdata")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, f := range files {
		if len(f) >= len("_test.go") && f[len(f)-len("_test.go"):] == "_test.go" {
			t.Fatalf("expected _test.go files to be excluded, got %s", f)
		}
	}
	if len(files) == 0 {
		t.Fatal("expected at least one file under testdata")
	}
}

func TestCollectFiles_MissingPath(t *testing.T) {
	_, err := CollectFiles("testdata/does-not-exist")
	if err == nil {
		t.Fatal("expected an error for a missing path")
	}
}

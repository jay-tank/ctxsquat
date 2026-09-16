package main

import (
	"strings"
	"testing"
)

func TestCheckGoFile(t *testing.T) {
	tests := []struct {
		name          string
		path          string
		wantCodes     []string
		wantMsgSubstr string
	}{
		{
			name:      "package-level var singleton is flagged",
			path:      "testdata/ctx001-package-var.go",
			wantCodes: []string{"CTX001"},
		},
		{
			name:          "package-level var typed then assigned in init is flagged",
			path:          "testdata/ctx001-package-var-typed.go",
			wantCodes:     []string{"CTX001"},
			wantMsgSubstr: "package-level var",
		},
		{
			name:          "global registry map entry is flagged",
			path:          "testdata/ctx001-registry-map.go",
			wantCodes:     []string{"CTX001"},
			wantMsgSubstr: "registry",
		},
		{
			name:          "assignment onto package-level singleton field is flagged",
			path:          "testdata/ctx001-singleton-field.go",
			wantCodes:     []string{"CTX001"},
			wantMsgSubstr: "singleton",
		},
		{
			name:          "derived context from stale field is called out in the message",
			path:          "testdata/ctx001-derived-context.go",
			wantCodes:     []string{"CTX001"},
			wantMsgSubstr: "derives new contexts",
		},
		{
			name:      "embedded context.Context field on a singleton is flagged",
			path:      "testdata/ctx001-embedded-field.go",
			wantCodes: []string{"CTX001"},
		},
		{
			name:      "aliased context import is still resolved",
			path:      "testdata/ctx001-aliased-import.go",
			wantCodes: []string{"CTX001"},
		},
		{
			name:      "only the long-lived struct is flagged, not the short-lived one",
			path:      "testdata/ctx001-multi-struct-mixed.go",
			wantCodes: []string{"CTX001"},
		},
		{
			name:      "short-lived local helper struct produces no findings",
			path:      "testdata/clean-local-helper.go",
			wantCodes: nil,
		},
		{
			name:      "ctx passed as a param, no struct field at all",
			path:      "testdata/clean-ctx-param.go",
			wantCodes: nil,
		},
		{
			name:      "struct stored only in a function-local map is not flagged",
			path:      "testdata/clean-local-map.go",
			wantCodes: nil,
		},
		{
			name:      "no context import means an early, error-free return",
			path:      "testdata/no-context-import.go",
			wantCodes: nil,
		},
		{
			name:      "struct built and returned locally, no global var anywhere",
			path:      "testdata/clean-const-only.go",
			wantCodes: nil,
		},
		{
			name:      "inline ignore comment suppresses an otherwise-flagged field",
			path:      "testdata/ignored-inline.go",
			wantCodes: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			findings, err := CheckGoFile(tc.path, IgnoreSet{})
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if len(findings) != len(tc.wantCodes) {
				t.Fatalf("expected %d finding(s), got %d: %+v", len(tc.wantCodes), len(findings), findings)
			}
			for i, code := range tc.wantCodes {
				if findings[i].Code != code {
					t.Fatalf("finding %d: expected code %s, got %s", i, code, findings[i].Code)
				}
				if findings[i].Severity != Blocker {
					t.Fatalf("finding %d: expected Blocker severity, got %s", i, findings[i].Severity)
				}
			}
			if tc.wantMsgSubstr != "" {
				found := false
				for _, f := range findings {
					if strings.Contains(f.Message, tc.wantMsgSubstr) {
						found = true
					}
				}
				if !found {
					t.Fatalf("expected a finding message containing %q, got %+v", tc.wantMsgSubstr, findings)
				}
			}
		})
	}
}

func TestCheckGoFile_IgnoreFile(t *testing.T) {
	ignores, err := LoadIgnoreFileFromLines([]string{"testdata/ignorefile-target.go:6"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	findings, err := CheckGoFile("testdata/ignorefile-target.go", ignores)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(findings) != 0 {
		t.Fatalf("expected the ignore-file entry to suppress the finding, got %+v", findings)
	}
}

func TestCheckGoFile_UnparsableFile_NoErrorNoFindings(t *testing.T) {
	findings, err := CheckGoFile("testdata/not-go-source.txt", IgnoreSet{})
	if err != nil {
		t.Fatalf("expected no error for an unparsable file, got %v", err)
	}
	if len(findings) != 0 {
		t.Fatalf("expected no findings for an unparsable file, got %+v", findings)
	}
}

func TestCheckGoFile_MissingFile_Errors(t *testing.T) {
	_, err := CheckGoFile("testdata/does-not-exist.go", IgnoreSet{})
	if err == nil {
		t.Fatal("expected an error for a missing file")
	}
}

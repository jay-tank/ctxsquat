package main

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// ignoreComments are the inline suppression markers recognized on the same
// source line as a flagged struct field.
var ignoreComments = []string{
	"ctxsquat:ignore",
}

// IgnoreSet holds file:line pairs loaded from a .ctxsquatignore file,
// keyed by "cleaned-path:line".
type IgnoreSet map[string]bool

// LoadIgnoreFile reads a .ctxsquatignore file located directly inside root
// (root may be a file or a directory; the ignore file is looked up next to
// it, or inside it if root is a directory). A missing file is not an
// error — it simply means nothing is ignored by path.
//
// Each non-blank, non-"#"-comment line must be "relative/or/absolute/path:line".
func LoadIgnoreFile(root string) (IgnoreSet, error) {
	dir := root
	if info, err := os.Stat(root); err == nil && !info.IsDir() {
		dir = filepath.Dir(root)
	}

	ignorePath := filepath.Join(dir, ".ctxsquatignore")
	f, err := os.Open(ignorePath)
	if os.IsNotExist(err) {
		return IgnoreSet{}, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()

	set := IgnoreSet{}
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		idx := strings.LastIndex(line, ":")
		if idx < 0 {
			continue
		}
		p, lineNo := line[:idx], line[idx+1:]
		if _, err := strconv.Atoi(lineNo); err != nil {
			continue
		}
		set[filepath.Clean(p)+":"+lineNo] = true
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return set, nil
}

// LoadIgnoreFileFromLines builds an IgnoreSet directly from "path:line"
// entries, in the same format as a .ctxsquatignore file — useful for tests
// that want to exercise the ignore-file suppression path without writing a
// real file to disk.
func LoadIgnoreFileFromLines(lines []string) (IgnoreSet, error) {
	set := IgnoreSet{}
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		idx := strings.LastIndex(line, ":")
		if idx < 0 {
			continue
		}
		p, lineNo := line[:idx], line[idx+1:]
		if _, err := strconv.Atoi(lineNo); err != nil {
			continue
		}
		set[filepath.Clean(p)+":"+lineNo] = true
	}
	return set, nil
}

// Ignored reports whether the given file:line is suppressed via the
// .ctxsquatignore file.
func (s IgnoreSet) Ignored(file string, line int) bool {
	key := filepath.Clean(file) + ":" + strconv.Itoa(line)
	return s[key]
}

// HasInlineIgnore reports whether the given source line's text carries the
// inline suppression comment ("// ctxsquat:ignore").
func HasInlineIgnore(lineText string) bool {
	for _, marker := range ignoreComments {
		if strings.Contains(lineText, marker) {
			return true
		}
	}
	return false
}

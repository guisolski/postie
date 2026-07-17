package main

import (
	"fmt"
	"go/parser"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func readGoFile(path string) ([]byte, error) {
	clean := filepath.Clean(path)
	if !strings.HasSuffix(clean, ".go") {
		return nil, fmt.Errorf("not a Go source file: %s", path)
	}
	root, err := os.OpenRoot(".")
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	f, err := root.Open(clean)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	return io.ReadAll(f)
}

func main() {
	os.Exit(run(os.Args[1:], os.Stderr))
}

func run(args []string, stderr io.Writer) int {
	if len(args) == 0 {
		if _, err := fmt.Fprintln(stderr, "usage: check-no-inline-comments <file.go> ..."); err != nil {
			return 1
		}
		return 1
	}

	failed := false
	for _, path := range args {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		errs := checkFile(path)
		for _, e := range errs {
			if _, err := fmt.Fprintln(stderr, e); err != nil {
				return 1
			}
		}
		if len(errs) > 0 {
			failed = true
		}
	}
	if failed {
		return 1
	}
	return 0
}

func isExempt(text string) bool {
	trimmed := strings.TrimPrefix(text, "//")
	if strings.HasPrefix(trimmed, "nolint:") || strings.HasPrefix(trimmed, "nolint ") {
		return true
	}
	if strings.HasPrefix(trimmed, "go:") {
		return true
	}
	if strings.HasPrefix(trimmed, " @") {
		return true
	}
	if strings.HasPrefix(trimmed, " #nosec") {
		return true
	}
	return false
}

func checkFile(path string) []string {
	src, err := readGoFile(path)
	if err != nil {
		return []string{fmt.Sprintf("%s: %v", path, err)}
	}

	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, src, parser.ParseComments)
	if err != nil {
		return []string{fmt.Sprintf("%s: parse error: %v", path, err)}
	}

	lines := strings.Split(string(src), "\n")
	var errs []string

	for _, cg := range f.Comments {
		for _, c := range cg.List {
			pos := fset.Position(c.Pos())
			if pos.Line < 1 || pos.Line > len(lines) {
				continue
			}
			prefix := ""
			if pos.Column > 1 {
				prefix = lines[pos.Line-1][:pos.Column-1]
			}
			if strings.TrimSpace(prefix) == "" {
				continue
			}
			if isExempt(c.Text) {
				continue
			}
			errs = append(errs, fmt.Sprintf("%s:%d: inline comment not allowed: %s", path, pos.Line, strings.TrimSpace(c.Text)))
		}
	}
	return errs
}

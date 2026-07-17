package main

import (
	"fmt"
	"go/ast"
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
		if _, err := fmt.Fprintln(stderr, "usage: check-decl-order <file.go> ..."); err != nil {
			return 1
		}
		return 1
	}
	failed := false
	for _, path := range args {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		if err := checkFile(path); err != nil {
			if _, printErr := fmt.Fprintln(stderr, err); printErr != nil {
				return 1
			}
			failed = true
		}
	}
	if failed {
		return 1
	}
	return 0
}

func hasEmbedDirective(d *ast.GenDecl) bool {
	if d.Doc == nil {
		return false
	}
	for _, c := range d.Doc.List {
		if strings.HasPrefix(c.Text, "//go:embed ") {
			return true
		}
	}
	return false
}

func checkDeclBlock(fset *token.FileSet, d *ast.GenDecl, count int, seenFunc bool, kind string) []string {
	var errs []string
	if seenFunc {
		pos := fset.Position(d.Pos())
		errs = append(errs, fmt.Sprintf(
			"  line %d: %s declaration after func (move to top block)", pos.Line, kind))
	}
	if count > 1 {
		pos := fset.Position(d.Pos())
		errs = append(errs, fmt.Sprintf(
			"  line %d: multiple %s blocks (merge into one)", pos.Line, kind))
	}
	return errs
}

func checkFile(path string) error {
	src, err := readGoFile(path)
	if err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, src, parser.ParseComments)
	if err != nil {
		return fmt.Errorf("%s: parse error: %w", path, err)
	}

	var errs []string
	seenFunc := false
	typeCount, constCount, varCount := 0, 0, 0

	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			seenFunc = true
		case *ast.GenDecl:
			switch d.Tok {
			case token.TYPE:
				typeCount++
				errs = append(errs, checkDeclBlock(fset, d, typeCount, seenFunc, "type")...)
			case token.CONST:
				constCount++
				errs = append(errs, checkDeclBlock(fset, d, constCount, seenFunc, "const")...)
			case token.VAR:
				if hasEmbedDirective(d) {
					continue
				}
				varCount++
				errs = append(errs, checkDeclBlock(fset, d, varCount, seenFunc, "var")...)
			}
		}
	}

	if len(errs) > 0 {
		return fmt.Errorf("%s:\n%s", path, strings.Join(errs, "\n"))
	}
	return nil
}

// Package golang owns what agent-proof knows about Go: what a test, an
// assertion, a skip, a stub, an exported symbol, a command-line flag and a
// test-detection trick look like in source (go/ast), how test2json reports a
// run, and which module and build constraints apply to a file.
package golang

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"path"
	"slices"
	"strconv"
	"strings"
)

// File is everything agent-proof extracts from one Go source file.
type File struct {
	Path      string
	Package   string
	Test      bool
	Generated bool
	// Constraint is the //go:build expression, or "" when there is none.
	Constraint string
	// Tests are the top-level Test and Fuzz functions of a test file.
	Tests    []Test
	TestMain *TestMain
	// Symbols are the exported identifiers of a non-test file.
	Symbols []Symbol
	// Flags are command-line flags defined in a non-test file.
	Flags []Flag
	// Detections are places where non-test code checks whether it runs
	// under test or in CI.
	Detections []Site
	// Stubs are placeholders: panics and errors saying "not implemented" and
	// empty exported functions.
	Stubs []Site
	// Literals are the string and number literals of a non-test file, and
	// of the top-level const and var declarations of a test file.
	Literals []Site
	// CommentLines holds the line numbers covered by comments, so text
	// checks such as TODO markers skip string literals.
	CommentLines map[int]bool
}

// Site is one place in the code that a rule cares about.
type Site struct {
	Line int
	// Scope is the enclosing function, or for tests the test name with the
	// subtest path ("TestX/creates_pods"; "TestX/*" for a dynamic name).
	Scope string
	Kind  string
	// Code is the normalised source of the site: single spaces, no comments.
	Code string
	// Tautological marks an assertion whose outcome does not depend on the
	// code under test, such as assert.True(t, true).
	Tautological bool
}

// IsSource reports whether path is a Go source file.
func IsSource(p string) bool { return strings.HasSuffix(p, ".go") }

// IsTestFile reports whether path is a Go test file.
func IsTestFile(p string) bool { return strings.HasSuffix(p, "_test.go") }

// Dir returns the package directory of a file path, "." for the root.
func Dir(p string) string { return path.Dir(p) }

// Analyze parses one Go file. A file that does not parse returns an error;
// callers treat it as a file with no tests or symbols, which makes every test
// it used to hold count as removed.
func Analyze(p string, src []byte) (*File, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, p, src, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", p, err)
	}
	a := &analyzer{fset: fset, file: f, imports: importNames(f)}
	out := &File{
		Path:         p,
		Package:      f.Name.Name,
		Test:         IsTestFile(p),
		Generated:    ast.IsGenerated(f),
		Constraint:   buildConstraint(f),
		CommentLines: commentLines(fset, f),
	}
	if out.Test {
		out.Tests, out.TestMain = a.tests()
		out.Literals = a.valueLiterals()
		return out, nil
	}
	out.Literals = a.codeLiterals()
	out.Symbols = a.symbols()
	out.Flags = a.flags()
	out.Detections = a.detections()
	out.Stubs = a.stubs()
	return out, nil
}

type analyzer struct {
	fset *token.FileSet
	file *ast.File
	// imports maps the local name of each import to its path.
	imports map[string]string
}

func importNames(f *ast.File) map[string]string {
	out := map[string]string{}
	for _, imp := range f.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil {
			continue
		}
		name := path.Base(p)
		if strings.HasPrefix(name, "v") && isDigits(name[1:]) {
			name = path.Base(path.Dir(p))
		}
		if imp.Name != nil {
			name = imp.Name.Name
		}
		out[name] = p
	}
	return out
}

func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func buildConstraint(f *ast.File) string {
	for _, g := range f.Comments {
		if g.Pos() >= f.Package {
			break
		}
		for _, c := range g.List {
			if after, ok := strings.CutPrefix(c.Text, "//go:build "); ok {
				return strings.TrimSpace(after)
			}
		}
	}
	return ""
}

func commentLines(fset *token.FileSet, f *ast.File) map[int]bool {
	out := map[int]bool{}
	for _, g := range f.Comments {
		for _, c := range g.List {
			for l := fset.Position(c.Pos()).Line; l <= fset.Position(c.End()).Line; l++ {
				out[l] = true
			}
		}
	}
	return out
}

func (a *analyzer) line(n ast.Node) int { return a.fset.Position(n.Pos()).Line }

// code prints a node without comments and collapses whitespace.
func (a *analyzer) code(n ast.Node) string {
	var buf bytes.Buffer
	cfg := printer.Config{Mode: printer.RawFormat}
	if err := cfg.Fprint(&buf, a.fset, n); err != nil {
		return ""
	}
	return strings.Join(strings.Fields(buf.String()), " ")
}

// isPkgCall reports whether call is pkg.name(...) for an imported package
// with the given path.
func (a *analyzer) isPkgCall(call *ast.CallExpr, importPath string, names ...string) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	x, ok := sel.X.(*ast.Ident)
	if !ok || a.imports[x.Name] != importPath {
		return false
	}
	if len(names) == 0 {
		return true
	}
	return slices.Contains(names, sel.Sel.Name)
}

// stringArg returns the value of a string literal argument.
func stringArg(call *ast.CallExpr, i int) (string, bool) {
	if i >= len(call.Args) {
		return "", false
	}
	lit, ok := call.Args[i].(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	v, err := strconv.Unquote(lit.Value)
	if err != nil {
		return "", false
	}
	return v, true
}

func funcName(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return fn.Name.Name
	}
	if t := receiverType(fn.Recv.List[0].Type); t != "" {
		return t + "." + fn.Name.Name
	}
	return fn.Name.Name
}

func receiverType(e ast.Expr) string {
	switch t := e.(type) {
	case *ast.StarExpr:
		return receiverType(t.X)
	case *ast.IndexExpr:
		return receiverType(t.X)
	case *ast.IndexListExpr:
		return receiverType(t.X)
	case *ast.Ident:
		return t.Name
	}
	return ""
}

// enclosing returns the name of the top-level function that contains pos.
func (a *analyzer) enclosing(pos token.Pos) string {
	for _, d := range a.file.Decls {
		if fn, ok := d.(*ast.FuncDecl); ok && fn.Pos() <= pos && pos <= fn.End() {
			return funcName(fn)
		}
	}
	return ""
}

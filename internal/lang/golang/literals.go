package golang

import (
	"go/ast"
	"go/token"
	"strconv"
	"strings"
)

// Site kinds for the values of tests and code.
const (
	// KindSetenv is t.Setenv, os.Setenv or os.Unsetenv in a test: it feeds
	// the code under test an environment the test did not have.
	KindSetenv = "setenv"
	// KindLiteral is a string or number literal; Code is its value in
	// canonical Go syntax.
	KindLiteral = "literal"
)

// inputKeys are composite literal keys that name what a table case feeds
// the code under test, as opposed to what it expects or how it is named.
func inputKey(key string) bool {
	k := strings.ToLower(key)
	for _, p := range []string{"want", "expect", "exp", "name", "desc", "msg", "err"} {
		if strings.HasPrefix(k, p) {
			return false
		}
	}
	return true
}

// literalValue returns the value of a string or number literal in canonical
// Go syntax, so `x` and "x" compare equal; ok is false for other literals.
func literalValue(lit *ast.BasicLit) (string, bool) {
	switch lit.Kind {
	case token.STRING:
		v, err := strconv.Unquote(lit.Value)
		if err != nil {
			return "", false
		}
		return strconv.Quote(v), true
	case token.INT, token.FLOAT:
		return lit.Value, true
	default:
		return "", false
	}
}

// valueWalker collects the environment changes, the literals and the inputs
// of one test body.
type valueWalker struct {
	a       *analyzer
	tw      *testWalker
	tparams map[string]bool
}

func (a *analyzer) testValues(fn *ast.FuncDecl, t *Test, tw *testWalker) {
	v := valueWalker{a: a, tw: tw, tparams: tw.tparams}
	var stack []ast.Node
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		stack = append(stack, n)
		switch n := n.(type) {
		case *ast.CallExpr:
			if v.setenv(n) {
				t.Env = append(t.Env, Site{Line: a.line(n), Scope: tw.scope(stack), Kind: KindSetenv, Code: a.code(n)})
			}
		case *ast.BasicLit:
			val, ok := literalValue(n)
			if !ok || v.inMessage(stack) {
				return true
			}
			site := Site{Line: a.line(n), Scope: tw.scope(stack), Kind: KindLiteral, Code: val}
			t.Literals = append(t.Literals, site)
			if v.isInput(stack) {
				t.Inputs = append(t.Inputs, site)
			}
		}
		return true
	})
}

func (v valueWalker) setenv(call *ast.CallExpr) bool {
	if v.a.isPkgCall(call, "os", "Setenv", "Unsetenv") {
		return true
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Setenv" {
		return false
	}
	x, ok := sel.X.(*ast.Ident)
	return ok && v.tparams[x.Name]
}

// inMessage reports whether the literal at the top of the stack is an
// argument of a call that only reports or names, or sets the environment,
// which Env records: a method of the testing handle (t.Errorf, t.Run,
// t.Setenv, ...), fmt.*, errors.New, os.Setenv or os.Unsetenv.
func (v valueWalker) inMessage(stack []ast.Node) bool {
	for i := len(stack) - 2; i >= 0; i-- {
		if outsideExpression(stack[i]) {
			return false
		}
		call, ok := stack[i].(*ast.CallExpr)
		if !ok || !isArg(call, stack[i+1]) {
			continue
		}
		if v.a.isPkgCall(call, "fmt") || v.a.isPkgCall(call, "errors", "New") || v.a.isPkgCall(call, "os", "Setenv", "Unsetenv") {
			return true
		}
		if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
			if x, ok := sel.X.(*ast.Ident); ok && v.tparams[x.Name] {
				return true
			}
		}
	}
	return false
}

// isInput reports whether the literal at the top of the stack is fed to code:
// it sits in an argument of a call, or in the value of a table case field
// whose key does not name an expectation.
func (v valueWalker) isInput(stack []ast.Node) bool {
	for i := len(stack) - 2; i >= 0; i-- {
		switch n := stack[i].(type) {
		case *ast.CallExpr:
			if isArg(n, stack[i+1]) {
				return true
			}
		case *ast.KeyValueExpr:
			if n.Value != stack[i+1] {
				return false
			}
			key, ok := n.Key.(*ast.Ident)
			return ok && inputKey(key.Name)
		case *ast.ValueSpec, *ast.BinaryExpr:
			return false
		default:
			if outsideExpression(n) {
				return false
			}
		}
	}
	return false
}

// outsideExpression reports whether n ends the expression a literal is part
// of: a statement, or a function literal whose body is a scope of its own.
func outsideExpression(n ast.Node) bool {
	switch n.(type) {
	case ast.Stmt, *ast.FuncLit:
		return true
	}
	return false
}

func isArg(call *ast.CallExpr, child ast.Node) bool {
	for _, a := range call.Args {
		if a == child {
			return true
		}
	}
	return false
}

// codeLiterals returns every string and number literal of a non-test file
// with the function that holds it.
func (a *analyzer) codeLiterals() []Site {
	var decls []ast.Decl
	for _, d := range a.file.Decls {
		if gd, ok := d.(*ast.GenDecl); !ok || gd.Tok != token.IMPORT {
			decls = append(decls, d)
		}
	}
	return a.literalsOf(decls)
}

// valueLiterals returns the literals of the top-level const and var
// declarations of a test file.
func (a *analyzer) valueLiterals() []Site {
	var decls []ast.Decl
	for _, d := range a.file.Decls {
		if gd, ok := d.(*ast.GenDecl); ok && (gd.Tok == token.CONST || gd.Tok == token.VAR) {
			decls = append(decls, d)
		}
	}
	return a.literalsOf(decls)
}

func (a *analyzer) literalsOf(decls []ast.Decl) []Site {
	var out []Site
	for _, d := range decls {
		ast.Inspect(d, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok {
				return true
			}
			if val, ok := literalValue(lit); ok {
				out = append(out, Site{Line: a.line(lit), Scope: a.enclosing(lit.Pos()), Kind: KindLiteral, Code: val})
			}
			return true
		})
	}
	return out
}

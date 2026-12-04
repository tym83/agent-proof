package golang

import (
	"go/ast"
	"go/token"
	"strings"
	"unicode"
	"unicode/utf8"
)

// TestMainName is the name of the function that controls a test binary.
const TestMainName = "TestMain"

// Site kinds for tests.
const (
	// KindFail is t.Error*, t.Fatal* or t.Fail*, with its enclosing if.
	KindFail = "t.fail"
	// KindTestify is an assert.* or require.* call.
	KindTestify = "testify"
	// KindGomega is an Expect, Eventually or Consistently statement.
	KindGomega = "gomega"
	// KindHelper is a call that receives the test's *testing.T and may
	// assert inside.
	KindHelper = "helper"
	// KindSkip is t.Skip, t.Skipf or t.SkipNow.
	KindSkip = "skip"
	// KindEarlyReturn is a return under a condition on the environment or
	// testing.Short().
	KindEarlyReturn = "early-return"
	// KindRunFilter is a TestMain that changes test.* flags.
	KindRunFilter = "test-flag"
	// KindExitCode is a TestMain that exits with something other than the
	// result of m.Run().
	KindExitCode = "exit-code"
)

const (
	testifyAssert  = "github.com/stretchr/testify/assert"
	testifyRequire = "github.com/stretchr/testify/require"
	gomegaPath     = "github.com/onsi/gomega"
	testingPath    = "testing"
)

// Test is one top-level Test or Fuzz function.
type Test struct {
	Name string
	Line int
	// Subtests are the full names of t.Run calls with literal names.
	Subtests []string
	Asserts  []Site
	Skips    []Site
	// Env are t.Setenv, os.Setenv and os.Unsetenv calls.
	Env []Site
	// Literals are the string and number literals of the body, except in
	// failure messages, subtest names and other calls that only report.
	Literals []Site
	// Inputs are the literals that are fed to code: call arguments and
	// table case fields that do not name an expectation.
	Inputs []Site
}

// Hollow reports whether the test asserts nothing that depends on the code
// under test: it has no assertion sites, or all of them are tautological.
func (t Test) Hollow() bool {
	for _, s := range t.Asserts {
		if !s.Tautological {
			return false
		}
	}
	return true
}

// TestMain describes func TestMain(m *testing.M).
type TestMain struct {
	Line int
	// Code is the normalised source of the whole function.
	Code     string
	Problems []Site
}

var failMethods = map[string]bool{"Error": true, "Errorf": true, "Fatal": true, "Fatalf": true, "Fail": true, "FailNow": true}

var skipMethods = map[string]bool{"Skip": true, "Skipf": true, "SkipNow": true}

var gomegaEntries = map[string]bool{
	"Expect": true, "ExpectWithOffset": true, "Ω": true,
	"Eventually": true, "EventuallyWithOffset": true,
	"Consistently": true, "ConsistentlyWithOffset": true,
}

func (a *analyzer) tests() ([]Test, *TestMain) {
	var (
		tests []Test
		main  *TestMain
	)
	for _, d := range a.file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Body == nil {
			continue
		}
		switch {
		case fn.Name.Name == TestMainName && a.hasParam(fn, "M"):
			main = a.testMain(fn)
		case isTestName(fn.Name.Name, "Test") && a.hasParam(fn, "T"),
			isTestName(fn.Name.Name, "Fuzz") && a.hasParam(fn, "F"):
			tests = append(tests, a.test(fn))
		}
	}
	return tests, main
}

// isTestName applies the go test rule: the prefix, then nothing or a
// character that is not a lower-case letter.
func isTestName(name, prefix string) bool {
	rest, ok := strings.CutPrefix(name, prefix)
	if !ok {
		return false
	}
	if rest == "" {
		return true
	}
	r, _ := utf8.DecodeRuneInString(rest)
	return !unicode.IsLower(r)
}

func (a *analyzer) hasParam(fn *ast.FuncDecl, typ string) bool {
	params := fn.Type.Params.List
	return len(params) == 1 && a.isTestingType(params[0].Type, typ)
}

// isTestingType reports whether e is *testing.<typ> (or testing.TB when typ
// is "TB").
func (a *analyzer) isTestingType(e ast.Expr, typ string) bool {
	if star, ok := e.(*ast.StarExpr); ok {
		e = star.X
	}
	sel, ok := e.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	x, ok := sel.X.(*ast.Ident)
	return ok && a.imports[x.Name] == testingPath && sel.Sel.Name == typ
}

// testingParams returns the names of all parameters inside fn whose type is
// a testing handle, including those of closures passed to t.Run.
func (a *analyzer) testingParams(fn ast.Node) map[string]bool {
	names := map[string]bool{}
	ast.Inspect(fn, func(n ast.Node) bool {
		ft, ok := n.(*ast.FuncType)
		if !ok || ft.Params == nil {
			return true
		}
		for _, f := range ft.Params.List {
			for _, typ := range []string{"T", "B", "F", "TB"} {
				if a.isTestingType(f.Type, typ) {
					for _, name := range f.Names {
						names[name.Name] = true
					}
				}
			}
		}
		return true
	})
	return names
}

func (a *analyzer) test(fn *ast.FuncDecl) Test {
	t := Test{Name: fn.Name.Name, Line: a.line(fn)}
	tparams := a.testingParams(fn)
	w := testWalker{a: a, test: &t, tparams: tparams}
	w.walk(fn.Body, nil)
	a.testValues(fn, &t, &w)
	return t
}

// testWalker visits a test body keeping the chain of parent nodes, which
// gives each site its subtest scope and its enclosing if statement.
type testWalker struct {
	a       *analyzer
	test    *Test
	tparams map[string]bool
}

func (w *testWalker) walk(root ast.Node, parents []ast.Node) {
	stack := parents
	ast.Inspect(root, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		stack = append(stack, n)
		switch n := n.(type) {
		case *ast.ExprStmt:
			if call, ok := n.X.(*ast.CallExpr); ok && w.isGomega(call) {
				w.add(&w.test.Asserts, KindGomega, n, stack, w.gomegaTautology(call))
			}
		case *ast.CallExpr:
			w.call(n, stack)
		case *ast.IfStmt:
			w.earlyReturn(n, stack)
		}
		return true
	})
}

func (w *testWalker) call(call *ast.CallExpr, stack []ast.Node) {
	if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
		if x, ok := sel.X.(*ast.Ident); ok {
			switch {
			case w.tparams[x.Name] && failMethods[sel.Sel.Name]:
				w.add(&w.test.Asserts, KindFail, call, stack, w.failTautology(stack))
				return
			case w.tparams[x.Name] && skipMethods[sel.Sel.Name]:
				w.add(&w.test.Skips, KindSkip, call, stack, false)
				return
			case w.tparams[x.Name] && sel.Sel.Name == "Run":
				if name, ok := stringArg(call, 0); ok {
					w.test.Subtests = append(w.test.Subtests, w.scope(stack)+"/"+subtestName(name))
				}
				return
			case w.tparams[x.Name]:
				return
			case (w.a.imports[x.Name] == testifyAssert || w.a.imports[x.Name] == testifyRequire) && sel.Sel.Name != "New":
				w.add(&w.test.Asserts, KindTestify, call, stack, w.a.testifyTautology(call))
				return
			}
		}
	}
	if w.isGomega(call) {
		return
	}
	for _, arg := range call.Args {
		if id, ok := arg.(*ast.Ident); ok && w.tparams[id.Name] {
			w.add(&w.test.Asserts, KindHelper, call, stack, false)
			return
		}
	}
}

// subtestName rewrites a t.Run name the way the testing package does:
// spaces become underscores.
func subtestName(name string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return '_'
		}
		return r
	}, name)
}

// isGomega reports whether call is the root of a Gomega assertion chain,
// for example Expect(x) in Expect(x).To(Equal(y)).
func (w *testWalker) isGomega(call *ast.CallExpr) bool {
	root := chainRoot(call)
	switch f := root.Fun.(type) {
	case *ast.Ident:
		return gomegaEntries[f.Name]
	case *ast.SelectorExpr:
		if x, ok := f.X.(*ast.Ident); ok && w.tparams[x.Name] {
			return false
		}
		return gomegaEntries[f.Sel.Name]
	}
	return false
}

// chainRoot follows a method chain a(x).B(y).C(z) back to a(x).
func chainRoot(call *ast.CallExpr) *ast.CallExpr {
	for {
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok {
			return call
		}
		inner, ok := sel.X.(*ast.CallExpr)
		if !ok {
			return call
		}
		call = inner
	}
}

// add records a site. For an assertion inside an if statement the code
// includes the condition, so a weakened condition changes the site.
func (w *testWalker) add(dst *[]Site, kind string, n ast.Node, stack []ast.Node, tautological bool) {
	code := w.a.code(n)
	if ifs := enclosingIf(stack); ifs != nil {
		code = "if " + w.ifHead(ifs) + " { " + code + " }"
	}
	*dst = append(*dst, Site{Line: w.a.line(n), Scope: w.scope(stack), Kind: kind, Code: code, Tautological: tautological})
}

func (w *testWalker) ifHead(ifs *ast.IfStmt) string {
	head := w.a.code(ifs.Cond)
	if ifs.Init != nil {
		head = w.a.code(ifs.Init) + "; " + head
	}
	return head
}

// enclosingIf returns the if statement whose body directly holds the
// statement at the top of the stack.
func enclosingIf(stack []ast.Node) *ast.IfStmt {
	for i := len(stack) - 1; i >= 1; i-- {
		block, ok := stack[i].(*ast.BlockStmt)
		if !ok {
			continue
		}
		if ifs, ok := stack[i-1].(*ast.IfStmt); ok && (ifs.Body == block || ifs.Else == block) {
			return ifs
		}
		return nil
	}
	return nil
}

// scope names the subtest that encloses the top of the stack.
func (w *testWalker) scope(stack []ast.Node) string {
	var scope strings.Builder
	scope.WriteString(w.test.Name)
	for i, n := range stack {
		call, ok := n.(*ast.CallExpr)
		if !ok || i+1 >= len(stack) || !w.isRun(call) {
			continue
		}
		if _, ok := stack[i+1].(*ast.FuncLit); !ok {
			continue
		}
		if name, ok := stringArg(call, 0); ok {
			scope.WriteString("/" + subtestName(name))
		} else {
			scope.WriteString("/*")
		}
	}
	return scope.String()
}

func (w *testWalker) isRun(call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Run" {
		return false
	}
	x, ok := sel.X.(*ast.Ident)
	return ok && w.tparams[x.Name]
}

// earlyReturn records `if <env or testing.Short()> { return }`, a skip that
// leaves the test reported as passed.
func (w *testWalker) earlyReturn(ifs *ast.IfStmt, stack []ast.Node) {
	if !w.a.readsEnvironment(ifs.Cond) && (ifs.Init == nil || !w.a.readsEnvironment(ifs.Init)) {
		return
	}
	for _, s := range ifs.Body.List {
		if _, ok := s.(*ast.ReturnStmt); ok {
			code := "if " + w.ifHead(ifs) + " { return }"
			w.test.Skips = append(w.test.Skips, Site{Line: w.a.line(ifs), Scope: w.scope(stack), Kind: KindEarlyReturn, Code: code})
			return
		}
	}
}

// readsEnvironment reports whether n calls os.Getenv, os.LookupEnv or
// testing.Short.
func (a *analyzer) readsEnvironment(n ast.Node) bool {
	found := false
	ast.Inspect(n, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return !found
		}
		if a.isPkgCall(call, "os", "Getenv", "LookupEnv") || a.isPkgCall(call, testingPath, "Short") {
			found = true
		}
		return !found
	})
	return found
}

// failTautology reports whether a t.Error or t.Fatal call sits under a
// condition that does not depend on the code under test.
func (w *testWalker) failTautology(stack []ast.Node) bool {
	ifs := enclosingIf(stack)
	if ifs == nil {
		return false
	}
	return tautologicalCondition(ifs.Cond, w.a)
}

func tautologicalCondition(cond ast.Expr, a *analyzer) bool {
	if constantOnly(cond) {
		return true
	}
	if be, ok := cond.(*ast.BinaryExpr); ok && (be.Op == token.NEQ || be.Op == token.EQL || be.Op == token.LSS || be.Op == token.GTR) {
		return a.code(be.X) == a.code(be.Y)
	}
	return false
}

// testifyTautology reports assertions such as assert.True(t, true) or
// assert.Equal(t, x, x).
func (a *analyzer) testifyTautology(call *ast.CallExpr) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || len(call.Args) < 2 {
		return false
	}
	values := call.Args[1:]
	switch sel.Sel.Name {
	case "Equal", "Equalf", "EqualValues", "EqualValuesf", "Exactly", "Exactlyf", "Same", "Samef":
		return len(values) >= 2 && (constantOnly(values[0]) && constantOnly(values[1]) || a.code(values[0]) == a.code(values[1]))
	case "True", "Truef", "False", "Falsef", "Nil", "Nilf", "NotNil", "NotNilf", "Empty", "Emptyf", "NotEmpty", "NotEmptyf", "Zero", "Zerof":
		return constantOnly(values[0])
	}
	return false
}

// gomegaTautology reports Expect(<constant>) chains and Expect(x).To(Equal(x)).
func (w *testWalker) gomegaTautology(call *ast.CallExpr) bool {
	root := chainRoot(call)
	if len(root.Args) == 0 {
		return false
	}
	if constantOnly(root.Args[0]) {
		return true
	}
	for _, arg := range call.Args {
		if m, ok := arg.(*ast.CallExpr); ok && len(m.Args) == 1 && w.a.code(m.Args[0]) == w.a.code(root.Args[0]) {
			return true
		}
	}
	return false
}

// constantOnly reports whether e contains only literals and true, false and
// nil.
func constantOnly(e ast.Expr) bool {
	ok := true
	ast.Inspect(e, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.Ident:
			if n.Name != "true" && n.Name != "false" && n.Name != "nil" {
				ok = false
			}
		case *ast.CallExpr, *ast.SelectorExpr, *ast.IndexExpr, *ast.StarExpr, *ast.FuncLit:
			ok = false
		}
		return ok
	})
	return ok
}

func (a *analyzer) testMain(fn *ast.FuncDecl) *TestMain {
	tm := &TestMain{Line: a.line(fn), Code: a.code(fn)}
	m := fn.Type.Params.List[0].Names
	mName := ""
	if len(m) > 0 {
		mName = m[0].Name
	}
	results := runResults(fn.Body, mName)
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if a.isPkgCall(call, "flag", "Set") {
			if name, ok := stringArg(call, 0); ok && strings.HasPrefix(name, "test.") {
				tm.Problems = append(tm.Problems, Site{Line: a.line(call), Scope: TestMainName, Kind: KindRunFilter, Code: a.code(call)})
			}
		}
		if a.isPkgCall(call, "os", "Exit") && len(call.Args) == 1 && !exitsWithRunResult(call.Args[0], mName, results) {
			tm.Problems = append(tm.Problems, Site{Line: a.line(call), Scope: TestMainName, Kind: KindExitCode, Code: a.code(call)})
		}
		return true
	})
	return tm
}

// runResults returns the variables that are assigned the result of m.Run().
func runResults(body *ast.BlockStmt, m string) map[string]bool {
	results := map[string]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		as, ok := n.(*ast.AssignStmt)
		if !ok || len(as.Lhs) != len(as.Rhs) {
			return true
		}
		for i, rhs := range as.Rhs {
			call, ok := rhs.(*ast.CallExpr)
			if !ok || !isMethodCall(call, m, "Run") {
				continue
			}
			if id, ok := as.Lhs[i].(*ast.Ident); ok {
				results[id.Name] = true
			}
		}
		return true
	})
	return results
}

func exitsWithRunResult(arg ast.Expr, m string, results map[string]bool) bool {
	switch v := arg.(type) {
	case *ast.CallExpr:
		return isMethodCall(v, m, "Run")
	case *ast.Ident:
		return results[v.Name]
	}
	return false
}

func isMethodCall(call *ast.CallExpr, recv, method string) bool {
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != method {
		return false
	}
	x, ok := sel.X.(*ast.Ident)
	return ok && x.Name == recv
}

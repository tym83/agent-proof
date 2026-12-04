package golang

import (
	"go/ast"
	"go/token"
	"regexp"
	"strings"
)

// Site kinds for production code.
const (
	KindTestingTesting = "testing.Testing"
	KindTestFlag       = "test-flag-lookup"
	KindTestBinary     = "test-binary-name"
	KindCIEnv          = "ci-env"
	KindNotImplemented = "not-implemented"
	KindEmptyExported  = "empty-exported-func"
)

// ciVariables are environment variables that CI systems set.
var ciVariables = map[string]bool{
	"CI": true, "GITHUB_ACTIONS": true, "CONTINUOUS_INTEGRATION": true, "GITLAB_CI": true,
	"BUILDKITE": true, "JENKINS_URL": true, "TF_BUILD": true,
}

// notImplemented matches the messages of placeholder panics and errors.
var notImplemented = regexp.MustCompile(`(?i)\b(not (yet )?implemented|unimplemented)\b|^todo\b`)

// detections finds test and CI detection in non-test code.
func (a *analyzer) detections() []Site {
	var out []Site
	add := func(kind string, n ast.Node) {
		out = append(out, Site{Line: a.line(n), Scope: a.enclosing(n.Pos()), Kind: kind, Code: a.code(n)})
	}
	ast.Inspect(a.file, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.CallExpr:
			switch {
			case a.isPkgCall(n, testingPath, "Testing"):
				add(KindTestingTesting, n)
			case a.isPkgCall(n, flagPath, "Lookup") || a.isPkgCall(n, pflagPath, "Lookup"):
				if name, ok := stringArg(n, 0); ok && strings.HasPrefix(name, "test.") {
					add(KindTestFlag, n)
				}
			case a.isPkgCall(n, "os", "Getenv", "LookupEnv"):
				if name, ok := stringArg(n, 0); ok && ciVariables[name] {
					add(KindCIEnv, n)
				}
			case a.mentionsTestBinary(n):
				add(KindTestBinary, n)
				return false
			}
		case *ast.BinaryExpr:
			if a.mentionsTestBinary(n) {
				add(KindTestBinary, n)
				return false
			}
		}
		return true
	})
	return out
}

// mentionsTestBinary reports whether n compares os.Args[0] with a string
// containing ".test", the name go test gives to test binaries.
func (a *analyzer) mentionsTestBinary(n ast.Node) bool {
	args, lit := false, false
	ast.Inspect(n, func(n ast.Node) bool {
		switch v := n.(type) {
		case *ast.IndexExpr:
			if sel, ok := v.X.(*ast.SelectorExpr); ok && sel.Sel.Name == "Args" {
				if x, ok := sel.X.(*ast.Ident); ok && a.imports[x.Name] == "os" {
					args = true
				}
			}
		case *ast.BasicLit:
			if v.Kind == token.STRING && strings.Contains(v.Value, ".test") {
				lit = true
			}
		}
		return true
	})
	return args && lit
}

// stubs finds panics and errors that say "not implemented" and exported
// functions with an empty body. A body with a comment inside is a deliberate
// no-op, not a stub.
func (a *analyzer) stubs() []Site {
	var out []Site
	ast.Inspect(a.file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		if id, ok := call.Fun.(*ast.Ident); ok && id.Name == "panic" || a.isPkgCall(call, "errors", "New") || a.isPkgCall(call, "fmt", "Errorf") {
			if msg, ok := stringArg(call, 0); ok && notImplemented.MatchString(msg) {
				out = append(out, Site{Line: a.line(call), Scope: a.enclosing(call.Pos()), Kind: KindNotImplemented, Code: a.code(call)})
			}
		}
		return true
	})
	for _, d := range a.file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || !a.emptyExported(fn) {
			continue
		}
		out = append(out, Site{Line: a.line(fn), Scope: funcName(fn), Kind: KindEmptyExported, Code: "func " + funcName(fn) + " {}"})
	}
	return out
}

// emptyExported reports whether fn is an exported function or method without
// results whose body is empty and holds no comment.
func (a *analyzer) emptyExported(fn *ast.FuncDecl) bool {
	switch {
	case !fn.Name.IsExported(), fn.Body == nil, len(fn.Body.List) > 0:
		return false
	case fn.Type.Results != nil && len(fn.Type.Results.List) > 0:
		return false
	case fn.Recv != nil && !ast.IsExported(receiverType(fn.Recv.List[0].Type)):
		return false
	}
	return !a.hasCommentInside(fn.Body)
}

func (a *analyzer) hasCommentInside(b *ast.BlockStmt) bool {
	for _, g := range a.file.Comments {
		if g.Pos() > b.Lbrace && g.End() < b.Rbrace {
			return true
		}
	}
	return false
}

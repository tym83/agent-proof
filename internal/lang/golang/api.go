package golang

import (
	"go/ast"
	"go/token"
	"strings"
)

// Symbol is one exported identifier: a function, type, constant, variable,
// method ("Type.Method"), struct field ("Type.Field") or interface method.
type Symbol struct {
	Name string
	Kind string
	Line int
}

// Flag is a command-line flag defined with the standard flag package, pflag
// or a cobra command's flag set.
type Flag struct {
	Name string
	Line int
}

// IsPublicPackage reports whether a package is importable by other modules:
// not package main, not under internal/, testdata/ or vendor/.
func IsPublicPackage(dir, pkg string) bool {
	if pkg == "main" {
		return false
	}
	for seg := range strings.SplitSeq(dir, "/") {
		if seg == "internal" || seg == "testdata" || seg == "vendor" {
			return false
		}
	}
	return true
}

func (a *analyzer) symbols() []Symbol {
	var out []Symbol
	for _, d := range a.file.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			if !d.Name.IsExported() {
				continue
			}
			if d.Recv != nil {
				recv := receiverType(d.Recv.List[0].Type)
				if !ast.IsExported(recv) {
					continue
				}
				out = append(out, Symbol{Name: recv + "." + d.Name.Name, Kind: "method", Line: a.line(d)})
				continue
			}
			out = append(out, Symbol{Name: d.Name.Name, Kind: "func", Line: a.line(d)})
		case *ast.GenDecl:
			out = append(out, a.genSymbols(d)...)
		}
	}
	return out
}

func (a *analyzer) genSymbols(d *ast.GenDecl) []Symbol {
	var out []Symbol
	for _, spec := range d.Specs {
		switch s := spec.(type) {
		case *ast.TypeSpec:
			if !s.Name.IsExported() {
				continue
			}
			out = append(out, Symbol{Name: s.Name.Name, Kind: "type", Line: a.line(s)})
			out = append(out, a.members(s)...)
		case *ast.ValueSpec:
			kind := "var"
			if d.Tok == token.CONST {
				kind = "const"
			}
			for _, n := range s.Names {
				if n.IsExported() {
					out = append(out, Symbol{Name: n.Name, Kind: kind, Line: a.line(n)})
				}
			}
		}
	}
	return out
}

// members returns exported struct fields and interface methods of a type.
func (a *analyzer) members(s *ast.TypeSpec) []Symbol {
	var (
		list *ast.FieldList
		kind string
	)
	switch t := s.Type.(type) {
	case *ast.StructType:
		list, kind = t.Fields, "field"
	case *ast.InterfaceType:
		list, kind = t.Methods, "method"
	default:
		return nil
	}
	var out []Symbol
	for _, f := range list.List {
		names := f.Names
		if len(names) == 0 {
			if name := receiverType(f.Type); name != "" {
				names = []*ast.Ident{{Name: name, NamePos: f.Pos()}}
			}
		}
		for _, n := range names {
			if n.IsExported() {
				out = append(out, Symbol{Name: s.Name.Name + "." + n.Name, Kind: kind, Line: a.line(f)})
			}
		}
	}
	return out
}

var flagSetGetters = map[string]bool{"Flags": true, "PersistentFlags": true, "LocalFlags": true, "InheritedFlags": true}

var flagTypes = map[string]bool{
	"Bool": true, "BoolSlice": true, "BytesBase64": true, "BytesHex": true, "Count": true,
	"Duration": true, "DurationSlice": true, "Float32": true, "Float32Slice": true,
	"Float64": true, "Float64Slice": true, "IP": true, "IPMask": true, "IPNet": true, "IPSlice": true,
	"Int": true, "Int8": true, "Int16": true, "Int32": true, "Int64": true, "Int32Slice": true,
	"Int64Slice": true, "IntSlice": true, "String": true, "StringArray": true, "StringSlice": true,
	"StringToInt": true, "StringToInt64": true, "StringToString": true, "Uint": true, "Uint8": true,
	"Uint16": true, "Uint32": true, "Uint64": true, "UintSlice": true, "Text": true, "": true,
}

const (
	flagPath  = "flag"
	pflagPath = "github.com/spf13/pflag"
)

func (a *analyzer) flags() []Flag {
	sets := a.flagSetVars()
	var out []Flag
	ast.Inspect(a.file, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		sel, ok := call.Fun.(*ast.SelectorExpr)
		if !ok || !a.isFlagSet(sel.X, sets) {
			return true
		}
		idx, ok := flagNameArg(sel.Sel.Name)
		if !ok {
			return true
		}
		if name, ok := stringArg(call, idx); ok {
			out = append(out, Flag{Name: name, Line: a.line(call)})
		}
		return true
	})
	return out
}

// flagNameArg returns the index of the flag name argument of a flag-defining
// method, such as 0 for String(name, value, usage) and 1 for
// StringVarP(&v, name, short, value, usage).
func flagNameArg(method string) (int, bool) {
	switch method {
	case "Func", "BoolFunc":
		return 0, true
	case "VarPF":
		return 1, true
	}
	base := strings.TrimSuffix(method, "P")
	if t, ok := strings.CutSuffix(base, "Var"); ok {
		return 1, flagTypes[t]
	}
	if base == "" {
		return 0, false
	}
	return 0, flagTypes[base]
}

// isFlagSet reports whether x is a flag set: the flag or pflag package,
// cmd.Flags() and friends, or a variable assigned from one of them.
func (a *analyzer) isFlagSet(x ast.Expr, sets map[string]bool) bool {
	switch v := x.(type) {
	case *ast.Ident:
		p := a.imports[v.Name]
		return p == flagPath || p == pflagPath || sets[v.Name]
	case *ast.CallExpr:
		sel, ok := v.Fun.(*ast.SelectorExpr)
		return ok && flagSetGetters[sel.Sel.Name]
	}
	return false
}

// flagSetVars returns the names of variables assigned from cmd.Flags(),
// flag.NewFlagSet or pflag.NewFlagSet anywhere in the file.
func (a *analyzer) flagSetVars() map[string]bool {
	out := map[string]bool{}
	ast.Inspect(a.file, func(n ast.Node) bool {
		as, ok := n.(*ast.AssignStmt)
		if !ok {
			return true
		}
		for i, rhs := range as.Rhs {
			call, ok := rhs.(*ast.CallExpr)
			if !ok || i >= len(as.Lhs) {
				continue
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				continue
			}
			if flagSetGetters[sel.Sel.Name] || a.isPkgCall(call, flagPath, "NewFlagSet") || a.isPkgCall(call, pflagPath, "NewFlagSet") {
				if id, ok := as.Lhs[i].(*ast.Ident); ok {
					out[id.Name] = true
				}
			}
		}
		return true
	})
	return out
}

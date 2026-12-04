package golang

import (
	"fmt"
	"go/build/constraint"
	"path"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/mod/modfile"
)

// Modules maps package directories to import paths using the go.mod files of
// a revision.
type Modules struct {
	// mods is sorted by directory length, longest first, so the innermost
	// module wins.
	mods []module
}

type module struct {
	dir  string
	path string
}

// ParseModules reads go.mod files, keyed by their path in the repository.
func ParseModules(gomods map[string][]byte) (Modules, error) {
	var m Modules
	for p, data := range gomods {
		f, err := modfile.ParseLax(p, data, nil)
		if err != nil {
			return Modules{}, fmt.Errorf("parse %s: %w", p, err)
		}
		if f.Module == nil {
			continue
		}
		m.mods = append(m.mods, module{dir: path.Dir(p), path: f.Module.Mod.Path})
	}
	sort.Slice(m.mods, func(i, j int) bool { return len(m.mods[i].dir) > len(m.mods[j].dir) })
	return m, nil
}

// ImportPath returns the import path of the package in dir.
func (m Modules) ImportPath(dir string) (string, bool) {
	for _, mod := range m.mods {
		if mod.dir == "." {
			if dir == "." {
				return mod.path, true
			}
			return mod.path + "/" + dir, true
		}
		if dir == mod.dir {
			return mod.path, true
		}
		if rest, ok := strings.CutPrefix(dir, mod.dir+"/"); ok {
			return mod.path + "/" + rest, true
		}
	}
	return "", false
}

// ModuleOf returns the module path that contains dir.
func (m Modules) ModuleOf(dir string) (string, bool) {
	for _, mod := range m.mods {
		if mod.dir == "." || dir == mod.dir || strings.HasPrefix(dir, mod.dir+"/") {
			return mod.path, true
		}
	}
	return "", false
}

var knownOS = map[string]bool{
	"aix": true, "android": true, "darwin": true, "dragonfly": true, "freebsd": true, "hurd": true,
	"illumos": true, "ios": true, "js": true, "linux": true, "nacl": true, "netbsd": true,
	"openbsd": true, "plan9": true, "solaris": true, "wasip1": true, "windows": true, "zos": true,
}

var knownArch = map[string]bool{
	"386": true, "amd64": true, "arm": true, "arm64": true, "loong64": true, "mips": true,
	"mipsle": true, "mips64": true, "mips64le": true, "ppc64": true, "ppc64le": true,
	"riscv64": true, "s390x": true, "wasm": true,
}

// BuiltByDefault reports whether `go test ./...` on linux/amd64 without
// -tags compiles the file, judging by its //go:build line and its
// _GOOS/_GOARCH file name suffix. CI runs on linux/amd64, so a test outside
// this set is not expected in the test2json output.
func (f *File) BuiltByDefault() bool {
	return BuiltByDefault(f.Path, f.Constraint)
}

// The platform whose default test run CI checks.
const (
	defaultOS   = "linux"
	defaultArch = "amd64"
)

// nameBuildsOnDefault applies the _GOOS, _GOARCH and _GOOS_GOARCH file name
// suffixes for the default platform.
func nameBuildsOnDefault(p string) bool {
	name := strings.TrimSuffix(strings.TrimSuffix(path.Base(p), ".go"), "_test")
	parts := strings.Split(name, "_")
	n := len(parts)
	if n < 2 {
		return true
	}
	last := parts[n-1]
	if !knownArch[last] {
		return !knownOS[last] || last == defaultOS
	}
	if last != defaultArch {
		return false
	}
	return n < 3 || !knownOS[parts[n-2]] || parts[n-2] == defaultOS
}

// BuiltByDefault is File.BuiltByDefault for a path and a //go:build
// expression.
func BuiltByDefault(p, expr string) bool {
	if !nameBuildsOnDefault(p) {
		return false
	}
	if expr == "" {
		return true
	}
	x, err := constraint.Parse("//go:build " + expr)
	if err != nil {
		return true
	}
	return x.Eval(defaultTag)
}

func defaultTag(tag string) bool {
	switch {
	case tag == defaultOS || tag == "unix" || tag == defaultArch || tag == "gc" || tag == "cgo":
		return true
	case strings.HasPrefix(tag, "go1."):
		minor, err := strconv.Atoi(strings.TrimPrefix(tag, "go1."))
		return err == nil && minor <= 26
	}
	return false
}

package policy

import (
	"errors"
	"fmt"
	"path"
	"strings"
)

// Glob is a path pattern with gitignore-like rules:
//   - a pattern without a slash matches the file name at any depth
//     ("Makefile", "*.golden");
//   - a pattern with a slash is anchored at the repository root, and a
//     leading slash is optional ("/hack/e2e/**" equals "hack/e2e/**"), except
//     before a single name, which it anchors ("/Makefile" is the root's);
//   - "**" matches zero or more directories; a trailing slash means
//     "everything below" ("test/" equals "test/**");
//   - other segments use path.Match syntax (*, ?, [...]).
type Glob struct {
	pattern  string
	segments []string
}

// CompileGlob checks a pattern and returns it ready for matching.
func CompileGlob(pattern string) (Glob, error) {
	p := strings.TrimSpace(pattern)
	if p == "" {
		return Glob{}, errors.New("empty pattern")
	}
	if strings.HasSuffix(p, "/") {
		p += "**"
	}
	if !strings.Contains(p, "/") {
		p = "**/" + p
	}
	p = strings.TrimPrefix(p, "/")
	segs := strings.Split(p, "/")
	for _, s := range segs {
		if s == "**" {
			continue
		}
		if _, err := path.Match(s, ""); err != nil {
			return Glob{}, fmt.Errorf("pattern %q: %w", pattern, err)
		}
	}
	return Glob{pattern: pattern, segments: segs}, nil
}

// String returns the pattern as written.
func (g Glob) String() string { return g.pattern }

// Match reports whether a slash-separated path relative to the repository
// root matches the pattern.
func (g Glob) Match(p string) bool {
	return matchSegments(g.segments, strings.Split(p, "/"))
}

func matchSegments(pat, name []string) bool {
	for len(pat) > 0 {
		if pat[0] == "**" {
			rest := pat[1:]
			for i := 0; i <= len(name); i++ {
				if matchSegments(rest, name[i:]) {
					return true
				}
			}
			return false
		}
		if len(name) == 0 {
			return false
		}
		if ok, _ := path.Match(pat[0], name[0]); !ok {
			return false
		}
		pat, name = pat[1:], name[1:]
	}
	return len(name) == 0
}

// globSet is an ordered list of compiled patterns.
type globSet []Glob

func compileGlobs(patterns []string) (globSet, error) {
	out := make(globSet, 0, len(patterns))
	for _, p := range patterns {
		g, err := CompileGlob(p)
		if err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, nil
}

// match returns the first pattern that matches p.
func (s globSet) match(p string) (string, bool) {
	for _, g := range s {
		if g.Match(p) {
			return g.String(), true
		}
	}
	return "", false
}

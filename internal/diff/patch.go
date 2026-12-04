package diff

import (
	"bufio"
	"bytes"
	"fmt"
	"strconv"
	"strings"
)

// Status says how a file changed between two revisions.
type Status string

// File statuses.
const (
	Added    Status = "added"
	Modified Status = "modified"
	Deleted  Status = "deleted"
	Renamed  Status = "renamed"
)

// Line is one added or removed line. Number is the line number in the head
// file for added lines and in the base file for removed lines.
type Line struct {
	Number int
	Text   string
}

// Change is one file that differs between two revisions.
type Change struct {
	// Path is the path at head; for a deleted file it is the path at base.
	Path string
	// OldPath is the path at base; it differs from Path only for renames.
	OldPath string
	Status  Status
	Binary  bool
	Added   []Line
	Removed []Line
}

// ChangedLines returns the number of added and removed lines.
func (c Change) ChangedLines() int { return len(c.Added) + len(c.Removed) }

// parsePatch reads the output of `git diff --unified=0` with a/ and b/
// prefixes.
func parsePatch(patch []byte) ([]Change, error) {
	var (
		changes []Change
		cur     *Change
		oldLine int
		newLine int
	)
	flush := func() {
		if cur != nil {
			if cur.OldPath == "" {
				cur.OldPath = cur.Path
			}
			changes = append(changes, *cur)
		}
	}
	sc := bufio.NewScanner(bytes.NewReader(patch))
	sc.Buffer(make([]byte, 1024*1024), 64*1024*1024)
	inHunk := false
	for sc.Scan() {
		line := sc.Text()
		if strings.HasPrefix(line, "diff --git ") {
			flush()
			oldPath, newPath, err := splitHeader(strings.TrimPrefix(line, "diff --git "))
			if err != nil {
				return nil, err
			}
			cur = &Change{Path: newPath, OldPath: oldPath, Status: Modified}
			inHunk = false
			continue
		}
		if cur == nil {
			continue
		}
		if inHunk && hunkLine(cur, line, &oldLine, &newLine) {
			continue
		}
		if err := parseHeaderLine(cur, line, &oldLine, &newLine, &inHunk); err != nil {
			return nil, err
		}
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("read patch: %w", err)
	}
	flush()
	return changes, nil
}

// hunkLine records one body line of a hunk and reports whether line was one.
func hunkLine(cur *Change, line string, oldLine, newLine *int) bool {
	switch {
	case strings.HasPrefix(line, "+"):
		cur.Added = append(cur.Added, Line{Number: *newLine, Text: line[1:]})
		*newLine++
	case strings.HasPrefix(line, "-"):
		cur.Removed = append(cur.Removed, Line{Number: *oldLine, Text: line[1:]})
		*oldLine++
	case strings.HasPrefix(line, `\`):
	case strings.HasPrefix(line, " "):
		*oldLine++
		*newLine++
	default:
		return false
	}
	return true
}

func parseHeaderLine(cur *Change, line string, oldLine, newLine *int, inHunk *bool) error {
	switch {
	case strings.HasPrefix(line, "@@ "):
		o, n, err := parseHunkHeader(line)
		if err != nil {
			return err
		}
		*oldLine, *newLine, *inHunk = o, n, true
	case strings.HasPrefix(line, "new file mode "):
		cur.Status = Added
	case strings.HasPrefix(line, "deleted file mode "):
		cur.Status = Deleted
	case strings.HasPrefix(line, "rename from "):
		cur.Status = Renamed
		cur.OldPath = unquote(strings.TrimPrefix(line, "rename from "))
	case strings.HasPrefix(line, "rename to "):
		cur.Status = Renamed
		cur.Path = unquote(strings.TrimPrefix(line, "rename to "))
	case strings.HasPrefix(line, "Binary files "):
		cur.Binary = true
	case strings.HasPrefix(line, "--- "):
		if p := strings.TrimPrefix(line, "--- "); p != "/dev/null" {
			cur.OldPath = strings.TrimPrefix(unquote(p), "a/")
		}
	case strings.HasPrefix(line, "+++ "):
		if p := strings.TrimPrefix(line, "+++ "); p != "/dev/null" {
			cur.Path = strings.TrimPrefix(unquote(p), "b/")
		}
	}
	if cur.Status == Deleted {
		cur.Path = cur.OldPath
	}
	return nil
}

// parseHunkHeader returns the first old and new line numbers of
// "@@ -a[,b] +c[,d] @@". For a hunk that only adds lines, a names the line
// before the insertion, which does not matter because no old lines follow.
func parseHunkHeader(line string) (int, int, error) {
	fields := strings.Fields(line)
	if len(fields) < 3 {
		return 0, 0, fmt.Errorf("bad hunk header %q", line)
	}
	o, err := hunkStart(fields[1], "-")
	if err != nil {
		return 0, 0, fmt.Errorf("bad hunk header %q: %w", line, err)
	}
	n, err := hunkStart(fields[2], "+")
	if err != nil {
		return 0, 0, fmt.Errorf("bad hunk header %q: %w", line, err)
	}
	return o, n, nil
}

func hunkStart(field, sign string) (int, error) {
	field = strings.TrimPrefix(field, sign)
	start, _, _ := strings.Cut(field, ",")
	n, err := strconv.Atoi(start)
	if err != nil {
		return 0, fmt.Errorf("line number %q: %w", start, err)
	}
	return n, nil
}

// splitHeader splits the "a/<old> b/<new>" part of a diff header. Quoted
// paths are unquoted; for unquoted paths with spaces the header is ambiguous,
// and the --- and +++ lines or rename lines that follow correct it.
func splitHeader(s string) (string, string, error) {
	if strings.HasPrefix(s, `"`) {
		old, rest, err := cutQuoted(s)
		if err != nil {
			return "", "", err
		}
		return strings.TrimPrefix(old, "a/"), strings.TrimPrefix(unquote(strings.TrimSpace(rest)), "b/"), nil
	}
	if strings.HasSuffix(s, `"`) {
		i := strings.LastIndex(s[:len(s)-1], ` "`)
		if i < 0 {
			return "", "", fmt.Errorf("bad diff header %q", s)
		}
		return strings.TrimPrefix(s[:i], "a/"), strings.TrimPrefix(unquote(s[i+1:]), "b/"), nil
	}
	// Without renames both halves are equal: "a/<p> b/<p>".
	if len(s)%2 == 1 {
		half := (len(s) - 1) / 2
		if s[half] == ' ' && s[2:half] == s[half+3:] {
			return s[2:half], s[half+3:], nil
		}
	}
	old, newPath, ok := strings.Cut(s, " b/")
	if !ok {
		return "", "", fmt.Errorf("bad diff header %q", s)
	}
	return strings.TrimPrefix(old, "a/"), newPath, nil
}

func cutQuoted(s string) (string, string, error) {
	for i := 1; i < len(s); i++ {
		if s[i] == '\\' {
			i++
			continue
		}
		if s[i] == '"' {
			v, err := strconv.Unquote(s[:i+1])
			if err != nil {
				return "", "", fmt.Errorf("bad quoted path %q: %w", s[:i+1], err)
			}
			return v, s[i+1:], nil
		}
	}
	return "", "", fmt.Errorf("unterminated quoted path in %q", s)
}

// unquote decodes a path that git quoted because it contains special
// characters. Git uses C-style escapes with octal bytes, which strconv
// accepts.
func unquote(p string) string {
	if len(p) >= 2 && strings.HasPrefix(p, `"`) && strings.HasSuffix(p, `"`) {
		if v, err := strconv.Unquote(p); err == nil {
			return v
		}
	}
	return p
}

package report

import (
	"fmt"
	"strings"
)

// Extract returns the YAML inside the one report block of text. Markers
// inside code fences or inside other HTML comments do not count, so a block
// hidden in a comment or quoted in a code sample is never the one judged.
// There must be exactly one begin and one end marker outside them, and the
// block must hold exactly one ```yaml fence and nothing else.
func Extract(text string) (string, error) {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	begins, ends := markerLines(lines)
	switch {
	case len(begins) == 0 && len(ends) == 0:
		return "", ErrMissing
	case len(begins) != 1 || len(ends) != 1:
		return "", &InvalidError{Problems: []string{fmt.Sprintf(
			"want exactly one %s and one %s outside comments and code fences, found %d and %d", Begin, End, len(begins), len(ends))}}
	case ends[0] < begins[0]:
		return "", &InvalidError{Problems: []string{"the end marker comes before the begin marker"}}
	}
	return fencedYAML(lines[begins[0]+1 : ends[0]])
}

// markerLines returns the indexes of begin and end marker lines that are
// outside code fences and outside other HTML comments.
func markerLines(lines []string) (begins, ends []int) {
	var fence string
	inComment := false
	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		if fence != "" {
			if strings.HasPrefix(line, fence) && strings.TrimLeft(line, fence[:1]) == "" {
				fence = ""
			}
			continue
		}
		if inComment {
			if strings.Contains(line, "-->") {
				inComment = false
			}
			continue
		}
		switch {
		case line == Begin:
			begins = append(begins, i)
		case line == End:
			ends = append(ends, i)
		case strings.HasPrefix(line, "```") || strings.HasPrefix(line, "~~~"):
			fence = fenceOf(line)
		case strings.Contains(line, "<!--"):
			last := line[strings.LastIndex(line, "<!--"):]
			inComment = !strings.Contains(last, "-->")
		}
	}
	return begins, ends
}

func fenceOf(line string) string {
	ch := line[:1]
	n := len(line) - len(strings.TrimLeft(line, ch))
	return strings.Repeat(ch, n)
}

func fencedYAML(block []string) (string, error) {
	var (
		body   []string
		fence  string
		fences int
	)
	for _, raw := range block {
		line := strings.TrimSpace(raw)
		if fence != "" {
			if strings.HasPrefix(line, fence) && strings.TrimLeft(line, fence[:1]) == "" {
				fence = ""
				continue
			}
			body = append(body, raw)
			continue
		}
		switch {
		case line == "":
		case strings.HasPrefix(line, "```") || strings.HasPrefix(line, "~~~"):
			fence = fenceOf(line)
			info := strings.TrimSpace(strings.TrimPrefix(line, fence))
			if info != "yaml" && info != "yml" {
				return "", &InvalidError{Problems: []string{fmt.Sprintf("the report fence must be ```yaml, found %q", line)}}
			}
			fences++
		default:
			return "", &InvalidError{Problems: []string{fmt.Sprintf("unexpected text inside the report block: %q", line)}}
		}
	}
	switch {
	case fence != "":
		return "", &InvalidError{Problems: []string{"the ```yaml fence in the report block is not closed"}}
	case fences != 1:
		return "", &InvalidError{Problems: []string{fmt.Sprintf("want one ```yaml fence in the report block, found %d", fences)}}
	}
	return strings.Join(body, "\n") + "\n", nil
}

// Block returns the report section of text: from the begin marker through
// the end marker. Text without a valid block returns an error from Extract.
func Block(text string) (string, error) {
	if _, err := Extract(text); err != nil {
		return "", err
	}
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	begins, ends := markerLines(lines)
	return strings.Join(lines[begins[0]:ends[0]+1], "\n"), nil
}

// Replace puts block into body: it replaces the existing report block, or
// appends the block when body has none.
func Replace(body, block string) string {
	lines := strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n")
	begins, ends := markerLines(lines)
	if len(begins) == 1 && len(ends) == 1 && begins[0] < ends[0] {
		out := append([]string{}, lines[:begins[0]]...)
		out = append(out, block)
		out = append(out, lines[ends[0]+1:]...)
		return strings.Join(out, "\n")
	}
	if strings.TrimSpace(body) == "" {
		return block + "\n"
	}
	return strings.TrimRight(body, "\n") + "\n\n" + block + "\n"
}

// SetStatus rewrites the status line inside the report block.
func SetStatus(text string, st Status) (string, error) {
	if _, err := Extract(text); err != nil {
		return "", err
	}
	lines := strings.Split(text, "\n")
	begins, ends := markerLines(lines)
	for i := begins[0] + 1; i < ends[0]; i++ {
		if strings.HasPrefix(lines[i], "status:") {
			// Keep the note after the value, if any.
			note := ""
			if j := strings.Index(lines[i], " #"); j >= 0 {
				note = strings.TrimRight(lines[i][j:], " ")
			}
			lines[i] = "status: " + string(st) + note
			return strings.Join(lines, "\n"), nil
		}
	}
	return "", &InvalidError{Problems: []string{"the report block has no top-level status line"}}
}

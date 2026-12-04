package report

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
)

// synonyms maps field names agents write instead of the schema's, compared
// after normalize, to the schema name.
const (
	fieldCommand  = "command"
	fieldExitCode = "exitCode"
	fieldRun      = "run"
)

var synonyms = map[string]string{
	"cmd":        fieldCommand,
	fieldRun:     fieldCommand,
	"exit":       fieldExitCode,
	"code":       fieldExitCode,
	"rc":         fieldExitCode,
	"status":     fieldExitCode,
	"returncode": fieldExitCode,
	"url":        fieldRun,
	"link":       fieldRun,
	"result":     "conclusion",
	"outcome":    "conclusion",
	"pass":       "passed",
	"fail":       "failed",
	"skip":       "skipped",
	"approvals":  "needsApproval",
	"owner":      "owner_actions",
	"actions":    "owner_actions",
	"todo":       "unimplemented",
	"test":       "tests",
}

// fieldHints names the fields of a report document that the schema does not
// know, with the field the author most likely meant, and the items of string
// lists that are not strings. The schema's own messages say what is wrong;
// these say how to fix it.
func fieldHints(js []byte) []string {
	var doc any
	if err := json.Unmarshal(js, &doc); err != nil {
		return nil
	}
	return walkHints("", doc, reflect.TypeFor[Report]())
}

func walkHints(path string, v any, t reflect.Type) []string {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch t.Kind() {
	case reflect.Struct:
		m, ok := v.(map[string]any)
		if !ok {
			return nil
		}
		return structHints(path, m, t)
	case reflect.Slice:
		list, ok := v.([]any)
		if !ok {
			return nil
		}
		var out []string
		for i, item := range list {
			at := fmt.Sprintf("%s[%d]", path, i)
			if t.Elem().Kind() == reflect.String {
				if _, ok := item.(string); !ok {
					out = append(out, fmt.Sprintf("%s: must be a string, not %s; write the item as one line of text", at, kindOf(item)))
				}
				continue
			}
			out = append(out, walkHints(at, item, t.Elem())...)
		}
		return out
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		if _, ok := v.(float64); ok || v == nil {
			return nil
		}
		return []string{fmt.Sprintf("%s: must be a number, not %s; a comment after the value starts with #", path, describe(v))}
	default:
		return nil
	}
}

// describe names a JSON value for a hint, quoting short strings so that the
// author sees what the parser read.
func describe(v any) string {
	s, ok := v.(string)
	if !ok {
		return kindOf(v)
	}
	const maxLen = 40
	if len(s) > maxLen {
		s = s[:maxLen] + "..."
	}
	return fmt.Sprintf("the text %q", s)
}

func structHints(path string, m map[string]any, t reflect.Type) []string {
	fields := map[string]reflect.Type{}
	var names []string
	for f := range t.Fields() {
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "" || name == "-" {
			continue
		}
		fields[name] = f.Type
		names = append(names, name)
	}
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	var out []string
	for _, k := range keys {
		child := k
		if path != "" {
			child = path + "." + k
		}
		if ft, ok := fields[k]; ok {
			out = append(out, walkHints(child, m[k], ft)...)
			continue
		}
		where := path
		if where == "" {
			where = "top level"
		}
		msg := fmt.Sprintf("%s: unknown field %q", where, k)
		if s := suggest(k, names, m); s != "" {
			msg += fmt.Sprintf("; the field is %q", s)
		} else {
			msg += "; the fields here are " + strings.Join(names, ", ")
		}
		out = append(out, msg)
	}
	return out
}

// suggest returns the known field that key most likely means and that the
// object does not already have, or "".
func suggest(key string, names []string, have map[string]any) string {
	free := func(name string) bool {
		_, taken := have[name]
		return slices.Contains(names, name) && !taken
	}
	n := normalize(key)
	for _, name := range names {
		if normalize(name) == n && free(name) {
			return name
		}
	}
	if s, ok := synonyms[n]; ok && free(s) {
		return s
	}
	best, bestDist := "", 3
	for _, name := range names {
		if d := distance(n, normalize(name)); d < bestDist && free(name) && len(n) >= 4 {
			best, bestDist = name, d
		}
	}
	return best
}

func normalize(s string) string {
	return strings.ToLower(strings.NewReplacer("_", "", "-", "", " ", "").Replace(s))
}

// distance is the Levenshtein distance of two short ASCII strings.
func distance(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(b)]
}

func kindOf(v any) string {
	switch v.(type) {
	case map[string]any:
		return "an object"
	case []any:
		return "a list"
	case float64:
		return "a number"
	case bool:
		return "a boolean"
	case nil:
		return "null"
	default:
		return "a " + reflect.TypeOf(v).String()
	}
}

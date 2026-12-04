package golang

import (
	"regexp"
	"strings"
)

// nolintDirective matches a //nolint directive with its optional linter list and
// trailing explanation.
var nolintDirective = regexp.MustCompile(`//\s?nolint(:([\w,\-]+))?(\s*//\s*(.*))?`)

// SuppressionProblem checks one line of Go for a //nolint directive. It
// returns a description of what is wrong, or "" when the line has no
// directive or the directive names its linters and gives a reason.
func SuppressionProblem(line string) string {
	m := nolintDirective.FindStringSubmatch(line)
	if m == nil {
		return ""
	}
	linters, reason := m[2], strings.TrimSpace(m[4])
	switch {
	case linters == "":
		return "//nolint without a linter name"
	case linters == "all" || strings.Contains(","+linters+",", ",all,"):
		return "//nolint:all switches off every linter"
	case reason == "":
		return "//nolint:" + linters + " without a reason after //"
	}
	return ""
}

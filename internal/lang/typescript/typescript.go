// Package typescript holds token-level knowledge of TypeScript and
// JavaScript: test files, skips and focused tests, expect calls, test
// detection in production code, placeholder throws and lint suppressions.
// v0.1 works on lines, not a syntax tree, so its test findings are warnings.
package typescript

import (
	"path"
	"regexp"
	"strings"
)

var sourceExt = map[string]bool{
	".ts": true, ".tsx": true, ".mts": true, ".cts": true,
	".js": true, ".jsx": true, ".mjs": true, ".cjs": true,
	".vue": true, ".svelte": true,
}

// IsSource reports whether path is a TypeScript or JavaScript source file.
func IsSource(p string) bool { return sourceExt[path.Ext(p)] }

var testFile = regexp.MustCompile(`\.(test|spec|e2e)\.[cm]?[jt]sx?$`)

// IsTestFile reports whether path holds Vitest, Jest or Playwright tests.
func IsTestFile(p string) bool {
	return testFile.MatchString(p) || strings.Contains("/"+p, "/__tests__/")
}

// Test markers found on a line of a test file.
const (
	MarkerSkip = "skip"
	MarkerOnly = "only"
	MarkerTodo = "todo"
)

var (
	skipCall = regexp.MustCompile(`\b(it|test|describe|suite|bench)\.(skip|skipIf|runIf)\b|\b(xit|xtest|xdescribe)\s*\(`)
	onlyCall = regexp.MustCompile(`\b(it|test|describe|suite)\.only\b|\b(fit|fdescribe)\s*\(`)
	todoCall = regexp.MustCompile(`\b(it|test|describe)\.todo\b`)
	expect   = regexp.MustCompile(`\bexpect(\.soft|\.poll)?\s*\(`)
)

// TestMarkers returns the skip, focus and todo markers on one line.
func TestMarkers(line string) []string {
	code := stripLineComment(line)
	var out []string
	if skipCall.MatchString(code) {
		out = append(out, MarkerSkip)
	}
	if onlyCall.MatchString(code) {
		out = append(out, MarkerOnly)
	}
	if todoCall.MatchString(code) {
		out = append(out, MarkerTodo)
	}
	return out
}

// CountExpects returns the number of expect calls in a file, comments aside.
func CountExpects(src []byte) int {
	n := 0
	for line := range strings.SplitSeq(string(src), "\n") {
		n += len(expect.FindAllStringIndex(stripLineComment(line), -1))
	}
	return n
}

var testDetection = []*regexp.Regexp{
	regexp.MustCompile(`process\.env\.(VITEST|VITEST_WORKER_ID|JEST_WORKER_ID|CI|GITHUB_ACTIONS|PLAYWRIGHT_TEST_BASE_URL)\b`),
	regexp.MustCompile(`process\.env\[\s*['"](VITEST|JEST_WORKER_ID|CI|GITHUB_ACTIONS)['"]\s*\]`),
	regexp.MustCompile(`NODE_ENV\s*[!=]==?\s*['"]test['"]|['"]test['"]\s*[!=]==?\s*process\.env\.NODE_ENV`),
	regexp.MustCompile(`import\.meta\.env\.(MODE\s*[!=]==?\s*['"]test['"]|VITEST\b)`),
	regexp.MustCompile(`import\.meta\.vitest\b`),
}

// TestDetection returns the matched text when a line of production code
// checks whether it runs under a test runner or in CI.
func TestDetection(line string) (string, bool) {
	code := stripLineComment(line)
	for _, re := range testDetection {
		if m := re.FindString(code); m != "" {
			return m, true
		}
	}
	return "", false
}

var notImplemented = regexp.MustCompile(`(?i)throw\s+new\s+\w*Error\s*\(\s*['"\x60](not (yet )?implemented|unimplemented|todo)`)

// IsStub reports whether a line throws a "not implemented" error.
func IsStub(line string) bool { return notImplemented.MatchString(line) }

var (
	eslintDisable = regexp.MustCompile(`eslint-disable(-next-line|-line)?\b(.*)$`)
	tsDirective   = regexp.MustCompile(`@ts-(ignore|nocheck|expect-error)\b:?\s*(.*)$`)
)

// SuppressionProblem checks one line for eslint-disable, @ts-ignore,
// @ts-nocheck and @ts-expect-error. It returns what is wrong, or "" when the
// line has no directive or the directive names its rules and gives a reason.
func SuppressionProblem(line string) string {
	if m := eslintDisable.FindStringSubmatch(line); m != nil {
		rest := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(m[2]), "*/"))
		rules, reason, _ := strings.Cut(rest, "--")
		rules, reason = strings.TrimSpace(rules), strings.TrimSpace(reason)
		switch {
		case rules == "":
			return "eslint-disable without rule names"
		case reason == "":
			return "eslint-disable " + rules + " without a reason after --"
		}
	}
	if m := tsDirective.FindStringSubmatch(line); m != nil {
		reason := strings.TrimSpace(strings.TrimSuffix(m[2], "*/"))
		if reason == "" {
			return "@ts-" + m[1] + " without a reason"
		}
	}
	return ""
}

// stripLineComment drops a trailing // comment and whole-line block comment
// continuations. Strings that contain // are rare in the patterns above, so
// the approximation is good enough for a warning-level check.
func stripLineComment(line string) string {
	t := strings.TrimSpace(line)
	if strings.HasPrefix(t, "*") || strings.HasPrefix(t, "/*") {
		return ""
	}
	if before, _, ok := strings.Cut(line, "//"); ok && !strings.HasSuffix(before, ":") {
		return before
	}
	return line
}

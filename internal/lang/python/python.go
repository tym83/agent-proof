// Package python reads pytest results: which files hold tests, the JUnit XML
// report of a run (`pytest --junitxml`) and the test list of
// `pytest --collect-only -q`. It knows the tests only from what pytest
// reports; there is no syntax tree of Python here.
package python

import (
	"bufio"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"path"
	"regexp"
	"strings"
)

// Test outcomes in the words of `go test -json`, so a pytest run is judged
// by the same rules as a Go run.
const (
	Pass = "pass"
	Fail = "fail"
	Skip = "skip"
)

// NameSeparator joins the classes and the function of a test in a pytest
// node id: tests/test_calc.py::TestAdd::test_zero.
const NameSeparator = "::"

var (
	pytestFile = regexp.MustCompile(`(^|/)(test_[^/]*|[^/]*_test)\.py$`)
	testsDir   = regexp.MustCompile(`(^|/)tests?/(.*/)?test[^/]*\.py$`)
)

// IsTestFile reports whether path holds Python tests: the default pytest
// patterns test_*.py and *_test.py, and test*.py under a tests/ or test/
// directory, which `python -m unittest discover` finds.
func IsTestFile(p string) bool {
	return pytestFile.MatchString(p) || testsDir.MatchString(p)
}

// Test is the outcome of one test in a pytest run.
type Test struct {
	// Name is the node id without the file: Class::test_name[param].
	Name    string
	Outcome string
	// Output holds the failure or error messages.
	Output string
}

// File is one test file of a pytest run. Failed without tests means the file
// did not load: pytest reports a collection error for it. Skipped without
// tests means the whole module was skipped at import.
type File struct {
	// Path is the file path in the repository as Resolve returned it, or
	// the path pytest reported when Resolve knew no such file.
	Path    string
	Failed  bool
	Skipped bool
	Message string
	Tests   []Test
}

type junitCase struct {
	Classname string        `xml:"classname,attr"`
	Name      string        `xml:"name,attr"`
	File      string        `xml:"file,attr"`
	Failures  []junitResult `xml:"failure"`
	Errors    []junitResult `xml:"error"`
	Skipped   []junitResult `xml:"skipped"`
}

type junitResult struct {
	Message string `xml:"message,attr"`
	Text    string `xml:",chardata"`
}

type junitSuite struct {
	Cases  []junitCase  `xml:"testcase"`
	Suites []junitSuite `xml:"testsuite"`
}

func (s junitSuite) cases() []junitCase {
	out := append([]junitCase{}, s.Cases...)
	for _, c := range s.Suites {
		out = append(out, c.cases()...)
	}
	return out
}

// IsJUnit reports whether data looks like a JUnit XML report rather than
// JSON, so the caller can tell the formats apart by content.
func IsJUnit(data []byte) bool {
	t := bytes.TrimSpace(data)
	return bytes.HasPrefix(t, []byte("<?xml")) || bytes.HasPrefix(t, []byte("<testsuite"))
}

// ReadJUnit parses a JUnit XML report that pytest wrote. Run pytest with
// `-o junit_family=xunit1`: that family adds the file attribute, which
// helps to find the file when a directory name holds a dot.
//
// pytest derives the classname from the node id: the file path with slashes
// turned into dots and ".py" dropped, then the classes. The file attribute
// alone is not enough, because it names the file that defines the function,
// which for a test method inherited from a mixin is another module. So the
// file is the longest dotted prefix of the classname that resolve maps to a
// file of the repository; resolve takes a path relative to the pytest
// rootdir and returns the repository path, or "" when there is no such file.
func ReadJUnit(data []byte, resolve func(string) string) ([]File, error) {
	var root struct {
		XMLName xml.Name
		junitSuite
	}
	if err := xml.Unmarshal(data, &root); err != nil {
		return nil, fmt.Errorf("junit report: %w", err)
	}
	if n := root.XMLName.Local; n != "testsuites" && n != "testsuite" {
		return nil, fmt.Errorf("junit report: root element <%s>, want <testsuites> or <testsuite>", n)
	}
	var files []File
	index := map[string]int{}
	tests := map[string]map[string]int{}
	for _, c := range root.cases() {
		if c.Name == "" {
			return nil, errors.New("junit report: a testcase without a name")
		}
		outcome, output := caseOutcome(c)
		file, name := locate(c, resolve)
		i, ok := index[file]
		if !ok {
			i = len(files)
			index[file] = i
			files = append(files, File{Path: file})
			tests[file] = map[string]int{}
		}
		f := &files[i]
		if name == "" {
			// A testcase for the module itself: a collection error or a
			// module-level skip.
			switch outcome {
			case Fail:
				f.Failed = true
			case Skip:
				f.Skipped = true
			}
			f.Message = joinOutput(f.Message, output)
			continue
		}
		if outcome == Fail {
			f.Failed = true
		}
		// pytest writes a second testcase when the teardown of a test fails;
		// the worse outcome wins.
		if j, ok := tests[file][name]; ok {
			t := &f.Tests[j]
			if rank(outcome) > rank(t.Outcome) {
				t.Outcome = outcome
			}
			t.Output = joinOutput(t.Output, output)
			continue
		}
		tests[file][name] = len(f.Tests)
		f.Tests = append(f.Tests, Test{Name: name, Outcome: outcome, Output: output})
	}
	return files, nil
}

func rank(outcome string) int {
	switch outcome {
	case Fail:
		return 2
	case Pass:
		return 1
	default:
		return 0
	}
}

func joinOutput(a, b string) string {
	switch {
	case a == "":
		return b
	case b == "":
		return a
	default:
		return a + "\n" + b
	}
}

// caseOutcome maps a testcase to pass, fail or skip. An error (in setup,
// teardown or collection) is a failure; an expected failure (xfail) is
// reported by pytest as skipped and stays a skip.
func caseOutcome(c junitCase) (outcome, output string) {
	bad := append(append([]junitResult{}, c.Failures...), c.Errors...)
	if len(bad) > 0 {
		var parts []string
		for _, r := range bad {
			parts = append(parts, strings.TrimSpace(firstNonEmpty(r.Text, r.Message)))
		}
		return Fail, strings.Join(parts, "\n")
	}
	if len(c.Skipped) > 0 {
		return Skip, strings.TrimSpace(firstNonEmpty(c.Skipped[0].Message, c.Skipped[0].Text))
	}
	return Pass, ""
}

func firstNonEmpty(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return a
	}
	return b
}

// dotted turns a file path into the module part of a pytest classname.
func dotted(p string) string {
	return strings.ReplaceAll(strings.TrimSuffix(p, ".py"), "/", ".")
}

// locate returns the repository path of the test file and the node id of the
// test without the file; the name is "" for a testcase of the module itself.
func locate(c junitCase, resolve func(string) string) (file, name string) {
	// A testcase with an empty classname stands for the module: its name is
	// the dotted module path.
	qualified, leaf := c.Classname, c.Name
	if qualified == "" {
		qualified, leaf = c.Name, ""
	}
	finish := func(file, rest string) (string, string) {
		var parts []string
		if rest != "" {
			parts = strings.Split(rest, ".")
		}
		if leaf != "" {
			parts = append(parts, leaf)
		}
		return file, strings.Join(parts, NameSeparator)
	}
	if attr := path.Clean(strings.ReplaceAll(c.File, "\\", "/")); c.File != "" && strings.HasSuffix(attr, ".py") {
		d := dotted(attr)
		if qualified == d || strings.HasPrefix(qualified, d+".") {
			if r := resolve(attr); r != "" {
				attr = r
			}
			return finish(attr, strings.TrimPrefix(strings.TrimPrefix(qualified, d), "."))
		}
	}
	parts := strings.Split(qualified, ".")
	for k := len(parts); k >= 1; k-- {
		if r := resolve(strings.Join(parts[:k], "/") + ".py"); r != "" {
			return finish(r, strings.Join(parts[k:], "."))
		}
	}
	// No file of the repository matches: keep what pytest said, so the
	// test still counts in the run and its failures are still reported.
	if c.File != "" {
		return c.File, leaf
	}
	return strings.Join(parts, "/") + ".py", leaf
}

// ListedTest is one test that `pytest --collect-only -q` printed.
type ListedTest struct {
	// File is the path as pytest printed it, relative to its rootdir.
	File string
	// Name is the node id without the file.
	Name string
}

// ReadCollectOnly parses the output of `pytest --collect-only -q`: one node
// id per line (path::Class::test), then an empty line and the summary,
// errors and warnings. Only the lines before the first empty line are read;
// a line there that is not a node id is an error, so other output does not
// pass for an empty list.
func ReadCollectOnly(data []byte) ([]ListedTest, error) {
	var out []ListedTest
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 64*1024), 16*1024*1024)
	for sc.Scan() {
		line := strings.TrimRight(sc.Text(), "\r")
		if strings.TrimSpace(line) == "" {
			break
		}
		file, name, ok := strings.Cut(line, NameSeparator)
		if !ok || file == "" || name == "" {
			if len(out) == 0 && isSummary(line) {
				// "no tests collected in 0.01s", "1 error in 0.06s": the
				// summary line follows the list directly when it is empty.
				break
			}
			return nil, fmt.Errorf("pytest --collect-only output: %q is not a node id", line)
		}
		out = append(out, ListedTest{File: file, Name: name})
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("pytest --collect-only output: %w", err)
	}
	return out, nil
}

var summary = regexp.MustCompile(`^(no tests (collected|ran)|\d+ (tests? collected|errors?|warnings?|deselected)|=+ .* =+$|!+ .* !+$)`)

func isSummary(line string) bool { return summary.MatchString(strings.TrimSpace(line)) }

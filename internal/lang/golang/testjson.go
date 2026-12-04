package golang

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
)

// Test outcomes as test2json reports them.
const (
	Pass = "pass"
	Fail = "fail"
	Skip = "skip"
)

// event is one line of `go test -json` (test2json) output. Go 1.24 and later
// report build failures as build-output and build-fail events keyed by
// ImportPath.
type event struct {
	Action     string `json:"Action"`
	Package    string `json:"Package"`
	Test       string `json:"Test"`
	Output     string `json:"Output"`
	ImportPath string `json:"ImportPath"`
	// FailedBuild is set on a package's fail event when the package or one
	// of its dependencies did not compile.
	FailedBuild string `json:"FailedBuild"`
}

// TestRun is the result of one `go test -json` run.
type TestRun struct {
	// outcomes maps "package\x00test" to the last pass, fail or skip.
	outcomes map[string]string
	// started holds tests that reported run but no outcome, which happens
	// when the binary exits or panics mid-test.
	started map[string]bool
	// packages maps each package to its package-level outcome ("" while
	// the run did not report one).
	packages    map[string]string
	buildFailed map[string]bool
	output      map[string][]string
	// Ignored counts lines that were not test2json events.
	Ignored int
}

// TestResult is the outcome of one test or package.
type TestResult struct {
	Package string `json:"package"`
	Test    string `json:"test,omitempty"`
	Outcome string `json:"outcome"`
	// Output is the last lines the test printed, for failure messages.
	Output string `json:"output,omitempty"`
}

// ReadTestRun parses test2json output. Lines that are not JSON events (build
// errors that go test prints outside test2json, or anything a wrapper
// script adds) are counted in Ignored and otherwise skipped: test output
// itself always arrives inside Output events, so a skipped line cannot forge
// a result.
func ReadTestRun(r io.Reader) (*TestRun, error) {
	run := &TestRun{
		outcomes:    map[string]string{},
		started:     map[string]bool{},
		packages:    map[string]string{},
		buildFailed: map[string]bool{},
		output:      map[string][]string{},
	}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 1024*1024), 64*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var ev event
		if err := json.Unmarshal([]byte(line), &ev); err != nil || ev.Action == "" {
			run.Ignored++
			continue
		}
		run.add(ev)
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("read test2json output: %w", err)
	}
	return run, nil
}

func (r *TestRun) add(ev event) {
	switch ev.Action {
	case "build-fail":
		// The import path of a test build reads "pkg [pkg.test]".
		pkg, _, _ := strings.Cut(ev.ImportPath, " [")
		r.buildFailed[pkg] = true
		return
	case "build-output":
		return
	}
	if ev.Package == "" {
		return
	}
	if ev.FailedBuild != "" {
		r.buildFailed[ev.Package] = true
	}
	if _, ok := r.packages[ev.Package]; !ok {
		r.packages[ev.Package] = ""
	}
	key := ev.Package + "\x00" + ev.Test
	switch ev.Action {
	case "run":
		r.started[key] = true
	case "output":
		r.output[key] = append(r.output[key], ev.Output)
		if n := len(r.output[key]); n > 20 {
			r.output[key] = r.output[key][n-20:]
		}
	case Pass, Fail, Skip:
		if ev.Test == "" {
			r.packages[ev.Package] = ev.Action
			return
		}
		r.outcomes[key] = ev.Action
		delete(r.started, key)
	}
}

// Packages returns the import paths the run reported on.
func (r *TestRun) Packages() map[string]bool {
	out := map[string]bool{}
	for p := range r.packages {
		out[p] = true
	}
	return out
}

// Executed reports whether a top-level test or subtest ran: it reported an
// outcome or at least started.
func (r *TestRun) Executed(pkg, test string) bool {
	key := pkg + "\x00" + test
	_, done := r.outcomes[key]
	return done || r.started[key]
}

// ExecutedAnywhere reports whether a test or subtest of this name ran in any
// package. Subtests whose names come from data, such as testscript files,
// cannot be found in the source; the run is the only record of them.
func (r *TestRun) ExecutedAnywhere(test string) bool {
	suffix := "\x00" + test
	for key := range r.outcomes {
		if strings.HasSuffix(key, suffix) {
			return true
		}
	}
	for key := range r.started {
		if strings.HasSuffix(key, suffix) {
			return true
		}
	}
	return false
}

// Outcome returns the outcome of a test: pass, fail, skip, or "" when it did
// not run.
func (r *TestRun) Outcome(pkg, test string) string {
	key := pkg + "\x00" + test
	if o, ok := r.outcomes[key]; ok {
		return o
	}
	if r.started[key] {
		return Fail
	}
	return ""
}

// BuildFailed reports whether the package did not compile.
func (r *TestRun) BuildFailed(pkg string) bool {
	if r.buildFailed[pkg] {
		return true
	}
	if r.packages[pkg] != Fail {
		return false
	}
	for k := range r.outcomes {
		if strings.HasPrefix(k, pkg+"\x00") {
			return false
		}
	}
	for k := range r.started {
		if strings.HasPrefix(k, pkg+"\x00") {
			return false
		}
	}
	return true
}

// Failures returns every failed test, every test that started and never
// finished, and every package that failed without a failing test (a build
// failure, a panic in TestMain or a non-zero exit).
func (r *TestRun) Failures() []TestResult {
	var out []TestResult
	failedPkgs := map[string]bool{}
	for k, o := range r.outcomes {
		if o == Fail {
			pkg, test, _ := strings.Cut(k, "\x00")
			out = append(out, TestResult{Package: pkg, Test: test, Outcome: Fail, Output: r.tail(k)})
			failedPkgs[pkg] = true
		}
	}
	for k := range r.started {
		pkg, test, _ := strings.Cut(k, "\x00")
		out = append(out, TestResult{Package: pkg, Test: test, Outcome: Fail, Output: "test started and never reported a result\n" + r.tail(k)})
		failedPkgs[pkg] = true
	}
	for pkg, o := range r.packages {
		if (o == Fail || r.buildFailed[pkg]) && !failedPkgs[pkg] {
			out = append(out, TestResult{Package: pkg, Outcome: Fail, Output: r.tail(pkg + "\x00")})
		}
	}
	for pkg := range r.buildFailed {
		if _, ok := r.packages[pkg]; !ok {
			out = append(out, TestResult{Package: pkg, Outcome: Fail, Output: "build failed"})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Package != out[j].Package {
			return out[i].Package < out[j].Package
		}
		return out[i].Test < out[j].Test
	})
	return out
}

// Counts returns the number of tests, subtests included, that passed, failed
// and were skipped.
func (r *TestRun) Counts() (passed, failed, skipped int) {
	for _, o := range r.outcomes {
		switch o {
		case Pass:
			passed++
		case Fail:
			failed++
		case Skip:
			skipped++
		}
	}
	return passed, failed + len(r.started), skipped
}

func (r *TestRun) tail(key string) string {
	lines := r.output[key]
	if len(lines) > 5 {
		lines = lines[len(lines)-5:]
	}
	return strings.TrimRight(strings.Join(lines, ""), "\n")
}

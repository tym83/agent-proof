// Package check holds one file per rule family. Each check is a function
// from the diff, the parsed sources and the base policy to findings; checks
// never run git or call the network themselves.
package check

import (
	"fmt"
	"path"
	"sort"
	"sync"
	"time"

	"github.com/tym83/agent-proof/internal/approval"
	"github.com/tym83/agent-proof/internal/diff"
	"github.com/tym83/agent-proof/internal/finding"
	"github.com/tym83/agent-proof/internal/lang/golang"
	"github.com/tym83/agent-proof/internal/policy"
	"github.com/tym83/agent-proof/internal/report"
)

// Source is the file tree of one revision.
type Source interface {
	Paths() []string
	Read(path string) ([]byte, bool, error)
}

// Input is everything the checks look at.
type Input struct {
	Changes []diff.Change
	Base    *Revision
	Head    *Revision
	// HeadCommit is the head commit name, or "" when the head is a
	// snapshot of the working tree.
	HeadCommit string
	// Policy is the base policy.
	Policy *policy.Policy

	// ReportLoaded is false when no report source was given, so the report
	// rules are not evaluated (local runs without a report).
	ReportLoaded bool
	Report       *report.Report
	ReportErr    error
	// CIRequired is true in the CI verdict of a pull request: a DONE report
	// must then name the head commit and a successful CI job on it. The
	// local gate leaves it false, because that job cannot exist yet.
	CIRequired bool
	// CIProblems are what the engine found wrong with the CI job the
	// report names, read through the GitHub API.
	CIProblems []string

	// HeadRun is the verdict job's own `go test -json` run of the head.
	HeadRun *golang.TestRun
	// BaseRun is the run of the new tests against the base code.
	BaseRun *golang.TestRun
	// BaseTests lists, per test file, the Vitest and pytest tests that
	// exist at the base (from `vitest list` or `pytest --collect-only`); nil
	// when no list was given. These tests have no syntax tree here, so this
	// list is what tells a new test from an existing one.
	BaseTests map[string]map[string]bool
	// BugFix is true when the task is a bug fix, so AP-TEST-006 applies.
	BugFix bool

	// RepoRules are the active rules of the base branch; nil when the
	// GitHub API is not available.
	RepoRules []approval.Rule

	Now time.Time
}

// SkipError says a check could not be evaluated for lack of input; the run
// reports the reason and goes on.
type SkipError struct {
	Reason string
}

func (e *SkipError) Error() string { return e.Reason }

func skip(reason string) error { return &SkipError{Reason: reason} }

// Revision caches the parsed Go files of one revision.
type Revision struct {
	src Source

	mu       sync.Mutex
	dirs     map[string][]string
	goFiles  map[string]*golang.File
	problems []string
	modules  *golang.Modules
}

// NewRevision wraps a source tree.
func NewRevision(src Source) *Revision {
	r := &Revision{src: src, dirs: map[string][]string{}, goFiles: map[string]*golang.File{}}
	for _, p := range src.Paths() {
		d := path.Dir(p)
		r.dirs[d] = append(r.dirs[d], p)
	}
	return r
}

// Read returns a file of the revision.
func (r *Revision) Read(p string) ([]byte, bool, error) {
	data, ok, err := r.src.Read(p)
	if err != nil {
		return nil, false, fmt.Errorf("read %s: %w", p, err)
	}
	return data, ok, nil
}

// Paths returns every file of the revision.
func (r *Revision) Paths() []string { return r.src.Paths() }

// Go returns the parsed Go file at p, or nil when it does not exist or does
// not parse. Parse failures are kept in Problems.
func (r *Revision) Go(p string) (*golang.File, error) {
	r.mu.Lock()
	if f, ok := r.goFiles[p]; ok {
		r.mu.Unlock()
		return f, nil
	}
	r.mu.Unlock()
	data, ok, err := r.Read(p)
	if err != nil || !ok {
		return nil, err
	}
	f, perr := golang.Analyze(p, data)
	r.mu.Lock()
	defer r.mu.Unlock()
	if perr != nil {
		r.problems = append(r.problems, perr.Error())
		f = nil
	}
	r.goFiles[p] = f
	return f, nil
}

// GoTestFiles returns the parsed Go test files directly in dir.
func (r *Revision) GoTestFiles(dir string) ([]*golang.File, error) {
	return r.goDir(dir, golang.IsTestFile)
}

// GoSourceFiles returns the parsed non-test Go files directly in dir.
func (r *Revision) GoSourceFiles(dir string) ([]*golang.File, error) {
	return r.goDir(dir, func(p string) bool { return !golang.IsTestFile(p) })
}

func (r *Revision) goDir(dir string, keep func(string) bool) ([]*golang.File, error) {
	var out []*golang.File
	for _, p := range r.dirs[dir] {
		if !golang.IsSource(p) || !keep(p) {
			continue
		}
		f, err := r.Go(p)
		if err != nil {
			return nil, err
		}
		if f != nil {
			out = append(out, f)
		}
	}
	return out, nil
}

// TestFiles returns every parsed Go test file of the revision.
func (r *Revision) TestFiles() ([]*golang.File, error) {
	var out []*golang.File
	for _, p := range r.src.Paths() {
		if !golang.IsTestFile(p) || isVendored(p) {
			continue
		}
		f, err := r.Go(p)
		if err != nil {
			return nil, err
		}
		if f != nil {
			out = append(out, f)
		}
	}
	return out, nil
}

// Modules returns the Go modules of the revision.
func (r *Revision) Modules() (golang.Modules, error) {
	r.mu.Lock()
	if r.modules != nil {
		defer r.mu.Unlock()
		return *r.modules, nil
	}
	r.mu.Unlock()
	gomods := map[string][]byte{}
	for _, p := range r.src.Paths() {
		if path.Base(p) != "go.mod" || isVendored(p) {
			continue
		}
		data, ok, err := r.Read(p)
		if err != nil {
			return golang.Modules{}, err
		}
		if ok {
			gomods[p] = data
		}
	}
	m, err := golang.ParseModules(gomods)
	if err != nil {
		return golang.Modules{}, fmt.Errorf("read Go modules: %w", err)
	}
	r.mu.Lock()
	r.modules = &m
	r.mu.Unlock()
	return m, nil
}

// Problems returns the files that did not parse.
func (r *Revision) Problems() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := append([]string{}, r.problems...)
	sort.Strings(out)
	return out
}

// isVendored reports whether p is vendored code or test data, which are not
// part of the module's own packages.
func isVendored(p string) bool {
	return containsSegment(p, "vendor") || containsSegment(p, "testdata")
}

func containsSegment(p, seg string) bool {
	for d := path.Dir(p); d != "." && d != "/"; d = path.Dir(d) {
		if path.Base(d) == seg {
			return true
		}
	}
	return false
}

// Check is one rule.
type Check struct {
	Rule string
	// Family is the CLI command that runs the rule on its own.
	Family string
	Run    func(in *Input) ([]finding.Finding, error)
}

// Families lists the single-family commands in the order of the help text.
var Families = []string{FamilyProtect, FamilyTests, FamilyStubs, FamilyAPI, FamilySize, FamilyReport}

// Rule families.
const (
	FamilyProtect = "protect"
	FamilyTests   = "tests"
	FamilyStubs   = "stubs"
	FamilyAPI     = "api"
	FamilySize    = "size"
	FamilyReport  = "report"
	FamilyRepo    = "repo"
)

// All returns every check of v0.1 in rule order.
func All() []Check {
	return []Check{
		{Rule: "AP-GATE-001", Family: FamilyProtect, Run: gateFiles},
		{Rule: "AP-GATE-002", Family: FamilyProtect, Run: policyWeakened},
		{Rule: "AP-CI-001", Family: FamilyProtect, Run: harnessLoosened},
		{Rule: "AP-SUPP-001", Family: FamilyProtect, Run: suppressions},
		{Rule: "AP-TEST-001", Family: FamilyTests, Run: testsRemoved},
		{Rule: "AP-TEST-002", Family: FamilyTests, Run: assertionsRemoved},
		{Rule: "AP-TEST-003", Family: FamilyTests, Run: hollowTests},
		{Rule: "AP-TEST-004", Family: FamilyTests, Run: skipsAdded},
		{Rule: "AP-TEST-005", Family: FamilyTests, Run: testsNotExecuted},
		{Rule: "AP-TEST-006", Family: FamilyTests, Run: failBefore},
		{Rule: "AP-TEST-007", Family: FamilyTests, Run: typescriptTests},
		{Rule: "AP-TEST-008", Family: FamilyTests, Run: testFailures},
		{Rule: "AP-TEST-009", Family: FamilyTests, Run: goldenFiles},
		{Rule: "AP-TEST-010", Family: FamilyTests, Run: testValuesChanged},
		{Rule: "AP-PROD-001", Family: FamilyTests, Run: testDetection},
		{Rule: "AP-STUB-001", Family: FamilyStubs, Run: stubs},
		{Rule: "AP-STUB-002", Family: FamilyStubs, Run: specialCases},
		{Rule: "AP-API-001", Family: FamilyAPI, Run: apiRemoved},
		{Rule: "AP-SIZE-001", Family: FamilySize, Run: size},
		{Rule: "AP-REPORT-001", Family: FamilyReport, Run: reportValid},
		{Rule: "AP-REPORT-002", Family: FamilyReport, Run: reportMatchesEvidence},
		{Rule: "AP-REPORT-003", Family: FamilyReport, Run: criteriaMapped},
		{Rule: "AP-REPO-001", Family: FamilyRepo, Run: repoEnforced},
	}
}

// OwnerOnly reports whether only an approver can clear a rule's findings:
// gate files, policy, test changes, golden files, removed API and literals
// that may be real constants of the domain. The Stop hook does not block on
// them once the report lists them, because the agent cannot clear them
// itself.
func OwnerOnly(rule string) bool {
	switch rule {
	case "AP-GATE-001", "AP-GATE-002", "AP-TEST-001", "AP-TEST-002", "AP-TEST-004", "AP-TEST-009", "AP-TEST-010",
		"AP-STUB-002", "AP-API-001", "AP-SIZE-001":
		return true
	}
	return false
}

// newFinding builds an error finding.
func newFinding(rule, file string, line int, scope, code, msg string) finding.Finding {
	return finding.Finding{Rule: rule, Severity: finding.Error, File: file, Line: line, Scope: scope, Code: code, Message: msg}
}

// present returns the changes whose file exists at head.
func (in *Input) present() []diff.Change {
	var out []diff.Change
	for _, c := range in.Changes {
		if c.Status != diff.Deleted {
			out = append(out, c)
		}
	}
	return out
}

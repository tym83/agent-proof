// Package engine runs agent-proof for a revision range: it resolves the
// revisions through internal/diff, loads the base policy, the report, the
// test runs and the GitHub state, runs the selected checks, applies owner
// decisions and builds the result and evidence. The CLI only parses flags and
// prints what the engine returns.
package engine

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/tym83/agent-proof/internal/approval"
	"github.com/tym83/agent-proof/internal/check"
	"github.com/tym83/agent-proof/internal/diff"
	"github.com/tym83/agent-proof/internal/evidence"
	"github.com/tym83/agent-proof/internal/finding"
	"github.com/tym83/agent-proof/internal/lang/golang"
	"github.com/tym83/agent-proof/internal/lang/python"
	"github.com/tym83/agent-proof/internal/lang/typescript"
	"github.com/tym83/agent-proof/internal/policy"
	"github.com/tym83/agent-proof/internal/report"
)

// UsageError is a mistake in how the command was called; the CLI exits 2.
type UsageError struct {
	Msg string
}

func (e *UsageError) Error() string { return e.Msg }

// Options select what one run looks at.
type Options struct {
	// Command names the CLI command, for the reproduce line.
	Command string
	Dir     string
	// Base and Head are revisions; empty Base means the merge base with the
	// remote default branch, empty Head means HEAD.
	Base, Head string
	// Worktree judges the working tree, including uncommitted and untracked
	// files, instead of a head commit.
	Worktree bool
	// Families limits the run to rule families; nil runs every rule.
	Families []string

	// TestJSON and BaseTestJSON are test runs of the head and of the new
	// tests against the base code: `go test -json` output, Vitest json
	// reports or pytest JUnit XML reports. Several files (shards, or Go,
	// Vitest and pytest) form one run.
	TestJSON     []string
	BaseTestJSON []string
	// BaseTestList is `vitest list --json` or `pytest --collect-only -q`
	// output for the changed test files at the base, which tells new Vitest
	// and pytest tests from existing ones.
	BaseTestList []string
	Coverage     string
	// BugFix forces AP-TEST-006; it is also set by a pull request title of
	// the form "fix: ..." or "fix(scope): ...".
	BugFix bool

	// ReportFile reads the report from a file; LocalReport reads
	// .agent-proof/report.md. A pull request body wins over both.
	ReportFile  string
	LocalReport bool
	// NoReport skips the report rules and reads no report. It exists for
	// pilots over pull requests merged before the project adopted acceptance
	// reports, so they measure the code rules only. It cannot be combined
	// with a pull request or a report file: the gate always judges a report.
	NoReport bool

	Repo   string
	PR     int
	GitHub approval.GitHub
	// WebHost is the host of the GitHub web pages, github.com or a GitHub
	// Enterprise Server; a CI job URL in the report must be on it. Empty
	// skips the host check.
	WebHost string

	Now     time.Time
	Version string
	Commit  string
}

// Outcome is the result of a run.
type Outcome struct {
	Result   finding.Result
	Evidence evidence.Evidence
	// Report is the parsed report, or nil when it is missing or invalid.
	Report *report.Report
	// ClaimedStatus is the status the report block states, read even when
	// the report is invalid.
	ClaimedStatus report.Status
	// Notes are diagnostics for stderr.
	Notes []string
	// Enforcement is the enforcement mode of the base policy, strict or
	// advisory. The CLI's verdict uses it to decide whether findings fail.
	Enforcement string
}

// Run judges a revision range.
func Run(ctx context.Context, opts Options) (*Outcome, error) {
	if err := validate(opts); err != nil {
		return nil, err
	}
	if opts.Now.IsZero() {
		opts.Now = time.Now()
	}
	repo, err := diff.Open(ctx, opts.Dir)
	if err != nil {
		return nil, err
	}
	pr, err := pullRequest(ctx, opts)
	if err != nil {
		return nil, err
	}
	r, err := resolve(ctx, repo, opts)
	if err != nil {
		return nil, err
	}
	defer r.close()

	in := &check.Input{
		Changes:    r.changes,
		Base:       check.NewRevision(r.baseTree),
		Head:       check.NewRevision(r.headTree),
		HeadCommit: r.headCommit,
		Policy:     r.policy,
		BugFix:     opts.BugFix || pr != nil && fixTitle.MatchString(pr.Title),
		Now:        opts.Now,
	}
	o := &Outcome{}
	reportText, err := loadReport(ctx, repo, opts, pr, in)
	if err != nil {
		return nil, err
	}
	if err := loadCI(ctx, opts, pr, r.headCommit, in); err != nil {
		return nil, err
	}
	if err := loadRuns(opts, in); err != nil {
		return nil, err
	}
	if in.RepoRules, err = repoRules(ctx, opts, pr); err != nil {
		return nil, err
	}

	findings, rules, err := runChecks(in, opts)
	if err != nil {
		return nil, err
	}
	finding.AssignIDs(findings)
	if pr != nil {
		notes, err := applyReviews(ctx, opts, pr, r, findings)
		if err != nil {
			return nil, err
		}
		o.Notes = append(o.Notes, notes...)
	}
	o.Notes = append(o.Notes, revisionNotes(in, r.policy, opts.Now)...)
	if r.adoption {
		o.Notes = append(o.Notes, AdoptionNote(r.policy.Enforcement()))
	}

	o.Report = in.Report
	o.Enforcement = r.policy.Enforcement()
	o.ClaimedStatus = report.ClaimedStatus(reportText)
	o.Result = finding.NewResult(opts.Version, opts.Command, r.baseCommit, r.headName(), findings,
		reproduce(opts, r))
	o.Evidence = buildEvidence(opts, r, in, rules, o, reportText)
	if opts.Coverage != "" {
		cov, err := diffCoverage(opts.Coverage, in)
		if err != nil {
			return nil, err
		}
		o.Evidence.Coverage = cov
	}
	return o, nil
}

// adopt handles the pull request that adopts agent-proof: its base has no
// policy file, so the built-in strict default would judge the very change
// that chooses a mode. When the head adds a valid policy, the base policy
// takes the head's enforcement mode, and only that field: a repository
// without a policy enforces nothing yet, so the head cannot weaken anything
// by choosing advisory mode. It reports whether it applied.
func adopt(base *policy.Policy, read policy.Reader, headRev string) bool {
	if !base.Source.Builtin {
		return false
	}
	head, err := policy.Load(read, headRev)
	if err != nil || head.Source.Builtin {
		return false
	}
	base.Config.Enforcement = head.Enforcement()
	return true
}

// AdoptionNote explains the enforcement mode of an adoption pull request.
func AdoptionNote(mode string) string {
	return "the base commit has no " + policy.File + ", so this change adopts agent-proof and is judged in the enforcement mode its own policy sets (" + mode + ")"
}

// validate rejects combinations of options that cannot be judged.
func validate(opts Options) error {
	if opts.NoReport && (opts.PR > 0 || opts.ReportFile != "") {
		return &UsageError{Msg: "--no-report skips the report rules for a history pilot; it cannot be combined with --pr or --report"}
	}
	if opts.PR > 0 && (opts.GitHub == nil || opts.Repo == "") {
		return &UsageError{Msg: "--pr needs GITHUB_REPOSITORY (or --repo) and a token in GH_TOKEN or GITHUB_TOKEN"}
	}
	return nil
}

// pullRequest reads the pull request named by --pr, or returns nil.
func pullRequest(ctx context.Context, opts Options) (*approval.PullRequest, error) {
	if opts.PR <= 0 {
		return nil, nil
	}
	p, err := opts.GitHub.PullRequest(ctx, opts.Repo, opts.PR)
	if err != nil {
		return nil, fmt.Errorf("read pull request #%d: %w", opts.PR, err)
	}
	return &p, nil
}

// revisionNotes reports head files that did not parse and disables of the
// policy that have expired.
func revisionNotes(in *check.Input, p *policy.Policy, now time.Time) []string {
	var notes []string
	for _, problem := range in.Head.Problems() {
		notes = append(notes, "head: "+problem)
	}
	for _, d := range p.Expired(now) {
		notes = append(notes, fmt.Sprintf("disable of %s expired on %s and no longer applies", d.Rule, d.Until))
	}
	return notes
}

// repoRules reads the rules of the pull request's base branch for
// AP-REPO-001. It returns nil when there is no pull request to read them for.
func repoRules(ctx context.Context, opts Options, pr *approval.PullRequest) ([]approval.Rule, error) {
	if pr == nil || pr.BaseRef == "" || opts.GitHub == nil || !wants(opts.Families, check.FamilyRepo) {
		return nil, nil
	}
	rules, err := opts.GitHub.BranchRules(ctx, opts.Repo, pr.BaseRef)
	if err != nil {
		return nil, fmt.Errorf("read rules of branch %s: %w", pr.BaseRef, err)
	}
	return append([]approval.Rule{}, rules...), nil
}

// applyReviews applies approver reviews to the findings and returns notes on
// approvals that matched nothing and on a pull request head this run did not
// judge.
func applyReviews(ctx context.Context, opts Options, pr *approval.PullRequest, r *resolved, findings []finding.Finding) ([]string, error) {
	reviews, err := opts.GitHub.Reviews(ctx, opts.Repo, opts.PR)
	if err != nil {
		return nil, fmt.Errorf("read reviews of pull request #%d: %w", opts.PR, err)
	}
	var notes []string
	for _, id := range finding.Apply(findings, approval.Decisions(reviews, r.policy.Config.Approvers, r.headCommit)) {
		notes = append(notes, "approval of "+id+" matches no finding of this head commit")
	}
	if pr.HeadSHA != "" && pr.HeadSHA != r.headCommit {
		notes = append(notes, fmt.Sprintf("pull request head is %s, this run judged %s; approvals count for %s only", pr.HeadSHA, r.headCommit, r.headCommit))
	}
	return notes, nil
}

// loadCI marks a pull request run as one that requires the CI fields of a
// DONE report and checks the job the report names.
func loadCI(ctx context.Context, opts Options, pr *approval.PullRequest, head string, in *check.Input) error {
	if pr == nil {
		return nil
	}
	in.CIRequired = true
	var err error
	in.CIProblems, err = verifyCI(ctx, opts, head, in.Report)
	return err
}

// verifyCI checks the CI job that a DONE report names: its URL is a job of
// this repository, of a run on the head commit, and the job succeeded. It
// returns the problems for AP-REPORT-001, and an error only when the GitHub
// API cannot be read.
func verifyCI(ctx context.Context, opts Options, head string, r *report.Report) ([]string, error) {
	if r == nil || r.Status != report.Done || r.CI == nil {
		return nil, nil
	}
	ref, problems := jobRef(opts, r.CI.Run)
	if len(problems) > 0 {
		return problems, nil
	}
	job, err := opts.GitHub.Job(ctx, opts.Repo, ref.JobID)
	if approval.IsNotFound(err) {
		return []string{fmt.Sprintf("ci.run names job %d, which does not exist in %s", ref.JobID, opts.Repo)}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read CI job %d: %w", ref.JobID, err)
	}
	if job.RunID != ref.RunID {
		problems = append(problems, fmt.Sprintf("job %d belongs to run %d, not to run %d of ci.run", ref.JobID, job.RunID, ref.RunID))
	}
	if job.HeadSHA != head {
		problems = append(problems, fmt.Sprintf("job %d ran on commit %s, not on the head commit %s", ref.JobID, short(job.HeadSHA), short(head)))
	}
	if job.Status != "completed" || job.Conclusion != "success" {
		problems = append(problems, fmt.Sprintf("job %d is %s with conclusion %q, not a finished success", ref.JobID, job.Status, job.Conclusion))
	}
	return problems, nil
}

// jobRef parses ci.run and checks that it names a job of this repository on
// the expected host.
func jobRef(opts Options, run string) (approval.JobRef, []string) {
	ref, err := approval.ParseJobURL(run)
	if err != nil {
		return ref, []string{"ci.run: " + err.Error()}
	}
	var problems []string
	if opts.WebHost != "" && !strings.EqualFold(ref.Host, opts.WebHost) {
		problems = append(problems, fmt.Sprintf("ci.run is on %s, not on %s", ref.Host, opts.WebHost))
	}
	if !strings.EqualFold(ref.Repo, opts.Repo) {
		problems = append(problems, fmt.Sprintf("ci.run names a job of %s, not of %s", ref.Repo, opts.Repo))
	}
	return ref, problems
}

var fixTitle = regexp.MustCompile(`^fix(\([^)]*\))?!?:`)

// resolved holds the revisions of one run.
type resolved struct {
	baseCommit, headCommit, headTreeName string
	baseTree, headTree                   *diff.Tree
	changes                              []diff.Change
	policy                               *policy.Policy
	// adoption is set when the base has no policy file and the head adds
	// one: the enforcement mode then comes from the head.
	adoption bool
}

func (r *resolved) headName() string {
	if r.headCommit != "" {
		return r.headCommit
	}
	return r.headTreeName
}

func (r *resolved) close() {
	for _, t := range []*diff.Tree{r.baseTree, r.headTree} {
		if t != nil {
			_ = t.Close()
		}
	}
}

func resolve(ctx context.Context, repo *diff.Repo, opts Options) (*resolved, error) {
	r := &resolved{}
	headRef := opts.Head
	if headRef == "" {
		headRef = "HEAD"
	}
	var err error
	if opts.Worktree {
		// The local report and the CLI copy are never part of the change,
		// even in a worktree whose exclude file lacks them.
		if r.headTreeName, err = repo.Snapshot(ctx, report.ReportFile, report.BinDir); err != nil {
			return nil, err
		}
	} else if r.headCommit, err = repo.Resolve(ctx, headRef); err != nil {
		return nil, &UsageError{Msg: err.Error()}
	}
	baseRef := opts.Base
	if baseRef == "" {
		if baseRef, err = repo.DefaultBase(ctx, headRef); err != nil {
			return nil, &UsageError{Msg: err.Error()}
		}
	}
	if r.baseCommit, err = repo.Resolve(ctx, baseRef); err != nil {
		return nil, &UsageError{Msg: err.Error()}
	}
	if r.baseTree, err = repo.Tree(ctx, r.baseCommit); err != nil {
		return nil, err
	}
	if r.headTree, err = repo.Tree(ctx, r.headName()); err != nil {
		r.close()
		return nil, err
	}
	if r.policy, err = policy.Load(r.baseTree.Read, r.baseCommit); err != nil {
		r.close()
		return nil, err
	}
	r.adoption = adopt(r.policy, r.headTree.Read, r.headName())
	if r.changes, err = repo.Changes(ctx, r.baseCommit, r.headName()); err != nil {
		r.close()
		return nil, err
	}
	return r, nil
}

// loadReport fills the report fields of the input and returns the text the
// report was read from.
func loadReport(ctx context.Context, repo *diff.Repo, opts Options, pr *approval.PullRequest, in *check.Input) (string, error) {
	var text string
	switch {
	case opts.NoReport:
		return "", nil
	case pr != nil:
		text = pr.Body
	case opts.ReportFile != "":
		data, err := os.ReadFile(opts.ReportFile)
		if err != nil {
			return "", fmt.Errorf("read report: %w", err)
		}
		text = string(data)
	case opts.LocalReport:
		local, err := Local(ctx, repo)
		if err != nil {
			return "", err
		}
		t, ok, err := local.ReadReport()
		if err != nil {
			return "", err
		}
		if !ok {
			in.ReportLoaded, in.ReportErr = true, report.ErrMissing
			return "", nil
		}
		text = t
	default:
		return "", nil
	}
	in.ReportLoaded = true
	in.Report, in.ReportErr = report.Parse(text)
	var invalid *report.InvalidError
	if in.ReportErr != nil && !errors.Is(in.ReportErr, report.ErrMissing) && !errors.As(in.ReportErr, &invalid) {
		return "", in.ReportErr
	}
	return text, nil
}

func loadRuns(opts Options, in *check.Input) error {
	paths := repoPaths(in)
	var err error
	if len(opts.TestJSON) > 0 {
		if in.HeadRun, err = readRuns(opts.TestJSON, paths); err != nil {
			return err
		}
	}
	if len(opts.BaseTestJSON) > 0 {
		if in.BaseRun, err = readRuns(opts.BaseTestJSON, paths); err != nil {
			return err
		}
	}
	if len(opts.BaseTestList) > 0 {
		if in.BaseTests, err = readBaseTests(opts.BaseTestList, paths); err != nil {
			return err
		}
	}
	return nil
}

// readBaseTests reads `vitest list --json` or `pytest --collect-only -q`
// output into test names per file. A Vitest list is a JSON array; anything
// else is read as pytest output.
func readBaseTests(files []string, paths map[string]bool) (map[string]map[string]bool, error) {
	out := map[string]map[string]bool{}
	add := func(file, name string) {
		if out[file] == nil {
			out[file] = map[string]bool{}
		}
		out[file][name] = true
	}
	for _, p := range files {
		data, err := os.ReadFile(p)
		if err != nil {
			return nil, fmt.Errorf("read base test list: %w", err)
		}
		if t := bytes.TrimSpace(data); len(t) > 0 && t[0] != '[' {
			listed, err := python.ReadCollectOnly(data)
			if err != nil {
				return nil, fmt.Errorf("read base test list %s: %w", p, err)
			}
			for _, t := range listed {
				add(pythonPath(t.File, paths), t.Name)
			}
			continue
		}
		listed, err := typescript.ReadVitestList(data)
		if err != nil {
			return nil, fmt.Errorf("read base test list %s: %w", p, err)
		}
		for _, t := range listed {
			add(relativePath(t.File, paths), t.Name)
		}
	}
	return out, nil
}

// repoPaths returns every file of the base and the head, to map the absolute
// paths that Vitest reports to paths in the repository.
func repoPaths(in *check.Input) map[string]bool {
	out := map[string]bool{}
	for _, rev := range []*check.Revision{in.Base, in.Head} {
		if rev == nil {
			continue
		}
		for _, p := range rev.Paths() {
			out[p] = true
		}
	}
	return out
}

// relativePath maps a path that a test runner reported, absolute in the
// checkout of the CI job or in a worktree of the base, to the longest suffix
// that names a file of the repository. A path that matches no file is
// returned with slashes normalised, so its tests still count as a run.
func relativePath(p string, paths map[string]bool) string {
	p = strings.TrimPrefix(strings.ReplaceAll(p, "\\", "/"), "file://")
	rest := strings.TrimLeft(p, "/")
	for rest != "" {
		if paths[rest] {
			return rest
		}
		_, after, ok := strings.Cut(rest, "/")
		if !ok {
			break
		}
		rest = after
	}
	return p
}

// pythonPath maps a path that pytest reported, relative to its rootdir, to a
// file of the repository. pytest's rootdir is the directory of its config
// file or of the tests, which may be a subdirectory of the repository, so a
// path that does not name a file is matched by its ending, if exactly one
// file of the repository ends with it. A path that matches nothing is
// returned as relativePath returns it.
func pythonPath(p string, paths map[string]bool) string {
	if r, ok := resolvePython(p, paths); ok {
		return r
	}
	return relativePath(p, paths)
}

func resolvePython(p string, paths map[string]bool) (string, bool) {
	q := relativePath(p, paths)
	if paths[q] {
		return q, true
	}
	q = strings.TrimPrefix(path.Clean(q), "./")
	match := ""
	for f := range paths {
		if strings.HasSuffix(f, "/"+q) {
			if match != "" {
				return "", false
			}
			match = f
		}
	}
	return match, match != ""
}

func readRuns(files []string, paths map[string]bool) (*golang.TestRun, error) {
	run := golang.NewTestRun()
	for _, p := range files {
		data, err := os.ReadFile(p)
		if err != nil {
			return nil, fmt.Errorf("read test run: %w", err)
		}
		if python.IsJUnit(data) {
			if err := recordJUnit(run, data, paths); err != nil {
				return nil, fmt.Errorf("read test run %s: %w", p, err)
			}
			continue
		}
		vitest, ok, err := typescript.ReadVitestReport(data)
		if err != nil {
			return nil, fmt.Errorf("read test run %s: %w", p, err)
		}
		if !ok {
			if err := run.ReadEvents(bytes.NewReader(data)); err != nil {
				return nil, fmt.Errorf("read test run %s: %w", p, err)
			}
			continue
		}
		recordVitest(run, vitest, paths)
	}
	return run, nil
}

// recordVitest adds the files of a Vitest json report to the run, keyed by
// the test file.
func recordVitest(run *golang.TestRun, files []typescript.VitestFile, paths map[string]bool) {
	for _, f := range files {
		file := relativePath(f.Path, paths)
		for _, t := range f.Tests {
			run.Record(file, t.Name, t.Outcome, t.Output)
		}
		pkgOutcome := typescript.Pass
		if f.Failed {
			pkgOutcome = typescript.Fail
		}
		run.Record(file, "", pkgOutcome, f.Message)
	}
}

// recordJUnit adds a pytest JUnit XML report to the run, keyed by the test
// file as a Vitest report is. A file with a collection error and no tests
// is recorded as a failed unit without tests, which the run treats as a
// build failure: the file does not load.
func recordJUnit(run *golang.TestRun, data []byte, paths map[string]bool) error {
	resolve := func(p string) string {
		r, _ := resolvePython(p, paths)
		return r
	}
	files, err := python.ReadJUnit(data, resolve)
	if err != nil {
		return err
	}
	for _, f := range files {
		for _, t := range f.Tests {
			run.Record(f.Path, t.Name, t.Outcome, t.Output)
		}
		unit := python.Pass
		switch {
		case f.Failed:
			unit = python.Fail
		case f.Skipped && len(f.Tests) == 0:
			unit = python.Skip
		}
		run.Record(f.Path, "", unit, f.Message)
	}
	return nil
}

// ruleState records which rules ran.
type ruleState struct {
	enabled      []string
	disabled     []evidence.Disabled
	notEvaluated []evidence.NotEvaluated
}

func runChecks(in *check.Input, opts Options) ([]finding.Finding, ruleState, error) {
	var (
		all   []finding.Finding
		state ruleState
	)
	for _, c := range check.All() {
		if !wants(opts.Families, c.Family) {
			continue
		}
		if opts.NoReport && c.Family == check.FamilyReport {
			state.notEvaluated = append(state.notEvaluated, evidence.NotEvaluated{Rule: c.Rule, Reason: NoReportReason})
			continue
		}
		if c.Family == check.FamilyRepo && in.Policy.Advisory() {
			state.notEvaluated = append(state.notEvaluated, evidence.NotEvaluated{Rule: c.Rule, Reason: AdvisoryRepoReason})
			continue
		}
		if d, off := in.Policy.Disabled(c.Rule, in.Now); off {
			state.disabled = append(state.disabled, evidence.Disabled{Rule: d.Rule, Owner: d.Owner, Until: d.Until, Reason: d.Reason})
			continue
		}
		fs, err := c.Run(in)
		if skip, ok := errors.AsType[*check.SkipError](err); ok {
			state.notEvaluated = append(state.notEvaluated, evidence.NotEvaluated{Rule: c.Rule, Reason: skip.Reason})
			continue
		}
		if err != nil {
			return nil, ruleState{}, fmt.Errorf("%s: %w", c.Rule, err)
		}
		state.enabled = append(state.enabled, c.Rule)
		all = append(all, fs...)
	}
	return all, state, nil
}

// NoReportReason is the not-evaluated reason of every report rule in a run
// with NoReport, so the output and evidence.json say the run was a pilot.
const NoReportReason = "skipped by --no-report (history pilot); this run is not a verdict on the acceptance report"

// AdvisoryRepoReason is the not-evaluated reason of AP-REPO-001 under an
// advisory policy: such a repository is not expected to have a ruleset.
const AdvisoryRepoReason = "the base policy sets enforcement: advisory, so no branch ruleset is expected"

func wants(families []string, family string) bool {
	return families == nil || slices.Contains(families, family)
}

func reproduce(opts Options, r *resolved) string {
	cmd := fmt.Sprintf("agent-proof@%s %s --base %s", opts.Version, opts.Command, short(r.baseCommit))
	if r.headCommit != "" {
		cmd += " --head " + short(r.headCommit)
	} else {
		cmd += " (working tree)"
	}
	if opts.NoReport {
		cmd += " --no-report"
	}
	return cmd
}

func buildEvidence(opts Options, r *resolved, in *check.Input, rules ruleState, o *Outcome, reportText string) evidence.Evidence {
	ev := evidence.Evidence{
		SchemaVersion: evidence.SchemaVersion,
		Tool:          evidence.Tool{Version: opts.Version, Commit: opts.Commit},
		Repository:    opts.Repo,
		PullRequest:   opts.PR,
		Base:          r.baseCommit,
		Head:          r.headName(),
		Policy:        r.policy.Source,
		Enforcement:   r.policy.Enforcement(),
		Rules:         evidence.Rules{Enabled: rules.enabled, Disabled: rules.disabled, NotEvaluated: rules.notEvaluated},
		Report: evidence.ReportState{
			Present: in.ReportLoaded && !errors.Is(in.ReportErr, report.ErrMissing),
			Valid:   in.Report != nil,
		},
		Findings: o.Result.Findings,
		Counts:   o.Result.Counts,
		Verdict:  o.Result.Verdict,
		Notes:    o.Notes,
	}
	if ev.Rules.Enabled == nil {
		ev.Rules.Enabled = []string{}
	}
	if in.Report != nil {
		ev.Report.Status = string(in.Report.Status)
	}
	if reportText != "" {
		sum := sha256.Sum256([]byte(reportText))
		ev.Report.BodySHA256 = hex.EncodeToString(sum[:])
	}
	if in.HeadRun != nil {
		t := evidence.SummarizeRun(in.HeadRun)
		ev.Tests = &t
	}
	if in.BaseRun != nil {
		t := evidence.SummarizeRun(in.BaseRun)
		ev.BaseRun = &t
	}
	return ev
}

func short(sha string) string {
	if len(sha) > 12 {
		return sha[:12]
	}
	return sha
}

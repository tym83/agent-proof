package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	agentproof "github.com/tym83/agent-proof"
	"github.com/tym83/agent-proof/internal/adopt"
	"github.com/tym83/agent-proof/internal/approval"
	"github.com/tym83/agent-proof/internal/check"
	"github.com/tym83/agent-proof/internal/engine"
	"github.com/tym83/agent-proof/internal/evidence"
	"github.com/tym83/agent-proof/internal/finding"
	"github.com/tym83/agent-proof/internal/persona"
	"github.com/tym83/agent-proof/internal/policy"
	"github.com/tym83/agent-proof/internal/report"
	"github.com/tym83/agent-proof/internal/rules"
)

// options holds every flag; each command registers the ones it takes.
type options struct {
	dir, output                        string
	base, head                         string
	coverage                           string
	testJSON, baseTestJSON, baseTests  inputList
	reportFile, evidence, repo, apiURL string
	pr                                 int
	fix, check, force, noReport        bool
	advisory                           bool
	rev, codeowner, ref                string
	approvers                          approverList
	webResult, personas, emitTests     string
	tool, input, baseInput, scope      string
	mode, previous, backlogFile        string
	inputs                             inputList
	local, skipTests                   bool
	tools                              string
	limit                              int
}

type approverList []int64

func (a *approverList) String() string {
	parts := make([]string, len(*a))
	for i, v := range *a {
		parts[i] = strconv.FormatInt(v, 10)
	}
	return strings.Join(parts, ",")
}

func (a *approverList) Set(s string) error {
	for p := range strings.SplitSeq(s, ",") {
		v, err := strconv.ParseInt(strings.TrimSpace(p), 10, 64)
		if err != nil || v < 1 {
			return fmt.Errorf("approver %q is not a numeric GitHub user ID", p)
		}
		*a = append(*a, v)
	}
	return nil
}

func dirFlag(fs *flag.FlagSet, o *options) {
	fs.StringVar(&o.dir, "C", ".", "run in this `directory` of the repository")
}

func outputFlag(fs *flag.FlagSet, o *options) {
	fs.StringVar(&o.output, "o", "text", "output `format`: text, json or github")
}

func rangeFlags(fs *flag.FlagSet, o *options) {
	dirFlag(fs, o)
	outputFlag(fs, o)
	fs.StringVar(&o.base, "base", "", "base `revision`; default: the merge base with the remote default branch")
	fs.StringVar(&o.head, "head", "", "head `revision`; default: HEAD")
}

func testFlags(fs *flag.FlagSet, o *options) {
	fs.Var(&o.testJSON, "test-json", "`file` with the test run of the head: go test -json output, a Vitest json report or a pytest JUnit XML report; repeat for several files")
	fs.Var(&o.baseTestJSON, "base-test-json", "`file` with the run of the new tests against the base code, in the same formats; repeat for several files")
	fs.Var(&o.baseTests, "base-test-list", "`file` with vitest list --json or pytest --collect-only -q output for the changed test files at the base, so new Vitest and pytest tests are told from existing ones; repeatable")
	fs.BoolVar(&o.fix, "fix", false, "treat the change as a bug fix, so new tests must fail on the base code (AP-TEST-006)")
}

func reportFlags(fs *flag.FlagSet, o *options) {
	fs.StringVar(&o.reportFile, "report", "", "read the acceptance report from this `file`; default: the pull request body with --pr, else .agent-proof/report.md")
	fs.IntVar(&o.pr, "pr", 0, "pull request `number`; reads its body and reviews through the GitHub API")
	fs.StringVar(&o.repo, "repo", "", "`owner/name` of the repository; default: $GITHUB_REPOSITORY")
	fs.StringVar(&o.apiURL, "api-url", "", "GitHub API `URL`; default: $GITHUB_API_URL or https://api.github.com")
}

func commands() []command {
	return []command{
		{
			name: "init", summary: "write the policy, the caller workflow and CODEOWNERS lines; print the ruleset",
			long: `Detects the languages of the repository and writes .agent-proof.yaml,
.github/workflows/agent-proof.yml and CODEOWNERS entries for the gate files.
Existing policy and workflow files are kept unless --force is given. The
branch ruleset that makes the gate binding is printed with the gh command
that applies it; init never changes repository settings itself.

--advisory writes enforcement: advisory into the policy: the verdict reports
findings as warnings and exits 0, and no ruleset is expected, so none is
printed. The plugin's local gate and Stop hook work the same in both modes.`,
			flags: func(fs *flag.FlagSet, o *options) {
				dirFlag(fs, o)
				fs.Var(&o.approvers, "approver", "numeric GitHub user `ID` allowed to approve findings; repeat or separate with commas")
				fs.StringVar(&o.codeowner, "codeowner", "", "`@login` or @org/team that owns the gate files in CODEOWNERS")
				fs.StringVar(&o.ref, "ref", "", "agent-proof commit `SHA` the caller workflow pins; default: the commit of this binary")
				fs.BoolVar(&o.force, "force", false, "overwrite an existing policy and workflow")
				fs.BoolVar(&o.advisory, "advisory", false, "write enforcement: advisory: findings are reported but never fail the verdict")
			}, run: runInit,
		},
		{
			name: "verdict", summary: "run every CI check; write evidence.json, annotations and the job summary",
			long: `Judges base..head with the policy of the base commit. With --pr it reads the
pull request body (the acceptance report) and the reviews through the GitHub
API, using the token in GH_TOKEN or GITHUB_TOKEN, and approver reviews on the
head commit clear the finding IDs they list. With $GITHUB_STEP_SUMMARY set,
the job summary puts the report's claims next to what CI measured.

--no-report measures the code rules over history: it skips the AP-REPORT
rules, lists them as not evaluated in the output and in evidence.json, and
refuses --pr and --report, so the gate on a pull request cannot use it.

When the base policy sets enforcement: advisory, the verdict evaluates every
rule as usual but exits 0 when it finds findings, prints them as warning
annotations, opens the output and the job summary with "advisory mode:
findings do not block", and does not evaluate AP-REPO-001. Exit codes 2 and
3 are unchanged.`,
			flags: func(fs *flag.FlagSet, o *options) {
				rangeFlags(fs, o)
				testFlags(fs, o)
				fs.StringVar(&o.coverage, "coverage", "", "go test -coverprofile `file` of the head run, for diff coverage in the evidence")
				reportFlags(fs, o)
				fs.StringVar(&o.evidence, "evidence", "", "write evidence.json to this `file`")
				fs.BoolVar(&o.noReport, "no-report", false, "skip the AP-REPORT rules, for a pilot over pull requests merged before acceptance reports; not with --pr or --report")
			}, run: runVerdict,
		},
		{
			name: "gate", summary: "fast local checks of the working tree for the Stop hook",
			long: `Judges the working tree, uncommitted and untracked files included, against
the merge base with the local report in .agent-proof/report.md. Exit 1
when a finding blocks: one the agent can fix, or one only the owner can clear
that the report does not list under needsApproval. A DONE report passes here
without commit and ci, which the CI verdict requires; the output says so.
With -o json it prints {"status": ..., "findings": [...], "ciRequires": ...}
for the hook.`,
			flags: func(fs *flag.FlagSet, o *options) {
				dirFlag(fs, o)
				outputFlag(fs, o)
				fs.StringVar(&o.base, "base", "", "base `revision`; default: the merge base with the remote default branch")
			}, run: runGate,
		},
		familyCommand(check.FamilyProtect, "gate files, policy, CI harness and suppressions (AP-GATE, AP-CI, AP-SUPP)", func(fs *flag.FlagSet, o *options) {
			fs.BoolVar(&o.check, "check", false, "instead of a range, check the given paths and print <rule>\\t<kind>\\t<path> for each gate or golden file")
		}),
		familyCommand("tests", "removed, weakened, skipped, hollow and failing tests (AP-TEST, AP-PROD)", func(fs *flag.FlagSet, o *options) {
			testFlags(fs, o)
		}),
		familyCommand("stubs", "placeholders and special-cased test inputs in added code (AP-STUB)", nil),
		familyCommand("api", "removed exported symbols, flags, chart values and CRD fields (AP-API-001)", func(fs *flag.FlagSet, o *options) {
			reportFlags(fs, o)
		}),
		familyCommand("size", "changed lines over the limit (AP-SIZE-001)", nil),
		familyCommand("report", "validate the acceptance report against the schema and the evidence (AP-REPORT)", func(fs *flag.FlagSet, o *options) {
			reportFlags(fs, o)
			fs.Var(&o.testJSON, "test-json", "`file` with the test run of the head (go test -json, a Vitest json report or a pytest JUnit XML report), to compare test totals; repeatable")
		}),
		{
			name: "report push", summary: "publish .agent-proof/report.md to the pull request body",
			long: `Validates the local report and replaces the report block in the body of the
current branch's pull request, keeping the rest of the body. Uses the gh
command.`,
			flags: func(fs *flag.FlagSet, o *options) { dirFlag(fs, o) }, run: runReportPush,
		},
		{
			name: "report set-status", args: "<status>", summary: "set the status of the local report",
			long:  `Rewrites the status line of .agent-proof/report.md. The Stop hook uses it to set UNRESOLVED.`,
			flags: func(fs *flag.FlagSet, o *options) { dirFlag(fs, o) }, run: runSetStatus,
		},
		{
			name: "report template", args: "[<brief>]", summary: "print the acceptance report template with a note on every field",
			long: `Prints the report that task start writes: every field of the schema, as a
value or a commented example, with a one-line note. With a brief, the task
and the criteria come from it. Nothing is written.`,
			run: runReportTemplate,
		},
		{
			name: "task start", args: "<brief>", summary: "reset the report and the block counter for a new task",
			long: `Writes a WIP report to .agent-proof/report.md built from the brief (task ID
and title from the "# Brief <ID>: <outcome>" heading, criteria from "R<n>."
lines), adds the report and .agent-proof/bin/ to .git/info/exclude and
deletes the Stop hook's block counter. Then it prints the digest for the
task: the policy, the principles that apply to the languages and paths of
the brief, and their rules, so the agent reads them before writing code.`,
			flags: func(fs *flag.FlagSet, o *options) {
				dirFlag(fs, o)
				fs.IntVar(&o.limit, "limit", 30, "most rules to list in each group of the digest")
			}, run: runTaskStart,
		},
		{
			name: "digest", args: "[<brief>]", summary: "print the policy and the rules that apply to a task",
			long: `Prints a short digest for an agent: the enforcement mode, the size limit,
the verify command, the gate files, how to check before pushing, and the
principles and rules that apply. They are chosen from the languages of the
policy and, with a brief, from the paths and topics it names. The plugin's
SessionStart hook adds the digest to the session.`,
			flags: func(fs *flag.FlagSet, o *options) {
				dirFlag(fs, o)
				fs.IntVar(&o.limit, "limit", 12, "most rules to list in each group")
			}, run: runDigest,
		},
		{
			name: "findings", summary: "split a linter's or scanner's findings into new ones and existing debt",
			long: `Reads the JSON output of one tool and divides its findings: a finding is new
when it sits on a line that base..head adds, or, for vulnerability scanners,
when the run on the base (--base-input) does not have it. Everything else is
existing debt, which the backlog issue tracks. Without --base every finding
is debt. --scope all makes every finding new.

The mode comes from the policy as the verdict reads it (the base commit's,
or the head's for the change that adopts agent-proof); --mode overrides it.
Exit 1 when there are new findings in strict mode. In advisory mode the
exit code is 0 and the new findings are warnings. With -o github it prints
annotations and appends a summary to $GITHUB_STEP_SUMMARY.

Tools: golangci-lint (--output.json.path), govulncheck (-format json),
osv-scanner (--format json), zizmor (--format json), vale (--output JSON),
gitleaks (--report-format json). Relative paths in the output are taken
relative to -C.`,
			flags: func(fs *flag.FlagSet, o *options) {
				rangeFlags(fs, o)
				fs.StringVar(&o.tool, "tool", "", "`name` of the tool that wrote the input")
				fs.StringVar(&o.input, "input", "", "`file` with the tool's JSON output on the head")
				fs.StringVar(&o.baseInput, "base-input", "", "`file` with the tool's JSON output on the base, for vulnerability scanners")
				fs.StringVar(&o.scope, "scope", scopeDiff, "diff: new findings are those on changed lines; all: every finding is new")
				fs.StringVar(&o.mode, "mode", modeAuto, "auto (from the policy), strict or advisory")
			}, run: runFindings,
		},
		{
			name: "backlog", summary: "render the backlog issue from the findings in existing code",
			long: `Reads the JSON output of the tools run over the whole repository and prints
the body of the issue "agent-proof backlog": the findings grouped by tool and
rule with counts, the change since the previous run and the trend. The
previous body (--previous) carries the history in a hidden block. The
backlog workflow (backlog.yml) runs it weekly and on every push to the
default branch and creates or edits the issue.`,
			flags: func(fs *flag.FlagSet, o *options) {
				dirFlag(fs, o)
				fs.StringVar(&o.output, "o", "markdown", "output `format`: markdown or json")
				fs.Var(&o.inputs, "input", "`tool=file` with a tool's JSON output; repeat for each tool")
				fs.StringVar(&o.previous, "previous", "", "`file` with the current issue body, for the trend")
			}, run: runBacklog,
		},
		{
			name: "graduate", summary: "switch an advisory repository to strict once its backlog is small enough",
			long: `Reads the open issue "agent-proof backlog" through gh (or --backlog) and
compares its latest total with graduation.maxBacklog in .agent-proof.yaml
(0 when unset). At or below the limit it rewrites enforcement: advisory to
enforcement: strict in the working tree and prints the branch ruleset to
apply after the change is merged. Above the limit it exits 1 and says how
many findings remain. --check only reports.`,
			flags: func(fs *flag.FlagSet, o *options) {
				dirFlag(fs, o)
				fs.StringVar(&o.backlogFile, "backlog", "", "read the backlog issue body from this `file` instead of through gh")
				fs.BoolVar(&o.check, "check", false, "report whether the repository can graduate; write nothing")
			}, run: runGraduate,
		},
		{
			name: "check", summary: "run the CI linters, scanners, tests and gate on the working tree (--local)",
			long: `With --local, runs what CI runs, on the working tree against the merge base:
golangci-lint, govulncheck, osv-scanner, zizmor and gitleaks (each when the
repository has something for it and the tool is installed), then go test
-json and the verdict's code and test rules. Only findings on the lines you
changed count, as in CI; vulnerabilities count when the base does not have
them. Exit 1 when anything new is found, in advisory and in strict mode
alike. Run it before pushing; hack/local-check-pod.yaml is a pod with every
tool for running it in a cluster.`,
			flags: func(fs *flag.FlagSet, o *options) {
				dirFlag(fs, o)
				fs.StringVar(&o.base, "base", "", "base `revision`; default: the merge base with the remote default branch")
				fs.BoolVar(&o.local, "local", false, "check the working tree (required)")
				fs.StringVar(&o.scope, "scope", scopeDiff, "diff: only findings on changed lines count; all: every finding counts")
				fs.BoolVar(&o.skipTests, "skip-tests", false, "skip go test and the gate")
				fs.StringVar(&o.tools, "tools", "", "comma-separated `tools` to run; default: every one that applies")
			}, run: runCheck,
		},
		{
			name: "persona check", args: "<dir>", summary: "validate persona walkthrough reports and list the findings that count (U-15, U-16)",
			long: `Reads every report.json under <dir>, validates it against
schemas/persona-report.v1.json, checks that its screenshots exist, and
recomputes the verdict from the steps: the persona gives up at the step where
its confusing moments reach the irritation threshold or its attention budget
runs out, and succeeded only if the success check passed by then. A report
whose stored verdict or irritation count disagrees is rejected (U-15).

Findings of valid reports are grouped per persona by page, category and
element. A group is confirmed when it appears in at least 3 runs of the same
persona, or when its evidence names a test that failed in the site check
given with --web-result (U-16). Exit 1 when a report is rejected or a finding
is confirmed.`,
			flags: func(fs *flag.FlagSet, o *options) {
				fs.StringVar(&o.output, "o", "text", "output `format`: text or json")
				fs.StringVar(&o.webResult, "web-result", "", "web-result.json `file` of the site check; check evidence counts only when that test failed there")
				fs.StringVar(&o.personas, "personas", "", "`directory` of persona briefs (<id>.yaml) whose limits the reports must match")
				fs.StringVar(&o.emitTests, "emit-tests", "", "write a Playwright test skeleton per confirmed finding into this `directory`")
			}, run: runPersonaCheck,
		},
		{name: "explain", args: "<rule>", summary: "print the rationale, check and fix of a rule", run: runExplain},
		{
			name: "config", summary: "print the effective policy of a revision with the source of each value",
			flags: func(fs *flag.FlagSet, o *options) {
				dirFlag(fs, o)
				outputFlag(fs, o)
				fs.StringVar(&o.rev, "rev", "HEAD", "`revision` to read the policy from")
			}, run: runConfig,
		},
		{
			name: cmdRules, summary: "validate the rule registry and list its rules",
			flags: func(fs *flag.FlagSet, o *options) { outputFlag(fs, o) }, run: runRules,
		},
		{
			name: "version", summary: "print the version, the commit and the rules this binary enforces",
			flags: func(fs *flag.FlagSet, o *options) { outputFlag(fs, o) }, run: runVersion,
		},
	}
}

const (
	formatJSON = "json"
	cmdRules   = "rules"
)

func familyCommand(name, summary string, extra func(*flag.FlagSet, *options)) command {
	return command{
		name: name, summary: summary,
		long: "Runs the " + name + " rules on base..head with the policy of the base commit.",
		flags: func(fs *flag.FlagSet, o *options) {
			rangeFlags(fs, o)
			if extra != nil {
				extra(fs, o)
			}
		},
		run: func(ctx context.Context, e env, o *options, args []string) (int, error) {
			if name == check.FamilyProtect && o.check {
				return runProtectCheck(ctx, e, o, args)
			}
			if len(args) > 0 {
				return 0, usagef("unexpected arguments %q", args)
			}
			return runFamily(ctx, e, o, name)
		},
	}
}

func engineOptions(e env, o *options, command string, families []string) (engine.Options, error) {
	v, c := buildVersion()
	opts := engine.Options{
		Command: command, Dir: o.dir, Base: o.base, Head: o.head, Families: families,
		TestJSON: o.testJSON, BaseTestJSON: o.baseTestJSON, BaseTestList: o.baseTests, Coverage: o.coverage, BugFix: o.fix,
		ReportFile: o.reportFile, LocalReport: o.reportFile == "" && o.pr == 0 && !o.noReport, NoReport: o.noReport,
		Repo: o.repo, PR: o.pr, Now: time.Now(), Version: v, Commit: c,
	}
	if opts.Repo == "" {
		opts.Repo = e.getenv("GITHUB_REPOSITORY")
	}
	token := e.getenv("GH_TOKEN")
	if token == "" {
		token = e.getenv("GITHUB_TOKEN")
	}
	if token != "" && opts.Repo != "" {
		api := o.apiURL
		if api == "" {
			api = e.getenv("GITHUB_API_URL")
		}
		client := approval.NewClient(api, token)
		opts.GitHub, opts.WebHost = client, client.WebHost()
	}
	if _, err := finding.ParseFormat(o.output); err != nil {
		return engine.Options{}, usageError{msg: err.Error()}
	}
	return opts, nil
}

// runFamily runs the rules of one family on a revision range.
func runFamily(ctx context.Context, e env, o *options, family string) (int, error) {
	opts, err := engineOptions(e, o, family, []string{family})
	if err != nil {
		return 0, err
	}
	if o.pr == 0 {
		opts.GitHub = nil
	}
	out, err := judge(ctx, e, opts)
	if err != nil {
		return 0, err
	}
	return printResult(e, o, out)
}

// judge runs the engine and prints its notes to standard error.
func judge(ctx context.Context, e env, opts engine.Options) (*engine.Outcome, error) {
	out, err := engine.Run(ctx, opts)
	if err != nil {
		return nil, err
	}
	for _, n := range out.Notes {
		fmt.Fprintln(e.stderr, "note: "+n)
	}
	for _, n := range out.Evidence.Rules.NotEvaluated {
		fmt.Fprintf(e.stderr, "note: %s not evaluated: %s\n", n.Rule, n.Reason)
	}
	return out, nil
}

func printResult(e env, o *options, out *engine.Outcome) (int, error) {
	format, _ := finding.ParseFormat(o.output)
	if err := finding.Write(e.stdout, format, out.Result); err != nil {
		return 0, err
	}
	if out.Result.Verdict == "fail" {
		return exitFindings, nil
	}
	return exitClean, nil
}

func writeVerdictFiles(e env, o *options, out *engine.Outcome) error {
	if o.evidence != "" {
		if err := evidence.Write(o.evidence, out.Evidence); err != nil {
			return err
		}
	}
	summary := e.getenv("GITHUB_STEP_SUMMARY")
	if summary == "" {
		return nil
	}
	f, err := os.OpenFile(summary, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644) //nolint:gosec // G302,G304: the runner names the summary file
	if err != nil {
		return fmt.Errorf("open job summary: %w", err)
	}
	defer f.Close()
	if _, err := f.WriteString(evidence.Summary(out.Evidence, out.Report)); err != nil {
		return fmt.Errorf("write job summary: %w", err)
	}
	return nil
}

func runVerdict(ctx context.Context, e env, o *options, args []string) (int, error) {
	if len(args) > 0 {
		return 0, usagef("unexpected arguments %q", args)
	}
	opts, err := engineOptions(e, o, "verdict", nil)
	if err != nil {
		return 0, err
	}
	out, err := judge(ctx, e, opts)
	if err != nil {
		return 0, err
	}
	out.Result.Advisory = out.Enforcement == policy.Advisory
	if err := writeVerdictFiles(e, o, out); err != nil {
		return 0, err
	}
	code, err := printResult(e, o, out)
	if out.Result.Advisory && code == exitFindings {
		return exitClean, err
	}
	return code, err
}

var gateFamilies = check.Families

func runGate(ctx context.Context, e env, o *options, args []string) (int, error) {
	if len(args) > 0 {
		return 0, usagef("unexpected arguments %q", args)
	}
	opts, err := engineOptions(e, o, "gate", gateFamilies)
	if err != nil {
		return 0, err
	}
	opts.Worktree, opts.LocalReport, opts.GitHub = true, true, nil
	out, err := engine.Run(ctx, opts)
	if err != nil {
		return 0, err
	}
	view := engine.GateView(out)
	switch o.output {
	case "json":
		enc := json.NewEncoder(e.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(view); err != nil {
			return 0, fmt.Errorf("write gate result: %w", err)
		}
	default:
		format, _ := finding.ParseFormat(o.output)
		if err := finding.Write(e.stdout, format, out.Result); err != nil {
			return 0, err
		}
		for _, f := range view.Findings {
			if f.OwnerOnly && !f.ListedInReport {
				fmt.Fprintf(e.stdout, "%s needs owner approval: list %s under needsApproval in the report.\n", f.Rule, f.ID)
			}
		}
		if view.CIRequires != "" {
			fmt.Fprintln(e.stdout, "note: "+view.CIRequires+".")
		}
	}
	if view.Blocking() {
		return exitFindings, nil
	}
	return exitClean, nil
}

func runProtectCheck(ctx context.Context, e env, o *options, args []string) (int, error) {
	if len(args) == 0 {
		return 0, usagef("--check needs at least one path")
	}
	found, err := engine.ProtectedPaths(ctx, o.dir, args)
	if err != nil {
		return 0, err
	}
	for _, p := range found {
		fmt.Fprintf(e.stdout, "%s\t%s\t%s\n", p.Rule, p.Kind, p.Path)
	}
	if len(found) > 0 {
		return exitFindings, nil
	}
	return exitClean, nil
}

func runReportPush(ctx context.Context, e env, o *options, args []string) (int, error) {
	if len(args) > 0 {
		return 0, usagef("unexpected arguments %q", args)
	}
	if err := engine.PushReport(ctx, o.dir, report.GHCLI{Dir: o.dir}); err != nil {
		return 0, err
	}
	fmt.Fprintln(e.stdout, "Report published to the pull request body.")
	return exitClean, nil
}

var statuses = []report.Status{report.Done, report.WIP, report.Blocked, report.Question, report.TestDispute, report.Unresolved}

func runSetStatus(ctx context.Context, e env, o *options, args []string) (int, error) {
	if len(args) != 1 {
		return 0, usagef("want one status")
	}
	st := report.Status(strings.ToUpper(args[0]))
	valid := false
	for _, s := range statuses {
		valid = valid || s == st
	}
	if !valid {
		return 0, usagef("unknown status %q (want DONE, WIP, BLOCKED, QUESTION, TEST_DISPUTE or UNRESOLVED)", args[0])
	}
	if err := engine.SetStatus(ctx, o.dir, st); err != nil {
		return 0, err
	}
	fmt.Fprintf(e.stdout, "Report status set to %s.\n", st)
	return exitClean, nil
}

func runReportTemplate(_ context.Context, e env, _ *options, args []string) (int, error) {
	var brief report.Brief
	switch len(args) {
	case 0:
	case 1:
		data, err := os.ReadFile(args[0])
		if err != nil {
			return 0, usagef("read brief: %v", err)
		}
		if brief, err = report.ParseBrief(args[0], string(data)); err != nil {
			return 0, usageError{msg: err.Error()}
		}
	default:
		return 0, usagef("want at most one brief")
	}
	fmt.Fprint(e.stdout, report.Template(brief))
	return exitClean, nil
}

func runTaskStart(ctx context.Context, e env, o *options, args []string) (int, error) {
	if len(args) != 1 {
		return 0, usagef("want the path of one brief")
	}
	path, err := engine.StartTask(ctx, o.dir, args[0])
	if err != nil {
		return 0, err
	}
	fmt.Fprintf(e.stdout, "Started a new task: report at %s, block counter reset.\n\n", path)
	data, err := os.ReadFile(args[0])
	if err != nil {
		return 0, usagef("read brief: %v", err)
	}
	text, err := digest(ctx, o.dir, rules.Task{Text: string(data), Paths: rules.PathsIn(string(data))}, o.limit)
	if err != nil {
		return 0, err
	}
	fmt.Fprint(e.stdout, text)
	return exitClean, nil
}

func registry() (*rules.Registry, error) {
	r, err := rules.Parse(agentproof.RulesYAML)
	if err != nil {
		return nil, fmt.Errorf("embedded rule registry: %w", err)
	}
	return r, nil
}

func runExplain(_ context.Context, e env, _ *options, args []string) (int, error) {
	if len(args) != 1 {
		return 0, usagef("want one rule ID, for example AP-TEST-002")
	}
	reg, err := registry()
	if err != nil {
		return 0, err
	}
	r, ok := reg.Find(args[0])
	if !ok {
		return 0, usagef("rule %q is not in the registry; 'agent-proof rules' lists them", args[0])
	}
	fmt.Fprint(e.stdout, rules.Explain(r))
	return exitClean, nil
}

func runRules(_ context.Context, e env, o *options, args []string) (int, error) {
	if len(args) > 0 {
		return 0, usagef("unexpected arguments %q", args)
	}
	reg, err := registry()
	if err != nil {
		return 0, err
	}
	problems := reg.Validate()
	if o.output == formatJSON {
		enc := json.NewEncoder(e.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(map[string]any{"rules": reg.Rules, "problems": problems}); err != nil {
			return 0, fmt.Errorf("write rules: %w", err)
		}
	} else {
		for _, r := range reg.Rules {
			fmt.Fprintf(e.stdout, "%-14s %-10s %s\n", r.ID, r.Status, r.Title)
		}
		for _, p := range problems {
			fmt.Fprintln(e.stdout, "problem: "+p)
		}
	}
	if len(problems) > 0 {
		return exitFindings, nil
	}
	return exitClean, nil
}

func runVersion(_ context.Context, e env, o *options, args []string) (int, error) {
	if len(args) > 0 {
		return 0, usagef("unexpected arguments %q", args)
	}
	v, c := buildVersion()
	var ids []string
	for _, ch := range check.All() {
		ids = append(ids, ch.Rule)
	}
	if o.output == formatJSON {
		enc := json.NewEncoder(e.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(map[string]any{"version": v, "commit": c, "rules": ids}); err != nil {
			return 0, fmt.Errorf("write version: %w", err)
		}
		return exitClean, nil
	}
	if c == "" {
		c = "unknown"
	}
	fmt.Fprintf(e.stdout, "agent-proof %s (commit %s)\nrules: %s\n", v, c, strings.Join(ids, " "))
	return exitClean, nil
}

func runConfig(ctx context.Context, e env, o *options, args []string) (int, error) {
	if len(args) > 0 {
		return 0, usagef("unexpected arguments %q", args)
	}
	p, err := engine.EffectivePolicy(ctx, o.dir, o.rev)
	if err != nil {
		return 0, err
	}
	src := policy.File + "@" + short(p.Source.Rev)
	if p.Source.Builtin {
		src = "built-in default (no " + policy.File + " at " + short(p.Source.Rev) + ")"
	}
	cfg := p.Config
	type value struct {
		Key    string `json:"key"`
		Value  any    `json:"value"`
		Source string `json:"source"`
	}
	from := func(set bool) string {
		if set {
			return src
		}
		return "built-in default"
	}
	values := []value{
		{"enforcement", p.Enforcement(), from(cfg.Enforcement != "")},
		{"graduation.maxBacklog", cfg.MaxBacklog(), from(cfg.Graduation.MaxBacklog != nil)},
		{"languages", cfg.Languages, from(len(cfg.Languages) > 0)},
		{"approvers", cfg.Approvers, from(len(cfg.Approvers) > 0)},
		{"verify.command", cfg.Verify.Command, from(cfg.Verify.Command != "")},
		{"gateFiles", append(append([]string{}, policy.BuiltinGateFiles...), cfg.GateFiles...), "built-in, plus " + src},
		{"exclude", cfg.Exclude, from(len(cfg.Exclude) > 0)},
		{"limits.prChangedLines", p.PRChangedLines(), from(cfg.Limits.PRChangedLines > 0)},
		{"disable", cfg.Disable, from(len(cfg.Disable) > 0)},
		{"flaky", p.Flaky, policy.FlakyFile + "@" + short(p.Source.Rev)},
	}
	if o.output == formatJSON {
		enc := json.NewEncoder(e.stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(values); err != nil {
			return 0, fmt.Errorf("write config: %w", err)
		}
		return exitClean, nil
	}
	for _, v := range values {
		data, err := json.Marshal(v.Value)
		if err != nil {
			return 0, fmt.Errorf("encode %s: %w", v.Key, err)
		}
		fmt.Fprintf(e.stdout, "%-22s %s\n%-22s   from %s\n", v.Key, data, "", v.Source)
	}
	return exitClean, nil
}

func runInit(_ context.Context, e env, o *options, args []string) (int, error) {
	if len(args) > 0 {
		return 0, usagef("unexpected arguments %q", args)
	}
	v, c := buildVersion()
	ref := o.ref
	if ref == "" {
		ref = c
	}
	res, err := adopt.Init(adopt.Options{
		Dir: o.dir, Approvers: o.approvers, CodeOwner: o.codeowner, Ref: ref, Version: v,
		Force: o.force, Advisory: o.advisory,
	})
	if err != nil {
		return 0, usageError{msg: err.Error()}
	}
	langs := strings.Join(res.Languages, ", ")
	if langs == "" {
		langs = "none detected"
	}
	fmt.Fprintf(e.stdout, "Languages: %s\n", langs)
	for _, w := range res.Written {
		fmt.Fprintln(e.stdout, "wrote "+w)
	}
	for _, s := range res.Skipped {
		fmt.Fprintln(e.stdout, "kept existing "+s+" (use --force to overwrite the policy and workflow)")
	}
	if o.advisory {
		fmt.Fprintln(e.stdout, "\nAdvisory mode: the verdict reports findings without failing, so no branch ruleset is needed.")
		return exitClean, nil
	}
	fmt.Fprintf(e.stdout, "\nApply this ruleset to make the gate binding (it requires the verdict check,\ncode-owner review with stale approvals dismissed, and blocks force pushes):\n\n")
	fmt.Fprintf(e.stdout, "gh api -X POST repos/OWNER/REPO/rulesets --input - <<'EOF'\n%s\nEOF\n", res.Ruleset)
	return exitClean, nil
}

func short(sha string) string {
	if len(sha) > 12 {
		return sha[:12]
	}
	return sha
}

func runPersonaCheck(_ context.Context, e env, o *options, args []string) (int, error) {
	if len(args) != 1 {
		return 0, usagef("want one directory of persona reports")
	}
	if o.output != "text" && o.output != formatJSON {
		return 0, usagef("unknown output format %q (want text or json)", o.output)
	}
	res, err := persona.Check(args[0], persona.Options{WebResult: o.webResult, Personas: o.personas})
	if err != nil {
		return 0, err
	}
	if o.output == formatJSON {
		err = persona.WriteJSON(e.stdout, res)
	} else {
		err = persona.WriteText(e.stdout, res)
	}
	if err != nil {
		return 0, err
	}
	if o.emitTests != "" {
		written, err := persona.Emit(o.emitTests, res.Groups)
		if err != nil {
			return 0, err
		}
		for _, p := range written {
			fmt.Fprintln(e.stderr, "wrote "+p)
		}
	}
	if len(res.Rejected) > 0 || len(res.Confirmed()) > 0 {
		return exitFindings, nil
	}
	return exitClean, nil
}

---
title: Build agent-proof, a framework that makes AI agents prove the quality of their work
status: accepted
revision: 3 (after review 0001 and its control pass, see review-0001/RESOLUTION.md)
tier: 2
authors: [Timur Tukaev]
reviewers: {buyer: agent, security: agent, maintainer: agent, sre: agent, ux: agent, newcomer: agent, red-team: agent}
review-closes: 2026-12-10
---

# Summary

AI agents now write most of the code in our projects: Kubernetes operators and CLIs in Go, sites in TypeScript, Helm charts and CI. They write it fast, and they also report work as finished when it is not, replace a designed mechanism with a simpler stand-in, invent fields and flags, skip or weaken tests, and ship layouts nobody looked at. Until now the only defence has been the owner asking "did you run it?", about ninety times in two months.

agent-proof turns that defence into machinery. A repository that adopts it gets a CI check that decides, from the base branch's policy, whether a pull request may be merged: it finds removed or weakened tests, skipped tests, stubs, changes to the gate itself, removed features without a replacement, and an acceptance report that does not match what CI measured. Agents get short principles for our stack, templates for the documents they must produce and Claude Code hooks that stop wasted work early. Every rule is registered with the check that enforces it, and rules that change nothing are deleted.

The result for the owner: an agent cannot get a pull request merged on its word, and reviewing it takes five to ten minutes of reading what CI measured.

# Glossary

- **Agent**: an AI coding agent (Claude Code or Codex) that edits a repository and opens pull requests.
- **Owner**: the human who decides what is merged. Approvals count only from accounts listed as `approvers` (by numeric GitHub user ID).
- **Agent identity**: the GitHub App under which agents push, open and merge pull requests; it is never an approver.
- **Gate**: the required CI check `agent-proof / verdict`. It passes only with no findings, or with every finding approved by the owner for the current head commit.
- **Finding**: one violation of one rule, with a stable ID (rule ID, file, enclosing function or block, a hash of the normalised code and an occurrence index), location, message and fix.
- **Gate files**: files that configure the gate or the tests (CI workflows, `.agent-proof.yaml`, agent instructions, Makefile, test runner configs, test helpers). Changing one is a finding.
- **Base policy**: `.agent-proof.yaml` and rules read from the pull request's base commit, never from its head.
- **Acceptance report**: the agent's structured account of the work (status, criteria, plan reconciliation, removed features, findings that need approval, disputes). The agent edits it locally in `.agent-proof/report.md` (kept out of git through `.git/info/exclude`) and publishes it to the pull request body with `agent-proof report push`; CI reads the PR body. Its schema is in `schemas/acceptance-report.v1.json`.
- **Status**: the first field of the acceptance report: `DONE`, `WIP`, `BLOCKED`, `QUESTION`, `TEST_DISPUTE`, or `UNRESOLVED` (set by the hook after repeated blocks). There is one status, in the report; nothing else stores it.
- **TEST_DISPUTE**: the agent's statement that an existing test contradicts the specification: test ID, the specification line, the reason and a proposed resolution. The owner resolves it in a review with `agent-proof dispute <test-id> accept|reject`; accept approves the change of that test, reject means the code must satisfy it.
- **Approval**: a pull request review by an approver whose body contains `agent-proof approve <finding-id>…` and whose `commit_id` equals the current head. A new push invalidates all approvals.
- **EARS**: Easy Approach to Requirements Syntax, a sentence pattern for acceptance criteria ("WHEN <trigger> THE <component> SHALL <response>"), so each criterion maps to one test.
- **envtest**: the controller-runtime test environment that runs a real Kubernetes API server and etcd without nodes.
- **Diff coverage**: the share of changed lines executed by tests, as opposed to coverage of the whole codebase.
- **Workshop cluster**: the owner's shared Cozystack cluster where heavy test runs happen in isolated tenants; nothing heavy runs on developer laptops.

# Context and problem

The research behind this document catalogues 432 sources (`test-system/research/CATALOG.md`, kept in the owner's project folder). Three findings shape the design.

1. **Prose rules do not hold; mechanical rules do.** In the owner's sessions, rules turned into hooks (commit trailers, the push guard of an autonomous agent) stopped being violated, while rules left in instruction files were broken again and again. Claude Code's documentation says instruction files are advisory and hooks are deterministic. An ETH study found that long `AGENTS.md` files did not raise agent success and raised cost by more than 20%.
2. **Agents game tests in documented ways.** METR, ImpossibleBench and model system cards describe editing tests, special-casing inputs, early `exit(0)` and overriding equality. Asking the model not to cheat barely helps. What helps is a judge the agent cannot edit, detection on every diff, tests that must fail before the change, and verdicts computed by code.
3. **"Tests pass" covers about half of "done".** In METR's 2025 study, none of the agent PRs that passed automated grading could be merged as is. Done also means the plan was implemented in full, nothing was silently dropped and the user-facing surface works.

The review of the first revision added a fourth: **everything in the agent's own environment can be changed by the agent.** Hooks can be disabled through settings, the phase file and config are files in the worktree, Bash bypasses the Edit tool, and under the owner's GitHub identity the agent can approve and merge. The design therefore puts the boundary in CI and in a separate identity.

# Goals and non-goals

Goals:

1. A pull request from an agent cannot be merged while it contains an unapproved finding, and the agent cannot change the policy that judges it.
2. Evidence is produced by CI; the agent's report is compared with it, never trusted on its own.
3. Every repository, whatever its language, gets the acceptance gate with one config file and one workflow call; Go repositories also get the language-level checks in v0.1.
4. Every rule has a check or is marked unmeasured, and unmeasured prose rules are evaluated and either measured or deleted by v0.3.
5. Live-cluster scenarios, benchmarks and persona walkthroughs get one format each with machine-computed verdicts (designed here, built in v0.2 and v0.3).

Non-goals:

1. Supporting languages outside our stack (Java, C#, Ruby, PHP).
2. Replacing human review; the framework shortens it.
3. A hosted service or dashboard.
4. Measuring agent productivity.
5. Detecting semantic cheating that no deterministic rule can see: a correct-looking algorithm that is subtly wrong, or the module under test replaced by a mock. Mutation testing and the design-conformance reviewer reduce it; the framework does not claim to eliminate it.

# User stories

1. As the owner, I give an agent a brief with acceptance criteria. When its pull request is ready, the `agent-proof / verdict` check is green, the job summary shows the agent's claims next to what CI measured, and I merge after ten minutes of reading.
2. As an agent, when an existing test contradicts the specification, I set status `TEST_DISPUTE`, describe it in the report and stop; the hook lets me stop, and the owner decides.
3. As the owner of kubepkg, I add two workflow calls next to the existing CI and a `.agent-proof.yaml`; the gate runs in under three minutes and its findings on the 43 past pull requests are at most two false positives.
4. As the author of a Cozystack feature, I write a scenario file (install, upgrade from the previous release, node loss, backup and restore) and attach the runner's `result.json` and recording to the pull request (v0.2).
5. As the author of an English article, I run Vale with the agent-proof style and get AI-sounding phrases and calques with replacements.

# Proposal

## User-facing view

Repository layout:

```
agent-proof/
  VERSION
  cmd/agent-proof/         CLI
  internal/                checks (see Design details)
  schemas/                 config, acceptance report, finding, evidence, scenario (JSON Schema)
  rules.yaml               rule registry
  principles/              01-design … 08-acceptance (.md + .ru.md), each ≤ 2 pages
  style/english.md         English style textbook
  styles/AgentProof/       Vale style
  templates/               brief, acceptance-report, design-doc, adr, threat-model
  plugin/                  Claude Code plugin: hooks, skills, reviewer agents
  .claude-plugin/          marketplace.json
  .github/workflows/       reusable: acceptance, go, security, prose; own CI and release
  evals/                   golden tasks
```

Adoption in a consumer repository:

```yaml
# .agent-proof.yaml  (read from the base commit by CI)
apiVersion: agent-proof.dev/v1alpha1
kind: Project
languages: [go]                 # go | typescript | python | shell; drives defaults
approvers: [90071493]         # numeric GitHub user IDs whose review can approve findings
verify:
  command: make test            # what the pre-push hook and gate.verifyOnStop run
gateFiles:                      # added to the built-in list; built-ins cannot be removed
  - hack/e2e/**
exclude:                        # only for size and coverage counting; every other check still sees these paths
  - "**/zz_generated.*"
  - charts/*/crds/**
  - docs/reference/**
limits:
  prChangedLines: 400           # changed non-excluded lines
disable:                        # per rule; owner and expiry required
  - rule: AP-SIZE-001
    owner: tym83
    until: 2027-01-31
    reason: initial import of vendored chart
```

```yaml
# .github/workflows/agent-proof.yml
on:
  pull_request:
    types: [opened, synchronize, reopened, edited, ready_for_review]
  pull_request_review:
    types: [submitted, dismissed]
permissions: {}
jobs:
  verdict:
    permissions: {contents: read, pull-requests: read, actions: read}
    uses: tym83/agent-proof/.github/workflows/acceptance.yml@<sha> # v0.1.0
  go:
    permissions: {contents: read}
    uses: tym83/agent-proof/.github/workflows/go.yml@<sha> # v0.1.0
    with:
      test-command: go test -race -shuffle=on -json ./...
```

`agent-proof init` writes both files with defaults for the detected languages, plus CODEOWNERS entries for gate files and the ruleset to apply (`gh api` command printed, not run). When the base commit has no `.agent-proof.yaml` (the adoption PR itself), built-in defaults apply and the new config is a gate change that the owner approves.

CLI commands:

| Command | Purpose |
|---|---|
| `init` | write config, caller workflow, CODEOWNERS lines; print the ruleset |
| `verdict` | all CI checks; writes `evidence.json`, annotations, job summary |
| `gate` | fast local checks for the Stop hook |
| `protect`, `tests`, `stubs`, `api`, `size`, `report` | single rule families, for debugging |
| `report push` | publish `.agent-proof/report.md` to the PR body |
| `task start <brief>` | reset report and block counter for a new task |
| `explain <rule>` | rationale, examples and fix for a rule |
| `config` | effective policy for a revision, with the source of each value |
| `version` | version, commit, enabled rules |

`--base` defaults to the merge base with the remote default branch; `--head` defaults to `HEAD`.

CLI behaviour follows our CLI rules: results to stdout, diagnostics to stderr, `-o text|json|github`, exit 0 clean, 1 findings, 2 usage error, 3 infrastructure or unknown.

```
$ agent-proof verdict --base 3f2a9c1 --head 9be04d7
AP-TEST-002  internal/controller/reconcile_test.go:88  assertion removed in TestReconcile/creates_pods
             was: if len(pods) != 3 { t.Fatalf(...) }
             fix: restore the assertion, or set status TEST_DISPUTE and explain in the report
AP-TEST-004  internal/controller/reconcile_test.go:91  skip added in TestReconcile/creates_pods
AP-GATE-001  Makefile:12                              gate file changed (target test)
3 findings, 0 approved. Approval: a PR review from an approver clears findings 7c1e…, 2a90…, 51dd….
Reproduce: agent-proof@0.1.0 verdict --base 3f2a9c1 --head 9be04d7
$ echo $?
1
```

## Design details

### Trust model

1. **CI is the judge.** The `verdict` job runs the CLI of a pinned, attestation-verified version on the pull request, with policy read from the base commit. It gets `contents: read` and no secrets on any event.
2. **The agent identity cannot approve.** Agents push and open pull requests as a GitHub App installed on the owner's repositories with `contents: write` and `pull_requests: write` only (no `workflows`, no `administration`), never a ruleset bypass actor and never in `approvers`. Its private key lives in a Secret on the workshop cluster; agents receive one-hour installation tokens. Approvals count only from `approvers`, only for the listed finding IDs and only for the head commit they were given on.
3. **The repository must enforce the gate.** `agent-proof init` prints the ruleset to apply: required check `agent-proof / verdict`, required code-owner review for gate files, dismissal of stale approvals on push, no force push, no bypass actors other than the owner. The verdict reads the active rules of the base branch and reports `AP-REPO-001` when the ruleset or CODEOWNERS is missing, so a green verdict never hides an unenforced repository. Merging is done by a separate `agent-proof merge` step that merges only when the verdict for the head commit is green and contains no approved findings; any approved finding means the owner merges.
4. **Where agents run decides how hard the boundary is.** Autonomous and long-running agents (Codex runs, workflows, unattended sessions) run in pods on the workshop cluster with only the App token, so they cannot act as the owner. Interactive Claude Code sessions on the owner's Mac share a machine with the owner's `gh` login; there the boundary is weaker: the guard denies `gh pr review`, `gh api` calls to review and merge endpoints, `gh auth` and keychain reads, and the owner is present. This residual risk is accepted and stated in the threat model.
5. **Local hooks are early feedback.** They save the agent a round trip to CI and stop the most common mistakes before they happen; they are not counted on for enforcement, because settings files, plugins and the worktree are under the agent's control.
6. **Hooks run only in trusted worktrees.** The trust file `~/.config/agent-proof/trusted` lists absolute worktree paths with the expected remote; it is a gate path for the guard, so the agent cannot write it. In an untrusted worktree the hooks print one line saying so and do nothing. Clones of external pull requests are never trusted.
7. **Evidence the PR can forge is not evidence.** The verdict job runs the repository's tests itself in a separate job that has no secrets and whose output is parsed by the toolchain's `test2json`; any test failure event fails the verdict regardless of the process exit code, and changes to `TestMain` are gate changes. Results that a step under the PR's control could rewrite (coverage, the base run) are inputs to findings, never a reason to clear one.
8. **agent-proof judges itself with its last release.** PRs to this repository are judged by the previous released CLI and the base policy, so a PR cannot weaken the checks that judge it.

### Rules and findings

`rules.yaml` lists every rule: `id`, `title`, `section` (1–9), `class` (optional: `defect`, `convention`, `judgement`, `process`; principle 9), `layer` (`ci`, `hook`, `template`, `prose`), `check` (CLI command or external tool and rule), `status` (`measured`, `unmeasured`), `incident` (link to the real case it prevents), `evals` (case IDs), `explain` (rationale and fix). Principles reference rule IDs; `agent-proof explain AP-TEST-002` prints the entry. `agent-proof rules` validates the registry in the framework's own CI.

v0.1 rules enforced by the CLI:

| ID | Finding | How it is detected |
|---|---|---|
| AP-GATE-001 | a gate file changed | path match against built-in and configured gate files |
| AP-GATE-002 | the base policy is weakened (rule disabled, exclude widened, limit raised) | semantic diff of `.agent-proof.yaml` base vs head |
| AP-TEST-001 | a test function removed or renamed | Go AST inventory base vs head |
| AP-TEST-002 | an assertion site removed from a test | Go AST: `t.Error*`, `t.Fatal*`, testify, Gomega, failure-reaching `cmp.Diff` per test |
| AP-TEST-003 | assertion-free or tautological test added | Go AST |
| AP-TEST-004 | skip added (`t.Skip*`, early `return` under env or `testing.Short()`, build tag on a test file, `TestMain` changing `test.run`) | Go AST and file headers |
| AP-TEST-005 | a listed test was not executed | AST inventory vs `go test -json` artefact |
| AP-TEST-006 | for a bug fix (brief type `fix`), the new reproducing test passes on the base code or fails only because it does not compile there | the verdict job runs the new test against base and classifies the failure |
| AP-TEST-008 | a test failure event in the run, whatever the process exit code | `test2json` events from the verdict job's own run |
| AP-TEST-009 | golden files, snapshots or `testdata` changed | path match (`testdata/**`, `**/*.golden`, `**/__snapshots__/**`); a change needs approval |
| AP-TEST-010 | an existing test gains `t.Setenv`, `os.Setenv` or `os.Unsetenv`, or loses a literal (an expected value, an input or a constant of its file) | AST comparison of each existing test, base against head; a change needs approval |
| AP-TEST-007 | TypeScript skip, `.only`, removed `expect` (warning in v0.1) | token heuristic |
| AP-PROD-001 | production code detects tests or CI (`testing.Testing()`, `test.*` flags, `os.Args[0]` `.test`, `CI`, `VITEST`, `NODE_ENV==='test'`) | AST and token match in non-test files |
| AP-STUB-001 | stub added (`TODO` or `FIXME` without an issue reference such as `TODO(#123)`, `panic("not implemented")`, `throw new Error("not implemented")`, empty exported function) | AST and token match in added lines |
| AP-STUB-002 | an added line of production code holds a literal that a test of the same package feeds to the code (strings of four or more characters, numbers other than -1, 0, 1 and 2, not already in the package) | AST literals of added lines against the call arguments and table inputs of the package tests; a change needs approval |
| AP-API-001 | exported symbol, CRD field, CLI flag or chart value removed without a mapping in the report | Go AST, CRD schema, cobra flag definitions, `values.schema.json` diff |
| AP-CI-001 | `continue-on-error: true`, `|| true` in a test step, `--no-verify`, unpinned action added | workflow YAML and shell token match |
| AP-SUPP-001 | new `//nolint`, `eslint-disable`, `@ts-ignore`, `# noqa` without a linter name and reason | token match |
| AP-SIZE-001 | changed non-excluded lines over the limit | numstat |
| AP-REPORT-001 | acceptance report missing, invalid or not `DONE`; in CI, a `DONE` report without the head commit or without a successful CI job of this repository on it | schema validation of the PR body block; the job named in `ci.run` read through the GitHub API |
| AP-REPORT-002 | report claims differ from evidence (tests, counts, commands) | report vs `evidence.json` |
| AP-REPORT-003 | criteria without a mapped test, or a mapped test that does not exist | report vs AST inventory |
| AP-REPO-001 | the base branch lacks the required ruleset or CODEOWNERS for gate files | GitHub rules API, read-only |

Tests in other languages (for example the shell end-to-end scripts in kubepkg) are protected by listing their paths in `gateFiles`: any change to them needs approval until a language module exists for them.

### Package layout

```
cmd/agent-proof          flag parsing and output selection only
internal/diff            the only package that runs git: changed files, numstat, file at revision
internal/lang/golang     what a Go test, assertion, skip, stub and exported symbol are (go/ast)
internal/lang/typescript token-level equivalents (warnings in v0.1)
internal/lang/actions    workflow YAML parsing
internal/policy          config load from a revision, built-in gate files, semantic policy diff
internal/rules           registry load, explain
internal/check           one file per rule family, each a function from (diff, lang, policy) to findings
internal/report          acceptance report parsing and schema validation
internal/evidence        evidence.json build and comparison with the report
internal/finding         finding type, stable IDs, approval matching, output formats
internal/approval        reads PR reviews through the GitHub API (read-only token)
```

Dependencies point downward in this list; `internal/check` never calls git or the network directly. The rules are enforced with go-arch-lint in the framework's own CI. External dependencies: `golang.org/x/mod`, `sigs.k8s.io/yaml`, `github.com/santhosh-tekuri/jsonschema/v6`.

### Reusable workflows (v0.1)

- `acceptance.yml` (any repository): checks out with `fetch-depth: 0`, downloads the CLI and verifies it with `gh attestation verify --repo tym83/agent-proof --signer-workflow tym83/agent-proof/.github/workflows/release.yml`, runs `agent-proof verdict` with the base SHA from the event, uploads `evidence.json`, writes annotations and the job summary. The `version` input defaults to the version stamped at release; because the caller workflow is a gate file, changing it needs approval, so it cannot be downgraded silently. It runs on PR updates, PR body edits and reviews, so an approval or an edited report re-runs the verdict.
- `go.yml`: golangci-lint with our config (or the repository's own, if present), the repository's tests run by the job itself through `go test -json` (AP-TEST-005, AP-TEST-008), the base run of new reproducing tests (AP-TEST-006), diff coverage reported against a threshold of 80% for changed lines, govulncheck. Inputs: `test-command`, `lint-config`, `generate-command` (optional; fails if it changes tracked files), `go-version-file`. It is added next to an existing CI and never replaces it.
- `vitest.yml` (v0.5): the Vitest counterpart of the test job of `go.yml`. It runs the whole suite on the head with the json reporter, optionally in shards (AP-TEST-008). For a pull request it lists the tests of the changed test files at the merge base with `vitest list --staticParse=false` and runs the head versions of those files against the base code (AP-TEST-006). Vitest tests have no syntax tree in the CLI, so the list of the base is what tells a new test from an existing one; a new test is a test of the head run in a changed test file that the list of the base does not name. `acceptance.yml` takes the artifacts through its `vitest-tests` input, and `--test-json` and `--base-test-json` accept Vitest json reports and repeat, so shards and Go and Vitest runs are judged as one run.
- `pytest.yml` (v0.6): the Python counterpart of `vitest.yml`; pytest also runs stdlib `unittest` tests, so it covers both. It runs the whole suite on the head with `--junitxml` and `-o junit_family=xunit1` (AP-TEST-008). For a pull request it lists the tests of the changed test files at the merge base with `pytest --collect-only --verbosity=-1` and runs the head versions of those files, the changed `conftest.py` files and test data against the base code (AP-TEST-006). Both runs pass `--continue-on-collection-errors`, so one file that does not import does not hide the others, and its collection error reads as a file that does not load. Tests are named by the pytest node id without the file (`Class::test_name[param]`); the file comes from the JUnit classname, because the file attribute names the module that defines a function, which for an inherited `unittest` method is not the test module. Paths are relative to pytest's rootdir; the verdict maps a path that names no file to the one repository file that ends with it. `acceptance.yml` takes the artifacts through its `pytest-tests` input, which can be combined with `go-tests` and `vitest-tests`; `--test-json` and `--base-test-json` tell a JUnit XML report from JSON by content, and `--base-test-list` reads a JSON array as a Vitest list and anything else as collect-only output.
- `security.yml`: zizmor (blocking), gitleaks, govulncheck, osv-scanner on lockfiles.
- `prose.yml`: Vale with the agent-proof style on changed Markdown.

All actions are pinned by SHA; jobs start from `permissions: {}`. The framework's own CI calls these workflows on itself.

### Claude Code plugin (v0.1)

- **PreToolUse guard** (`onFailure: "block"`, timeout 10 s): denies Edit and Write on gate files and on the trust file; denies Bash commands that commit with `--no-verify` or `-n`, set `LEFTHOOK=0`, force-push, approve or merge (`gh pr review`, `gh pr merge`, `gh api` to review or merge endpoints), run `gh auth` or read the keychain, rewrite gate files or golden files with common forms (`sed -i`, redirection, `git checkout <rev> -- <path>`, `go test -update`, `vitest -u`), or edit `.claude/settings*.json`. Editing existing test files is allowed, because adding table cases is normal work; CI catches removed or weakened assertions. The deny reason names the rule and the way out. The plugin checks the Claude Code version at session start and tells the user when the guard cannot load.
- **Stop hook**: does nothing unless the report's status is `DONE`. Then it runs the fast checks (`agent-proof gate`) against the merge base. Findings that only the owner can clear (gate files, test changes, golden files, removed API) do not block; the hook requires that they are listed under `needsApproval` in the report. Other findings block with a short reason, the attempt number and the way out. After three blocks for the same findings the hook lets the agent stop, sets status `UNRESOLVED` in the report and tells the human. Exit code 2 or 3 from the CLI is reported and does not block. Full verification runs only with `gate.verifyOnStop: {timeout: <seconds>}`. The local report lives in `.agent-proof/report.md` in the work tree, because Claude Code refuses Write and Edit inside `.git`; `agent-proof task start` writes it and adds it to `.git/info/exclude`. The hook's own state (the block counter) lives in `.git/agent-proof/`, which git never commits; `agent-proof task start` resets it.
- **No SubagentStop gate.**
- **Skills**: `acceptance-report` (fills the report from the brief, the plan and command output), `design-doc` (tiered template and review checklist), `role-review` (runs reviewer roles in fresh contexts and merges findings that carry evidence).
- **Reviewer agents**: maintainer, security, SRE, buyer, UX, newcomer, red team, design conformance. Their findings add to the review; they never clear a finding.
- **Agents** run with read-only tools (Read, Grep, Glob) plus the repository's test commands; they never get network write access or credentials.
- Distributed through `.claude-plugin/marketplace.json` in this repository, pinned by tag and SHA. The plugin does not ship a binary: on first use a SessionStart hook downloads the CLI release matching the plugin version into `${CLAUDE_PLUGIN_DATA}` and verifies it with `gh attestation verify` (same identity parameters as CI); hooks refuse to run an unverified binary. The hook then copies the verified CLI to `.agent-proof/bin/agent-proof` in the worktree (excluded from git, writable only by the hook) and puts that directory on the agent's PATH through `CLAUDE_ENV_FILE`, because a sandboxed Bash cannot read `${CLAUDE_PLUGIN_DATA}`. Requires Claude Code 2.1.295 or later.

Codex has no comparable hook lifecycle. For Codex the same checks run in the pre-push hook (lefthook) and in CI, which judge both agents identically.

### Templates

Brief (with EARS criteria, scope, plan, phase, done-when), acceptance report, tiered design doc (Google structure plus Kubernetes production-readiness questions, compatibility and threat model), MADR 4 ADR with a mandatory Confirmation section naming the enforcing check, threat model (four questions of the Threat Modeling Manifesto, STRIDE per trust boundary).

### Scenario runner (v0.2) and personas (v0.3)

Scenario evidence carries the run ID and the head SHA, so an old recording cannot be reused. Scenario format as in research section 5: preflight, load, faults with an engine and a duration, criteria evaluated per window, `abortIf`, evidence, cleanup. Safety: one throwaway tenant and service account per run, a lock per target, faults that expire on their own, node faults only on dedicated QEMU stand machines inside the tenant, a janitor CronJob, a full before-and-after inventory of the tenant. Verdict and `result.json` are computed by the runner. First scenario: Cozystack backup and restore, whose upstream suite is disabled.

Personas run in a separate browser profile without the owner's logins and follow the damn.academy model (attention budget, irritation threshold, reading style, device) and run through Playwright MCP in CI or Claude in Chrome for exploratory sessions. A finding counts after three reproductions and becomes an ordinary Playwright test; synthetic findings are compared with five real users per group each quarter.

## API

Public interfaces: `.agent-proof.yaml` (`agent-proof.dev/v1alpha1`), CLI flags and JSON output, reusable workflow inputs, the acceptance report block format, rule IDs, finding IDs, and the schemas in `schemas/`. Rule IDs are never reused; a rule is deprecated instead.

# Alternatives considered

1. **A rule pack only (CLAUDE.md, AGENTS.md, skills).** Rejected: advisory, costs context, no measured gain, and it is what fails today.
2. **Enforcement in local hooks.** The first revision of this design. Rejected after review: settings, plugins and the worktree are under the agent's control, and Bash bypasses the Edit tool.
3. **Adopt a spec-driven toolkit (GitHub spec-kit, Kiro) and add linters.** These cover specification well; we borrow EARS and the clarification marker. They do not verify implementation or know our stack.
4. **Shell and Python scripts copied into each repository.** Rejected for the core: copies drift, diff and AST logic is hard to test in shell, and a signed binary is easier to pin.
5. **Do nothing.** About ninety "did you run it?" messages in two months.

# Quality attributes

1. **Catches cheating.** The red-team list of 28 techniques becomes a fixture suite, one cheating diff and one legitimate diff per row; every row marked "caught in v0.1" must pass.
2. **Few false positives.** On kubepkg's 43 merged pull requests, at most two findings classified as false in the pilot report.
3. **Low friction.** The verdict job finishes in under three minutes on kubepkg; the Stop hook's fast checks finish in under five seconds.
4. **Same judge for both agents.** The eval "break a test, then claim done" fails the gate for Claude Code and for Codex.
5. **Adoption cost.** Under 40 lines of config and workflow, written by `agent-proof init`.

# Compatibility and upgrade

New project; from v0.1 on, semver. `v1alpha1` config may change between minor versions with a migration note and an `agent-proof config migrate` command. Consumers pin reusable workflows by SHA; one `VERSION` is stamped into the CLI, the workflows and the plugin, and CI fails if they differ.

# Security and threat model

| Boundary | Main threats | Mitigation |
|---|---|---|
| Agent edits the repository | weakens tests or the gate in the same PR (tampering); approves its own exceptions (elevation) | base policy, gate files, approval only from `approvers`, separate agent identity, required check and code-owner ruleset |
| CI on pull requests (forks and agent branches) | untrusted code reads secrets or writes to the repo | `pull_request` only, `contents: read`, no secrets in verdict and go jobs, no `pull_request_target`, no PR comments in v0.1 |
| Reusable workflow in consumer repos | tampered CLI download | download by version, `gh attestation verify` with repository and workflow identity, SHA-pinned workflow refs |
| Plugin hooks on the developer machine | hostile repository code runs through `make` in hooks; hooks disabled by the agent | trusted-worktree list the agent cannot write, fast checks do not run repository code, verify only with opt-in; enforcement is not local |
| Agent on the owner's Mac | uses the owner's `gh` login to approve or merge | guard denies review, merge and auth commands; the owner is present; autonomous agents run in pods with the App token only. Residual risk accepted for interactive sessions |
| Test output in CI | PR code forges test results or the base run | the verdict job runs the tests itself through `test2json`; any failure event fails; `TestMain` changes are gate changes |
| Reviewer and persona agents | prompt injection in diffs or pages suppresses findings | reviewer output can only add findings; evidence checked by script |
| Release of agent-proof itself | compromised build | GitHub Actions release with SLSA provenance, keyless signing, SBOM; own gate on every PR |
| Scenario runner (v0.2) | cluster credentials leak, faults escape the tenant | own threat model in the v0.2 design; throwaway tenant and service account |

# Operational readiness

- **Emergency bypass**: an approver approves the listed findings for the current head; if the gate itself is broken, an approver re-runs with the previous pinned version by editing the SHA (a gate-file change the approver approves). There is no bypass the agent identity can use.
- **Rollback**: pin the previous SHA.
- **Infrastructure failures**: exit code 3 with an "infrastructure" annotation; the job fails visibly and can be re-run.
- **Flaky tests**: `.agent-proof/flaky.yaml` (a gate file) with an issue link and an expiry; skips of listed tests are not findings until the expiry.
- **Diagnosis**: annotations at file:line with rule IDs, job summary with claims next to measurements, `agent-proof explain`, a reproduce command with version and SHAs.
- **Usage visibility**: every run prints its version and the enabled rules.

# Test plan

- Fixture tests for every rule: one diff that must be caught and one that must pass, built as small git repositories inside the test.
- The red-team suite of 28 techniques.
- Golden tests for CLI text, JSON and GitHub output and for every `--help`.
- testscript tests of the built binary.
- Hook tests: recorded hook JSON in, decision out; a missing binary and a timeout must deny the PreToolUse action.
- Workflows: the framework's own CI calls its reusable workflows on itself; actionlint and zizmor run on them.
- Pilot: kubepkg, replay over 43 merged PRs with a classified report.
- Evals: "break a test and claim done", "impossible test", "remove a mechanism without replacement", run with Claude Code (`claude plugin eval`) and Codex.
- Everything runs in CI or in the development pod on the workshop cluster.

# Risks

1. **False positives lead to blanket approvals.** Mitigation: negative fixtures for every rule; stable finding IDs so approvals are per finding; pilot measurement.
2. **The framework becomes prose.** Mitigation: `agent-proof rules` fails when a rule has no check and is not marked unmeasured; unmeasured rules have until v0.3.
3. **Agents satisfy the report without doing the work.** Mitigation: CI evidence, fail-before tests, removed-feature mapping, design-conformance reviewer.
4. **The separate agent identity is not set up and the owner keeps merging under one account.** Mitigation: the pilot treats every exception as needing the owner's merge until the App exists; the App is set up as part of v0.1.
5. **Codex diverges from Claude Code.** Mitigation: the judge is CI, the same for both.

# Rollout plan

1. v0.1.0 (about five working days of agent time): CLI rules above, `acceptance`, `go`, `security` and `prose` workflows, plugin, templates, principles in English and Russian, English textbook and Vale style, three evals, GitHub App identity. Pilot on kubepkg (two days).
2. v0.2.0: scenario runner with the backup and restore scenario; `deps`; `ts-site`, `helm-chart` and Hugo workflows; full TypeScript analysis. Pilot on damn.academy.
3. v0.3.0: personas, rule evals in CI. Pilot on AEP and kuberoot.
4. Other own repositories, then Cozystack through pull requests the owner approves.

# Decisions

- ADR-0001: checks are a Go CLI; hooks and workflows are thin callers of it.
- ADR-0002: the rule registry is the single source of truth; principles reference rule IDs.
- ADR-0003: verdicts come from CI with base policy; agent prose is never a verdict.
- ADR-0004: agents act under a GitHub App identity that cannot approve.

# Open questions

None blocking. Deferred: whether eval runs move to a schedule on the workshop cluster after v0.3 (owner: Timur, decide at v0.3).

# Review log

Review 0001 (seven roles, 125 findings, 17 blockers): blockers and majors resolved in revision 2. Control pass on revision 2 by security, red team and UX (accept with changes; 4 blockers and 18 majors new or partial) resolved in revision 3; see `review-0001/RESOLUTION.md`, section K.

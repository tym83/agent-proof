---
title: Build agent-proof, a framework that makes AI agents prove the quality of their work
status: in-review
revision: 2 (after review 0001, see review-0001/RESOLUTION.md)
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
- **Owner**: the human who decides what is merged. Approvals count only from accounts listed as `approvers`.
- **Agent identity**: the GitHub App under which agents push, open and merge pull requests; it is never an approver.
- **Gate**: the required CI check `agent-proof / verdict`. It passes only with no findings, or with every finding approved by the owner.
- **Finding**: one violation of one rule, with a stable ID (rule ID plus a hash of file and normalised code), location, message and fix.
- **Gate files**: files that configure the gate or the tests (CI workflows, `.agent-proof.yaml`, agent instructions, Makefile, test runner configs, test helpers). Changing one is a finding.
- **Base policy**: `.agent-proof.yaml` and rules read from the pull request's base commit, never from its head.
- **Acceptance report**: the agent's structured account of the work (status, criteria, plan reconciliation, removed features, disputes), kept in the pull request body. Its schema is in `schemas/acceptance-report.v1.json`.
- **Status**: the agent's claim about its state: `DONE`, `WIP`, `BLOCKED`, `QUESTION`, `TEST_DISPUTE`, or `UNRESOLVED` (set by the hook after repeated blocks).
- **TEST_DISPUTE**: the agent's statement that an existing test contradicts the specification: test ID, the specification line, the reason and a proposed resolution. The owner resolves it.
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
5. Detecting semantic cheating that no deterministic rule can see (for example, a correct-looking algorithm that is subtly wrong). Mutation testing and reviewers reduce it; the framework does not claim to eliminate it.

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
approvers: [tym83]              # GitHub accounts whose PR approval clears findings
verify:
  command: make test            # what the pre-push hook and gate.verifyOnStop run
gateFiles:                      # added to the built-in list; built-ins cannot be removed
  - hack/e2e/**
exclude:                        # never counted in size and coverage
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
permissions: {}
jobs:
  verdict:
    permissions: {contents: read}
    uses: tym83/agent-proof/.github/workflows/acceptance.yml@<sha> # v0.1.0
  go:
    permissions: {contents: read}
    uses: tym83/agent-proof/.github/workflows/go.yml@<sha> # v0.1.0
    with:
      test-command: go test -race -shuffle=on -json ./...
```

`agent-proof init` writes both files with defaults for the detected languages, plus CODEOWNERS entries for gate files and the ruleset to apply (`gh api` command printed, not run).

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
2. **The agent identity cannot approve.** Agents push and open pull requests as a GitHub App installed on the owner's repositories. Approvals count only from `approvers`. A repository ruleset requires the `agent-proof / verdict` check and code-owner review for gate files; CODEOWNERS lists the owner for gate files. The agent may merge its own pull request only when the verdict is green without approvals.
3. **Local hooks are early feedback.** They save the agent a round trip to CI and stop the most common mistakes before they happen; they are not counted on for enforcement, because settings files, plugins and the worktree are under the agent's control.
4. **Hooks run only in trusted repositories** listed in `~/.config/agent-proof/trusted`, a file the owner edits. Clones of external pull requests are never trusted.

### Rules and findings

`rules.yaml` lists every rule: `id`, `title`, `section` (1–8), `layer` (`ci`, `hook`, `template`, `prose`), `check` (CLI command or external tool and rule), `status` (`measured`, `unmeasured`), `incident` (link to the real case it prevents), `evals` (case IDs), `explain` (rationale and fix). Principles reference rule IDs; `agent-proof explain AP-TEST-002` prints the entry. `agent-proof rules` validates the registry in the framework's own CI.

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
| AP-TEST-006 | a new criterion test passes on the base code | the workflow runs new tests against base; the CLI reads the result |
| AP-TEST-007 | TypeScript skip, `.only`, removed `expect` (warning in v0.1) | token heuristic |
| AP-PROD-001 | production code detects tests or CI (`testing.Testing()`, `test.*` flags, `os.Args[0]` `.test`, `CI`, `VITEST`, `NODE_ENV==='test'`) | AST and token match in non-test files |
| AP-STUB-001 | stub added (`TODO`, `FIXME`, `panic("not implemented")`, `throw new Error("not implemented")`, empty exported function) | AST and token match in added lines |
| AP-API-001 | exported symbol, CRD field, CLI flag or chart value removed without a mapping in the report | Go AST, CRD schema, cobra flag definitions, `values.schema.json` diff |
| AP-CI-001 | `continue-on-error: true`, `|| true` in a test step, `--no-verify`, unpinned action added | workflow YAML and shell token match |
| AP-SUPP-001 | new `//nolint`, `eslint-disable`, `@ts-ignore`, `# noqa` without a linter name and reason | token match |
| AP-SIZE-001 | changed non-excluded lines over the limit | numstat |
| AP-REPORT-001 | acceptance report missing, invalid or not `DONE` | schema validation of the PR body block |
| AP-REPORT-002 | report claims differ from evidence (tests, counts, commands) | report vs `evidence.json` |
| AP-REPORT-003 | criteria without a mapped test, or a mapped test that does not exist | report vs AST inventory |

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

- `acceptance.yml` (any repository): checks out with `fetch-depth: 0`, downloads and verifies the CLI, runs `agent-proof verdict` with the base SHA from the event, uploads `evidence.json`, writes annotations and the job summary. Input: `version` (default stamped at release), `test-results` (artefact name with `go test -json` or runner JSON, optional).
- `go.yml`: golangci-lint with our config (or the repository's own, if present), the repository's test command producing `go test -json` as an artefact for the verdict, the base-run of new criterion tests (AP-TEST-006), diff coverage, govulncheck. Inputs: `test-command`, `lint-config`, `generate-command` (optional; fails if it changes tracked files), `go-version-file`. It is added next to an existing CI and never replaces it.
- `security.yml`: zizmor (blocking), gitleaks, govulncheck, osv-scanner on lockfiles.
- `prose.yml`: Vale with the agent-proof style on changed Markdown.

All actions are pinned by SHA; jobs start from `permissions: {}`. The framework's own CI calls these workflows on itself.

### Claude Code plugin (v0.1)

- **PreToolUse guard** (`onFailure: "block"`, timeout 10 s): denies Edit and Write on gate files and on existing test files while the brief's phase is `implement`; denies Bash commands that commit with `--no-verify` or `-n`, set `LEFTHOOK=0`, force-push, merge with `--admin` or through `gh api`, write to protected paths with common forms (`sed -i`, redirection, `git checkout <rev> -- <path>`, `go test -update`, `vitest -u`), or edit `.claude/settings*.json`. The deny reason names the rule and the way out.
- **Stop hook**: does nothing unless `.agent-proof/status` says `DONE`. Then it runs the fast checks (`agent-proof gate`: gate files, tests, stubs, report schema, status consistency) against `origin/<base>`. It blocks with a short reason, the attempt number and the way out; after three blocks for the same findings it lets the agent stop, sets status `UNRESOLVED` and tells the human. Full verification runs only with `gate.verifyOnStop`.
- **No SubagentStop gate.**
- **Skills**: `acceptance-report` (fills the report from the brief, the plan and command output), `design-doc` (tiered template and review checklist), `role-review` (runs reviewer roles in fresh contexts and merges findings that carry evidence).
- **Agents**: maintainer, security, SRE, buyer, UX, newcomer, red team, design conformance. Their findings add to the review; they never clear a finding.
- Distributed through `.claude-plugin/marketplace.json` in this repository, pinned by tag and SHA; hooks call `${CLAUDE_PLUGIN_ROOT}/bin/agent-proof` and check that its version matches the plugin's. Requires Claude Code 2.1.295 or later.

Codex has no comparable hook lifecycle. For Codex the same checks run in the pre-push hook (lefthook) and in CI, which judge both agents identically.

### Templates

Brief (with EARS criteria, scope, plan, phase, done-when), acceptance report, tiered design doc (Google structure plus Kubernetes production-readiness questions, compatibility and threat model), MADR 4 ADR with a mandatory Confirmation section naming the enforcing check, threat model (four questions of the Threat Modeling Manifesto, STRIDE per trust boundary).

### Scenario runner (v0.2) and personas (v0.3)

Scenario format as in research section 5: preflight, load, faults with an engine and a duration, criteria evaluated per window, `abortIf`, evidence, cleanup. Safety: one throwaway tenant and service account per run, a lock per target, faults that expire on their own, node faults only on dedicated QEMU stand machines inside the tenant, a janitor CronJob, a full before-and-after inventory of the tenant. Verdict and `result.json` are computed by the runner. First scenario: Cozystack backup and restore, whose upstream suite is disabled.

Personas follow the damn.academy model (attention budget, irritation threshold, reading style, device) and run through Playwright MCP in CI or Claude in Chrome for exploratory sessions. A finding counts after three reproductions and becomes an ordinary Playwright test; synthetic findings are compared with five real users per group each quarter.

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
| Plugin hooks on the developer machine | hostile repository code runs through `make` in hooks; hooks disabled by the agent | trusted-repository list, fast checks do not run repository code, verify only with opt-in; enforcement is not local |
| Reviewer and persona agents | prompt injection in diffs or pages suppresses findings | reviewer output can only add findings; evidence checked by script |
| Release of agent-proof itself | compromised build | GitHub Actions release with SLSA provenance, keyless signing, SBOM; own gate on every PR |
| Scenario runner (v0.2) | cluster credentials leak, faults escape the tenant | own threat model in the v0.2 design; throwaway tenant and service account |

# Operational readiness

- **Emergency bypass**: an approver approves the PR, which clears all findings of that PR; if the gate itself is broken, an approver re-runs with the previous pinned version by editing the SHA (a gate-file change the approver approves). There is no bypass the agent identity can use.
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

Review 0001 (seven roles, 125 findings, 17 blockers): all blockers and majors resolved in this revision; see `review-0001/RESOLUTION.md`. Control pass by security, red team and UX on revision 2: pending.

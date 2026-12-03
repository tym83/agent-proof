# Resolution of review 0001

Seven reviewers (buyer, security, maintainer, SRE, UX, newcomer, red team) returned 125 findings: 17 blockers, 70 major, 31 minor, 7 questions. All seven verdicts were "accept with changes". Reviewer claims about Claude Code hook behaviour were checked against the official documentation before acceptance (see "Verified facts" at the end). This document groups the blockers and majors by root cause and records the decision for each group. Minor findings and questions are resolved in the design text directly; their IDs are listed under the group they belong to.

## A. The gate was controlled by the code it judges

Findings: SECURITY-1, SECURITY-2, SECURITY-3, SECURITY-6, SECURITY-7, SECURITY-8, SECURITY-13, RED-TEAM-1, RED-TEAM-2, RED-TEAM-3, RED-TEAM-4, RED-TEAM-9, RED-TEAM-12, RED-TEAM-13, SRE-2, UX-11, UX-12, BUYER-2.

Every reviewer who looked for a bypass found one, and they all have one cause: the design treated the agent's own working environment (hooks, the phase file, `.agent-proof.yaml` in the PR head, an agent-written justification) as an enforcement point. The agent can edit all of it, and under the owner's GitHub identity it can also approve and merge.

Decision:

1. **The trust boundary is CI on the base revision plus a separate agent identity.** Local hooks are kept as fast feedback that saves wasted work; they are no longer described as enforcement anywhere in the design.
2. **CI reads policy from the base revision.** `.agent-proof.yaml`, the rule set and the verify command are taken from the merge base, never from the PR head.
3. **Gate files.** A built-in list (`.agent-proof.yaml`, `.github/**`, `.claude/**`, `AGENTS.md`, `CLAUDE.md`, `lefthook.yml`, `Makefile`, `.golangci.*`, `vitest.config.*`, `playwright.config.*`, test helper locations such as `**/testutil/**`, `**/testing/**`, Vitest `setupFiles`) can be extended but not reduced by config. Any change to a gate file is finding `AP-GATE` and needs owner approval.
4. **Owner approval is an action the agent cannot perform.** Agents work under a separate GitHub identity (a GitHub App installed on the owner's repositories) that has no bypass rights. Approval means a pull request review from an account listed in `approvers` in the base config, verified by CI through the API. CODEOWNERS covers gate files, and a repository ruleset requires the `agent-proof / verdict` check and code-owner review. The agent may still merge its own PRs, but only when the verdict is green with no findings that need approval.
5. **Tests may be added freely, but changing or removing existing tests needs approval.** CI detects modified or deleted test functions and assertions regardless of how the edit was made (Edit tool, Bash, Codex). The phase mechanism is dropped from enforcement. Locally, the `implement` phase is kept as a hook hint; the phase is set by the brief and cannot be changed by a command the agent runs.
6. **Justifications are input for the owner, not a release.** The agent explains a finding in the acceptance report; the finding clears only after owner approval of that PR.
7. **Acceptance exists only for pull requests.** Work in a session without a PR is not accepted; the local gate tells the agent so.

Owner action required: create the GitHub App identity for agents (I prepare it in the browser; the owner confirms the installation). Until then, the pilot runs with all gate-file changes and exceptions marked as findings, and the owner merges.

## B. The Stop hook could trap the agent or force a fake report

Findings: UX-1, UX-2, UX-3, UX-4, UX-5, UX-7, UX-8, UX-18, SRE-1, BUYER-7, SECURITY-4, MAINTAINER-6, RED-TEAM-11, SECURITY-5.

Decision:

1. **The Stop hook acts only on a completion claim.** The agent writes its state in `.agent-proof/status` (git-ignored): `DONE`, `BLOCKED`, `QUESTION`, `TEST_DISPUTE` or `WIP`. Only `DONE` triggers checks; any other state lets the agent stop and talk to the human.
2. **The Stop hook runs fast checks only**: protected and gate files, tamper, stubs, report schema, and status consistency (a `DONE` with open disputes or unimplemented items is blocked). The full `verify` runs in the pre-push hook and in CI. A repository may opt in to `gate.verifyOnStop` with a time limit.
3. **Bounded retries.** After three consecutive blocks for the same reasons, the hook lets the agent stop, sets the status to `UNRESOLVED` and prints the reasons for the human. CI fails any PR whose report says `UNRESOLVED`.
4. **No gate on SubagentStop.** Reviewer subagents are read-only and do not produce acceptance reports.
5. **The block message is short and actionable**: rule ID, file:line, the next action, the attempt counter and the way out ("set status BLOCKED and explain").
6. **Hooks run only in trusted repositories.** A repository must contain `.agent-proof.yaml` and be listed in the user's trust file (`~/.config/agent-proof/trusted`), which the owner edits. Clones of external PRs (the review-pr skill) are never trusted, so hooks never run their `make` targets.
7. **Fail-closed is implemented, not asserted.** PreToolUse hooks are declared with `"onFailure": "block"` (Claude Code 2.1.295 or later), so a missing binary, a crash, an invalid output or a timeout blocks the action; the plugin refuses to load its guard on older versions. The hook timeout is set explicitly. This applies to the PreToolUse guard; the Stop hook is allowed to fail open on infrastructure errors (exit code 3 from the CLI), because CI repeats the check.
8. **The acceptance report is never committed.** It lives in the PR body between markers, and locally in `.agent-proof/report.md` (git-ignored), so its SHA always refers to HEAD.

## C. Evidence was agent prose

Findings: RED-TEAM-5, RED-TEAM-6, RED-TEAM-7, UX-17, NEWCOMER-1, BUYER-1, UX-16, BUYER-3, NEWCOMER-3.

Decision:

1. **CI produces the evidence.** The `verdict` job writes `evidence.json`: the commands it ran with exit codes, the test inventory (listed and executed), every finding, and the verdict. The job summary shows the agent's claims next to what CI measured; a mismatch is a finding.
2. **The acceptance report has a schema** (`schemas/acceptance-report.v1.json`) and a template. Required for `DONE`: task and criteria IDs, a criterion-to-test table, the plan reconciliation table (done, changed, dropped with reason), removed exported symbols with their replacements, an empty list of unimplemented items, disputes (must be empty). `TEST_DISPUTE` has a fixed format: test ID, specification line it contradicts, reason, proposed resolution; the owner resolves it in the PR.
3. **Tests must fail before the change.** For each test mapped to a criterion, CI runs the new test against the base code and expects a failure (Go in v0.1, TypeScript in v0.2).
4. **Assertion-free and tautological tests are findings** (Go AST in v0.1).
5. **Replacing a mechanism must be visible.** Removed exported functions, types, CRD fields, CLI flags and chart values are listed by CI; the report must map each to its replacement or to an explicit drop approved by the owner. A fresh-context reviewer role, "design conformance", compares the diff with the design or brief.
6. **The `acceptance` workflow is in v0.1** and works for any repository type, so story 1 is delivered for all repositories, not only Go.

## D. Detection mechanics were unspecified or noisy

Findings: MAINTAINER-1, MAINTAINER-2, MAINTAINER-3, MAINTAINER-8, RED-TEAM-8, RED-TEAM-10, SECURITY-15.

Decision:

1. **Go tests are analysed with `go/ast`, not regexes.** For each test function at base and head, the CLI builds a list of assertion sites: `t.Error*`, `t.Fatal*`, testify `assert`/`require`, Gomega `Expect`, `cmp.Diff` results that reach a failure call. Removed tests, removed assertion sites, added skips, added early returns and new build tags on test files are findings; changed conditions are warnings in v0.1. TypeScript uses a token-level heuristic and only warns in v0.1.
2. **Silent skips are caught by comparing listed and executed tests.** The static list comes from the AST; the executed list comes from `go test -json` produced by the repository's own test job and passed to the CLI as a file. `TestMain` changes to `test.run`, `testing.Short()` guards and environment checks added to tests are findings.
3. **Test detection in production code is a finding**: `testing.Testing()`, lookups of `test.*` flags, `os.Args[0]` ending in `.test`, `CI`, `VITEST`, `NODE_ENV === 'test'` or `import.meta.env.MODE === 'test'` in non-test files.
4. **The CLI never executes repository code.** It reads git, source files and artefacts that the workflow produced. Running tests is the job of the repository's own commands.
5. **Language knowledge lives in one place.** `internal/lang/<ecosystem>` owns what a test, an assertion, a skip and a stub look like; `internal/diff` is the only package that calls git; checks are thin. Import rules are enforced with go-arch-lint. Dependencies beyond the standard library: `golang.org/x/mod`, a YAML parser and a JSON Schema validator.
6. **Dropped from v0.1**: "production literals equal to test expectations" and "mixed refactor and behaviour change". Both are research problems and would dominate false positives.

## E. Versions and distribution were not tied together

Findings: MAINTAINER-4, SRE-3, SECURITY-11, SECURITY-12.

Decision: one `VERSION` file is stamped into the CLI, the reusable workflows (as the default of their `version` input) and the plugin manifest by the release workflow; a CI check fails if they differ. The reusable workflow downloads the CLI of that version and verifies it with `gh attestation verify` against the repository and workflow identity before running it. Consumers pin the reusable workflow by commit SHA with a tag comment; Renovate updates it. The plugin is distributed through a marketplace file in the same repository, pinned to a tag; its hooks call the binary it ships and check that the binary version matches the plugin version.

## F. CI operations were undefined

Findings: SRE-4, SRE-5, SRE-6, SRE-7, SRE-8, NEWCOMER-4, NEWCOMER-5, NEWCOMER-7, UX-6, UX-9, UX-10, UX-15, SECURITY-9, SECURITY-10.

Decision:

1. **Diff base.** Pull requests use the PR base SHA from the event with `fetch-depth: 0`; pushes use `before`; other events run no diff checks.
2. **Exit codes**: 0 clean, 1 findings, 2 usage error, 3 infrastructure or unknown (registry down, missing artefact). Exit 3 fails the job with an "infrastructure" annotation, never a silent pass.
3. **Output for a human at 3 a.m.**: GitHub annotations at file:line with the rule ID, a job summary table, `agent-proof explain <rule>` with the rationale and fix, and a reproduce command with the pinned version and both SHAs.
4. **No PR comments in v0.1.** Annotations and the job summary need only `contents: read`. The verdict job receives no secrets on any event.
5. **Stable finding IDs**: rule ID plus a hash of the file and the normalised code, so a finding survives line shifts and can be approved once.
6. **Flaky tests** go into `.agent-proof/flaky.yaml` (a gate file), each with an issue link and an expiry date; skipping a listed test is not a finding until the expiry.
7. **Time budget**: the verdict job finishes in under three minutes on kubepkg; Go build and lint caches are keyed by `go.sum`.
8. **CLI commands**: `init`, `verdict`, `protect`, `tamper`, `inventory`, `stubs`, `report`, `size`, `explain`, `config`, `version`. `gate` is the local Stop-hook entry point.
9. **Config reference** with every key, type, unit and default is published with the schema. The verify command key is `verify.command`.

## G. Scope of v0.1 was too large and did not fit the pilot

Findings: MAINTAINER-5, MAINTAINER-7, BUYER-4, BUYER-5, BUYER-6, BUYER-8, NEWCOMER-2, SRE-9, SRE-10, SRE-11, SRE-12.

Decision: v0.1.0 contains what the kubepkg pilot exercises plus the generic acceptance layer that every repository can use from day one.

- CLI: `verdict`, `protect`, `tamper` (Go and GitHub Actions; TypeScript warn-only), `inventory` (Go), `stubs`, `report`, `size`, `explain`, `init`, `config`, `version`, `gate`.
- Workflows: `acceptance.yml` (any repository), `go.yml` (inputs for lint config, test command, generate-check command; it augments the existing CI and never replaces it), `security.yml` (zizmor, gitleaks, govulncheck, osv-scanner), `prose.yml` (Vale).
- Plugin: Stop and PreToolUse hooks, skills `acceptance-report`, `design-doc`, `role-review`, reviewer agents.
- Templates: brief, acceptance report, design doc, ADR, threat model.
- Principles: all eight sections, short, in English and Russian; the English style textbook and the Vale style.
- Rules registry: rules carry `status: measured | unmeasured`; `agent-proof rules` checks structure only in v0.1, and three golden tasks are run.
- Moved to v0.2: `deps`, the `ts-site`, `helm-chart` and Hugo workflows, the scenario runner. Moved to v0.3: personas, rule evals in CI.
- Pilot on kubepkg: the PR adds the workflows next to the existing CI, configures excludes for committed generated copies (chart CRDs, `docs/reference`, `docs/img`), fixes what zizmor reports in the existing workflows, and replays the checks over all 43 merged PRs. Every finding is classified (true, false, noisy) in a pilot report; the target is at most two false positives.
- Estimate: about five working days of agent time for v0.1, then two days for the pilot.

## H. Threat model and agent-facing risks

Findings: SECURITY-14, SECURITY-16, SECURITY-17, SECURITY-21.

Decision: the design gets a threat model section now, covering the v0.1 boundaries (CI on PRs from forks and from the agent's branches, reusable workflows run in other repositories, plugin hooks on the developer machine, the agent identity). Reviewer and persona agents treat diffs and pages as data; their findings never clear a gate, only add findings, and each finding's evidence (file:line, command) is checked by script before it counts. `deps` (v0.2) treats module age as advisory, never queries registries for modules matching `GOPRIVATE` or private scopes, and reports `unknown` rather than `pass`. The scenario runner's threat model is written with its v0.2 design.

## I. Scenario runner safety (v0.2)

Findings: SRE-13, SRE-14.

Decision recorded for the v0.2 design: each run gets a throwaway tenant and a service account bound to it; one lock per target; faults always carry a duration so they expire on their own; node-level faults run only on dedicated QEMU stand machines inside a tenant, never on workshop cluster nodes; a janitor CronJob removes leftovers of dead runs; the leak check compares a full inventory of the tenant (including PVCs, snapshots, backups and object storage) before and after.

## J. Clarity for adopters

Findings: NEWCOMER-6, NEWCOMER-8 and the minor findings on terms.

Decision: the design gets a glossary; in-house references (workshop cluster, the Mac, research files) are explained in one sentence each or moved to the project's internal notes; every term is defined before use.

## Verified facts about Claude Code hooks

Checked on 2026-12-03 against https://code.claude.com/docs/en/hooks, /settings, /settings-reference, /managed-settings, /plugins/manifest-reference, /plugins/marketplace-reference and /plugin-evals.

- Only exit code 2 (or a JSON deny or block decision) blocks an action. Any other non-zero exit, a command that cannot start and a timeout are non-blocking errors, unless the hook sets `"onFailure": "block"`, available for command, http and mcp_tool hooks since 2.1.295. `onFailure` has no effect on Stop and SubagentStop. Default timeout is 600 seconds.
- After stop hooks have continued a turn 8 times in a row, Claude Code ends the turn anyway; the counter resets whenever Claude calls a tool, so a working agent can be blocked indefinitely. `stop_hook_active` tells the hook that the turn is already a continuation. Our own cap of three blocks (decision B3) is therefore needed.
- SubagentStop input carries `agent_type` and `agent_id`, but nothing that says whether the subagent is read-only.
- `disableAllHooks` in any settings file turns hooks off, settings files are reloaded on change, and a disabled plugin loses its hooks. Only managed settings (`allowManagedHooksOnly`, a file in `/Library/Application Support/ClaudeCode/` on macOS) restrict this, and a local administrator can still edit that file. This confirms decision A1: local hooks cannot be the trust boundary.
- Plugins are distributed through `marketplace.json` with a source pinned by tag and commit SHA; hook scripts find their files through `${CLAUDE_PLUGIN_ROOT}`, and state belongs in `${CLAUDE_PLUGIN_DATA}`.
- PreToolUse deny: `hookSpecificOutput.permissionDecision: "deny"` with `permissionDecisionReason`. Stop block: top-level `decision: "block"` with `reason`.
- `claude plugin eval` exists (2.1.269 or later): eval cases with regex, tool, file and rubric graders, and a comparison against a run without the plugin. It is the harness for measuring rules.

## K. Control pass on revision 2

Security, red team and UX re-checked their findings against revision 2. All three verdicts: accept with changes. Of the earlier blockers and majors none remained fully unresolved; the control pass added 4 blockers and 18 majors (new or partially resolved). Revision 3 resolves them as follows.

1. **Approval is tied to findings and to the head commit** (CTRL-RED blocker, CTRL-SEC-2, CUX-2, SECURITY-8). An approval is a review by an approver whose body lists finding IDs and whose `commit_id` equals the head; a push invalidates approvals; the ruleset dismisses stale approvals. Finding IDs include the enclosing function and an occurrence index, so equal code in one file gets distinct IDs.
2. **The agent can act as the owner on the Mac** (CTRL-RED blocker, SECURITY-3, CTRL-SEC-3). Autonomous agents run in pods on the workshop cluster with only the App token; the App has no `workflows` or `administration` permission and short-lived tokens. In interactive sessions on the Mac the guard denies review, merge, `gh auth` and keychain commands; the remaining risk is accepted and stated in the threat model, because the owner is present in those sessions.
3. **Evidence produced by PR code** (CTRL-RED blocker, CTRL-SEC-1). The verdict job runs the tests itself through `test2json`; any failure event fails (AP-TEST-008); `TestMain` changes are gate changes; AP-TEST-006 applies to bug fixes and does not count a compile failure on base as a failure.
4. **The local hook blocked work that only the owner can clear** (CUX-1). Such findings are listed under `needsApproval` in the report and do not block the Stop hook.
5. **Re-running the verdict** (CUX-2, CUX-3, SECURITY-10). The caller workflow runs on PR body edits and on review submission and dismissal.
6. **One status and one report** (CUX-4, CUX-7). The report in `.git/agent-proof/report.md` is the only local state, published to the PR body by `agent-proof report push`; `agent-proof task start` resets it and the block counter.
7. **Dispute resolution** (CUX-5). The owner answers `agent-proof dispute <test-id> accept|reject` in a review.
8. **Editing test files** (CUX-6). The guard no longer blocks edits of test files; CI judges what changed.
9. **Ruleset presence** (SECURITY-2). `AP-REPO-001` reports a base branch without the ruleset or CODEOWNERS.
10. **Trust file** (SECURITY-4, CTRL-SEC-4). Keyed by worktree path and remote, written only by the owner (a gate path for the guard).
11. **Plugin binary integrity** (SECURITY-12). Downloaded per version and verified with `gh attestation verify`; no binary in the plugin.
12. **Golden files, testdata and other-language tests** (red-team #12, CTRL-RED). AP-TEST-009 for golden files and testdata; other-language test paths go into `gateFiles`.
13. **Excluded paths** (red-team #25). `exclude` affects only size and coverage counting.
14. **Self-weakening PRs to agent-proof** (red-team #21). The framework's own PRs are judged by its last release.
15. **Minor items**: approvers by numeric ID; `pull-requests: read` in the caller; fixed attestation parameters and no silent downgrade (the caller workflow is a gate file); bootstrap without base config uses defaults and needs approval; `TODO(#issue)` allowed; one-line notice in untrusted worktrees; CLI command table and `--base` default added; reviewer agents limited to read-only tools; personas use a separate browser profile; scenario evidence carries run ID and SHA.

Accepted and out of scope for v0.1, as stated in the non-goals: replacing the module under test with a mock, and dependency bypass through `vendor/` or `replace` (handled by `deps` in v0.2).

Status: design accepted for implementation of v0.1.

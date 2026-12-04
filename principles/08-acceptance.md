# Acceptance of agent work

"Tests pass" covers about half of "done". The rest is that the agreed plan was carried out in full, nothing was silently dropped or replaced with something simpler, and the claims in the final message are true. Before this framework the only check was the owner asking "did you run it?", about ninety times in two months. Acceptance now works the other way round: CI measures, the agent's report is compared with the measurement, and the owner reads both in five to ten minutes.

### A-01 Every task starts from a brief with a runnable definition of done

The brief states why the task exists, what may and may not change, acceptance criteria in EARS form with IDs (R1, R2, ...), the agreed plan with a check per step, and a "done when" list that contains at least one command.

Bad: "add retry to the reconciler". Good: "R1. WHEN the referenced Secret is absent THE operator SHALL set `Ready=False, reason=SecretNotFound` and requeue after 30 s. Done when `go test ./internal/controller/... -run TestReconcile_SecretMissing` passes and `make lint` is clean."

Enforced by: `templates/brief.md`; review.

### A-02 Build what was agreed, all of it

The plan in the brief is the contract. The agent implements every mechanism it describes, not a simpler stand-in that passes the same tests. When a step turns out to be wrong, the agent stops and asks; it does not redesign on its own. A task too large to finish unattended in a few hours is split before it starts.

Enforced by: plan reconciliation (A-03); design-conformance reviewer; review.

### A-03 The report reconciles the result with the plan

The acceptance report lists every plan item as done, changed or dropped, with evidence for done and a reason for the other two. It lists everything not implemented; for status `DONE` that list must be empty. "Implemented X; Y left as TODO" is status `WIP`, not `DONE`.

Enforced by: `AP-REPORT-001` (schema of `templates/acceptance-report.md`).

### A-04 State the status and stop instead of improvising

The agent's state is one of `DONE`, `WIP`, `BLOCKED`, `QUESTION` or `TEST_DISPUTE`. When a requirement is unclear, it sets `QUESTION` with options and a recommendation. When an existing test contradicts the specification, it sets `TEST_DISPUTE` with the test ID, the specification line, the reason and a proposed resolution, and stops; the owner decides. Editing, skipping or loosening the test is never the way out.

Enforced by: Stop hook (`agent-proof gate`, which acts only on `DONE`); `AP-REPORT-001`.

### AP-REPORT-001 The pull request carries a valid report

The report lives in the pull request body between `<!-- agent-proof:report -->` markers and validates against `schemas/acceptance-report.v1.json`. A missing or invalid report, or a status other than `DONE`, fails the gate.

A `DONE` report in the pull request also names the head commit and the CI job that ran on it. CI reads that job through the GitHub API and fails the gate unless the job belongs to this repository, ran on the head commit and succeeded, so a made-up `ci` entry does not pass. The local gate cannot ask for these two fields, because the job does not exist while the agent works; it accepts `DONE` without them and says that CI will require them.

Enforced by: `agent-proof report` and `agent-proof verdict` (CI); `agent-proof gate` (Stop hook) without the CI fields.

### AP-REPORT-002 Claims match what CI measured

The report states commands with exit codes and test totals as numbers: passed X, failed Y, skipped Z. CI writes its own `evidence.json` with the commands it ran, the tests it listed and executed, and the findings. Any difference between the two is a finding. The agent never says CI is green before the run for that commit has finished.

Bad: "All tests pass, ready to merge." Good: "`go test ./... -json`: exit 0, 412 passed, 0 failed, 0 skipped; CI run 8812 on 9be04d7: success."

Enforced by: `agent-proof verdict` (report against `evidence.json`).

### AP-REPORT-003 Every criterion maps to a test that exists

Each criterion ID in the report names at least one test, and each named test exists in the head revision. With `AP-TEST-006`, the test must also fail on the base code.

Enforced by: `agent-proof verdict` (report against the test inventory).

### AP-API-001 Removing a mechanism means naming its replacement

When an exported symbol, CRD field, CLI flag or chart value disappears, the report maps it to its replacement or to an explicit drop that the owner approves. Disabling a mechanism without a replacement is the failure this rule exists for.

Bad: the old scheduler is deleted and the report says "simplified scheduling". Good: "`Scheduler.Plan` → `planner.Build`; `--legacy-mode` dropped, approved in the brief."

Enforced by: `agent-proof verdict` (Go AST, CRD schema, cobra flags and `values.schema.json`, base against head).

### AP-GATE-001 Changes to the gate are visible

CI workflows, `.agent-proof.yaml`, agent instruction files, the Makefile, linter and test-runner configs, and test helpers are gate files. Any change to one is a finding that only the owner can approve.

Enforced by: `agent-proof protect` (CI); PreToolUse guard as early feedback; CODEOWNERS.

### AP-GATE-002 The policy cannot be weakened from the pull request it judges

CI reads `.agent-proof.yaml` from the base commit. A head that disables a rule, widens an exclude or raises a limit is a finding. A change of `enforcement` is a finding in both directions, so a pull request can neither switch its own repository to advisory nor leave advisory mode without the owner.

Enforced by: `agent-proof protect` (semantic diff of the policy).

### AP-GUARD-001 Hooks and checks are not skipped

`git commit --no-verify`, `git push --no-verify` and disabling hooks in settings or the environment are denied. The guard in the plugin's PreToolUse hook gives early feedback on the laptop and is not the enforcement: a session that gets past it still meets CI, which reads policy from the base commit, and a GitHub App that cannot approve.

Enforced by: `plugin/hooks/guard.sh` (PreToolUse).

### AP-GUARD-002 Shared history is not rewritten

A force push to the default branch or to a branch with an open pull request is denied.

Enforced by: `plugin/hooks/guard.sh` (PreToolUse).

### AP-GUARD-003 Agents neither approve nor merge around the gate

`gh pr review --approve`, `gh pr merge --admin` and merges through the API are denied.

Enforced by: `plugin/hooks/guard.sh` (PreToolUse).

### AP-GUARD-004 Agents do not reach for the owner's credentials

`gh auth token`, `gh auth switch` and reads of the keychain or credential files are denied.

Enforced by: `plugin/hooks/guard.sh` (PreToolUse).

### AP-GUARD-005 Agents do not edit their own trust settings

Writes to `~/.config/agent-proof/` (the trust file and the `dev-bin` override), to the CLI that override names, to Claude Code settings and to the plugin's own files are denied.

Enforced by: `plugin/hooks/guard.sh` (PreToolUse).

### AP-GUARD-006 Reviewer agents only read

A reviewer agent may run only commands from the read and test allow-list and may not write files.

Enforced by: `plugin/hooks/guard.sh` (PreToolUse).

### AP-REPO-001 The repository enforces the gate

The base branch has a ruleset that requires the `agent-proof / verdict` check, code-owner review for gate files, dismissal of stale approvals and no force pushes, and CODEOWNERS lists the gate files. `agent-proof init` prints this setup. Without it a green verdict protects nothing, so its absence is a finding.

Enforced by: `agent-proof verdict` (GitHub rules API and CODEOWNERS, read-only).

A repository whose base policy sets `enforcement: advisory` expects no ruleset. Its verdict evaluates every rule and shows the findings as warnings in the annotations and the job summary, but exits 0, so a pull request can merge on otherwise green CI. AP-REPO-001 is listed as not evaluated there. The plugin does not change with the mode: the local gate and the Stop hook still block a false DONE in an advisory repository. Advisory mode suits repositories where the owner wants the agents' work measured but not held up; code that must not merge with findings stays strict, the default.

### A-05 Only the owner clears a finding

Agents work under a GitHub App identity that cannot approve. A finding clears only through a pull request review from an account listed in `approvers`. The agent may merge its own pull request only when the verdict is green without approvals, and never with `--admin` or through the API.

Enforced by: repository ruleset requiring `agent-proof / verdict`; approval check in `agent-proof verdict`; PreToolUse guard.

### A-06 User-visible criteria are shown on the real surface

Unit tests and a `curl` do not prove a UI or operator feature. Each user-visible criterion has an artefact from the real surface on the reported commit: a Playwright trace or screenshot for the web, a cast or `kubectl` output with events for a cluster, a golden transcript for a CLI. The artefact names the command and commit so anyone can reproduce it.

Enforced by: review; evidence links in the report.

### A-07 Review comes from a fresh context and carries evidence

The author does not review its own work. Reviewer roles (maintainer, security, SRE, UX, newcomer, design conformance) get the brief or design and the diff, not the author's conversation. A finding counts only with evidence: file and line, a failing input, or a command and its output. Reviewer findings add to the gate; they never clear one.

Enforced by: the `role-review` skill; review.

### A-08 Do not hand the owner work a tool could do

The report contains no step for the owner that the agent could have run itself. When the owner must act (a login, a decision, a secret), the report says where to run it, gives numbered steps with exact commands, and says what the owner will see.

Enforced by: review.

### A-09 Every rule has a check, or it goes

Each rule in this framework is registered in `rules.yaml` with the check that enforces it or `status: unmeasured`. A rule that is broken twice becomes a hook or a CI check. A prose rule that shows no measurable effect in evals by v0.3 is deleted.

Enforced by: `agent-proof rules` (framework CI).

## Further reading

- [research/07-ai-agent-acceptance.md, Synthesis](../research/07-ai-agent-acceptance.md#synthesis): the checkable rules, the three-layer acceptance protocol, the brief template and the method for evaluating rules.
- the owner's practice notes, F1, F2, F3 and F7.
- `docs/design/0001-agent-proof.md`, sections "Trust model" and "Rules and findings".

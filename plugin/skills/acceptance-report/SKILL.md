---
name: acceptance-report
description: Fill in and publish the agent-proof acceptance report for the current task from the brief, the agreed plan and the commands actually run. Use when starting a task from a brief, before claiming a task is done, when the Stop hook blocks a DONE claim, or when asked to write or update the acceptance report.
---

# Acceptance report

The acceptance report is your account of the work. CI does not trust it: `agent-proof verdict` compares it with what CI measured (`evidence.json`) and fails the pull request on any difference. Write it so that the owner can check every claim in five to ten minutes.

## Where it lives

- Locally in `.agent-proof/report.md` at the root of the work tree. Edit it with the Write and Edit tools like any other file. `agent-proof task start <brief>` writes the skeleton there with a comment on every field, adds it to `.git/info/exclude` so it is never committed, and resets the Stop hook's block counter; run it once at the start of every task. `agent-proof report template` prints the full template with the field notes.
- In the pull request body, between `<!-- agent-proof:report -->` and `<!-- /agent-proof:report -->`. Publish it with `agent-proof report push`; CI reads only the PR body.
- The block is YAML validated against `schemas/acceptance-report.v1.json` (rule AP-REPORT-001).

## How to fill it in

1. **status** is your claim. Use `DONE` only when every criterion has a passing test, every plan item is done, and `unimplemented`, `disputes` and `questions` are empty. Otherwise use `WIP`, `BLOCKED` (say what access or input is missing), `QUESTION` (options and your recommendation) or `TEST_DISPUTE` (an existing test contradicts the specification). `UNRESOLVED` is set by the Stop hook, never by you.
2. **criteria**: one entry per EARS criterion of the brief (R1, R2, ...). Name the tests as they appear in the code (`TestReconcile/secret_missing`). Each named test must exist (AP-REPORT-003); for a bug fix it must fail on the base code (AP-TEST-006). For a user-visible criterion add an artefact from the real surface: a Playwright trace or screenshot, a cast, `kubectl` output with events.
3. **plan**: one entry per step of the agreed plan, as `done`, `changed` or `dropped`. `done` needs evidence (commit, test or command); `changed` and `dropped` need a reason. Implement the plan as designed: a simpler stand-in that passes the same tests is a `changed` item the owner must accept, not `done`.
4. **removed**: every exported symbol, CRD field, CLI flag or chart value that disappears, with its replacement or `replacement: null` and the reason (AP-API-001).
5. **needsApproval**: the findings only the owner can clear (gate files, changed or removed tests, golden files, removed API), each with the finding ID from `agent-proof gate` and why the change is needed. Listed findings do not block the Stop hook; unlisted ones do.
6. **commands**: every command you ran to verify the work, verbatim, with its exit code and test totals as numbers. Copy them from the real output. "All tests pass" is not a total, and a command you did not run does not go here.
7. **ci**: the run for the head commit, added only after that run has finished.

## Before you stop

1. Run `agent-proof gate` and fix what it reports, or list owner-only findings under `needsApproval`.
2. Re-read every claim against the command output in this session. Remove any claim you cannot point to.
3. Run `agent-proof report push`.

If the Stop hook blocks you three times for the same findings, it lets you stop and sets the status to `UNRESOLVED`. Explain in the report what you tried and what you need from the owner.

## Example

```yaml
version: 1
status: DONE
task: {id: KP-142, title: Report a missing Secret in the Ready condition, brief: docs/briefs/KP-142.md}
commit: 9be04d7
criteria:
  - id: R1
    text: WHEN the referenced Secret is absent THE operator SHALL set Ready=False, reason=SecretNotFound and requeue after 30 s.
    tests: [TestReconcile/secret_missing]
    evidence: []
plan:
  - {item: Add SecretNotFound reason to the condition helpers, status: done, evidence: TestConditions/secret_not_found}
  - {item: Requeue after 30 s instead of the default backoff, status: done, evidence: TestReconcile/secret_missing}
removed: []
needsApproval: []
unimplemented: []
disputes: []
questions: []
commands:
  - {command: go test -race ./internal/controller/... -json, exitCode: 0, tests: {passed: 48, failed: 0, skipped: 0}}
  - {command: make lint, exitCode: 0}
```

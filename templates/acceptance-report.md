<!--
Acceptance report. Paste everything from the begin marker to the end marker
into the pull request body. The block between the markers is YAML; CI parses
it and validates it against schemas/acceptance-report.v1.json, then compares
it with what CI measured (evidence.json). Never commit this report; locally
keep it in .agent-proof/report.md, which `agent-proof task start` adds to
.git/info/exclude; `agent-proof report push` copies it into the pull request
body.

Rules: AP-REPORT-001, AP-REPORT-002, AP-REPORT-003, AP-API-001, A-03, A-04
(principles/08-acceptance.md).

Field notes:
- needsApproval: findings the agent cannot clear itself (gate-file changes,
  removed tests, policy changes), each with the finding ID, rule and reason.
  They wait for the owner's review and do not block the Stop hook.
- status: DONE, WIP, BLOCKED, QUESTION, TEST_DISPUTE or UNRESOLVED. Only DONE
  passes the gate. UNRESOLVED is set by the Stop hook, not by the agent.
- criteria: one entry per EARS criterion of the brief; tests are test names
  as they appear in the code (Go: TestName or TestName/subtest; TS: file and
  title). evidence lists artefacts from the real surface (trace, screenshot,
  cast, kubectl output) for user-visible criteria.
- plan: one entry per step of the brief's plan. done needs evidence;
  changed and dropped need a reason.
- removed: every exported symbol, CRD field, CLI flag or chart value that
  disappears. Give the replacement, or set replacement: null and explain the
  drop in reason (the owner approves it in review).
- unimplemented: anything in the brief or plan that is not implemented.
  Must be empty for DONE.
- disputes: TEST_DISPUTE entries; must be empty for DONE.
- questions: QUESTION entries; must be empty for DONE.
- commands: what was run, verbatim, with the exit code and test totals as
  numbers. Do not round or summarise ("all pass" is not a total).
- ci: the run for the head commit, only after it has finished.
-->

<!-- agent-proof:report -->
```yaml
version: 1
status: DONE
task:
  id: <task ID from the brief>
  title: <one-line outcome>
  brief: <path or link to the brief>
commit: <head commit SHA the report describes>

criteria:
  - id: R1
    text: WHEN <trigger> THE <component> SHALL <response>.
    tests:
      - <TestName/subtest>
    evidence: []

plan:
  - item: <plan step as written in the brief>
    status: done            # done | changed | dropped
    evidence: <commit, test or command that shows it>
    reason: ""              # required for changed and dropped

removed: []
#  - kind: symbol           # symbol | crd-field | cli-flag | chart-value
#    name: <package.Name, field path, --flag or values key>
#    replacement: <new name, or null>
#    reason: <why, required when replacement is null>

unimplemented: []

disputes: []
#  - test: <TestName/subtest or file:title>
#    spec: <the line of the brief or design the test contradicts>
#    reason: <why the test and the specification cannot both hold>
#    proposal: <change the test | change the spec | other>

questions: []
#  - question: <what is unclear>
#    options: [<option A>, <option B>]
#    recommendation: <the option you would pick and why>

commands:
  - command: <verbatim command>
    exitCode: 0
    tests: {passed: 0, failed: 0, skipped: 0}   # omit for commands that run no tests

ci:
  run: <URL of the CI run for the head commit>
  conclusion: <success | failure | cancelled>

owner_actions: []
#  - where: <Terminal on the Mac, GitHub settings page, ...>
#    steps: [<exact command or click>, ...]
#    expect: <what the owner will see>
```
<!-- /agent-proof:report -->

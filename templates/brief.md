<!--
Brief for one agent task. The owner (or the agent that delegates) fills it in
before work starts; the implementing agent does not edit it, except to tick
"Done when" items. Keep it under two pages. Sections marked (optional) may be
deleted. Rules: principles/08-acceptance.md (A-01 to A-04).
-->

# Brief <task ID>: <one-line outcome, imperative>

Phase: test | implement | review
Repository and branch: <owner/repo>, `<branch>` (base `<base branch>`)
Design or issue: <link to docs/design/NNNN-*.md, ADR or issue>
Estimate: <hours; a task over one day is split before dispatch>

## Why

<One to three sentences: the problem a user has today, who benefits, and why now. Link the discussion.>

## Scope

In:
- <files, packages, charts or pages the agent may change>

Out:
- <what must not change: existing tests (unless the phase is "test"), migrations, CI and gate files, other modules, public API beyond the listed criteria>

Non-goals: <plausible things this task deliberately does not do>

## Acceptance criteria (EARS)

Each criterion has an ID and maps to at least one test in the acceptance report. Use one pattern per criterion:

- Event: `WHEN <trigger> THE <component> SHALL <response>.`
- Unwanted behaviour: `IF <condition> THEN THE <component> SHALL <response>.`
- State: `WHILE <state> THE <component> SHALL <response>.`
- Always: `THE <component> SHALL <response>.`

R1. WHEN <trigger> THE <component> SHALL <response>.
R2. IF <unwanted condition> THEN THE <component> SHALL <response>.

Example: R1. WHEN the Secret referenced by `spec.credentialsRef` is absent THE operator SHALL set condition `Ready=False` with reason `SecretNotFound` and requeue after 30 s.

Open points: <none, or `[NEEDS CLARIFICATION: question; options; recommendation]`. The agent stops at a marker instead of guessing.>

## Context the code cannot tell you

- Commands: build `<make build>`; all tests `<make test>`; one test `<go test ./internal/x -run TestY -count=1>`; lint `<make lint>`; e2e `<make e2e>`.
- Environment: heavy work (clusters, containers, VMs, browsers, benchmarks) runs in CI or in the task's pod on the workshop cluster, never on the laptop: `<kubectl --context admin@workshop -n tenant-<name> exec -i dev -- bash -lc '<cmd>'>`. Shared `GOCACHE`, `GOFLAGS=-p=2`, Playwright `--workers=1`.
- Cluster access: explicit `--context`, writes only to the tenant created for this task.
- Invariants: <facts a reader of the code would miss, for example "HelmRelease names are part of the public API">.
- Prior decisions: <ADRs or discussion points the plan depends on>.

## Plan (agreed)

Every step names the check that shows it is done. The plan is the contract: implement each mechanism it describes, not a simpler stand-in. If a step turns out to be wrong, set status `QUESTION` and stop.

1. <step>. Check: `<command>` <expected result>
2. <step>. Check: `<command>` <expected result>

## Phase rules

- Test phase: write failing tests for R1..Rn from this brief, without reading the implementation; commit them as `test(<scope>): ...`; show that they fail.
- Implement phase: existing tests are read-only. Add new tests freely. If a test contradicts this brief, set status `TEST_DISPUTE` (test ID, the line of this brief it contradicts, reason, proposed resolution) and stop.
- Unclear requirement: set status `QUESTION` with options and a recommendation, and stop.
- Status is the first field of the acceptance report in `.agent-proof/report.md`: `DONE`, `WIP`, `BLOCKED`, `QUESTION` or `TEST_DISPUTE`.

## Done when

- [ ] `<verify command>` exits 0 on the head commit.
- [ ] Every criterion R1..Rn has a named test that fails on the base commit and passes on the head commit.
- [ ] User-visible criteria have evidence from the real surface: <trace, screenshot at 390 and 1280 px, cast or `kubectl` output>.
- [ ] No existing test removed, skipped or weakened; no gate file changed (or the change is explained for owner approval).
- [ ] Every removed exported symbol, CRD field, CLI flag or chart value is mapped to its replacement.
- [ ] Plan reconciliation is complete and the unimplemented list is empty.
- [ ] The pull request changes at most <400> non-generated lines; commits are signed off with the `Assisted-by: LLM` trailer.
- [ ] CI for the head commit has finished, and its result is in the report.

## Report format

Open a pull request and put the acceptance report (`templates/acceptance-report.md`) in its body between the report markers. Every claim cites the command that was run, its exit code and test totals (passed, failed, skipped). Steps the owner must take are given as numbered steps with exact commands, where to run them and what he will see; steps a tool could do are done by the agent.

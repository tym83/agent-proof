# Persona walkthroughs

A persona walkthrough lets an AI agent use a website as one particular person would, towards one goal, and records where that person would get lost. It finds problems that deterministic checks cannot see: a term nobody explained, a page that does not say where to start, a control a screen reader cannot name. The agent is a source of hypotheses, not a user. Agents follow clean paths and report success too readily, so every report is checked by code, and a finding counts only after it reproduces (principles U-14 to U-16 in [principle 3](../../principles/03-ux.md)).

## Parts

- **Persona briefs** in [personas/](../../personas/), one YAML file per person, valid against [schemas/persona.v1.json](../../schemas/persona.v1.json). A brief describes behaviour rather than demographics. It gives the job story, the tools the person knows, skills from 1 to 5, the device and viewport, how the person reads and its accessibility constraints. It also sets an attention budget in steps and an irritation threshold, the number of confusing moments after which the person leaves.
- **The persona agent**, [plugin/agents/persona.md](../../plugin/agents/persona.md). It receives one brief and one goal and drives the browser only through the Playwright MCP tools. It takes a screenshot at every step, marks each confusing step with a reason, stops when the threshold or the budget is reached, and returns a report. It never fixes anything and never submits forms.
- **The report**, valid against [schemas/persona-report.v1.json](../../schemas/persona-report.v1.json). It names the persona and its limits, the run ID, the site version, the goal and the success check with its result. It then lists the steps, the irritation count, the verdict, the findings with evidence and what was not checked.
- **`run.sh`**, which runs the walkthroughs headless and collects the reports.
- **`agent-proof persona check`**, which decides what the reports prove.

## Running walkthroughs

`run.sh` needs `claude` (logged in), `npx`, `jq` and the `agent-proof` CLI:

```bash
runners/persona/run.sh \
  --persona personas/novice-student.yaml --persona personas/cto-on-phone.yaml \
  --url https://damn.academy/ \
  --goal "I want to try the first lesson of the DevOps profession tonight" \
  --success-kind url --success "#/block/" \
  --runs 3 --out persona-runs
```

Each run gets its own directory, `persona-runs/<persona>/<goal>/run-<n>/`, with the screenshots, `mcp.json`, the raw answer of `claude` and `report.json`. The browser starts with an in-memory profile (`--isolated`), so no login of the person running the script reaches the site. It opens at the viewport of the persona. A persona with `screen-reader` gets no images back from the browser (`--image-responses omit`) and must decide from the accessibility tree alone, and a persona with a zoom gets it applied to every page. `claude -p` runs with the persona agent as its only agent and the Playwright browser tools as its only tools. Built-in tools, settings files and other MCP servers are switched off. Script execution in the page is not among the allowed tools.

`run.sh` reads `id`, `device.viewport`, `device.zoom`, `irritationThreshold`, `attentionBudget.steps` and the `accessibility` list from the brief with plain text matching, so keep `accessibility` on one line as in the examples. A misread value cannot slip through, because the final check compares every report's limits with the brief.

At the end `run.sh` runs `agent-proof persona check` on the output directory and exits with its code: 0 when every report is valid and nothing is confirmed, 1 when a report is rejected or a finding is confirmed. It exits 2 on a usage error and 3 when a run produced no report.

For exploratory sessions on a site behind a login, use Claude in Chrome in a dedicated Chrome profile with a test account, never a personal one, and save the report in the same format so the same check applies.

## Checking reports

```bash
agent-proof persona check --personas personas --web-result agent-proof-web/web-result.json persona-runs
```

The command reads every `report.json` under the directory and rejects a report (U-15) when:

- it does not match the schema, for example a confused step without a reason;
- a screenshot it names does not exist in its directory;
- its irritation count differs from the number of confused steps;
- its verdict differs from the verdict the steps give, or it goes on after the step where the persona had to stop;
- with `--personas`, its threshold or budget differs from the brief.

The verdict is computed this way: the persona gives up at the step where its confused steps reach the irritation threshold, or at the last step of its attention budget. A run succeeded when the success check passed at or before that step. A run that ended earlier without success is `blocked`.

Findings of the valid reports are grouped per persona by page (path and hash route), category and element (`link 'Courses'`, normalised for case and quotes). A group is confirmed when at least three runs of the persona show it, or when its evidence names a test that failed in the site check given with `--web-result` (U-16). With `--emit-tests <dir>` the command writes one Playwright test per confirmed finding. The test is marked `test.fixme`, which is the one placeholder agent-proof allows: the check knows what the persona met and expected, but not how the fixed page looks in code. A person writes the assertion and removes `.fixme` in the pull request that fixes the finding. Until then Playwright reports the test as skipped, never as passed.

`-o json` prints the result as JSON. The command exits 0 when nothing is confirmed and every report is valid, 1 for findings or rejected reports, 2 for a usage error and 3 when the directory or the site check result cannot be read.

## Testing the runner

`test/run-test.sh` runs `run.sh` with the stub in `test/stub/claude`, which writes screenshots and answers with a report built from the prompt. It checks the browser arguments, the agent and tool arguments, the collected reports, the confirmation of a finding seen in three runs, and the exit codes for a missing report and for usage errors. It does not run a real model.

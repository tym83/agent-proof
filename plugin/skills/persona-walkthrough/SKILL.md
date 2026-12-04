---
name: persona-walkthrough
description: Run persona walkthroughs of a website (principles U-14 to U-16) - one persona agent per persona and goal in an isolated browser, three runs each, reports checked by agent-proof persona check, confirmed findings turned into Playwright tests. Use when asked for persona tests, a usability walkthrough, synthetic users, or a persona pass on a UI change.
---

# Persona walkthrough

A persona walkthrough shows where real people would stall on a site. The persona agent is a hypothesis generator, not a user: agents follow clean paths and report success too readily, so every report is checked by code and a finding counts only after it reproduces. The results never replace tests with real users.

## Protocol

1. **Pick the personas.** Use the briefs in `personas/` (schema `schemas/persona.v1.json`) or write new ones with the same fields: job story, prior tools, skills 1 to 5, device and viewport, reading style, accessibility constraints, attention budget, irritation threshold, language. Four to eight personas per product, at least one with an accessibility constraint and one non-native English reader. The file is named `<id>.yaml`.
2. **Write the goal in the persona's words**, with no hints about the interface, and a success check a script can verify: a URL the browser reaches, a text that becomes visible, or an element with a role and a name. Bad: "Click Courses, then the first card". Good: "Find a course that teaches Kubernetes from scratch and open its first lesson". Success check: the URL contains `#/block/`.
3. **Run three walkthroughs per persona and goal** with `runners/persona/run.sh`. Each run gets a fresh browser profile with no stored logins (`--isolated`), the persona's viewport, and the persona agent (`agent-proof:persona`) as the only agent. For an exploratory session on a site behind a login, use Claude in Chrome in a dedicated Chrome profile with a test account, never the owner's personal sessions, and keep the same report format.
4. **Check the reports**, never by reading them alone:

   ```
   agent-proof persona check --personas personas --web-result agent-proof-web/web-result.json <out-dir>
   ```

   It rejects a report whose verdict or irritation count disagrees with its steps, whose screenshots are missing, or whose limits differ from the brief (U-15). It groups findings by persona, page, category and element, and confirms a group after three runs or when its evidence names a failed test of the site check (U-16).
5. **Turn each confirmed finding into a test:** add `--emit-tests tests/personas` to the command above. Each file is a Playwright test marked `test.fixme`, which is the only placeholder agent-proof accepts. Write the assertion of the expected behaviour in the pull request that fixes the finding, and remove `.fixme` there.
6. **Report** the number of runs per persona, the verdicts, the rejected reports with their reasons, the confirmed findings with severity and the paths of the emitted tests. Do not report unconfirmed findings as defects, and never report a synthetic satisfaction score.

## Rules for the agent that runs this skill

- Never fix the site during a walkthrough, and never give the persona agent hints beyond the brief and the goal.
- Never let a walkthrough submit forms, log in, create accounts or pay on a live site.
- A rejected report is a defect of the run, not of the site; rerun it rather than editing the report by hand.
- Each quarter, compare the confirmed findings with five real users per persona group, and revise the briefs when the personas miss what people hit.

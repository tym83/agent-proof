# Pilot: site check and persona walkthroughs on damn.academy

damn.academy is a public Vite site with a DevOps course. It was the first real target for the browser part of agent-proof, chosen because it has a hash router, a theme switch, two languages and pages long enough to lose a newcomer. All checks were read-only: no form was submitted and no account was created.

## Site check

The kit opened 13 routes, taken from the top navigation and the sitemap, in light and dark theme (the site keeps the theme in `localStorage` under `dt.theme`). It ran 91 tests, and 79 of them passed. Every route passed the phone layout check at 390, 360 and 1280 px, the console and failed-request check, and the placeholder check.

All 12 failures came from axe (U-08):

- `/#/about`: a code sample (`.lang-yaml`) scrolls but cannot get keyboard focus (`scrollable-region-focusable`), in both themes.
- `/#/profession/devops`: 48 `dt` and `dd` elements sit inside `div.level` rather than directly in `dl` (`dlitem`), in both themes.
- `/learn/devops-basics/`, `/learn/kubernetes-basics/` and their `/en/` versions: the language switch link has no accessible name (`link-name`) in both themes, and in the dark theme seven navigation and footer links fail `color-contrast`.

## Persona walkthroughs

The novice student persona (`personas/novice-student.yaml`) ran three times with the goal "I want to try the first lesson of the DevOps profession tonight" and the success check "the URL reaches `#/block/`". Each run used `claude -p` with the persona agent and an isolated headless browser through Playwright MCP.

All three reports passed `agent-proof persona check`, and all three reached the goal within three steps. One finding reproduced in all three runs and was confirmed under U-16:

> [major] "Start the profession" leads to a syllabus, not to a first lesson (`/#/profession/devops`).

Five other findings appeared in one or two runs and stay unconfirmed. Among them are the unexplained "API key" and "virtual machines in the cloud" on the profession page, a level choice repeated in every block, and the interface opening in English for a Russian-speaking visitor. Two of these describe the same problem under different categories (`content` and `wording`), so they were counted as separate groups. Grouping by category is too strict for such cases, and the next version groups by page and target first.

`agent-proof persona check --emit-tests` turned the confirmed finding into a Playwright test skeleton. The skeleton is marked `test.fixme` until the fix lands, and it records the persona's steps and the expected behaviour: a clear "Start the first lesson" button near the top of the profession page.

## What the pilot changed in agent-proof

The first real walkthrough produced a report that the check rejected, because the screenshots were missing. Playwright MCP saves a screenshot with a bare file name relative to its working directory, not to `--output-dir`, so the files landed in the directory `run.sh` was started from. `run.sh` now starts `claude`, and with it the MCP server, from each run directory. The rejection itself showed that the check works: a report whose evidence is missing does not count.

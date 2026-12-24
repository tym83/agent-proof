# agent-proof

agent-proof makes an AI coding agent prove that its work is done before anyone has to take its word for it. CI judges each pull request against a policy read from the base branch and compares the agent's acceptance report with what CI measured itself. It also blocks the shortcuts agents are known to take: deleting or weakening tests, adding skips, leaving stubs behind, editing the CI that judges them, or dropping a mechanism without naming its replacement. Only the owner can clear a finding, by reviewing the pull request.

The framework grew out of two months of daily work with Claude Code and Codex on Go operators, Helm charts, CLIs and websites. Rules written only as prose were broken again and again, while rules backed by a hook or a CI check held. So every rule here is registered with the check that enforces it.

## What is in the repository

- `cmd/agent-proof`: the CLI that evaluates the rules, writes `evidence.json`, annotations and the job summary, and works as a fast local gate for the Stop hook.
- `.github/workflows/`: reusable workflows. `acceptance.yml` gives the verdict, and `go.yml` lints and tests Go and runs the base revision of new tests. `vitest.yml` does the same for Vitest tests and `pytest.yml` for pytest and `unittest` tests. `security.yml` runs zizmor, gitleaks, govulncheck and osv-scanner, `prose.yml` runs Vale on English documents, and `ts-site.yml` runs the site check in the Playwright container.
- `plugin/`: a Claude Code plugin. It adds a PreToolUse guard against edits to gate files and bypass commands, a Stop hook that checks a `DONE` claim before the agent stops, skills for the acceptance report, design docs and role review, and eight reviewer agents.
- `runners/web/`: the site check, a Playwright kit that checks every route of a website for accessibility, phone layout, console errors, unfinished content and visual design: layout defects fail the check, design conventions are reported as signals.
- `runners/art-director/`: the advisory art-director judgement, which compares screenshots of a page with recognised products of its kind, axis by axis, in both orders and several runs.
- `runners/persona/` and `personas/`: persona walkthroughs, in which an agent uses a site as one person would, and six example persona briefs.
- `principles/`: nine principles (design, code, user experience, tests, live-cluster scenarios, security, load and benchmarks, acceptance, visual design) with 148 rules, in English and Russian.
- `rules.yaml`: the registry that links every rule to its check, its status and the incident that motivated it.
- `templates/` and `schemas/`: the brief, the acceptance report, the design doc, the ADR and the threat model, plus JSON Schemas for the report, the evidence, the findings and the policy.
- `configs/` and `styles/`: linter configs for Go, TypeScript, Python, shell, YAML, Helm and GitHub Actions, and the AgentProof Vale style for English prose.
- `research/` and `style/english.md`: the research the principles cite, a catalogue of the practices and tools it reviewed, and a textbook on writing English that reads as if a person wrote it.
- `docs/design/0001-agent-proof.md`: the design, with the reviews by seven roles and the resolution log.

## How it works

The agent works under a GitHub App identity that cannot approve pull requests. When it opens a pull request, the body carries an acceptance report. The report gives the status, the plan items with evidence and a test for every criterion. It also maps removed mechanisms to their replacements and lists the commands the agent ran with their exit codes and test totals.

CI then reads `.agent-proof.yaml` from the base commit, so a pull request cannot loosen the policy that judges it. It runs the repository's tests itself through `go test -json` and checks the diff for the known shortcuts. The new tests run against the base code and must fail there. Finally CI compares the report with its own measurements. Each finding has a stable ID, and only a review from an account listed in `approvers` whose body says `agent-proof approve <id>` clears it. A new push invalidates earlier approvals.

The plugin gives the same feedback earlier, on the agent's own machine, so that most problems are fixed before CI ever sees them. It is a convenience rather than the enforcement: a session that gets past the hooks still meets CI and a GitHub App without the right to approve.

## Getting started

Install the CLI from a release and check its provenance:

```bash
gh release download v0.5.0 --repo tym83/agent-proof --pattern 'agent-proof_0.5.0_darwin_arm64'
gh attestation verify agent-proof_0.5.0_darwin_arm64 --repo tym83/agent-proof
```

In the repository you want to protect, run `agent-proof init`. It writes `.agent-proof.yaml`, a caller workflow and CODEOWNERS lines for the gate files, and prints the repository ruleset to apply. That ruleset makes `agent-proof / verdict` a required check, requires code-owner review for gate files and dismisses stale approvals. Until the ruleset exists, every verdict reports `AP-REPO-001`.

For a repository where the agents' work should be measured but not held up, run `agent-proof init --advisory`. It writes `enforcement: advisory` into the policy and prints no ruleset. The verdict then evaluates every rule and shows the findings as warning annotations and in the job summary, which opens with "advisory mode: findings do not block". It exits 0 when it finds findings, so a pull request can merge on otherwise green CI, and it does not evaluate `AP-REPO-001`. The plugin works the same in both modes: the local gate and the Stop hook still stop a false DONE. Like every policy field, the mode is read from the base commit, and a pull request that changes it gets an `AP-GATE-002` finding.

Then add the plugin to Claude Code:

```bash
claude plugin marketplace add tym83/agent-proof
claude plugin install agent-proof@agent-proof
```

At the start of each task, run `agent-proof task start <brief.md>`; it resets the local report. Before opening the pull request, run `agent-proof report push` to put the report into its body. To see why a rule fired and how to fix it, run `agent-proof explain <rule-id>`.

## Existing code, the backlog and switching to strict

A repository that adopts agent-proof usually already has lint findings and known vulnerabilities in code that nobody is changing. If CI judged every pull request by the whole repository, each one would fail for reasons its author did not cause. The reusable workflows therefore apply a ratchet: they run golangci-lint, govulncheck, osv-scanner, zizmor, Vale and gitleaks over the whole tree, but only the findings that the pull request introduces count. A lint finding is new when it sits on a line the pull request adds, and a vulnerability is new when the base commit does not have it. New findings fail the job in strict mode and become warnings in advisory mode; the rest is counted in the job summary as existing debt. The `scope: all` input makes every finding count, for repositories that keep no debt.

The pull request that adopts agent-proof has no policy in its base commit. Its verdict and the workflows are judged in the mode of the policy that the pull request adds, so an advisory adoption does not fail on the strict default, and the verdict says so in a note.

The debt does not disappear by itself, so `agent-proof init` also writes a caller of `backlog.yml`. That workflow runs the same tools over the default branch every week and on every push to it. It keeps one issue, "agent-proof backlog", where the findings are grouped by tool and rule with their counts, the change since the previous run and the trend. The issue is a work queue for agents. When it has shrunk to `graduation.maxBacklog` findings (0 by default), `agent-proof graduate` switches the policy from `enforcement: advisory` to `enforcement: strict` and prints the branch ruleset to apply after the change is merged; `agent-proof graduate --check` only reports how far the repository is from that point.

Before pushing, `agent-proof check --local` runs the same tools, the tests and the gate on the working tree and reports what the change introduces. [docs/local-check.md](docs/local-check.md) describes it and a pod manifest for running it in a cluster.

## Site checks and persona walkthroughs

The site check ([runners/web](runners/web/README.md)) opens every route listed in `agent-proof-web.yaml` in Chromium. For each route it runs axe with the WCAG 2.2 AA tags in light and dark theme. It also fails on sideways scrolling at 390, 360 and 1280 px, on console errors and failed requests, and on placeholder images and text. Screenshots at every width go into the report. It works for Vite, TypeScript and Hugo sites and for preview deployments. In CI the reusable `ts-site.yml` workflow runs it in the Playwright container and uploads an HTML report, JUnit XML and `web-result.json`.

Persona walkthroughs ([runners/persona](runners/persona/README.md)) find what such checks miss: a page that does not say where to start, a term a newcomer does not know, a control a screen reader cannot name. An agent receives one persona brief and one goal and drives an isolated browser through Playwright MCP, taking a screenshot at each step. It counts the confusing moments against the persona's irritation threshold and returns a report. `agent-proof persona check` then recomputes each verdict from the steps and rejects reports that disagree with them. A finding counts only when three runs of the same persona show it, or when a failed test of the site check backs it. Each confirmed finding becomes a Playwright test.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | no findings |
| 1 | findings (the verdict under `enforcement: advisory` exits 0 instead) |
| 2 | usage error |
| 3 | infrastructure error (git, network, GitHub API) |

## Status

Version 0.4 covers Go repositories, GitHub Actions, English prose and websites. For websites it runs the site check, the visual design checks with the art director, and persona walkthroughs in a real browser. Evals in real Claude Code sessions show the plugin stopping an agent that skips a test and claims DONE. The scenario runner for live clusters, dependency checks and checks for Helm charts are planned for later versions. Since 0.3 the verdict can run in advisory mode. Version 0.4 judges pull requests only by the findings they introduce, keeps the backlog issue for the rest, switches a repository to strict mode with `agent-proof graduate` and checks a change locally with `agent-proof check --local`. Version 0.5 reads Vitest json reports as well as `go test -json`, so a bug fix in a TypeScript project must also bring a test that fails on the base code and passes with the fix. Version 0.6 does the same for Python. The verdict reads the JUnit XML report of pytest and the list of `pytest --collect-only`, and `pytest.yml` produces both. A bug fix in a project with pytest or `unittest` tests is judged by the same rule.

## License

Apache License 2.0, see [LICENSE](LICENSE).

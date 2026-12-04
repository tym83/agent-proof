# agent-proof

agent-proof makes an AI coding agent prove that its work is done before anyone has to take its word for it. CI judges each pull request against a policy read from the base branch and compares the agent's acceptance report with what CI measured itself. It also blocks the shortcuts agents are known to take: deleting or weakening tests, adding skips, leaving stubs behind, editing the CI that judges them, or dropping a mechanism without naming its replacement. Only the owner can clear a finding, by reviewing the pull request.

The framework grew out of two months of daily work with Claude Code and Codex on Go operators, Helm charts, CLIs and websites. Rules written only as prose were broken again and again, while rules backed by a hook or a CI check held. So every rule here is registered with the check that enforces it.

## What is in the repository

- `cmd/agent-proof`: the CLI that evaluates the rules, writes `evidence.json`, annotations and the job summary, and works as a fast local gate for the Stop hook.
- `.github/workflows/`: reusable workflows. `acceptance.yml` gives the verdict, `go.yml` lints and tests Go and runs the base revision of new tests, `security.yml` runs zizmor, gitleaks, govulncheck and osv-scanner, and `prose.yml` runs Vale on English documents.
- `plugin/`: a Claude Code plugin. It adds a PreToolUse guard against edits to gate files and bypass commands, a Stop hook that checks a `DONE` claim before the agent stops, skills for the acceptance report, design docs and role review, and eight reviewer agents.
- `principles/`: eight principles (design, code, user experience, tests, live-cluster scenarios, security, load and benchmarks, acceptance) with 124 rules, in English and Russian.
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
gh release download v0.1.1 --repo tym83/agent-proof --pattern 'agent-proof_0.1.1_darwin_arm64'
gh attestation verify agent-proof_0.1.1_darwin_arm64 --repo tym83/agent-proof
```

In the repository you want to protect, run `agent-proof init`. It writes `.agent-proof.yaml`, a caller workflow and CODEOWNERS lines for the gate files, and prints the repository ruleset to apply. That ruleset makes `agent-proof / verdict` a required check, requires code-owner review for gate files and dismisses stale approvals. Until the ruleset exists, every verdict reports `AP-REPO-001`.

Then add the plugin to Claude Code:

```bash
claude plugin marketplace add tym83/agent-proof
claude plugin install agent-proof@agent-proof
```

At the start of each task, run `agent-proof task start <brief.md>`; it resets the local report. Before opening the pull request, run `agent-proof report push` to put the report into its body. To see why a rule fired and how to fix it, run `agent-proof explain <rule-id>`.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | no findings |
| 1 | findings |
| 2 | usage error |
| 3 | infrastructure error (git, network, GitHub API) |

## Status

Version 0.1 covers Go repositories, GitHub Actions and English prose, with warnings only for TypeScript tests. The scenario runner for live clusters, dependency checks and checks for TypeScript sites and Helm charts are planned for 0.2. Persona walkthroughs in a real browser and evals of the rules are planned for 0.3.

## License

Apache License 2.0, see [LICENSE](LICENSE).

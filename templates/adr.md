---
status: proposed          # proposed | accepted | rejected | deprecated | superseded by ADR-NNNN
date: YYYY-MM-DD
decision-makers: [<name>]
consulted: [<name or role>]
informed: [<name or role>]
---

<!--
MADR 4 with two additions required by agent-proof (principles/01-design.md, D-08):
- a one-sentence Y-statement at the top of "Decision outcome";
- a mandatory "Confirmation" section that names the check enforcing the decision.
One decision per file, named docs/adr/NNNN-<short-title>.md. After acceptance
the body is not edited; a new ADR supersedes this one, and only the status
field here changes.
-->

# <Short title of the problem and the chosen solution>

## Context and problem statement

<Two or three sentences: the situation and the question that needs a decision. Link the design doc or issue it comes from.>

## Decision drivers

- <driver, for example "the gate must not trust anything the agent can edit">
- <driver>

## Considered options

1. <option>
2. <option>
3. <option>

## Decision outcome

In the context of <use case or situation>, facing <concern>, we decided for <option> and against <other options> to achieve <quality or goal>, accepting <downside>.

Chosen option: "<option>", because <reasons tied to the decision drivers>.

### Consequences

- Good, because <positive consequence>.
- Bad, because <negative consequence and what we do about it>.

### Confirmation

<Required. Name the check that keeps this decision true and where it runs: a CI job, a linter rule with its config file, a test, an architecture rule, or a rule ID from rules.yaml. If no automated check is possible, name the reviewer role and the checklist item, and say why automation is not possible.>

Example: "go-arch-lint forbids `internal/check` from importing `os/exec` (`.go-arch-lint.yml`, component `check`); job `arch` in `.github/workflows/ci.yml` runs it on every pull request."

## Pros and cons of the options

### <Option 1>

- Good, because <argument>.
- Bad, because <argument>.

### <Option 2>

- Good, because <argument>.
- Bad, because <argument>.

## More information

<Links to the design doc, related ADRs, discussions, and the condition under which this decision should be revisited.>

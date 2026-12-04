---
title: <imperative and specific, for example "Spread Postgres replicas across failure domains">
status: draft            # draft | in-review | accepted | implemented | superseded | abandoned
tier: 1                  # 1: new module, flag or CRD field; 2: new API group, service, migration, breaking change or security boundary
authors: [<name>]
reviewers: {buyer: <name or agent>, security: <>, maintainer: <>, sre: <>, ux: <>, newcomer: <>, red-team: <>}
review-closes: YYYY-MM-DD
supersedes: <doc or none>
superseded-by: <doc or none>
---

<!--
How to use this template (principles/01-design.md):
- Tier 0 (one PR can undo it) needs no design doc; describe it in the PR.
- Tier 1 keeps the sections marked with *; delete the others.
- Tier 2 keeps every section and goes to a role review before "accepted".
- Write prose inside sections. Define every term before using it.
- Delete these comments and the hints in angle brackets when you fill it in.
-->

# Summary*

<One paragraph for a user or buyer: what changes for them and why now. No mechanism yet. The buyer reviewer must be able to restate the value in two sentences from this paragraph alone.>

# Glossary

<Terms a newcomer would not know, one sentence each. Delete if there are none.>

# Context and problem*

<Background a newcomer can follow: what exists today, what goes wrong, who is affected, with a real incident or number. Why this has to be solved now.>

# Goals and non-goals*

Goals:

1. <outcome that can be checked>

Non-goals:

1. <a goal someone could reasonably expect that this design excludes, and where it is handled instead>

# User stories

<Two to five stories: "As <role>, I <do something> and <observe a result>." Each one later becomes a scenario or e2e test.>

# Proposal*

## User-facing view*

<The CRD, CLI, chart values or UI as the user sees it, with a full example and its output. Show the error the user gets for the most likely mistake.>

## Design details*

<Components and how data flows between them. Include a C4 context and container diagram as code (Mermaid or Structurizr) with labelled arrows. For operators: the reconcile loop, owned objects and owner references, finalizers and what they clean up, behaviour on conflicts and stale cache. Failure handling for each external dependency. New packages under internal/ and the dependency direction between them, with the go-arch-lint or dependency-cruiser rule that will enforce it.>

## API

<Types, conditions (positive polarity, reason, observedGeneration), validation in the schema and CEL, defaults, immutable fields, versioning. A webhook only for what CEL cannot express, with its failurePolicy and why.>

# Alternatives considered*

<At least two real alternatives. For each: what it is, and the trade-off that made us reject it. "Do nothing" may be added as a third.>

1. <Alternative>: rejected because <named trade-off>.
2. <Alternative>: rejected because <named trade-off>.

# Quality attributes

<At most five, each a scenario with a measure and the test that checks it. An attribute without a test is removed.>

| Attribute | Stimulus and environment | Response and measure | Test or fitness function |
|---|---|---|---|
| <availability> | <one of three control-plane nodes powered off under write load> | <writes resume within 30 s> | <scenario `node-failure`> |

# Compatibility and upgrade*

<What happens to old clients, old custom resources, old values files and stored data. Upgrade from the last release, downgrade, mixed versions during a rolling upgrade, deprecated fields and when they are removed. Within an API version changes are additive only.>

# Security

<Trust boundaries crossed or added, RBAC of every new service account (no wildcards), secret handling, new network exposure. For a new boundary, endpoint, CRD, webhook, RBAC rule or external integration, include the threat model from templates/threat-model.md here or link it.>

# Operational readiness

<Answer every question; "TBD" is not an answer.>

1. How is the feature enabled and disabled? Does enabling it change any default?
2. What happens on rollback, and on enabling it again after a rollback? Was upgrade, downgrade and upgrade tested?
3. Which metrics, events or log lines show that it is used and working? What is the SLI, and the SLO if there is one?
4. How does it behave when the API server, etcd or each external dependency is unavailable?
5. What does it cost: API calls, object sizes, CPU and memory, storage?
6. What are the known failure modes, how are they detected, and where is the runbook?

# Test plan*

<Tests per level with the pass criterion for each new behaviour and each user story.>

| Level | Test | Covers | Pass criterion |
|---|---|---|---|
| unit | <TestName> | <rule or story> | <assertion> |
| integration (envtest) | <TestName> | <reconcile, validation, deletion> | <condition and observed state> |
| scenario (cluster) | <scenario ID> | <upgrade from N-1, node loss, restore> | <numeric criterion> |

# Risks

<From a pre-mortem ("it is six months later and this failed; why?", at least five stories) and a list of key assumptions. Each maps to a risk with a mitigation or an explicit acceptance.>

| Risk | Source (pre-mortem story or assumption) | Mitigation or acceptance |
|---|---|---|
| <risk> | <story> | <mitigation> |

# Rollout plan

<Feature gate or flag, phases, who gets it first, the signal that triggers a rollback, and how the rollback is done.>

# Decisions

<Links to the ADRs this design creates (templates/adr.md).>

# Open questions*

<Empty before "accepted", or each item deferred with an owner and a date. Agents stop at `[NEEDS CLARIFICATION: ...]` markers.>

# Review log

<Role findings and their resolution, grouped by root cause: finding IDs, decision, and the section that changed. Reviewer claims about external systems are checked against code or documentation before acceptance. A control pass reviews the revised sections.>

## Review checklist

The moderator answers each item with yes or no and the evidence (section, quote or link).

1. The summary explains the user value without jargon, and the buyer reviewer restated it.
2. Problem and "why now" are clear to a newcomer; every term is defined before use.
3. Non-goals exist and are plausible.
4. At least two alternatives with trade-offs; the chosen option wins on the stated quality goals.
5. At most five quality attributes, each a measurable scenario linked to a planned test.
6. The API follows Kubernetes conventions (spec and status, conditions, observedGeneration, optional fields, enums instead of booleans, additive changes), and a reviewer wrote a sample resource against it.
7. Reconcile is level-based and idempotent; ownership, finalizers, stale cache and conflicts are handled; status does not churn.
8. Compatibility covers upgrade from the last release, downgrade, mixed versions and deprecated fields.
9. Operational readiness questions are answered; metrics, alerts and failure modes are named.
10. Security covers trust boundaries, RBAC scope without wildcards, secret handling and abuse cases; a threat model exists for a new boundary.
11. Charts have a strict values schema, deterministic templates and no changes to immutable fields.
12. New packages are under internal/, the dependency direction is stated, and arch-lint rules are added or updated.
13. No planned pass-through layers or single-implementation interfaces without a reason.
14. The test plan covers unit, envtest and cluster scenarios for every user story and failure mode.
15. A pre-mortem and a key-assumptions check were done, and each item maps to a risk.
16. Decisions that are expensive to reverse have ADRs with a Confirmation section.
17. Open questions are empty or deferred with an owner and a date.
18. Every blocker and major review finding is resolved with a recorded reason.

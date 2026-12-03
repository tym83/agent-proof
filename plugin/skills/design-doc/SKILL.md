---
name: design-doc
description: Write or revise a design document with the agent-proof tiered template and check it against the review checklist before role review. Use when a change adds a module, CLI flag, CRD field, API group, service, migration, breaking change or security boundary, or when asked to write, review or update a design doc.
---

# Design document

A design document lets reviewers find what is wrong before code exists, and it is the contract the implementation is later checked against (the design-conformance reviewer maps each decision to code or a test). Write prose: full sentences, every term defined before use, user value before mechanism.

## Choose the tier

- **Tier 0**: one pull request can undo the change. No design document; describe it in the pull request.
- **Tier 1**: a new module, flag or CRD field. Keep the sections marked with `*` below.
- **Tier 2**: a new API group, service, migration, breaking change or security boundary. Keep every section and run the `role-review` skill before the status becomes `accepted`.

## Sections

Front matter: `title` (imperative and specific), `status` (draft, in-review, accepted, implemented, superseded, abandoned), `tier`, `authors`, `reviewers` per role, `review-closes`.

1. Summary* — what changes for the user and why now, in one paragraph without mechanism.
2. Glossary — terms a newcomer would not know.
3. Context and problem* — what exists, what goes wrong, who is affected, with a real incident or number.
4. Goals and non-goals* — checkable outcomes; non-goals that someone could reasonably expect.
5. User stories — as a role, I do something, so that an outcome.
6. Proposal* — user-facing view (commands, resources, screens) first, then design details and the API.
7. Alternatives considered* — at least two, each rejected with a trade-off.
8. Quality attributes — at most five, each a scenario with a number and a planned test.
9. Compatibility and upgrade* — upgrade from the last release, downgrade, mixed versions, deprecations.
10. Security — trust boundaries, RBAC scope, secrets, abuse cases; a threat model for a new boundary.
11. Operational readiness — enable and disable, rollback, signals, behaviour when dependencies fail, cost, failure modes and runbook.
12. Test plan* — per level (unit, envtest, cluster scenario) with a pass criterion for each behaviour and story.
13. Risks — from a pre-mortem with at least five stories, each with a mitigation or an explicit acceptance.
14. Rollout plan — gate, phases, rollback signal and procedure.
15. Decisions — ADRs for choices that are expensive to reverse, each with a Confirmation section naming the enforcing check.
16. Open questions* — empty before `accepted`, or deferred with an owner and a date. Agents stop at `[NEEDS CLARIFICATION: ...]` markers.
17. Review log — findings grouped by root cause with the decision and the section that changed.

The full template with hints is `templates/design-doc.md` in the agent-proof repository.

## Review checklist

Answer each item with yes or no and the evidence (section, quote or link) before asking for review:

1. A buyer can restate the user value from the summary alone.
2. A newcomer can follow the problem and "why now"; every term is defined before use.
3. Non-goals exist and are plausible.
4. At least two alternatives with trade-offs; the chosen one wins on the stated quality goals.
5. Every quality attribute is measurable and linked to a planned test.
6. The API follows Kubernetes conventions (spec and status, conditions, observedGeneration, optional fields, enums over booleans, additive changes).
7. Reconcile is level-based and idempotent; ownership, finalizers, stale cache and conflicts are handled.
8. Compatibility covers upgrade, downgrade, mixed versions and deprecated fields.
9. Operational readiness is answered with metrics, alerts and failure modes.
10. Security covers boundaries, RBAC without wildcards, secrets and abuse cases.
11. The test plan covers every user story and failure mode at the right level.
12. Risks come from a pre-mortem and each has a mitigation or acceptance.
13. Expensive decisions have ADRs; open questions are empty or deferred with an owner and a date.
14. Every blocker and major review finding is resolved with a recorded reason.

## After review

Group findings by root cause in the review log, verify each reviewer claim about external systems against code or documentation before accepting it, revise the sections, and run a control pass with the roles that raised blockers on the changed sections only.

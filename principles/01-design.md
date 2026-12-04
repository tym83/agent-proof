# Design and architecture

An agent builds what it understands, and it understands what is written down. When the design lives only in a chat, the agent fills the gaps with the simplest thing that compiles, and the owner finds out at review time that a mechanism was replaced by a stand-in. A written design with checkable claims gives the agent a target and gives the reviewer something to compare the diff against.

Rules marked "review" are checked by a person or a reviewer agent; everything else has a mechanical check.

### D-01 Size the design to how hard the change is to undo

A change that one pull request can revert needs only a good PR description. A new module, flag or CRD field needs a short design doc (tier 1, up to three pages). A new API group, service, data migration, breaking change or new security boundary needs the full template, operational-readiness answers and a role review (tier 2). A decision that is expensive to reverse also gets an ADR.

Bad: fifteen pages for renaming a flag, and no document for a new CRD. Good: the PR states its tier and links the doc for tier 1 and above.

Enforced by: `templates/design-doc.md` (front matter `tier:`); review.

### D-02 Open with what changes for the user

The first section tells a user or buyer, in prose, what they get and why it matters now. Mechanism comes later. If the buyer reviewer cannot restate the value in two sentences from the summary alone, the summary is rewritten.

Enforced by: `templates/design-doc.md`; review (buyer role).

### D-03 Non-goals are things someone could reasonably expect

A non-goal that nobody would want ("the system should not lose data") says nothing. A useful one excludes a plausible goal and says where it is handled: "multi-cluster replication of tenant databases is a separate proposal."

Enforced by: `templates/design-doc.md`; review.

### D-04 Design it twice

Every design names at least two real alternatives, and each is rejected with a named trade-off. "Do nothing" may be listed, but only in addition to the two.

Bad: "Alternatives: none considered." Good: "A mutating webhook instead of a controller: rejected, because every Pod create would then depend on the webhook being available."

Enforced by: `templates/design-doc.md`; review.

### D-05 Quality attributes are scenarios with a number and a test

"Highly available" cannot be tested. "When one of three control-plane nodes is powered off, tenant API writes resume within 30 seconds, measured by the `node-failure` scenario" can. At most five such attributes per design, each linked to the scenario (section 5) or benchmark (section 7) that measures it. An attribute without a test is removed from the document.

Enforced by: `templates/design-doc.md`; review.

### D-06 Compatibility is answered for every public surface

Anything with an API, CLI, chart values or stored data states what happens to old clients, old custom resources, old values files and a downgrade. Within an API version, changes are additive: nothing is removed or renamed, no new required fields, no changed defaults.

Bad: `values.storageClass` silently becomes `values.persistence.storageClass`. Good: both keys are accepted for one minor release, `NOTES.txt` prints a deprecation warning, and the removal is scheduled.

Enforced by: `AP-API-001` (removed exported symbols, CRD fields, CLI flags and chart values must be mapped in the acceptance report); `templates/design-doc.md`; review.

### D-07 Open questions are closed before implementation starts

A design moves to `accepted` only when its open questions are answered, or each is deferred with an owner and a date. Specs mark unknowns with `[NEEDS CLARIFICATION: ...]`, and an agent stops at the marker instead of guessing.

Enforced by: `templates/design-doc.md`, `templates/brief.md`; review.

### D-08 Hard-to-reverse decisions get an ADR that names its check

Each such decision is one MADR 4 record with a Y-statement and a Confirmation section that names the CI job, linter rule or test that enforces it. Accepted ADRs are not edited; a new ADR supersedes the old one.

Bad: Confirmation left empty. Good: "Confirmation: go-arch-lint forbids `internal/check` importing `os/exec`; job `arch` in CI."

Enforced by: `templates/adr.md`; review.

### D-09 Dependency direction is enforced, not described

Go code that is not a public API lives under `internal/`. `cmd/` wires dependencies and nothing else. API types import only apimachinery and the standard library; pure logic does not import controller-runtime or client-go. The layer matrix is a go-arch-lint config, banned imports are depguard rules, and TypeScript projects use dependency-cruiser with `no-circular`. Every invariant in `ARCHITECTURE.md` names the rule that enforces it.

Enforced by: go-arch-lint and depguard (`configs/go`), dependency-cruiser (`configs/typescript`) in CI.

### D-10 Prefer deep modules to layers

A module should hide more than it exposes. Do not add pass-through methods, wrappers that forward one-to-one, or an interface with a single implementation unless it sits at a real boundary such as an external system or a test seam declared by the consumer.

Bad: a `PodRepository` interface whose methods call `client.Client` one-to-one. Good: use `client.Client` directly; it already is the interface, and the fake client already is the seam.

Enforced by: review; `iface` and `interfacebloat` (`configs/go`) as hints.

### D-11 Kubernetes APIs follow the conventions

Status uses `[]metav1.Condition` with positive-polarity types such as `Ready`, a CamelCase `reason` and `observedGeneration`; new APIs do not add a `phase` field. Extensible settings are enums, not booleans. Validation lives in the CRD schema and CEL first; a webhook is used only for what CEL cannot express, and the design justifies its `failurePolicy`.

Enforced by: kube-api-linter (custom golangci-lint build, `configs/go`); review.

### D-12 Reconcile is idempotent and quiet

A second reconcile of an unchanged object makes zero writes. Status changes only when the observed state changes, and templates contain nothing random or time-based.

Bad: `status.lastReconciled = now()` on every loop, which makes Flux report drift forever. Good: an envtest test reconciles twice and counts write requests through a counting client.

Enforced by: envtest test listed in the design's test plan; review.

### D-13 Designs are reviewed by independent roles

Tier 2 designs go to reviewer roles (buyer, security, maintainer, SRE, UX, newcomer, red team), each in a fresh context without the author's conversation. Each finding quotes the document and carries a severity. A resolution log groups blockers by root cause and records each decision; reviewer claims about external systems are checked against code or documentation before they are accepted. A control pass by a subset of roles reviews the revised sections.

Enforced by: the `role-review` skill; review.

### D-14 The implementation is checked against the design

After coding, every design claim (API field, behaviour, invariant, test) maps to a code location or test with a status. A divergence updates the design or adds an ADR in the same pull request.

Enforced by: plan reconciliation in the acceptance report (`AP-REPORT-001`); design-conformance reviewer agent.

## Further reading

- [research/01-design-architecture.md, Synthesis](../../research/01-design-architecture.md#synthesis), including the design-doc template and review checklist.
- [research/00-own-practices.md, P3](../../research/00-own-practices.md#p3-design--n-role-reviewers--resolution--control-pass--implementation-aenix-enterprise-platform) and F3.

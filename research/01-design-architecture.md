# 01 — Design docs, architecture and their verification

Research for section 1 of the test-system framework. State as of 2026-12-03. Versions marked "unverified" could not be confirmed from a primary source during this pass.

Scope: how to write a design before code (design docs, RFCs, enhancement proposals, ADRs), how to describe architecture (C4, arc42, 4+1, ISO/IEC/IEEE 42010), how to evaluate it (ATAM and lighter methods, pre-mortems, multi-role review, LLM reviewers), and how to keep code faithful to it (fitness functions, architecture tests, import-boundary linters, Kubernetes API and operator conventions, Helm chart design).

---

## Catalog

### A. Design document and RFC practices

**Google design docs** ([Malte Ubl, "Design Docs at Google"](https://www.industrialempathy.com/posts/design-docs-at-google/); [Google SWE book, ch. 10 "Documentation"](https://abseil.io/resources/swe-book/html/ch10.html))
An informal, 10–20 page document written before a significant project, reviewed by peers, kept as the record of why the system looks the way it does.
- Sections: Context and scope; Goals and non-goals; The actual design (system-context diagram, APIs, data storage, code only for novel algorithms); Alternatives considered; Cross-cutting concerns (security, privacy, observability).
- Non-goals are things that could reasonably be goals but are explicitly excluded ("ACID compliance" is a non-goal, "the system should not crash" is not a non-goal).
- Alternatives considered is mandatory: each alternative states the trade-off that made the chosen design win.
- The doc is worth writing only when the solution is ambiguous; if the design is "implement it obviously", skip the doc. A "mini design doc" (1–3 pages) covers incremental work.
- Review is lightweight: share with a few senior reviewers, then optionally a broader review meeting. The doc becomes stale after implementation; update it or mark it historical.
- Enforcement: none (cultural). Fit: high; this is the base for our template. **ADOPT** — the clearest proven structure; non-goals and alternatives catch most design errors.

**Uber RFCs / Pragmatic Engineer survey** ([Gergely Orosz, "Software Engineering RFC and Design Doc Examples and Templates"](https://newsletter.pragmaticengineer.com/p/software-engineering-rfc-and-design); [Orosz, "Scaling Engineering Teams via RFCs"](https://blog.pragmaticengineer.com/scaling-engineering-teams-via-writing-things-down-rfcs/))
Uber moved from design docs to RFCs with mandatory approvers by type (service, mobile, data); the survey collects templates from ~40 companies.
- Templates scale with risk: a lightweight template for most changes, a heavy one (with SLAs, capacity, rollout, monitoring, security, data and cost sections) for new services.
- Named approvers per domain must sign off; broad distribution for comments, explicit decision owner.
- Failure mode observed at Uber: RFC volume grew until review became a bottleneck and documents were rubber-stamped; mitigation was tiering.
- Fit: high for tiering idea. **ADAPT** — take tiered templates and named approvers, drop bureaucracy.

**Stripe** — Stripe's internal design-review process is frequently cited (writing culture, API review by a central API review group), but its templates are not public. Primary source for API review: ["Stripe's APIs: designing for the long term" (Stripe blog)](https://stripe.com/blog/payment-api-design) and [API versioning post](https://stripe.com/blog/api-versioning). Key checkable idea: every public API change passes a dedicated API-design review and is shipped behind dated versions with backward-compatible defaults. Template details: unverified. **ADAPT** — use the "API review is a separate gate" idea.

**HashiCorp RFC / PRD** ([HashiCorp, "Writing Practices and Culture"](https://works.hashicorp.com/articles/writing-practices-and-culture); [RFC template](https://works.hashicorp.com/articles/rfc-template))
- Two-part RFC: Background (must be understandable by a newcomer to the area) and Proposal; then Abandoned ideas, Implementation, UX, Security.
- Rule: the Background section must let a reader who knows nothing of the problem understand why it matters.
- Product requirements (PRD) are a separate document owned by product; RFC owned by engineering.
- **ADAPT** — "background readable by a newcomer" and "abandoned ideas" are directly checkable.

**Rust RFCs** ([rust-lang/rfcs README](https://github.com/rust-lang/rfcs); [0000-template.md](https://github.com/rust-lang/rfcs/blob/master/0000-template.md))
- Sections: Summary, Motivation, Guide-level explanation (explain as if teaching it to a Rust user), Reference-level explanation (precise semantics, corner cases), Drawbacks, Rationale and alternatives ("what is the impact of not doing this?"), Prior art, Unresolved questions, Future possibilities.
- Process: PR to the repo; sub-team shepherd; Final Comment Period (FCP) of 10 days with disposition (merge/close/postpone) requiring sign-off of most team members; accepted RFC still needs a tracking issue and stabilization.
- The two-level explanation (user-facing vs. reference) separates UX from mechanics. "Unresolved questions" must be empty or explicitly deferred before stabilization.
- **ADOPT** — guide-level vs reference-level and explicit FCP with dated close map well to our OSS work (Cozystack governance, "silent consensus with a date").

**Kubernetes Enhancement Proposals (KEPs) and Production Readiness Review** ([KEP process, kubernetes/enhancements](https://github.com/kubernetes/enhancements/tree/master/keps); [KEP template](https://github.com/kubernetes/enhancements/blob/master/keps/NNNN-kep-template/README.md); [PRR guide](https://github.com/kubernetes/community/blob/master/sig-architecture/production-readiness.md))
- Machine-readable `kep.yaml` (status, stage alpha/beta/stable, milestones, feature gates, owning SIG, approvers) plus README.
- Template: Release signoff checklist; Summary; Motivation (Goals, Non-goals); Proposal (User stories, Notes/constraints, Risks and mitigations); Design details (Test plan with unit/integration/e2e, Graduation criteria, Upgrade/downgrade strategy, Version skew strategy); PRR questionnaire; Implementation history; Drawbacks; Alternatives.
- PRR questionnaire (required before alpha, expanded for beta/GA): how to enable/disable in a live cluster; does enabling change defaults; can it be disabled after enabling; what happens on re-enable; are enablement/disablement tested; how can rollout/rollback fail and hurt running workloads; which metrics trigger rollback; was upgrade→downgrade→upgrade tested; deprecations; how operators know it is in use and working; SLOs and SLIs; missing metrics; dependencies; new API calls, object sizes, resource usage, node resource exhaustion (PIDs, sockets, inodes); behavior when API server/etcd is unavailable; known failure modes; what to do when SLOs are breached.
- Enforcement: `kepval` validates `kep.yaml`; PRR approvers are a separate gate from SIG approvers.
- Fit: very high — our products are Kubernetes operators and Helm-packaged platform features. **ADOPT** — the PRR questionnaire is the single most reusable artifact for our stack.

**Go proposals** ([golang/proposal README](https://github.com/golang/proposal); [design doc template](https://github.com/golang/proposal/blob/master/design/TEMPLATE.md))
- Start with a GitHub issue; only if the proposal is non-trivial or contested, a design doc is requested. Proposal review committee meets weekly; states: likely accept → final comment period → accepted/declined.
- Design doc sections: Abstract, Background, Proposal, Rationale (trade-offs and alternatives), Compatibility (Go 1 compatibility promise), Implementation, Open issues.
- Explicit "Compatibility" section is mandatory; changes that break the compatibility promise are declined by default.
- **ADOPT** the explicit Compatibility section and "issue first, doc only if needed" escalation.

**Oxide RFDs (Requests for Discussion)** ([RFD 1: Requests for Discussion](https://rfd.shared.oxide.computer/rfd/0001); [Oxide blog, "RFD 1"](https://oxide.computer/blog/rfd-1-requests-for-discussion))
- States: prediscussion → ideation → discussion → published → committed → abandoned. An RFD can be written early as an "idea" with little content.
- Each RFD is a branch/PR in a git repo (AsciiDoc/Markdown), discussion happens on the PR; numbered, permanent.
- Emphasis: writing to think, not to get approval; determinations are recorded in the document.
- **ADAPT** — the explicit state machine and "write early, in git, via PR" fit agent workflows; we do not need Oxide's full process.

**Amazon PR-FAQ and 6-pager** ([Bryar & Carr, *Working Backwards*, 2021](https://www.workingbackwards.com/); [Amazon "working backwards" overview, aboutamazon](https://www.aboutamazon.com/news/workplace/an-insider-look-at-amazons-culture-and-processes))
- PR-FAQ: a one-page press release written as of launch day (customer, problem, solution, quote, how to start) plus external FAQ (customer questions) and internal FAQ (cost, risks, dependencies). 6-pager: narrative memo, no bullets, read silently at the start of the meeting.
- Checkable rules: the press release names the customer and the problem in the first paragraph; the internal FAQ answers "why now", "what are the hardest problems", "what would make us stop".
- Narrative rule: prose forces reasoning; bullet lists hide missing logic.
- **ADAPT** — use a short "press release / user-facing summary" as the first section of a design doc for user-visible features; this is what a buyer-persona reviewer reads.

**ARCHITECTURE.md** ([Aleksey Kladov (matklad), "ARCHITECTURE.md"](https://matklad.github.io/2021/02/06/ARCHITECTURE.md.html))
- A short, rarely changing file at repo root: bird's-eye view of the problem, coarse-grained code map ("where is the thing that does X"), and architectural invariants, especially absent dependencies ("the model layer does not know about HTTP").
- Names files and modules but does not link to them (links rot); keep only what changes rarely.
- **ADOPT** — cheapest high-value artifact for agents; invariants stated here are what architecture tests enforce.

### B. Architecture Decision Records

**Nygard ADRs** ([Michael Nygard, "Documenting Architecture Decisions", 2011](https://cognitect.com/blog/2011/11/15/documenting-architecture-decisions))
- One short file per architecturally significant decision: Title, Status (proposed/accepted/deprecated/superseded by N), Context, Decision ("We will …"), Consequences (all of them, not only positive).
- Immutable once accepted: change by superseding, not editing. Numbered sequentially in `doc/adr/` or `docs/adr/`.
- Tooling: [adr-tools](https://github.com/npryce/adr-tools) (bash), [log4brains](https://github.com/thomvaill/log4brains) (static site). **ADOPT**.

**MADR** ([MADR 4.0.0, 2024-09-17](https://adr.github.io/madr/); [adr.github.io](https://adr.github.io/))
- Front matter: `status`, `date`, `decision-makers`, `consulted`, `informed`. Sections: Context and problem statement; Decision drivers; Considered options; Decision outcome (+ Consequences); Confirmation (how compliance with the decision is verified); Pros and cons of the options; More information.
- The **Confirmation** section is the bridge to verification: it names the review, test, or fitness function that proves the decision is followed.
- **ADOPT** MADR 4 as our ADR format; make Confirmation mandatory.

**Y-statements** ([Zdun, Capilla, Tran, Zimmermann, "Sustainable Architectural Design Decisions", IEEE Software 2013](https://www.ifi.uzh.ch/dam/jcr:ffffffff-a2c2-0a2a-ffff-ffff98a7f0e7/IEEE_Software_SustainableADD.pdf); [Zimmermann, "Y-Statements"](https://medium.com/olzzio/y-statements-10eb07b5a177))
- One sentence: "In the context of <use case>, facing <concern>, we decided for <option> and neglected <other options>, to achieve <quality>, accepting <downside>."
- Useful as a commit-message-sized or PR-description decision summary.
- **ADOPT** as the one-line summary at the top of each ADR and in PR bodies that carry a decision.

**ADR practice research** ([Keeling, "Love Unrequited: The Story of Architecture, Agile, and How Architecture Decision Records Brought Them Together", IEEE Software 2022](https://ieeexplore.ieee.org/document/9801811); [Ahmeti et al., ADR usage surveys, unverified specific numbers])
- Reported failures: ADRs written after the fact, never read, or too many trivial ones. Mitigation: write an ADR only for decisions that are expensive to reverse; link ADRs from the code area they govern.
- **ADAPT** — define "architecturally significant" explicitly (see Synthesis).

### C. Architecture description models and standards

**ISO/IEC/IEEE 42010:2022** ([ISO page](https://www.iso.org/standard/74393.html); [Rich Hilliard's 42010 site](http://www.iso-architecture.org/42010/))
- Conceptual model: an architecture description (AD) identifies stakeholders and their concerns, defines viewpoints (conventions for addressing concerns) and views (instances), correspondence rules between views, and records decisions and rationale.
- Checkable rule: every listed stakeholder concern is addressed by at least one view; every view is governed by a viewpoint.
- Enforcement: none. **ADAPT** — use the stakeholder→concern→view mapping as the logic behind our role-based review, not as a document format.

**4+1 views** ([Philippe Kruchten, "The 4+1 View Model of Architecture", IEEE Software 1995](https://www.cs.ubc.ca/~gregor/teaching/papers/4+1view-architecture.pdf))
- Logical, process (concurrency), development (modules), physical (deployment), plus scenarios that tie the four together.
- For operators: process view = controllers, workqueues, leader election, webhooks; physical view = which pods/nodes/namespaces; scenarios = reconcile walkthroughs.
- **ADAPT** — scenarios-as-glue is the part that matters; we test designs by walking scenarios.

**C4 model** ([c4model.com](https://c4model.com/); [Simon Brown, *The C4 model*, O'Reilly 2025 (unverified edition date)](https://c4model.com/); [Structurizr DSL](https://docs.structurizr.com/dsl))
- Four levels: System Context, Container (deployable/runnable units, not Docker containers), Component, Code. Supplementary: deployment, dynamic, system landscape diagrams.
- Notation rules: every diagram has a title, key/legend, and every element states type, technology and responsibility; every arrow is unidirectional and labelled with intent and protocol.
- Tools: Structurizr DSL (diagrams as code, renderable in CI), PlantUML C4, Mermaid C4 (experimental). The diagrams-as-code form allows a CI check that the model and code agree (e.g. structurizr exported model vs. package graph — custom).
- Fit: high for Cozystack-level docs (system context + container). Component level usually rots; keep it only for complex operators. **ADOPT** levels 1–2, **ADAPT** level 3, **SKIP** level 4.

**arc42** ([arc42.org](https://arc42.org/); [arc42 docs](https://docs.arc42.org/))
- 12-section template: Introduction and goals (top quality goals, stakeholders); Constraints; Context and scope; Solution strategy; Building block view; Runtime view; Deployment view; Crosscutting concepts; Architecture decisions; Quality requirements (quality tree + scenarios); Risks and technical debt; Glossary.
- Pragmatic: all sections optional; "arc42 by example" shows lean usage.
- **ADAPT** — too heavy as a per-feature template; good as the skeleton for a product-level `ARCHITECTURE.md` (sections 1, 3, 4, 5, 8, 10, 11, 12).

**Quality attribute scenarios** ([Bass, Clements, Kazman, *Software Architecture in Practice*, 4th ed., 2021](https://www.oreilly.com/library/view/software-architecture-in/9780136885979/))
- Six-part scenario: source, stimulus, artifact, environment, response, response measure. Example: "When a node hosting an etcd member is powered off (stimulus) during normal operation (environment), the tenant API (artifact) continues to serve writes (response) with < 30 s of unavailability (measure)."
- Every non-functional requirement in a design must be expressed as a scenario with a measurable response; this turns "highly available" into a test.
- **ADOPT** — the bridge from design doc to section 5 (scenario tests on live clusters) and section 7 (load/chaos).

### D. Architecture evaluation

**ATAM** ([Kazman, Klein, Clements, "ATAM: Method for Architecture Evaluation", CMU/SEI-2000-TR-004](https://insights.sei.cmu.edu/library/atam-method-for-architecture-evaluation/))
- Nine steps: present method; present business drivers; present architecture; identify approaches; build utility tree (quality attributes → refined scenarios, ranked by importance and difficulty H/M/L); analyze approaches against top scenarios; brainstorm and prioritize scenarios with stakeholders; re-analyze; present results.
- Outputs: risks, non-risks, sensitivity points (one parameter strongly affects one quality), trade-off points (one parameter affects several qualities in opposite directions), risk themes.
- Cost: multi-day, 10+ people. **ADAPT** — keep the utility tree and the four output categories; drop the ceremony.

**Lightweight evaluation** ([SEI "Lightweight ATAM" variants, Bass et al. ch. 21](https://www.oreilly.com/library/view/software-architecture-in/9780136885979/); [Michael Keeling, *Design It!*, Pragmatic 2017](https://pragprog.com/titles/mkdsa/design-it/); [Mini-QAW, Keeling & Ozkaya](https://insights.sei.cmu.edu/library/a-mini-quality-attribute-workshop/))
- Keeling's activities: architecture briefing, question–comment–concern, risk storming (participants independently mark risks on a diagram, then cluster), sanity check, code review against design, "observe quality attributes".
- Risk storming is directly runnable with multiple LLM personas: each independently lists risks on the C4 container diagram; a moderator merges and ranks.
- **ADOPT** risk storming and question–comment–concern as the structure of multi-role review.

**SAAM, CBAM, ARID** ([SEI, "Active Reviews for Intermediate Designs" CMU/SEI-2000-TN-009](https://insights.sei.cmu.edu/library/active-reviews-for-intermediate-designs/))
- ARID's key idea (Active Design Review, Parnas & Weiss 1985): reviewers do not answer "is this OK?"; they must *use* the design to do a task (write pseudo-code against the proposed API, answer a specific question). Passive "looks good" reviews miss defects.
- **ADOPT** for LLM reviewers: ask them to write a client of the proposed API/CRD or walk a scenario, not to "review".

**Pre-mortem** ([Gary Klein, "Performing a Project Premortem", HBR 2007](https://hbr.org/2007/09/performing-a-project-premortem))
- "Imagine it is a year later and the project failed. Write down why." Prospective hindsight increases the number of identified failure reasons (Klein cites Mitchell, Russo, Pennington 1989: ~30% more reasons).
- Each reason becomes a risk with mitigation or explicit acceptance in the design.
- **ADOPT** — cheap, works well as an LLM prompt; output must be reconciled into the Risks section.

**Red team / devil's advocate** ([UK MoD, *Red Teaming Handbook*, 3rd ed. 2021](https://www.gov.uk/government/publications/a-guide-to-red-teaming); [Google SRE book, "Postmortem Culture"](https://sre.google/sre-book/postmortem-culture/))
- A reviewer assigned to argue against the design; structured techniques: key-assumptions check, "what would have to be true", alternative futures.
- Key-assumptions check: list every assumption the design relies on; for each, ask what happens if it is false and how we would notice.
- **ADOPT** key-assumptions check as a mandatory reviewer role.

### E. Fitness functions and evolutionary architecture

**Building Evolutionary Architectures** ([Ford, Parsons, Kua, Sadalage, 2nd ed., O'Reilly 2022](https://www.oreilly.com/library/view/building-evolutionary-architectures/9781492097532/); [Thoughtworks, "Fitness function-driven development"](https://www.thoughtworks.com/insights/articles/fitness-function-driven-development))
- Fitness function: an objective, automated (or at least repeatable) check of an architectural characteristic. Classified as atomic vs holistic, triggered vs continual, static vs dynamic, automated vs manual, temporal, intentional vs emergent.
- Examples: dependency direction checks, cyclic dependency count = 0, p99 latency under load ≤ X, image size ≤ Y, number of CRD fields without description = 0, coupling metrics (afferent/efferent, instability).
- Rule: every architectural characteristic named as important in a design has at least one fitness function in CI or on the stand; otherwise it is a wish.
- **ADOPT** — the conceptual core of our "design → proof" chain.

**Software Architecture: The Hard Parts / Fundamentals** ([Richards & Ford, *Fundamentals of Software Architecture*, 2nd ed. 2025 (unverified edition year)](https://www.oreilly.com/library/view/fundamentals-of-software/9781098175504/))
- Architecture characteristics ("-ilities") must be few (3–7 top), explicit, and traded off; "architecture quantum" = independently deployable unit with high functional cohesion.
- **ADAPT** — limit top quality goals per design to ≤ 5.

### F. Architecture tests and enforcement for our stack

**Go `internal` packages** ([Go 1.4 release notes](https://go.dev/doc/go1.4#internalpackages); [Go modules layout](https://go.dev/doc/modules/layout))
- A package under `.../internal/...` can be imported only by code rooted at the parent of `internal`. Enforced by the compiler.
- Rule: everything not meant as public API of a module lives under `internal/`; `pkg/` is only for packages intentionally consumed by other modules.
- **ADOPT** — zero-cost, compiler-enforced boundary.

**depguard (golangci-lint)** ([depguard settings](https://golangci-lint.run/docs/linters/configuration/#depguard); [OpenPeeDeeP/depguard](https://github.com/OpenPeeDeeP/depguard))
- Named rules with `files` globs (`$all`, `$test`, negation), `allow`/`deny` lists (`$gostd`, prefixes, exact with `$`), `list-mode` original/strict/lax.
- Typical use: deny `k8s.io/client-go/...` imports in `api/` types package; deny `sigs.k8s.io/controller-runtime` in pure domain packages; deny `math/rand`, `github.com/pkg/errors`, `io/ioutil`.
- Limitation: rules are per file glob, not per "layer → layer"; expressing a full layer matrix is verbose. golangci-lint current v2.x (v2.13 referenced in docs); `gomodguard` deprecated in favour of `gomodguard_v2` (module-level allow/block with version constraints).
- **ADOPT** — already in our golangci-lint; use for forbidden imports.

**go-arch-lint** ([fe3dback/go-arch-lint](https://github.com/fe3dback/go-arch-lint); [pkg.go.dev](https://pkg.go.dev/github.com/fe3dback/go-arch-lint))
- `.go-arch-lint.yml` (config `version: 3`) declares `components` (package globs), `deps` (`mayDependOn`, `canUse` vendors), `commonComponents`, `excludeFiles`; `deepScan` also catches dependency injection via interfaces/fields. Can render a dependency graph (`go-arch-lint graph`).
- Latest version: v1.12.0 on pkg.go.dev (May 2025); Docker Hub tag release-v1.14.0 seen — exact latest unverified.
- **ADOPT** — the most direct "layer matrix" tool for Go; run in CI next to golangci-lint.

**arch-go** ([arch-go/arch-go](https://github.com/arch-go/arch-go))
- YAML rules: `dependenciesRules` (`shouldOnlyDependsOn`, `shouldNotDependsOn` for internal/standard/external), content rules (package should only contain interfaces/structs), function rules (max lines, max params, max return values), naming rules; compliance threshold; runs as CLI or inside `go test`.
- **ADAPT** — useful if we want function-size rules in the same file; overlap with go-arch-lint and golangci-lint (funlen, gocognit).

**import-boss (Kubernetes)** ([k8s.io/kubernetes/cmd/import-boss](https://pkg.go.dev/k8s.io/kubernetes@v1.31.1/cmd/import-boss); [gengo import-boss docs](https://pkg.go.dev/k8s.io/gengo/examples/import-boss))
- `.import-restrictions` files per directory: selector regex + allowed/forbidden prefixes, plus inverse rules (a package declares who may import it). Used in kubernetes/kubernetes to keep staging repos independent.
- **ADAPT** — reference model of colocated rules; for our repos go-arch-lint is simpler.

**kube-api-linter (KAL)** ([kubernetes-sigs/kube-api-linter](https://github.com/kubernetes-sigs/kube-api-linter))
- golangci-lint module plugin (built via `golangci-lint custom`) that checks Go API types against Kubernetes API conventions: e.g. `conditions` (status conditions shape and markers), `nobools`, `optionalorrequired` markers, `jsontags`, `integers` (no unsigned/int), `maxlength`, `nophase`, `statussubresource`, `commentstart`, `requiredfields`, `optionalfields`. No tagged releases; pin a pseudo-version. Exact linter list: check repo (partially unverified).
- Adopted by Cluster API providers and other SIG projects.
- **ADOPT** — the only automated enforcement of API conventions for our CRDs.

**dependency-cruiser (TS/JS)** ([sverweij/dependency-cruiser](https://github.com/sverweij/dependency-cruiser))
- `.dependency-cruiser.js` rules with `from`/`to` path regexes, `forbidden`/`allowed`, built-ins `no-circular`, `no-orphans`, `not-to-unresolvable`, `not-to-dev-dep`, `no-deprecated-core`; outputs graphs (dot/mermaid) and can run in CI with `--validate`.
- **ADOPT** for Vite/React SPAs; covers cycles and orphans that ESLint rules miss.

**eslint-plugin-boundaries** ([javierbrea/eslint-plugin-boundaries](https://github.com/javierbrea/eslint-plugin-boundaries))
- Define element types by path pattern (`app`, `feature`, `shared`, `ui`); rule `boundaries/dependencies` (renamed from `element-types` in v6; options renamed to `policies` in v7) allows/denies imports between types; also entry-point and external rules. Latest seen 7.4.x (verify on npm).
- Alternatives: `import/no-restricted-paths` ([eslint-plugin-import](https://github.com/import-js/eslint-plugin-import/blob/main/docs/rules/no-restricted-paths.md)), Nx `@nx/enforce-module-boundaries` (only in Nx monorepos), TS project references for hard boundaries.
- **ADOPT** one of dependency-cruiser or boundaries per repo — not both; dependency-cruiser preferred for small static sites (no ESLint coupling), boundaries for React apps already on ESLint.

**ArchUnit (JVM) as reference** ([archunit.org](https://www.archunit.org/))
- The pattern that Go/TS tools copy: architecture rules as unit tests ("classes in ..service.. should only be accessed by ..controller.."), layered and onion architecture helpers, "freeze" to baseline existing violations.
- The **freeze/baseline** idea matters: adopt the rule now, block only new violations. **ADAPT** — implement baseline via go-arch-lint excludes or golangci-lint `new-from-rev`.

**Rust**: crate visibility (`pub(crate)`), workspace crates as boundaries, [cargo-deny](https://github.com/EmbarkStudios/cargo-deny) for dependency bans. **ADAPT** — rare in our stack.

### G. Code-level architecture styles

**Domain-Driven Design** ([Eric Evans, *Domain-Driven Design*, 2003](https://www.domainlanguage.com/ddd/); [Evans, *DDD Reference*, 2015](https://www.domainlanguage.com/ddd/reference/); [Vernon, *Implementing DDD*, 2013])
- Useful parts: ubiquitous language (code names = domain terms), bounded contexts with explicit context maps, aggregates as consistency boundaries.
- For Kubernetes: a CRD is close to an aggregate root; a controller's ownership of a Kind is a bounded context; the API group is a published language.
- Critique: tactical patterns (repositories, factories, domain services) add ceremony in small Go services; heavy DDD is designed for complex business domains, not infrastructure glue.
- **ADAPT** — strategic DDD (language, contexts) yes; tactical pattern zoo no.

**Hexagonal / Ports and Adapters** ([Alistair Cockburn, "Hexagonal Architecture", 2005](https://alistair.cockburn.us/hexagonal-architecture/)) and **Clean Architecture** ([Robert C. Martin, "The Clean Architecture", 2012](https://blog.cleancoder.com/uncle-bob/2012/08/13/the-clean-architecture.html); book 2017)
- Shared core rule: dependencies point inward; domain logic does not import transport, storage or framework. Test the core without I/O.
- Critique: [Casey Muratori, "'Clean' Code, Horrible Performance", 2023](https://www.computerenhance.com/p/clean-code-horrible-performance); [Dan North, "CUPID — for joyful coding", 2022](https://dannorth.net/cupid-for-joyful-coding/); Go community guidance against premature interfaces ([Go Code Review Comments, "Interfaces"](https://go.dev/wiki/CodeReviewComments#interfaces): define interfaces at the consumer, do not export interfaces for mocking); Ousterhout's "shallow modules" critique of layer-per-concept designs. Excess layers produce pass-through methods and interface-per-struct.
- In controller-runtime, the framework *is* the adapter: Reconcile is the inbound port, client.Client is the outbound port. Wrapping client.Client in a custom repository interface is usually a shallow module.
- **ADAPT** — keep "dependencies point inward" for non-trivial domain logic (e.g. billing, quota calculation, rendering), enforced with go-arch-lint; do not add layers to thin controllers.

**A Philosophy of Software Design** ([John Ousterhout, 2nd ed., 2021](https://web.stanford.edu/~ouster/cgi-bin/book.php); [Ousterhout vs Martin debate, 2024–2025](https://github.com/johnousterhout/aposd-vs-clean-code))
- Complexity = dependencies + obscurity; symptoms: change amplification, cognitive load, unknown unknowns.
- Deep modules: simple interface, much functionality. Shallow modules (interface ≈ implementation) are a red flag; so are pass-through methods, information leakage (two modules sharing knowledge of a format), temporal decomposition (structure by order of operations instead of knowledge).
- "Define errors out of existence"; "pull complexity downwards"; "design it twice" (always sketch at least two alternatives); comments describe what is not obvious from code, interface comments written first.
- The debate repo records direct disagreement with Clean Code on function length and comments.
- **ADOPT** — "design it twice", "deep modules" and the red-flag list are directly reviewable by an agent.

**Other relevant**: [Parnas, "On the Criteria To Be Used in Decomposing Systems into Modules", 1972](https://dl.acm.org/doi/10.1145/361598.361623) (information hiding: decompose by likely-to-change decisions) — **ADOPT** as the reasoning behind module boundaries. [Conway's law / Team Topologies](https://teamtopologies.com/) — **SKIP** for a small team, except as a reminder that one maintainer should own each controller.

### H. API design: Kubernetes, AIP, operators

**Kubernetes API conventions** ([api-conventions.md](https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api-conventions.md); [api_changes.md](https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api_changes.md))
- `spec` = desired state written by users; `status` = observed state written by controllers; status must be reconstructable from the world (never the only copy of information).
- Conditions: `[]metav1.Condition` with `type`, `status` (True/False/Unknown), `observedGeneration`, `lastTransitionTime`, `reason` (CamelCase, machine-readable), `message` (human). Condition types describe current state ("Ready", "Available"), not transitions; avoid `phase` enums for new APIs.
- `metadata.generation` increments on spec change; `status.observedGeneration` tells clients whether status reflects the latest spec.
- Fields: camelCase JSON; optional fields `+optional` with `omitempty` (pointers where zero value is meaningful); units in names (`timeoutSeconds`); avoid booleans (prefer enum strings that can grow); enum values CamelCase; lists of named objects with `+listType=map` and `+listMapKey=name` instead of maps; references as `fooRef` with name (+namespace only when cross-namespace allowed).
- Compatibility (api_changes.md): within a version, no field removal or rename, no new required fields, defaults may not change; new fields must be optional; round-trip across versions lossless; storage version migration.
- Enforcement: kube-api-linter; CRD structural schema; CEL rules (`x-kubernetes-validations`) with transition rules (`oldSelf`) for immutability; [crd-schema-checker / crdify](https://github.com/kubernetes-sigs/crdify) for compatibility between CRD versions (crdify name unverified as current; check).
- **ADOPT**.

**Google AIP** ([aip.dev](https://google.aip.dev/); [AIP-121 resource-oriented design](https://google.aip.dev/121); [AIP-180 backwards compatibility](https://google.aip.dev/180); [AIP-193 errors](https://google.aip.dev/193); [api-linter](https://github.com/googleapis/api-linter))
- Resource-oriented: nouns with standard methods (Get/List/Create/Update/Delete); custom methods only when standard ones do not fit; resource names as paths; pagination (`page_size`, `page_token`) from day one; long-running operations; `etag` for concurrency; field masks for partial updates; explicit backward-compatibility rules.
- Enforcement: `api-linter` for protobuf APIs.
- **ADAPT** — we rarely write gRPC/proto; reuse AIP-180 compatibility rules and "paginate from day one" for HTTP APIs and CLIs.

**controller-runtime / kubebuilder best practices** ([Kubebuilder good practices](https://book.kubebuilder.io/reference/good-practices); [controller-runtime FAQ](https://github.com/kubernetes-sigs/controller-runtime/blob/main/FAQ.md); [Operator SDK best practices](https://sdk.operatorframework.io/docs/best-practices/best-practices/); [Kubernetes Operator pattern](https://kubernetes.io/docs/concepts/extend-kubernetes/operator/))
- Reconcile is level-based and idempotent: compute desired state from spec + world, converge, ignore the event type. Running Reconcile twice in a row on an unchanged object makes zero writes.
- One controller per Kind it owns (the "primary" resource); watches on owned resources via `Owns()`, other dependencies via `Watches()` with a mapping function.
- Owner references: `controllerutil.SetControllerReference` on every created namespaced child for garbage collection; cross-namespace or cluster-scoped children need finalizers instead (owner refs cannot cross namespaces).
- Finalizers: add before creating external resources; on deletion (`DeletionTimestamp` set) clean up external state, then remove finalizer; cleanup must be idempotent and must not block forever (timeouts, status condition reporting the blocker).
- Status: use the status subresource; update status with a separate call; set `observedGeneration`; use `meta.SetStatusCondition`. Do not trigger reconcile loops by writing status that changes on every reconcile (timestamps, random order).
- Cache semantics: reads come from an informer cache that may be stale; tolerate conflicts (`IsConflict` → requeue) and do not assume read-your-writes. Prefer server-side apply or `CreateOrUpdate`/`CreateOrPatch` with deterministic objects.
- Errors: return error for transient failures (exponential backoff); `RequeueAfter` for polling external systems; terminal errors surface as conditions, not infinite retries (`reconcile.TerminalError` exists in recent controller-runtime).
- Leader election on for any controller with > 1 replica; RBAC markers minimal (`+kubebuilder:rbac`), no wildcard verbs.
- Webhooks: defaulting and validation via CEL in the CRD where possible; webhooks only for what CEL cannot express; `failurePolicy` chosen deliberately.
- Testing: envtest for controller integration; `ginkgo`/`gomega` or standard tests.
- **ADOPT** — these are the main design-review checks for operator designs.

**Helm chart design** ([Helm chart best practices](https://helm.sh/docs/chart_best_practices/); [chart-testing (ct)](https://github.com/helm/chart-testing); [helm-unittest](https://github.com/helm-unittest/helm-unittest); [kubeconform](https://github.com/yannh/kubeconform); [Helm 4 release](https://helm.sh/blog/) — Helm 4 released Nov 2025, details unverified)
- Values: camelCase, flat where possible, every value documented with a comment (generate README with [helm-docs](https://github.com/norwoodj/helm-docs)); `values.schema.json` validates types and required fields at install time.
- Labels: `app.kubernetes.io/name`, `instance`, `version`, `component`, `part-of`, `managed-by`; selectors use only immutable labels (name + instance).
- Templates: one resource per file, named templates prefixed with chart name, `{{ include }}` over `template`, `required` for mandatory values, no randomness (`randAlphaNum`, `now`, `genCA`) in rendered output that triggers reconcile churn under Flux; CRDs in `crds/` are never upgraded by Helm — ship CRDs as templates or a separate chart if they must upgrade.
- Upgrade safety: immutable fields (selectors, Secret.type, PVC specs) must not change across chart versions; hooks need deletion policies and deadlines.
- Enforcement: `helm lint --strict`, `ct lint` (version bump, maintainers, schema), `helm template | kubeconform -strict`, helm-unittest snapshot and assertion tests, [kube-linter](https://github.com/stackrox/kube-linter) / [Polaris](https://github.com/FairwindsOps/polaris) for workload hygiene.
- **ADOPT**.

### I. Reviewing a design document

**Review checklists in the wild**
- Google: reviewers check goals/non-goals coherence, alternatives, cross-cutting concerns ([Ubl](https://www.industrialempathy.com/posts/design-docs-at-google/)).
- KEP PRR questionnaire (above) — the operational checklist.
- [SEI, "Architecture Review checklists" in Bass et al.](https://www.oreilly.com/library/view/software-architecture-in/9780136885979/) — tactic-based questionnaires per quality attribute (availability: fault detection, recovery, prevention tactics).
- [OWASP Threat Modeling / STRIDE](https://owasp.org/www-community/Threat_Modeling); [Threat Modeling Manifesto](https://www.threatmodelingmanifesto.org/) — four questions: what are we working on, what can go wrong, what are we going to do about it, did we do a good job. (Detail belongs to section 6.)
- [Google SRE, "Production Readiness Reviews" (SRE book ch. 32)](https://sre.google/sre-book/evolving-sre-engagement-model/) — PRR as SRE onboarding gate.
- [Nielsen heuristics](https://www.nngroup.com/articles/ten-usability-heuristics/) for UX reviewer (detail in section 3).

**Multi-role review (buyer, security, maintainer, SRE, UX, newcomer)**
- Grounded in 42010 (stakeholders → concerns) and perspective-based reading ([Basili et al., "The Empirical Investigation of Perspective-Based Reading", EMSE 1996](https://link.springer.com/article/10.1007/BF00368702)): inspectors assigned distinct perspectives (user, designer, tester) find more and different defects than unstructured readers; each perspective has a scenario ("build a test plan from this spec").
- Rule: each role gets a *task*, not a vibe: buyer writes the one-paragraph pitch and the three objections; security writes the trust boundaries and abuse cases; maintainer writes the list of modules touched and the upgrade path; SRE answers the PRR questions; UX writes the first-run transcript; newcomer lists every undefined term and unanswered "why".
- **ADOPT**.

**LLM agents as design reviewers (research 2023–2026)**
- [Kakran, Miryala, Vaidhyanathan, "Agents as Architecture Evaluators: Automating ATAM and SAAM", arXiv 2611.23278 (2026)](https://arxiv.org/abs/2611.23278): agentic workflow generates ATAM/SAAM reports from architecture descriptions; human-rated relevance 4.5/5, completeness 3.9/5; minutes and < $0.50 per run. Strongest at scenario generation and risk identification; completeness is the weak spot → pair with a fixed checklist.
- [Wang, Li, Liang et al., "Using LLMs in Software Design: An Empirical Study of GitHub and a Practitioner Survey", arXiv 2605.01392 (2026)](https://arxiv.org/abs/2605.01392): practitioners report early detection of design flaws and better technology selection; limitations include verbosity, hallucination, context sensitivity; cites a gap in LLM work on quality-attribute evaluation and conformance checking.
- [E2EDevBench, arXiv 2511.04064](https://arxiv.org/abs/2511.04064): flawed agent-written design documents propagate errors into implementation; agents met roughly half of requirements → design review is where to catch them.
- [Collaborative LLM Agents for C4 Architecture Design, arXiv 2510.22787](https://arxiv.org/abs/2510.22787): multi-agent C4 generation scored by deterministic checks plus LLM-as-judge — the hybrid (rules + judge) pattern.
- [Dhar et al. / "Using LLMs in Generating Design Rationale", arXiv 2504.20781](https://arxiv.org/abs/2504.20781): multi-agent setup vs zero-shot/CoT for design rationale; multi-agent improves rationale quality but some generated arguments are wrong or irrelevant (precision issue).
- Requirements review with role agents: [MARE, arXiv 2405.03256](https://arxiv.org/abs/2405.03256); [MARV thesis, Tampere 2025](https://trepo.tuni.fi/handle/10024/229441) (developer/architect/product-manager agents improve issue detection); [multi-agent debate for RE, arXiv 2507.05981](https://arxiv.org/abs/2507.05981).
- Judge biases: [Zheng et al., "Judging LLM-as-a-Judge", NeurIPS 2023, arXiv 2306.05685](https://arxiv.org/abs/2306.05685) — position, verbosity and self-enhancement bias; [Panickssery et al., "LLM Evaluators Recognize and Favor Their Own Generations", arXiv 2404.13076](https://arxiv.org/abs/2404.13076); sycophancy ([Sharma et al., "Towards Understanding Sycophancy in Language Models", arXiv 2310.13548](https://arxiv.org/abs/2310.13548)) — reviewers agree with a confidently stated author position.
- Practical conclusions: (1) the reviewer must not be the same session that wrote the design; (2) do not show the author's own assessment ("this design is solid") to reviewers; (3) give each reviewer a role, a task and a fixed output schema (finding, severity, evidence quote, proposed change); (4) require quoted evidence from the doc for each finding to cut hallucinated issues; (5) aggregate and de-duplicate with a separate moderator; (6) a human or the author resolves each finding explicitly (accept/reject with reason). **ADOPT**.

---

## Synthesis

Rules for the framework. Each is phrased so that an agent or CI can check it. "Verify" says how.

### Design document

1. **Tier the design artifact by reversibility.** Tier 0 (obvious, reversible in one PR): PR description only. Tier 1 (new module, new flag, new CRD field): mini design doc ≤ 3 pages. Tier 2 (new CRD/API group, new service, data migration, breaking change, security boundary change): full design doc + PRR + multi-role review. Decisions expensive to reverse get an ADR.
   Bad: 15-page doc for renaming a flag; no doc for a new CRD. Good: the PR template asks "tier?" and links the doc for tier ≥ 1.
   Verify: PR template checkbox; CI fails a PR that adds a new `apis/**/types.go` Kind or `crds/*.yaml` without a link to `docs/design/` or `docs/adr/`.

2. **Every design doc has non-goals that are plausible goals.**
   Bad: "Non-goals: the system should not lose data." Good: "Non-goals: multi-cluster replication of tenant databases (handled by a separate proposal)."
   Verify: LLM reviewer checks each non-goal against "could a reasonable stakeholder expect this?"; section must exist and be non-empty (markdown lint script).

3. **Design it twice: at least two real alternatives, each rejected with a named trade-off.** "Do nothing" counts only in addition.
   Bad: "Alternatives: none considered." Good: "Alternative B: a mutating webhook instead of a controller — rejected: adds an availability dependency on the webhook for every Pod create."
   Verify: section parser counts ≥ 2 alternatives with a "rejected because" sentence.

4. **Non-functional requirements are quality-attribute scenarios with a measurable response.**
   Bad: "Must be highly available." Good: "When one of three control-plane nodes is powered off, tenant API writes resume within 30 s; measured by the `node-failure` scenario test."
   Verify: each NFR row has source/stimulus/environment/response/measure columns and a link to a scenario test (section 5) or benchmark (section 7).

5. **User-facing summary first.** The first section explains to a user/buyer what changes for them, in prose, before any mechanism (PR-FAQ / Rust guide-level explanation).
   Verify: buyer-persona reviewer must be able to restate the value in two sentences using only the first section.

6. **Compatibility section is mandatory for anything with an API, CLI, chart values or stored data.** It states what old clients, old CRs, old values files and downgrade do.
   Bad: silent rename of `values.storageClass` → `values.persistence.storageClass`. Good: both accepted for one minor release, deprecation warning in NOTES.txt, removal scheduled.
   Verify: reviewer checklist; for charts, CI renders the chart with the previous release's default and example values files and must succeed.

7. **Operational readiness (adapted KEP PRR) is answered for tier 2.** Enable/disable path; does enabling change defaults; rollback and re-enable behavior; upgrade→downgrade→upgrade tested; metrics that show it is used and working; SLI/SLO; behavior when API server/etcd or dependency is down; resource impact (API calls, object size, CPU/RAM); known failure modes and runbook pointer.
   Verify: template section with every question present and answered (no "TBD"); SRE-persona reviewer checks answers against the design body.

8. **Test plan in the design names concrete tests per level** (unit, envtest/integration, e2e/scenario on cluster) and the pass criterion for each new behavior.
   Verify: after implementation, the acceptance step (section 8) checks that each listed test exists and ran green.

9. **Risks come from a pre-mortem and a key-assumptions check, not from the author's intuition.** Each risk has mitigation or explicit acceptance.
   Verify: doc contains a "Pre-mortem" list (≥ 5 failure stories) and "Assumptions" list; every item maps to a Risk row.

10. **Open questions are empty before implementation starts**, or each is explicitly deferred with an owner and a deadline.
    Verify: CI/agent refuses "status: implementable" when `## Open questions` contains undeferred items.

11. **Design docs live in git, go through PRs, carry a status** (draft → in review → accepted → implemented → superseded/abandoned) and a dated close for silent consensus in OSS.
    Verify: front matter `status:` field and `review-closes: YYYY-MM-DD`; lint script.

### Decisions and descriptions

12. **One MADR 4 ADR per hard-to-reverse decision, with a Y-statement summary and a mandatory Confirmation section that names the check enforcing it.**
    Bad: Confirmation empty. Good: "Confirmation: go-arch-lint rule `domain may not depend on controller-runtime`; job `arch-lint` in CI."
    Verify: ADR lint (front matter present, Confirmation non-empty and references an existing file/job).

13. **ADRs are immutable after acceptance; change by superseding.**
    Verify: CI rejects diffs to accepted ADR bodies except the `status`/`superseded-by` fields.

14. **Each repo has an `ARCHITECTURE.md`**: bird's-eye view, code map by name (no deep links), and architectural invariants phrased as absent dependencies. Each invariant points to the test that enforces it.
    Bad: "We use clean architecture." Good: "`internal/render` never imports `sigs.k8s.io/controller-runtime` (go-arch-lint: `render`)."
    Verify: script checks that every invariant line references a rule name present in `.go-arch-lint.yml` / depguard / dependency-cruiser config.

15. **Diagrams are C4 levels 1–2 as code** (Structurizr DSL, Mermaid or PlantUML) committed next to the doc; every element has type/technology/responsibility; every arrow has a label. No hand-drawn component/code-level diagrams for simple services.
    Verify: diagram source in repo renders in CI; lint for unlabelled relationships (custom script over DSL).

### Architecture enforcement (fitness functions)

16. **Every architectural characteristic named in a design has a fitness function in CI or on the stand; otherwise remove it from the doc.**
    Verify: design reviewer maps "top quality goals" (≤ 5) → CI job/scenario names.

17. **Go: non-public code under `internal/`; layer matrix in `.go-arch-lint.yml`; forbidden imports in depguard.** Typical operator rules: `api/**` imports only `k8s.io/apimachinery` and stdlib; pure logic packages do not import controller-runtime or client-go; `cmd/` is the only place wiring dependencies.
    Bad: `api/v1alpha1/types.go` imports `sigs.k8s.io/controller-runtime/pkg/client`. Good: API types depend only on apimachinery.
    Verify: `go-arch-lint check` and `golangci-lint run` (depguard) as required CI checks; baseline existing violations via excludes, block new ones.

18. **TS: dependency-cruiser (or eslint-plugin-boundaries) with `no-circular`, `no-orphans`, and a layer rule** (e.g. `ui` cannot import `pages`, `shared` imports nothing app-specific).
    Verify: `depcruise --validate` in CI.

19. **Zero import cycles between packages/modules** (Go forbids package cycles; enforce module-level and TS cycles).
    Verify: dependency-cruiser `no-circular`; for Go multi-module repos, `go list -deps` script.

20. **Deep modules over layers.** No pass-through methods, no interface with a single implementation unless it is at a real boundary (external system, test seam declared in the consumer), no wrapper over `client.Client` that only renames methods.
    Bad: `type PodRepository interface { Get(...); List(...) }` implemented by delegating 1:1 to client.Client. Good: use client.Client directly; extract an interface at the consumer only when a second implementation exists.
    Verify: LLM code reviewer with Ousterhout red-flag checklist; `interfacebloat`/`ireturn` linters as hints (not gates).

### Kubernetes API and operators

21. **CRD types pass kube-api-linter** (conditions shape, optional/required markers, no bools for extensible settings, no unsigned ints, max lengths, status subresource).
    Bad: `Enabled bool`. Good: `Mode string // +kubebuilder:validation:Enum=Disabled;Enabled;Auto`.
    Verify: golangci-lint custom build with KAL in CI.

22. **Status uses `[]metav1.Condition` with positive-polarity types (`Ready`), CamelCase `reason`, and `observedGeneration`; no new `phase` fields.**
    Verify: KAL `conditions`/`nophase`; envtest asserts `observedGeneration == generation` after reconcile.

23. **Reconcile is idempotent and quiescent: a second reconcile of an unchanged object issues zero writes.**
    Bad: status `lastReconciled: now()` updated every loop; Helm template with `randAlphaNum` → endless Flux drift. Good: status changes only when observed state changes.
    Verify: envtest test that reconciles twice and counts write requests (wrap client with a counting decorator); scenario test watches resourceVersion stability for N minutes.

24. **Every created namespaced child has a controller owner reference; cross-namespace/cluster-scoped/external resources are cleaned by a finalizer with idempotent, time-bounded cleanup that reports blockers in a condition.**
    Verify: envtest asserts ownerRefs; deletion test asserts the CR disappears within a deadline and external resources are gone.

25. **API changes within a version are additive only**: no removal/rename, no new required fields, no changed defaults; immutable fields enforced with CEL transition rules; version bumps ship conversion and storage-version migration.
    Verify: CRD schema diff check against the last release (crdify or a custom script), CEL tests in envtest.

26. **Validation lives in the CRD schema/CEL first; webhooks only for what CEL cannot express**, with an explicit `failurePolicy` justified in the design.
    Verify: reviewer checklist; grep for webhooks without a design reference.

### Helm charts

27. **Charts are deterministic and upgrade-safe**: no random or time-based functions in rendered output, selectors only from immutable labels, no changes to immutable fields between versions, `values.schema.json` present and strict, every value documented.
    Verify: `helm template` twice → identical output (diff); `helm lint --strict`; `ct lint`; `kubeconform -strict`; helm-unittest; upgrade test from previous chart version on a cluster (section 5).

### Reviewing designs

28. **Review is active, not passive (ARID / perspective-based reading).** Each reviewer role gets a task with an output artifact:
    - Buyer/user: two-sentence value statement + top 3 objections.
    - Security: trust boundaries, assets, STRIDE list, abuse cases.
    - Maintainer: modules touched, new dependencies, compatibility and upgrade path, what it costs to maintain in 2 years.
    - SRE: answers to the PRR questions from the doc; missing metrics/alerts.
    - UX: first-run transcript (commands/clicks and outputs) for the main story; error messages for the top 3 failures.
    - Newcomer: every undefined term, every "why?" not answered by the doc.
    - API client: write a client (YAML CR, CLI invocation or code) against the proposed API; report friction.
    - Red team: key-assumptions check and pre-mortem.
    Verify: each role output exists in the review record (`docs/design/<doc>/review/*.md` or PR comments).

29. **LLM reviewers are independent of the author.** Separate session/agent, no access to the author's chat or self-assessment, fixed role prompt and output schema `{role, finding, severity (blocker/major/minor/question), quote from the doc, proposed change}`. Findings without a quote are dropped.
    Verify: review harness rejects findings lacking a verbatim quote that exists in the doc.

30. **A moderator merges findings, and the author resolves every blocker/major explicitly** (accepted → doc changed; rejected → reason recorded). A doc moves to `accepted` only with zero unresolved blockers.
    Verify: resolution table in the doc or PR; script counts unresolved blockers.

31. **Use rules before judges.** Everything checkable deterministically (sections present, ≥ 2 alternatives, Confirmation non-empty, linters) runs as scripts first; LLM review covers only semantic questions. Use a different model or at least a different prompt family for judge vs author where possible to reduce self-preference bias.
    Verify: CI runs the structural lint before invoking reviewers.

32. **Implementation is checked against the design.** After coding, an agent produces a design-conformance table: each design claim (API field, behavior, invariant, test) → code location/test → status. Divergences update the design (or an ADR) in the same PR.
    Verify: acceptance step (section 8) fails if the table has unmapped claims.

### Recommended design-doc template (tier 2; tier 1 keeps sections marked *)

```markdown
---
title: <imperative, specific>
status: draft | in-review | accepted | implemented | superseded | abandoned
tier: 1 | 2
authors: [..]
reviewers: {buyer: .., security: .., maintainer: .., sre: .., ux: .., newcomer: ..}
review-closes: YYYY-MM-DD
supersedes / superseded-by:
---
# Summary*                — what changes for the user, in prose (PR-FAQ style), 1 paragraph
# Context and problem*    — background readable by a newcomer; why now
# Goals and non-goals*    — non-goals are plausible goals we exclude
# User stories            — 2–5, each later becomes a scenario test
# Proposal*
## User-facing view*      — CRD/CLI/values/UI as the user sees it, with examples
## Design details*        — C4 context + container diagram (as code), components, data flow,
                            reconcile loop, ownership/finalizers, failure handling
## API                    — types, conditions, validation (CEL), versioning
# Alternatives considered* — ≥ 2, each rejected with a named trade-off
# Quality attributes      — top ≤ 5, each as a scenario with measure + fitness function/test link
# Compatibility and upgrade* — old clients/CRs/values, upgrade, downgrade, version skew, deprecations
# Security                — trust boundaries, RBAC, secrets, threat list (detail per section 6)
# Operational readiness   — adapted KEP PRR questionnaire
# Test plan*              — tests per level with pass criteria
# Risks                   — from pre-mortem and key-assumptions check, with mitigation
# Rollout plan            — feature gate/flag, phases, rollback trigger
# Decisions               — links to ADRs created
# Open questions*         — must be empty or deferred with owner+date before "accepted"
# Review log              — role findings and their resolution
```

### Design review checklist (for the moderator; each item yes/no with evidence)

1. Summary explains user value without jargon; buyer persona can restate it.
2. Problem and "why now" are clear to a newcomer; every term is defined before use.
3. Non-goals exist and are plausible.
4. ≥ 2 alternatives with trade-offs; the chosen option wins on the stated top quality goals.
5. Top quality goals ≤ 5, each a measurable scenario linked to a planned test or fitness function.
6. API follows Kubernetes conventions (spec/status, conditions, observedGeneration, optional fields, no bools, additive changes); a reviewer wrote a sample CR successfully.
7. Reconcile design is level-based and idempotent; ownership, finalizers, cache staleness and conflicts handled; no status churn.
8. Compatibility: upgrade from the last release, downgrade, mixed versions, deprecated fields — all answered.
9. Operational readiness questions answered; metrics, alerts and failure modes named.
10. Security: trust boundaries, RBAC scope (no wildcards), secret handling, abuse cases listed.
11. Helm/packaging: values schema, deterministic templates, immutable-field safety.
12. Module boundaries: new packages placed under `internal/`, dependency direction stated, arch-lint rules added or updated.
13. Deep modules: no planned pass-through layers or single-implementation interfaces without a reason.
14. Test plan covers unit, integration (envtest) and cluster scenarios for every user story and failure mode.
15. Pre-mortem and key-assumptions check done; each item mapped to a risk with mitigation.
16. Decisions expensive to reverse have ADRs with Confirmation.
17. Open questions empty or deferred with owner and date.
18. All blocker/major review findings resolved with recorded reasons.

---

## Gaps and disagreements

- **Clean/hexagonal architecture vs Ousterhout and Go idioms.** Martin recommends many small layers and interfaces; Ousterhout, the Go wiki and performance-oriented critics argue this produces shallow modules and indirection. Recommendation: enforce *dependency direction* (hard, via go-arch-lint), but not *layer count*; in controllers treat controller-runtime as the adapter and keep domain logic in plain packages only when it is non-trivial.

- **Function length and comments** (Clean Code vs A Philosophy of Software Design, see the [debate repo](https://github.com/johnousterhout/aposd-vs-clean-code)). Martin: very short functions, comments are failures. Ousterhout: depth over brevity, interface comments are essential. Recommendation: follow Ousterhout for interface comments and module depth; use function length only as a soft linter signal (handled in section 2).

- **How heavy should the doc be?** Google/Oxide favour informal, early writing; Uber/KEP favour mandatory templates and approvers; Amazon favours narrative memos over templates. Recommendation: tiered templates (rule 1), structural lint only on tier 2, narrative prose inside sections.

- **ADRs vs design docs.** Some teams use only ADRs, others only design docs. They serve different purposes: design docs explore and persuade (mutable until accepted), ADRs record a single decision (immutable). Recommendation: both, with design docs linking the ADRs they produce.

- **C4 level 3–4 diagrams** go stale fast; Brown himself says level 4 is optional. Recommendation: levels 1–2 always as code; level 3 only for complex operators and generated where possible.

- **Phase vs conditions.** Older Kubernetes APIs and many operators (including Flux `Ready` conventions and some Cozystack resources) still expose `phase`; the API conventions deprecate phase for new APIs. Recommendation: conditions are the source of truth; a printer column may summarise them, but no new `phase` field.

- **Webhooks vs CEL.** CEL validation is now mature, but some invariants (cross-object checks) still need webhooks, which add availability risk. Recommendation: CEL first; webhooks require an explicit design justification and failurePolicy rationale.

- **Tool choice for Go boundaries.** depguard (already in golangci-lint, per-file globs), go-arch-lint (layer matrix, separate binary), arch-go (adds function/naming rules, runs in `go test`), import-boss (Kubernetes-native, colocated files). Recommendation: depguard for banned imports + go-arch-lint for layers; skip arch-go and import-boss unless a repo already uses them. go-arch-lint's latest version is unverified (pkg.go.dev v1.12.0 vs Docker tag v1.14.0).

- **kube-api-linter maturity.** No tagged releases; requires a custom golangci-lint build; some rules (`nobools`) are disabled by notable adopters. Recommendation: adopt with a pinned pseudo-version, start with conditions/optional/required/jsontags/integers, enable `nobools` for new APIs only.

- **Evidence for LLM design review is thin.** The 2026 ATAM/SAAM agent paper reports good relevance but weaker completeness, and it was evaluated against literature cases, not live projects; LLM judges show self-preference, verbosity and sycophancy biases; no study found compares multi-persona LLM design review to human review on real industrial design docs. Recommendation: use LLM reviewers for breadth (scenario and risk generation, persona tasks) with quote-backed findings, deterministic structural checks first, and the owner or a human maintainer as final resolver for tier 2. Measure our own hit rate: log which LLM findings were accepted vs rejected and prune roles that produce mostly rejected findings.

- **Unverified items:** Stripe internal design template details; exact current versions of go-arch-lint, eslint-plugin-boundaries (7.4.x seen), C4 book edition year, *Fundamentals of Software Architecture* 2nd edition year, Helm 4 specifics, and the current name/status of the CRD compatibility checker (crdify). Check before quoting versions in the public framework.

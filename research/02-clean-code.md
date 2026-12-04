# 02 — Clean, readable, meaningful code for our stack

Research date: 2026-12-03. Scope: rules that make an AI coding agent write code the way a careful senior engineer would, limited to the owner's stack (Go operators/CLIs/TUIs, TypeScript + Vite, Bash, small Python scripts, Helm/YAML/Kubernetes manifests, Markdown docs, GitHub Actions). Every entry carries a source link. Tool versions were checked on the web on the research date; anything not confirmed from a primary source is marked "unverified".

---

## Catalog

### A. Classic books and the critiques that survived

**Clean Code, 2nd ed.** (Robert C. Martin, 2025; https://www.oreilly.com/library/view/clean-code-a/9780135398586/) — the most cited book on readable code; the 2nd edition adds an appendix on the debate with Ousterhout.
- Rules that survive critique: intention-revealing names; a function does one thing at one level of abstraction; no flag arguments that switch behaviour; command–query separation; no hidden side effects; boy-scout rule (leave touched code slightly cleaner); tests are first-class code.
- Rules that did not survive: "functions should be 2–4 lines" and "comments are always a failure". Both produce shallow, fragmented code and missing interface documentation (see the debate below, and https://qntm.org/clean for a line-by-line critique of the book's own examples).
- Enforcement: naming and flag-argument rules via review prompts; `revive` `flag-parameter`, `gocognit`, `nestif`.
- Fit: names, side effects and CQS apply to everything we write. Verdict: **ADAPT** — keep the naming and side-effect rules, drop the extreme function-size and anti-comment rules.

**A Philosophy of Software Design, 2nd ed.** (John Ousterhout, 2021; https://web.stanford.edu/~ouster/cgi-bin/aposd.php) — complexity is the root problem; the main tool against it is deep modules.
- Rules: a module's interface should be much simpler than its implementation (deep module); avoid pass-through methods and pass-through variables; define errors out of existence where possible (e.g. "delete if exists" rather than "error if missing"); pull complexity downward into the module instead of pushing it onto callers; write the interface comment first ("comments-first design"); comments describe what is not obvious from the code; general-purpose-ish interfaces beat special-purpose ones; avoid temporal decomposition (splitting by "step 1, step 2" instead of by knowledge).
- Enforcement: pass-through and shallow-wrapper detection is mostly review; `unparam` and `iface` catch some dead parameters and interfaces.
- Fit: directly addresses the main LLM failure mode (thin wrappers, shallow helpers). Verdict: **ADOPT** — the best single source for "no wrapper layer replacing the core".

**APOSD vs Clean Code debate** (Ousterhout and Martin, 2024–2025; https://github.com/johnousterhout/aposd-vs-clean-code) — written debate on method length, comments and TDD.
- Outcome usable as rules: split a function only when the pieces can be understood independently; a reader should not have to jump between many tiny methods to understand one behaviour; interface comments are required for non-obvious contracts; the TDD dispute ended without agreement.
- Verdict: **ADOPT** as the tie-breaker between the two books.

**Refactoring, 2nd ed.** (Martin Fowler, 2018; https://martinfowler.com/books/refactoring.html, catalog https://refactoring.com/catalog/) — catalog of behaviour-preserving transformations and code smells.
- Rules: refactor only under green tests; separate refactoring commits from behaviour changes; named smells as review vocabulary (Mysterious Name, Duplicated Code, Long Function, Long Parameter List, Global Data, Feature Envy, Data Clumps, Primitive Obsession, Repeated Switches, Speculative Generality, Middle Man, Message Chains, Comments-as-deodorant).
- Enforcement: `dupl`/`jscpd` (Duplicated Code), `gocognit` (Long Function), `revive` `argument-limit`, `gochecknoglobals` (Global Data), review prompt listing smells.
- Fit: "Speculative Generality" and "Middle Man" are exactly the LLM over-abstraction smells. Verdict: **ADOPT** the smell vocabulary and the "refactor and feature in separate commits" rule.

**The Pragmatic Programmer, 20th anniv. ed.** (Thomas & Hunt, 2019; https://pragprog.com/titles/tpp20/the-pragmatic-programmer-20th-anniversary-edition/)
- Rules: DRY is about knowledge, not text (two identical lines encoding different facts are not duplication); ETC ("easier to change") as the tie-breaker for design choices; crash early instead of limping on; tracer bullets; don't program by coincidence (understand why code works); orthogonality.
- Verdict: **ADOPT** — "DRY is about knowledge" and "crash early" are directly checkable in review.

**Code Complete, 2nd ed.** (Steve McConnell, 2004; https://www.microsoftpressstore.com/store/code-complete-9780735619678-9780735619678)
- Rules: variable name length proportional to scope; use the problem-domain vocabulary; keep the span and live time of variables short; routine cohesion; defensive programming at boundaries only, assertions for internal invariants; pseudocode-programming process.
- Verdict: **ADAPT** — the naming/scope and "defend at boundaries only" rules are timeless; construction-process chapters are dated.

**Tidy First?** (Kent Beck, 2023; https://www.oreilly.com/library/view/tidy-first/9781098151232/)
- Rules: small structural "tidyings" (guard clauses, dead-code removal, normalize symmetries, explaining variables, chunk statements, move declaration and initialization together); never mix tidying and behaviour change in one commit/PR; tidy first only when it makes the next change cheaper.
- Verdict: **ADOPT** — gives agents a concrete, bounded definition of allowed incidental cleanup.

**The Art of Readable Code** (Boswell & Foucher, 2011; https://www.oreilly.com/library/view/the-art-of/9781449318482/)
- Rules: code should minimize the time for someone else to understand it; pack information into names (`delay_secs`, `max_items`, `is_`/`has_` for booleans, `first/last` inclusive, `begin/end` half-open); avoid negated booleans; return early to reduce nesting; explaining variables for complex conditions; comment the "why", flaws (`TODO`, `HACK`) and surprising behaviour, never the obvious.
- Verdict: **ADOPT** — the most directly operational naming and commenting rules.

**Working Effectively with Legacy Code** (Michael Feathers, 2004; https://www.oreilly.com/library/view/working-effectively-with/0131177052/)
- Rules: legacy code is code without tests; add characterization tests before changing behaviour; find seams to break dependencies; sprout/wrap method instead of editing a huge function blind.
- Fit: agents constantly edit upstream forks (Cozystack, kubebuilder scaffolds). Verdict: **ADOPT** "characterization test before change" for untested code.

**Critiques and modern essays worth encoding**
- Sandi Metz, "The Wrong Abstraction" (https://sandimetz.com/blog/2016/1/20/the-wrong-abstraction): duplication is far cheaper than the wrong abstraction; inline a bad abstraction back before re-extracting. **ADOPT**.
- Kent C. Dodds, "AHA Programming" (https://kentcdodds.com/blog/aha-programming): avoid hasty abstractions; extract on the third occurrence when the shared concept is clear. **ADOPT**.
- Dan Abramov, "Goodbye, Clean Code" (https://overreacted.io/goodbye-clean-code/): deduplicating for aesthetics creates coupling. **ADOPT** as an example.
- Casey Muratori, "Clean Code, Horrible Performance" (https://www.computerenhance.com/p/clean-code-horrible-performance): polymorphism-everywhere has real cost. Relevant only in hot paths (reconcile loops over thousands of objects). **ADAPT**.
- Go Proverbs (Rob Pike; https://go-proverbs.github.io/): "a little copying is better than a little dependency", "clear is better than clever", "the bigger the interface, the weaker the abstraction", "errors are values", "don't just check errors, handle them gracefully". **ADOPT**.

### B. Go

**Effective Go** (https://go.dev/doc/effective_go) — the canonical idiom document; partly dated (pre-generics, pre-modules) but still authoritative for naming and control flow.
- Rules: MixedCaps, no underscores; package names short, lowercase, single word, no `util`/`common`; getters without `Get`; one-method interfaces named `-er`; indent error flow, return early; `gofmt` is not negotiable.
- Enforcement: `gofmt`/`gofumpt`, `revive` (`var-naming`, `exported`, `indent-error-flow`, `early-return`, `package-comments`).
- Verdict: **ADOPT**.

**Go Code Review Comments** (https://go.dev/wiki/CodeReviewComments) — the checklist Go reviewers apply.
- Rules: error strings lowercase, no trailing punctuation; don't panic for normal errors; receiver names short and consistent, never `this`/`self`; initialisms keep case (`URL`, `ID`, `HTTPClient`); interfaces belong in the consumer package; don't define interfaces "for mocking" before there is a consumer; avoid naked returns except in tiny functions; `context.Context` first parameter, never stored in a struct; in-band error values (`-1`, `""`) are forbidden, return `(T, bool)` or `(T, error)`; useful test failures print got and want; synchronous functions over async ones.
- Enforcement: `revive` (`error-strings`, `receiver-naming`, `context-as-argument`, `unexported-return`), `staticcheck` ST1005/ST1016, `containedctx`, `nakedret`.
- Verdict: **ADOPT**.

**Google Go Style Guide — Guide / Decisions / Best Practices** (https://google.github.io/styleguide/go/, https://google.github.io/styleguide/go/decisions, https://google.github.io/styleguide/go/best-practices)
- Principles in priority order: clarity, simplicity, concision, maintainability, consistency.
- Concrete rules: avoid repetition in names (`yamlconfig.Parse`, not `yamlconfig.ParseYAMLConfig`; no type in variable name); package names like `util`, `helper`, `common`, `models` are forbidden; prefer the standard `testing` package over assertion libraries, failures must say `Func(input) = got, want want`; use `cmp.Diff` for structs; table tests only when cases share logic; add error context only when it adds information the caller lacks (`%w` vs `%v` is an API decision: `%w` exposes the wrapped error to `errors.Is`); place `%w` at the end (`"...: %w"`); don't both log and return an error; doc comments are full sentences beginning with the name; comments explain why, the code explains what; pass contexts, don't create `context.Background()` deep in the call chain; avoid `init()` except for registration; don't use `panic` across package boundaries.
- Verdict: **ADOPT** as the primary Go reference, with the Ginkgo exception below.

**Uber Go Style Guide** (https://github.com/uber-go/guide/blob/master/style.md)
- Rules: verify interface compliance at compile time (`var _ http.Handler = (*Handler)(nil)`); zero-value mutexes, not pointers; copy slices and maps at API boundaries; `defer` to clean up; channel size is one or none; start enums at one (or make zero explicitly "unknown"); use `time.Time`/`time.Duration`, never ints, for time; error naming (`ErrFoo` sentinel, `FooError` type); handle each error once; don't panic; avoid mutable globals; avoid embedding types in public structs; avoid `init()`; exit only in `main`, and only once (`run() error` pattern); reduce nesting; functional options for growing constructors.
- Enforcement: `errname`, `gochecknoglobals`, `gochecknoinits`, `exhaustive`, `forcetypeassert`, `revive deep-exit`, `durationcheck`.
- Verdict: **ADOPT** — complements Google with concrete API-hygiene rules.

**Kubernetes coding conventions and API conventions** (https://github.com/kubernetes/community/blob/master/contributors/guide/coding-conventions.md, https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api-conventions.md)
- Rules: follow Effective Go and Code Review Comments; import aliases follow the conventional set (`metav1`, `corev1`, `apierrors`, `ctrl`); API types: `spec` is desired state, `status` is observed state; status uses `conditions []metav1.Condition` with `type`, `status`, `reason` (CamelCase), `message`, `observedGeneration`; optional fields are pointers with `omitempty`; prefer enums over booleans for fields that may grow; durations as `metav1.Duration` or `...Seconds` integer fields; never reuse a removed field name.
- Enforcement: `importas` (alias table), **Kube API Linter** (https://github.com/kubernetes-sigs/kube-api-linter) — a golangci-lint v2 module plugin built via `golangci-lint custom` that checks API types against these conventions (optional/required markers, status subresource, conditions, etc.).
- Verdict: **ADOPT** for every CRD we own.

**Kubernetes structured/contextual logging** (https://github.com/kubernetes/community/blob/master/contributors/devel/sig-instrumentation/logging.md, KEP-3077 https://www.kubernetes.dev/resources/keps/3077/)
- Rules: message starts with a capital letter, no trailing period, past tense, names the object kind ("Deleted Pod"); message is constant, variable data goes to key/value pairs; object refs via `klog.KObj(obj)` (`namespace/name`); verbosity: V(0) operator-relevant, V(2) default steady state, V(4) debug, V(5) trace; libraries return errors and do not log them; don't log an error and then return it; don't start wrapped errors with "failed to"; get the logger from context (`log.FromContext(ctx)` in controller-runtime), don't use a global.
- Enforcement: `logcheck` (Kubernetes' own analyzer, https://github.com/kubernetes-sigs/logtools), `loggercheck` (golangci, checks odd key/value counts for logr/klog/zap), `sloglint` for slog code.
- Verdict: **ADOPT** for operators; for CLIs use `log/slog` with the same message discipline.

**controller-runtime / kubebuilder idioms** (https://book.kubebuilder.io/reference/good-practices, https://pkg.go.dev/sigs.k8s.io/controller-runtime)
- Rules: reconcile is level-based and idempotent, never branch on event type; one controller per Kind; status via conditions and `observedGeneration`; use `controllerutil.CreateOrPatch`/server-side apply rather than get-modify-update races; set owner references for garbage collection; return `ctrl.Result{RequeueAfter: d}` for polling, return the error for retry with backoff (not both); `apierrors.IsNotFound` → `client.IgnoreNotFound(err)` at Get; finalizers added before external side effects and removed last; RBAC via `+kubebuilder:rbac` markers kept minimal; no `time.Sleep` in reconcile; tests with `envtest`.
- Verdict: **ADOPT** — these are correctness rules, not style.

**Errors, context, logging, testing in Go (stdlib sources)** — Go 1.13 errors blog (https://go.dev/blog/go1.13-errors), `errors.Join` (https://pkg.go.dev/errors#Join), `context` (https://pkg.go.dev/context), `log/slog` (https://go.dev/blog/slog), `logr` (https://github.com/go-logr/logr), table-driven tests (https://go.dev/wiki/TableDrivenTests).
- Rules: compare with `errors.Is`/`errors.As`, never `==` on wrapped errors or string matching; wrap with `fmt.Errorf("get secret %s: %w", name, err)` — context first, no "failed to/error while"; sentinel errors only when callers branch on them; `ctx` flows from the entrypoint (cobra's `cmd.Context()`, reconcile's `ctx`); `t.Context()` (Go 1.24+) instead of `context.Background()` in tests; `t.Helper()` in helpers; `t.Parallel()` where tests are independent.
- Enforcement: `errorlint`, `err113` (too strict, see below), `contextcheck`, `noctx`, `usetesting`, `thelper`, `tparallel`.
- Verdict: **ADOPT**.

**golangci-lint v2** (https://golangci-lint.run/docs/linters/, config https://golangci-lint.run/docs/configuration/file/, changelog https://golangci-lint.run/docs/product/changelog/) — the de-facto Go meta-linter. Latest observed: **v2.15.0 (2026-10-16)**. v2 config uses `version: "2"`, `linters.default: standard|all|none|fast`, separate `formatters:` section (gofmt, gofumpt, goimports, gci, golines, swaggo), `linters.exclusions.presets` (`comments`, `std-error-handling`, `common-false-positives`, `legacy`). Recently added: `modernize` (v2.6, rewrites to modern stdlib idioms), `godoclint`, `iotamixing` (v2.5). Deprecated: `wsl` → `wsl_v5`, `gomodguard` → `gomodguard_v2`, `exhaustruct` → `exhaustruct_v5` (v2.13).
- Verdict: **ADOPT** with the config in the Synthesis (section S-Go).

**deadcode** (https://go.dev/blog/deadcode) — whole-program unreachable-function finder (`golang.org/x/tools/cmd/deadcode`), catches exported-but-unused helpers that `unused` misses. Verdict: **ADOPT** as a periodic CI job.

**Ginkgo/Gomega vs std testing** — kubebuilder scaffolds Ginkgo + envtest; Google style prefers plain `testing`. Use `ginkgolinter` where Ginkgo is present. Verdict: **ADAPT** — keep Ginkgo where scaffolded, plain `testing` + `cmp` everywhere else.

### C. TypeScript

**Google TypeScript Style Guide** (https://google.github.io/styleguide/tsguide.html)
- Rules: no `any` (use `unknown` and narrow); no default exports; no `namespace`; `const`/`let`, never `var`; no `#private` mixed with `private` (pick one, Google prefers TS `private`); `===` only; type inference for trivially inferred locals, explicit return types on exported functions; no non-null assertion `!` without justification; interfaces over type aliases for object shapes; `UpperCamelCase` types, `lowerCamelCase` values, `CONSTANT_CASE` for true constants; file names `snake_case` (Google-internal; we use the ecosystem's `kebab-case`); comments JSDoc for API, `//` for implementation; never throw non-`Error` values.
- Verdict: **ADAPT** — adopt type-safety rules, keep ecosystem file naming.

**typescript-eslint** (https://typescript-eslint.io/users/configs/) — current major v8 (v8.74.0 observed). Configs: `recommended(-type-checked)`, `strict(-type-checked)`, `stylistic(-type-checked)`. `strict*` may change outside majors. Type-aware linting via `parserOptions.projectService: true`.
- High-value type-aware rules for AI code: `no-floating-promises`, `no-misused-promises`, `no-unnecessary-condition` (catches defensive checks on values the type says cannot be null), `no-unsafe-*` family, `strict-boolean-expressions`, `switch-exhaustiveness-check`, `only-throw-error`, `no-unnecessary-type-assertion`, `prefer-nullish-coalescing`, `restrict-template-expressions`, `no-deprecated`.
- ESLint itself: v10.0 released 2026-02; v9.x end-of-life 2026-08-06 (https://eslint.org/blog/2026/02/eslint-v10.0.0-released/). Compatibility of typescript-eslint v8 with ESLint 10 — unverified, check `typescript-eslint.io/users/dependency-versions` before pinning.
- Verdict: **ADOPT** `strictTypeChecked` + `stylisticTypeChecked` for anything with real logic.

**Biome v2** (https://biomejs.dev/blog/biome-v2/, changelog https://biomejs.dev/internals/changelog) — Rust formatter + linter; v2 added type-aware rules (`noFloatingPromises`, `noMisusedPromises`, `noUnnecessaryConditions`) using its own inference, no `typescript` dependency. Current line 2.5.x. Coverage of typescript-eslint's type-aware set is partial.
- Verdict: **ADOPT** for formatting and baseline lint on small Vite sites; pair with `tsc --noEmit`.

**Oxlint type-aware** (https://oxc.rs/blog/2026-07-22-type-aware-linting-stable) — type-aware linting declared stable 2026-07-22 via `oxlint-tsgolint` v7, which requires TypeScript 7. Verdict: **ADAPT** — a fast alternative once a project is on TS 7; rule coverage count unverified.

**TypeScript 7 (native Go compiler)** (https://devblogs.microsoft.com/typescript/announcing-typescript-7-0/) — stable 2026-07-08, ~10x faster `tsc`; full programmatic API only from 7.1, which affects tools that embed the compiler API (typescript-eslint's typed linting compatibility with TS 7 — unverified). Verdict: **ADOPT** for `tsc --noEmit` type checking; check linter compatibility per project.

**tsconfig strict flags** (https://www.typescriptlang.org/tsconfig/, cheat sheet https://www.totaltypescript.com/tsconfig-cheat-sheet)
- Required: `strict`, `noUncheckedIndexedAccess`, `exactOptionalPropertyTypes`, `noImplicitOverride`, `noImplicitReturns`, `noFallthroughCasesInSwitch`, `noPropertyAccessFromIndexSignature`, `useUnknownInCatchVariables` (part of strict), `verbatimModuleSyntax`, `isolatedModules`, `moduleResolution: "bundler"` for Vite, `noEmit: true` (Vite emits), `skipLibCheck: true`. `erasableSyntaxOnly` (TS 5.8+) forbids enums/namespaces/parameter properties — good fit for "plain TS" codebases.
- Unused locals: prefer linter rules (`@typescript-eslint/no-unused-vars` / Biome `noUnusedVariables`) over `noUnusedLocals`, which blocks builds during work-in-progress.
- Verdict: **ADOPT**.

**Vite project layout** (https://vite.dev/guide/) — `index.html` at root, `src/` with `main.ts`, `public/` for unprocessed assets; Vite uses esbuild/Rolldown for transpile and does no type-checking, so CI must run `tsc --noEmit`.
- Rules: feature folders (`src/features/<name>/`), not type folders (`components/`, `utils/`, `helpers/`) beyond the top level; no barrel `index.ts` files that re-export everything (hurt tree-shaking and create cycles); env vars only via `import.meta.env.VITE_*` with a typed `env.d.ts`.
- Verdict: **ADOPT**.

**knip** (https://knip.dev) — finds unused files, exports, dependencies and unlisted deps in TS projects. Directly catches dead abstractions and hallucinated/unused dependencies. Verdict: **ADOPT**.

**Playwright / Vitest lint** — `eslint-plugin-playwright` (https://github.com/playwright-community/eslint-plugin-playwright) rules `no-focused-test`, `no-skipped-test`, `no-wait-for-timeout`, `prefer-web-first-assertions`; Playwright config `forbidOnly: !!process.env.CI` (https://playwright.dev/docs/api/class-testconfig#test-config-forbid-only); `@vitest/eslint-plugin` `no-disabled-tests`, `no-focused-tests`, `expect-expect`. Verdict: **ADOPT** — blocks the "agent disabled the failing test" move.

### D. Bash

**Google Shell Style Guide** (https://google.github.io/styleguide/shellguide.html)
- Rules: Bash only (`#!/usr/bin/env bash`), shell only for small utilities and wrappers — if a script exceeds ~100 lines or has non-trivial control flow, rewrite it in Go or Python; 2-space indent; `main "$@"` at the bottom for scripts with functions; `local` for function variables; quote every expansion (`"${var}"`); `$(...)` not backticks; `[[ ]]` over `[ ]`; arrays for lists of arguments; errors to stderr; check return values; constants `readonly` and UPPER_CASE; function header comment with globals, args, outputs, returns for non-trivial functions.
- Verdict: **ADOPT**.

**ShellCheck** (https://www.shellcheck.net/, releases https://github.com/koalaman/shellcheck/releases) — static analysis for shell; latest observed **v0.12.0** (released 2026-12-02/03). Every warning has an SCxxxx wiki page. High-value checks: SC2086 (unquoted), SC2155 (`local x=$(cmd)` masks exit status), SC2164 (`cd` without `|| exit`), SC2046, SC2068, SC2181 (check `$?` indirectly), SC2312 (optional: command substitution masks return values).
- Config `.shellcheckrc`: `enable=all` minus noisy optional checks; `# shellcheck disable=SCxxxx` must carry a reason comment.
- Verdict: **ADOPT**, zero warnings in CI.

**shfmt** (https://github.com/mvdan/sh) — formatter. Flags matching Google style: `shfmt -i 2 -ci -bn -sr` (or put them in `.editorconfig`). Verdict: **ADOPT**.

**Strict mode caveats** (BashFAQ/105 https://mywiki.wooledge.org/BashFAQ/105; Bash manual https://www.gnu.org/software/bash/manual/bash.html#The-Set-Builtin)
- `set -euo pipefail` is the baseline, but: `set -e` is ignored inside functions called from `if`, `&&`, `||` and in command substitutions unless `shopt -s inherit_errexit` (bash ≥ 4.4); `local x=$(cmd)` hides failures (split declaration and assignment); `pipefail` turns `cmd | head -1` into a SIGPIPE failure; `((i++))` returns 1 when `i` was 0; `set -u` breaks `"${arr[@]}"` on empty arrays in bash < 4.4 (macOS ships 3.2 — scripts meant for macOS must handle this); `grep` exit 1 on no match kills the script.
- Rule: use strict mode, add `shopt -s inherit_errexit` when targeting bash ≥ 4.4, handle expected non-zero exits explicitly (`if ! grep -q ...; then`), add an `ERR`/`EXIT` trap for cleanup of temp dirs (`mktemp -d` + `trap 'rm -rf "$tmp"' EXIT`).
- Verdict: **ADOPT** with caveats written into the agent brief.

**bats-core** (https://github.com/bats-core/bats-core) — test framework for Bash scripts that are kept rather than rewritten. Verdict: **ADAPT** — only for scripts that live long.

### E. Python (small scripts only)

**PEP 8 / PEP 20** (https://peps.python.org/pep-0008/, https://peps.python.org/pep-0020/) — style and the Zen ("explicit is better than implicit", "errors should never pass silently", "flat is better than nested"). Formatting is delegated to `ruff format`. Verdict: **ADOPT** via ruff.

**Google Python Style Guide** (https://google.github.io/styleguide/pyguide.html) — no bare `except:`, no mutable default arguments, `if __name__ == "__main__": main()`, docstrings for public functions, type annotations on public APIs. Verdict: **ADOPT** the listed rules.

**Ruff** (https://docs.astral.sh/ruff/, default rules https://docs.astral.sh/ruff/default-rules/) — linter + formatter. v0.15.0 added range suppressions and stabilized RUF103/RUF104 (suppression-comment checks) (https://astral.sh/blog/ruff-v0.15.0). The current default rule page lists ~408 rules across 34 linters (B, UP, SIM, RUF, PL, TRY, etc.); a secondary source says the expanded default became stable in v0.16.0 (2026-07) — release attribution unverified.
- AI-slop-relevant rules: `BLE001` (blind `except Exception`), `S110` (`try/except/pass`), `E722` (bare except), `TRY300/TRY400`, `RUF100` (unused `noqa`), `ERA001` (commented-out code), `PLR0913` (too many args), `C901` (complexity), `ARG001` (unused argument), `F401` (unused import).
- Verdict: **ADOPT**.

**Type hints + uv scripts** (typing https://typing.python.org/, PEP 723 https://peps.python.org/pep-0723/, uv scripts https://docs.astral.sh/uv/guides/scripts/) — single-file scripts declare deps inline (`# /// script` block with `requires-python` and `dependencies`), shebang `#!/usr/bin/env -S uv run --script`, lock with `uv lock --script`. Type checker: `mypy --strict` or `pyright`; Astral's `ty` (https://docs.astral.sh/ty/) — maturity status unverified. Verdict: **ADOPT** PEP 723 + uv; type checker of choice in strict mode.

### F. Helm, YAML, Kubernetes manifests, GitHub Actions

**Helm Chart Best Practices** (https://helm.sh/docs/chart_best_practices/) — conventions, values, templates, dependencies, labels, pods, CRDs, RBAC. Helm 4 is current (changelog https://helm.sh/docs/changelog; some best-practice pages are not yet updated for Helm 4).
- Rules: values keys camelCase, flat over nested where possible; every value documented in `values.yaml` with a comment; templates named `{{ include "chart.fullname" . }}`, defined templates namespaced by chart name; standard labels `app.kubernetes.io/{name,instance,version,component,part-of,managed-by}`, `helm.sh/chart`; selectors use only immutable labels; image as `repository` + `tag` (+ `digest`); `quote` strings; use `include` + `nindent`, not `template`; `required` for mandatory values with a message that tells the user what to set; CRDs in `crds/` or a separate chart; no hard-coded namespaces (`{{ .Release.Namespace }}`).
- Verdict: **ADOPT**.

**values.schema.json** (https://helm.sh/docs/topics/charts/#schema-files) — JSON Schema validated on `install`, `upgrade`, `lint`, `template`. Catches typos in values (`additionalProperties: false`) and hallucinated keys. Cozystack already ships schemas per app. Verdict: **ADOPT** for every chart; generate with `helm-schema`/`cozyvalues-gen`-style tools but review by hand.

**helm lint / chart-testing (ct) / helm-unittest / helm-docs** — `helm lint --strict` (https://helm.sh/docs/helm/helm_lint/); `ct lint` checks version bumps, maintainers, YAML lint across changed charts, `ct install` installs in a kind/live cluster (https://github.com/helm/chart-testing); `helm-unittest` for template assertions (https://github.com/helm-unittest/helm-unittest); `helm-docs` generates README tables from values comments (https://github.com/norwoodj/helm-docs). Verdict: **ADOPT** lint + unittest; `ct install` on the workshop cluster, not on the Mac.

**kubeconform** (https://github.com/yannh/kubeconform) — validates rendered manifests against Kubernetes OpenAPI schemas, plus CRD schemas (Datree catalog or our own extracted with `openapi2jsonschema`). Use `-strict` to reject unknown fields. Verdict: **ADOPT** — the most effective guard against hallucinated fields in manifests.

**yamllint** (https://yamllint.readthedocs.io/) — syntax and style: duplicate keys, truthy values (`yes/no`), indentation, line length. Run on non-template YAML only (Helm templates are not valid YAML). Verdict: **ADOPT**.

**kube-linter / Polaris** (https://github.com/stackrox/kube-linter, https://github.com/FairwindsOps/polaris) — best-practice checks on rendered manifests (no `latest` tag, resources set, `runAsNonRoot`, probes, read-only root FS, no privileged). Overlap is large; pick one. Verdict: **ADOPT kube-linter** (CLI-first, annotations for justified exceptions); Polaris optional as an in-cluster audit.

**actionlint** (https://github.com/rhysd/actionlint) — type-checks GitHub Actions workflows, runs ShellCheck on `run:` blocks. Verdict: **ADOPT** (security-oriented `zizmor` belongs to research file 06).

### G. Markdown and docs

**markdownlint / markdownlint-cli2** (https://github.com/DavidAnson/markdownlint, https://github.com/DavidAnson/markdownlint-cli2) — structural rules (heading levels, list style, fenced code language, no bare URLs). Disable MD013 (line length) for prose. Verdict: **ADOPT**.

**Vale** (https://vale.sh) — prose linter with style packages (Google, Microsoft, write-good, proselint) and project vocabularies (`accept.txt` for "Cozystack", "Talos"). Catches filler words, passive overuse, weasel words; in our case also "AI prose slop" via custom rules (e.g. "delve", "seamless", "robust", "leverage"). Verdict: **ADOPT** for EN docs; RU prose stays human/Claude-edited.

**lychee** (https://github.com/lycheeverse/lychee) — link checker for docs and READMEs. Verdict: **ADOPT** in CI (cached, non-blocking on external flakiness).

**Google developer documentation style guide** (https://developers.google.com/style) — base style for Vale's Google package. Verdict: **ADOPT** as the EN docs reference.

### H. Research 2023–2026 on LLM-generated code quality ("AI slop")

**GitClear, AI Copilot Code Quality 2025** (https://www.gitclear.com/ai_assistant_code_quality_2025_research) — 211M changed lines 2020–2024: duplicated blocks (≥5 lines) up ~8x in 2024; copy/pasted lines exceeded moved (refactored) lines for the first time. A later GitClear report covering 2023–2026 reports moved code falling to 3.8% of changed lines (via https://thenewstack.io/ai-coding-duplication-rose/). Vendor research. Implication: **duplication detection must be a blocking CI gate**. Verdict: **ADOPT** the conclusion.

**Huang et al., "More Code, Less Reuse" (MSR 2026)** (https://arxiv.org/abs/2601.21276) — agent-authored PRs miss reuse opportunities and carry more redundancy than human PRs, while reviewers rate them more positively. Implication: reviewers (human or model) need an explicit "does this already exist in the repo?" step. Verdict: **ADOPT**.

**Paul, Zhu, Bayley, "Investigating the Smells of LLM Generated Code"** (https://arxiv.org/abs/2510.03029) — smell increases vs reference solutions of 42–85% depending on model. **Velasco et al.** (https://arxiv.org/abs/2412.18989, https://arxiv.org/abs/2511.15817) — LLMs have measurable smell propensity; correctness benchmarks ignore it. **Zhu, Tsantalis, Rigby, "AI-Generated Smells"** (https://arxiv.org/abs/2605.02741) — more capable models produce more bloated and coupled code; code volume nearly predicts structural degradation; detailed prompting does not prevent it. Implication: **diff size is a quality signal**; agents should be told to minimize lines added and CI should report net LOC. Verdict: **ADOPT**.

**Spracklen et al., package hallucinations (USENIX Security 2025)** (https://www.usenix.org/conference/usenixsecurity25/presentation/spracklen) — 576k samples from 16 models: ~5.2% hallucinated packages for commercial models, ~21.7% for open models; 43% of hallucinated names repeat across runs ("slopsquatting"). Implication: every new dependency must be verified to exist and be the intended one. Verdict: **ADOPT** (details in research file 06).

**Baltes, Cheong, Treude, "An Endless Stream of AI Slop"** (https://arxiv.org/abs/2603.27249) — 1,154 developer posts coded into review friction, quality degradation, systemic forces. Useful vocabulary; not a detector. Verdict: **ADAPT**.

**DORA 2024** (https://dora.dev/research/2024/dora-report/) — AI adoption correlated with slightly better perceived code quality but lower delivery stability. **METR 2025** (https://metr.org/blog/2025-07-10-early-2025-ai-experienced-os-dev-study/) — experienced OSS developers were 19% slower with AI tools while believing they were faster. Implication: perceived quality is not evidence; measure. Verdict: **ADOPT** as rationale.

**Practitioner slop catalogs** (Anaconda "Deslopping AI code" https://www.anaconda.com/blog/deslopping-ai-code; https://dev.to/d3lm/what-makes-ai-generated-code-slop-40on) — recurring patterns: restating comments, defensive validation of already-typed inputs, try/catch around everything, leftover code from earlier attempts, generic TODOs, unnecessary wrappers, success-only logging. No validated detector benchmark exists (as of the research date). Verdict: **ADAPT** — use as review-prompt checklist, back each item with a deterministic linter where possible.

**jscpd** (https://github.com/kucherenko/jscpd) — copy/paste detector for 150+ languages (Go, TS, YAML, Bash, Python) with thresholds and CI reporters. **dupl** (golangci) for Go AST-level clones. Verdict: **ADOPT** both: `dupl` inside golangci, `jscpd` across the repo on the diff.

---

## Synthesis

Rules are grouped: general (G), Go (GO), TypeScript (TS), Bash (SH), Python (PY), Helm/YAML (HY), docs (DOC), AI-slop gates (AI). Each rule states how an agent or CI verifies it.

### General rules

**G1. Names say what a thing is in the domain, with length proportional to scope.** No `data`, `info`, `result2`, `tmp`, `helper`, `manager`, `util`, `common`, `misc` packages/files/types.
- Bad: `func processData(d *Data) (*Result, error)` in `pkg/utils/helpers.go`
- Good: `func renderTenantNamespace(t *v1alpha1.Tenant) (*corev1.Namespace, error)` in `internal/tenant/namespace.go`
- Verify: `revive` `var-naming`; a CI grep failing on `/(utils?|helpers?|common|misc)/` package paths and `func (process|handle|do)(Data|Info|Stuff)\b`; review prompt.

**G2. Functions are as long as one idea, not shorter.** Split when a piece has its own name and can be understood alone; never split into chains of 3-line functions that must be read together. Cap cognitive complexity, not line count.
- Verify: `gocognit` ≤ 20, `nestif` ≤ 4 (Go); Biome `noExcessiveCognitiveComplexity` / ESLint `complexity`; ruff `C901` ≤ 10. Line-count linters (`funlen`) off or generous (≥ 100 lines).

**G3. Deep modules: the interface is smaller than the implementation.** No pass-through functions, no wrapper type whose methods forward one-to-one, no interface with a single implementation unless it is a real seam (test fake, plugin boundary, external system).
- Bad:
  ```go
  type SecretService interface{ Get(ctx context.Context, ns, name string) (*corev1.Secret, error) }
  type secretService struct{ c client.Client }
  func (s *secretService) Get(ctx context.Context, ns, name string) (*corev1.Secret, error) {
      var sec corev1.Secret
      return &sec, s.c.Get(ctx, client.ObjectKey{Namespace: ns, Name: name}, &sec)
  }
  ```
- Good: call `r.Get(ctx, key, &sec)` on the controller-runtime client directly; it already is the interface, and `fake.NewClientBuilder()` already is the test seam.
- Verify: `iface` (unused/identical interfaces), `unparam`, `deadcode`; review prompt: "for every new type/func, name the complexity it hides; if none, inline it".

**G4. Comments explain why, constraints and surprises; never restate the code.** Exported API gets a doc comment (contract, units, error cases). Delete comments that paraphrase the next line, section-banner comments, and change-log comments ("// Added X to fix Y").
- Bad: `// Increment retry counter` above `retries++`; `// Check if err is not nil` above `if err != nil`.
- Good: `// Requeue instead of returning the error: the API server returns 409 on every concurrent tenant update and backoff would delay status by minutes.`
- Verify: `revive exported`/`godoclint` for missing docs; review prompt flags restating comments; heuristic script: ratio of comment lines to code lines in the diff > 0.3 → manual look.

**G5. One error is handled once: either handled, or returned with context — never logged and returned, never swallowed.**
- Bad (Go): `if err != nil { log.Error(err, "failed"); return err }`; `_ = r.Status().Update(ctx, obj)`
- Bad (TS): `try { await save() } catch (e) { console.log(e) }`
- Good (Go): `return fmt.Errorf("update status of %s: %w", klog.KObj(obj), err)`
- Good (TS): let it propagate, or `catch (e) { throw new SaveError("save profile", { cause: e }) }`
- Verify: `errcheck`, `nilerr`, `nilnesserr`, `errorlint`; TS `no-floating-promises`, `no-empty` / Biome `noEmptyBlockStatements`, `@typescript-eslint/only-throw-error`; ruff `BLE001`, `S110`, `E722`; ShellCheck SC2155 + grep for `|| true` without a comment.

**G6. Validate at the boundary, trust inside.** Inputs from users, network, files, CR specs and env are validated once at entry (CRD schema/webhook, `values.schema.json`, zod/valibot at fetch boundary, cobra `Args`/`PreRunE`). Internal functions don't re-check types the compiler guarantees.
- Bad (TS): `function total(items: Item[]) { if (!items || !Array.isArray(items)) return 0; ... }`
- Good: `function total(items: readonly Item[]): number { return items.reduce(...) }`
- Verify: `@typescript-eslint/no-unnecessary-condition`, Biome `noUnnecessaryConditions`; staticcheck SA4xxx dead-condition checks; review prompt.

**G7. Errors and user-facing messages say what happened, to what, and what to do.**
- Bad: `Error: invalid input`; `failed to process request`
- Good: `tenant "acme": spec.quota.cpu "4x" is not a quantity (example: "4" or "500m")`
- Go error strings: lowercase, no trailing punctuation, context first, no "failed to"/"error:" prefixes (k8s logging guide). Log messages: capitalized, past tense, no period, constant text + key/values.
- Verify: `staticcheck ST1005`, `revive error-strings`; `logcheck`/`loggercheck`/`sloglint`; grep for `"failed to ` in `fmt.Errorf`.

**G8. No speculative generality.** No options, flags, config keys, interfaces, generics or plugin points without a current caller. Add the second implementation when it exists.
- Verify: `unparam` (always-same arguments), `unused`, `deadcode`, `knip`; ruff `ARG001`; review prompt "which caller uses this parameter today?".

**G9. Duplication of knowledge is removed; duplication of text may stay until the third occurrence (AHA / Rule of Three).** Before writing a helper, search the repo for an existing one.
- Verify: `dupl` (threshold 100 tokens) and `jscpd --min-lines 10 --threshold 3` on the diff; agent brief requires `rg` for similar names before adding helpers; reviewer prompt asks "does this already exist?" (MSR 2026 finding).

**G10. Small diffs; refactoring and behaviour changes in separate commits (Tidy First, Refactoring).** Incidental tidying is limited to the code being touched.
- Verify: CI reports net added lines per PR and flags > 400 for split; commit messages typed `refactor:` must not change tests' expected values (script: diff of `*_test.go`/`*.test.ts` assertions in refactor commits).

**G11. No placeholders in finished work.** No `TODO: implement`, `panic("not implemented")`, `throw new Error("Not implemented")`, `return nil // stub`, hard-coded fake data, `pass` bodies. A `TODO` must reference an issue: `// TODO(#123): ...`.
- Verify: `godox` configured to fail on `FIXME|XXX|HACK`; `forbidigo` patterns `^panic\("(not implemented|unimplemented|TODO)`; CI grep for `TODO(?!\(#\d+\))`, `Not implemented`, `NotImplementedError`; mutation testing (file 04) catches fake implementations that pass weak tests.

**G12. Suppressions are specific and justified.**
- Bad: `//nolint`, `// eslint-disable-next-line`, `# noqa`, `# shellcheck disable=SC2086`
- Good: `//nolint:gosec // G204: command is a fixed kubectl binary path, args come from a typed enum`
- Verify: `nolintlint` (`require-explanation: true`, `require-specific: true`); ESLint `--report-unused-disable-directives` + `@eslint-community/eslint-comments/require-description`; ruff `RUF100`, `PGH004`; ShellCheck disables checked by grep for trailing reason.

**G13. Tests are never weakened to pass.** No `t.Skip`, `it.skip`, `.only`, `xit`, commented-out tests, loosened assertions, or deleted cases without an explicit, reviewed reason.
- Verify: `forbidigo` on `t.Skip(` outside `testing.Short()` guards; `eslint-plugin-playwright no-skipped-test/no-focused-test`, `@vitest/eslint-plugin no-disabled-tests`, Playwright `forbidOnly`; CI diff check: count of test cases must not decrease without a `tests-removed:` trailer.

### Go rules

**GO1. Errors.** Wrap with `%w` at the end and context first; compare with `errors.Is/As`; sentinel `ErrX` only when callers branch; error types end in `Error`; don't `panic` outside `main`/init-time programming errors.
- Bad: `if err.Error() == "not found"`; `fmt.Errorf("Failed to get pod: %v.", err)`
- Good: `if apierrors.IsNotFound(err)`; `fmt.Errorf("get pod %s: %w", key, err)`
- Verify: `errorlint`, `errname`, `staticcheck ST1005`, `revive error-strings`, `forbidigo` on `panic(` in non-main packages.

**GO2. Context.** `ctx context.Context` is the first parameter, flows from the entry point, is never stored in structs, never replaced by `context.Background()`/`TODO()` below `main`/tests. HTTP requests use `NewRequestWithContext`.
- Verify: `contextcheck`, `containedctx`, `noctx`, `fatcontext`, `usetesting` (prefers `t.Context()`).

**GO3. Logging.** Operators: `log := log.FromContext(ctx)`; `log.Info("Created Deployment", "deployment", klog.KObj(dep))`; `V(1+)` for debug; no `fmt.Println`, no global logger. CLIs/TUIs: `log/slog` with the same discipline; user output goes to stdout via the command, diagnostics to stderr.
- Verify: `loggercheck`, `sloglint` (`kv-only` or `attr-only`, `static-msg`, `no-global: all`), `forbidigo` on `^fmt\.Print` in `internal/controller`.

**GO4. Reconcilers are level-based and idempotent.** No branching on event type, no `time.Sleep`, return error XOR `RequeueAfter`, `client.IgnoreNotFound` on Get, status via `metav1.Condition` with `ObservedGeneration`, owner references set, finalizer before external side effects.
- Bad: `if obj.CreationTimestamp.After(time.Now().Add(-time.Minute)) { /* "new object" path */ }`
- Good: compute desired state from spec, `controllerutil.CreateOrPatch`, set `Ready` condition from observed state.
- Verify: Kube API Linter for types; review prompt; envtest scenario that reconciles twice and asserts no diff (file 04).

**GO5. Interfaces live with the consumer and stay small.** Accept interfaces, return concrete types; compile-time assertion `var _ Iface = (*Impl)(nil)` where an implementation must satisfy a contract.
- Verify: `iface`, `interfacebloat` (max 5 methods), `ireturn` off (too noisy with k8s `client.Object`).

**GO6. Package layout.** `cmd/<binary>/main.go` only parses flags and calls `run(ctx) error`; logic in `internal/<domain>`; no `pkg/utils`. Exit only in `main`.
- Bad: `os.Exit(1)` inside `internal/cli/sync.go`
- Good: `func main() { if err := run(ctx); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(1) } }`
- Verify: `revive deep-exit`; `forbidigo` pattern `^os\.Exit$` with a path exclusion for `cmd/`; CI grep for directories named `utils`/`helpers`/`common`.

**GO7. Tests.** Plain `testing` + `cmp.Diff` (Ginkgo only where kubebuilder scaffolded it); table tests when cases share logic; failure messages `Func(in) = got, want want`; `t.Helper()`, `t.Parallel()` where safe; fakes over mocks (`fake.NewClientBuilder`, `envtest`); no sleeps, poll with `Eventually`/`wait.PollUntilContextTimeout`.
- Bad: `assert.True(t, ok)` with no message; `time.Sleep(2 * time.Second)`
- Good: `if diff := cmp.Diff(want, got); diff != "" { t.Errorf("render() mismatch (-want +got):\n%s", diff) }`
- Verify: `thelper`, `tparallel`, `testifylint` (if testify used), `ginkgolinter`, `usetesting`, `forbidigo` on `time\.Sleep` in `_test.go` (allow with justification).

**GO8. Modern Go.** Use stdlib replacements (`slices`, `maps`, `min/max`, `for i := range n`, `errors.Join`, `t.Context()`); no `ioutil`.
- Verify: `modernize`, `intrange`, `usestdlibvars`, `staticcheck` SA1019 (deprecated).

**S-Go. Recommended `.golangci.yml` (golangci-lint v2.15)**

```yaml
version: "2"

run:
  timeout: 5m
  tests: true

formatters:
  enable:
    - gofumpt        # stricter gofmt; removes style debates
    - goimports      # import grouping and pruning
  settings:
    goimports:
      local-prefixes: [github.com/cozystack, github.com/tym83]

linters:
  default: standard  # errcheck, govet, ineffassign, staticcheck, unused
  enable:
    # errors: swallowed, mis-compared, mis-wrapped
    - errorlint      # errors.Is/As, %w usage
    - nilerr         # returns nil while err != nil
    - nilnesserr     # returns a different (nil) error after checking err
    - errname        # ErrFoo / FooError naming
    - wrapcheck      # errors from other packages get context (see exclusions)
    # context and resources
    - contextcheck   # non-inherited context passed down
    - containedctx   # context stored in struct
    - fatcontext     # context grown in loops
    - noctx          # HTTP/SQL without context
    - bodyclose      # unclosed HTTP bodies
    # logging
    - loggercheck    # odd key/value pairs in logr/klog/zap
    - sloglint       # slog consistency
    # complexity and dead weight (anti-slop)
    - gocognit       # cognitive complexity, replaces line-count limits
    - nestif         # deep if nesting
    - dupl           # copy-pasted blocks
    - goconst        # repeated string literals that should be one constant
    - unparam        # parameters that always get the same value / unused results
    - unconvert      # needless conversions
    - wastedassign   # assignments never read
    - iface          # unused or duplicate interfaces
    - interfacebloat # interfaces with too many methods
    - forcetypeassert
    - exhaustive     # missing enum cases in switch
    - predeclared    # shadowing of len, new, error...
    # style and hygiene
    - revive         # golint successor; rule list below
    - gocritic       # broad style/perf diagnostics
    - misspell
    - dupword
    - godox          # FIXME/HACK/XXX must not land
    - forbidigo      # stubs, prints, sleeps, exits (patterns below)
    - nolintlint     # suppressions must be specific and explained
    - importas       # k8s import aliases
    - modernize      # modern stdlib idioms
    - intrange
    - usestdlibvars
    - perfsprint
    - gosec          # security subset; details in file 06
    # tests
    - thelper
    - tparallel
    - usetesting
    - testifylint
    - ginkgolinter
  settings:
    gocognit:
      min-complexity: 20
    nestif:
      min-complexity: 4
    dupl:
      threshold: 100
    goconst:
      min-len: 3
      min-occurrences: 3
    interfacebloat:
      max: 5
    godox:
      keywords: [FIXME, HACK, XXX]
    nolintlint:
      require-explanation: true
      require-specific: true
      allow-unused: false
    forbidigo:
      analyze-types: true
      forbid:
        - pattern: '^panic$'
          msg: "return an error; panic only in main or for programmer errors with a comment"
        - pattern: '^fmt\.Print(f|ln)?$'
          msg: "use the logger or cmd.OutOrStdout()"
        - pattern: '^os\.Exit$'
          msg: "exit only in cmd/*/main.go"
        - pattern: '^time\.Sleep$'
          msg: "use RequeueAfter, a ticker, or wait.PollUntilContextTimeout"
    sloglint:
      kv-only: true
      static-msg: true
      no-global: all
      context: scope
    wrapcheck:
      ignore-package-globs:
        - sigs.k8s.io/controller-runtime/*   # client errors are checked with apierrors.*
        - k8s.io/apimachinery/*
    importas:
      no-unaliased: true
      alias:
        - pkg: k8s.io/api/core/v1
          alias: corev1
        - pkg: k8s.io/api/apps/v1
          alias: appsv1
        - pkg: k8s.io/apimachinery/pkg/apis/meta/v1
          alias: metav1
        - pkg: k8s.io/apimachinery/pkg/api/errors
          alias: apierrors
        - pkg: sigs.k8s.io/controller-runtime
          alias: ctrl
    revive:
      rules:
        - name: exported
        - name: package-comments
        - name: var-naming
        - name: receiver-naming
        - name: error-strings
        - name: error-naming
        - name: error-return
        - name: context-as-argument
        - name: indent-error-flow
        - name: early-return
        - name: superfluous-else
        - name: unused-parameter
        - name: unexported-return
        - name: deep-exit
        - name: flag-parameter
        - name: confusing-naming
        - name: argument-limit
          arguments: [6]
        - name: redefines-builtin-id
    exhaustive:
      default-signifies-exhaustive: true
  exclusions:
    generated: strict
    presets: [std-error-handling, common-false-positives]
    rules:
      - path: _test\.go
        linters: [dupl, goconst, wrapcheck, forcetypeassert, gocognit]
      - path: ^cmd/
        linters: [forbidigo]
        text: "os.Exit|fmt.Print"
      - path: zz_generated
        linters: [all]
```

Deliberately not enabled, with reasons: `funlen`, `lll` (line/statement counts punish readable code; `gocognit` measures the real thing); `varnamelen` (short names are idiomatic in small scopes); `exhaustruct`/`exhaustruct_v5` (fights zero-value idioms and k8s types); `ireturn` (k8s returns `client.Object`); `err113` (forbids `fmt.Errorf` without wrapping — too strict, Google style allows it); `gochecknoinits` (kubebuilder registers schemes in `init`); `wsl_v5`, `nlreturn` (whitespace taste); `paralleltest` (envtest suites share one API server); `mnd` (noisy on ports and k8s constants); `godot` (low value; `godoclint` and `revive exported` already check doc comment form). For CRD repositories add `kubeapilinter` via `.custom-gcl.yml` and `golangci-lint custom`. Run `golangci-lint config verify` in CI so hallucinated keys in the config fail fast.

### TypeScript rules

**TS1. No `any`, no unchecked casts, no non-null `!` without a comment.** Parse untrusted data at the boundary into typed values.
- Bad: `const user = (await res.json()) as User;`
- Good: `const user = UserSchema.parse(await res.json());` (zod/valibot) or a hand-written type guard.
- Verify: `@typescript-eslint/no-explicit-any`, `no-unsafe-*`, `no-non-null-assertion`, `consistent-type-assertions` (`assertionStyle: "never"` in app code); Biome `noExplicitAny`, `noNonNullAssertion`.

**TS2. Every promise is awaited, returned, or explicitly `void`-ed with a reason.**
- Bad: `onClick={() => save(form)}` where `save` is async and errors vanish.
- Good: `onClick={() => void save(form).catch(showError)}`
- Verify: `no-floating-promises`, `no-misused-promises`; Biome `noFloatingPromises`, `noMisusedPromises`.

**TS3. Exhaustive unions instead of booleans and stringly types.**
- Bad: `{ loading: boolean; error?: string; data?: T }`
- Good: `type State<T> = { kind: "loading" } | { kind: "error"; error: Error } | { kind: "ready"; data: T }` + `switch` with `const _: never = s`.
- Verify: `switch-exhaustiveness-check`, `strict-boolean-expressions`.

**TS4. Named exports, feature folders, no barrels, no `utils.ts` grab-bags.**
- Verify: `import/no-default-export` (ESLint) or Biome `noDefaultExport`; Biome `noBarrelFile` / `noReExportAll`; `knip` for unused exports and files.

**TS5. Compiler is the first linter.** `tsc --noEmit` with the strict tsconfig below runs in CI; Vite does not type-check.

```jsonc
// tsconfig.json (Vite app)
{
  "compilerOptions": {
    "target": "ES2022",
    "module": "ESNext",
    "moduleResolution": "bundler",
    "lib": ["ES2022", "DOM", "DOM.Iterable"],
    "strict": true,
    "noUncheckedIndexedAccess": true,
    "exactOptionalPropertyTypes": true,
    "noImplicitOverride": true,
    "noImplicitReturns": true,
    "noFallthroughCasesInSwitch": true,
    "noPropertyAccessFromIndexSignature": true,
    "verbatimModuleSyntax": true,
    "isolatedModules": true,
    "erasableSyntaxOnly": true,
    "noEmit": true,
    "skipLibCheck": true,
    "types": ["vite/client"]
  },
  "include": ["src", "tests"]
}
```

**TS6. Toolchain choice (2026).**
- Small Vite sites and SPAs without custom lint plugins: **Biome 2.5** (format + lint, `recommended` + the type-aware nursery rules above) + `tsc --noEmit` + `knip`.
- React apps with real business logic, or where `no-unsafe-*`/`strict-boolean-expressions` matter: **ESLint flat config + typescript-eslint `strictTypeChecked` + `stylisticTypeChecked`**, Prettier or Biome as formatter only. Check typescript-eslint support for ESLint 10 and TS 7 before upgrading (unverified at research date).
- Oxlint with `--type-aware` (stable since 2026-07, requires TS 7): candidate replacement for ESLint where speed matters; evaluate rule coverage per project.

```js
// eslint.config.mjs (logic-heavy apps)
import js from "@eslint/js";
import tseslint from "typescript-eslint";
import playwright from "eslint-plugin-playwright";
import { defineConfig } from "eslint/config";

export default defineConfig(
  js.configs.recommended,
  tseslint.configs.strictTypeChecked,
  tseslint.configs.stylisticTypeChecked,
  {
    languageOptions: { parserOptions: { projectService: true } },
    linterOptions: { reportUnusedDisableDirectives: "error" },
    rules: {
      complexity: ["error", 15],
      "max-depth": ["error", 4],
      "no-console": ["error", { allow: ["warn", "error"] }],
      "@typescript-eslint/switch-exhaustiveness-check": "error",
      "@typescript-eslint/strict-boolean-expressions": "error",
      "@typescript-eslint/consistent-type-assertions": ["error", { assertionStyle: "never" }],
    },
  },
  { files: ["tests/e2e/**"], ...playwright.configs["flat/recommended"] },
);
```

```jsonc
// biome.json (small sites)
{
  "formatter": { "indentStyle": "space", "indentWidth": 2, "lineWidth": 100 },
  "linter": {
    "rules": {
      "recommended": true,
      "complexity": { "noExcessiveCognitiveComplexity": "error" },
      "suspicious": { "noExplicitAny": "error", "noConsole": "error" },
      "style": { "noNonNullAssertion": "error", "noDefaultExport": "error" },
      "performance": { "noBarrelFile": "error", "noReExportAll": "error" },
      "nursery": { "noFloatingPromises": "error", "noMisusedPromises": "error" }
    }
  }
}
```
(Biome rule group placement changes between minors — run `biome migrate` and check names against the installed version; group for the type-aware rules is unverified for 2.5.)

### Bash rules

**SH1. Bash is for glue under ~100 lines.** Longer scripts, or scripts that parse JSON/YAML beyond a `jq`/`yq` one-liner, are rewritten in Go or Python.
- Verify: CI `wc -l` check on `*.sh` > 150 → warning; review prompt.

**SH2. Header and strict mode with known caveats.**
```bash
#!/usr/bin/env bash
# Rotate the workshop kubeconfig secret and print the new expiry.
set -Eeuo pipefail
shopt -s inherit_errexit 2>/dev/null || true  # bash >= 4.4; macOS bash 3.2 lacks it

main() {
  local tmp
  tmp="$(mktemp -d)"
  trap 'rm -rf -- "${tmp}"' EXIT
  ...
}
main "$@"
```
- Bad: `local out=$(kubectl get ...)` (masks failure, SC2155); `cd "$dir"; rm -rf *` (SC2164); `for f in $(ls *.yaml)`.
- Good: `local out; out="$(kubectl --context "${ctx}" get ...)"`; `cd -- "${dir}" || exit`; `for f in ./*.yaml; do`.
- Verify: `shellcheck -o all` (minus `require-variable-braces` if undesired) with zero findings; `shfmt -d -i 2 -ci -bn -sr`; actionlint for inline `run:` blocks.

**SH3. Expected non-zero exits are explicit.** `if ! grep -q ...; then`, `kubectl get ... --ignore-not-found`, never a bare `|| true` without a comment.
- Verify: grep for `\|\| true$` without trailing `#` comment.

### Python rules

**PY1. Scripts are self-contained uv scripts with types.**
```python
#!/usr/bin/env -S uv run --script
# /// script
# requires-python = ">=3.12"
# dependencies = ["httpx>=0.27"]
# ///
"""Export GA4 sessions per landing page to CSV."""

def main() -> int:
    ...
    return 0

if __name__ == "__main__":
    raise SystemExit(main())
```
- Verify: `ruff check` + `ruff format --check`; `mypy --strict` or `pyright --strict` on the file.

**PY2. ruff config.**
```toml
# ruff.toml
target-version = "py312"
line-length = 100
[lint]
extend-select = ["B", "UP", "SIM", "RUF", "BLE", "S110", "TRY", "ERA", "ARG", "C90", "PL", "PTH", "ANN"]
ignore = ["PLR2004"]  # magic numbers: noisy in scripts
[lint.mccabe]
max-complexity = 10
```
(With ruff's expanded defaults, `extend-select` keeps the list additive rather than replacing defaults.)
- Bad: `except Exception: pass`; `def f(x, cache={})`
- Good: `except httpx.HTTPStatusError as e: raise SystemExit(f"GA4 API returned {e.response.status_code} for {url}") from e`

### Helm, YAML, Kubernetes rules

**HY1. Every chart has a strict `values.schema.json`, and every value has a comment.**
- Bad: `values.yaml` key `replicaCount: 1` with no schema; typo `replicacount: 3` silently ignored.
- Good: schema with `"additionalProperties": false`, `"type": "integer", "minimum": 1`, description copied from the comment.
- Verify: `helm lint --strict`; `helm template` with a fixture containing an unknown key must fail (helm-unittest `failedTemplate`).

**HY2. Rendered output is validated against real schemas.**
- Verify: `helm template . -f ci/*.yaml | kubeconform -strict -summary -schema-location default -schema-location 'crds/{{.ResourceKind}}_{{.ResourceAPIVersion}}.json'`; `kube-linter lint` on the same output; `yamllint` on non-template YAML; `ct lint` for version bumps.

**HY3. Templates stay readable.** One resource per template file named after the kind (`deployment.yaml`); helpers in `_helpers.tpl` prefixed with the chart name; `include ... | nindent`; `required "set .Values.host to the public hostname" .Values.host`; no logic deeper than two nested `if`/`range` — move it to a helper or to the operator.
- Verify: helm-unittest per template; review prompt; CI grep counting nested `{{- if` depth > 2.

**HY4. Labels and images.** Standard `app.kubernetes.io/*` labels; selectors only `name` + `instance`; images by `repository` + `tag` (+ `digest`), never `latest`.
- Verify: kube-linter `latest-tag`, `required-label-*` checks.

### Docs rules

**DOC1. Markdown is linted, prose is linted, links are checked.** `markdownlint-cli2` (MD013 off), Vale with the Google package + project vocabulary + a custom `AISlop` rule set (e.g. "delve", "seamless", "robust", "leverage", "it's important to note", "In conclusion"), `lychee` for links.
- Verify: three CI jobs; Vale level `error` for project terms, `warning` for style.

### AI-slop gates (agent brief + CI)

**AI1. Detection matrix — every slop pattern has a deterministic check where one exists.**

| Pattern | Go | TypeScript | Bash/Python/YAML | Fallback |
|---|---|---|---|---|
| Restating / excessive comments | — | — | — | review prompt; comment-ratio heuristic on diff |
| Defensive checks on impossible states | staticcheck SA4xxx, `nilnesserr` | `no-unnecessary-condition`, Biome `noUnnecessaryConditions` | ruff `SIM`, `PLR` | review prompt |
| Swallowed errors | `errcheck`, `nilerr`, `errorlint` | `no-floating-promises`, `no-empty`, `noUselessCatch` | ruff `BLE001`/`S110`/`E722`; SC2155; `|| true` grep | — |
| Dead abstractions / speculative generality | `unparam`, `unused`, `iface`, `deadcode` | `knip`, `no-unused-vars` | ruff `ARG`, `F401` | review prompt (G3/G8) |
| Wrapper layer replacing the core | `iface`, `interfacebloat` | — | — | review prompt; architecture tests (file 01) |
| Stubs / fake implementations | `forbidigo`, `godox` | grep `Not implemented`, `throw new Error("TODO` | grep `NotImplementedError`, `pass$` | mutation testing (file 04) |
| Duplicated helpers | `dupl` | `jscpd` | `jscpd` | "does it already exist?" prompt |
| Hallucinated APIs | compile + `go vet` | `tsc --noEmit` | `kubeconform -strict`, `helm lint --strict`, schema | — |
| Hallucinated / new dependencies | `go mod tidy -diff`, `depguard`/`gomodguard_v2` | lockfile diff, `knip` unlisted deps | uv lock diff | existence + provenance check (file 06) |
| Weakened tests | `forbidigo` `t.Skip` | `no-skipped-test`, `no-disabled-tests`, `forbidOnly` | test-count diff | — |
| Blanket suppressions | `nolintlint` | `reportUnusedDisableDirectives`, `eslint-comments/require-description` | `RUF100`, `PGH004`, shellcheck-disable grep | — |
| Bloat (volume) | net LOC report | net LOC report | net LOC report | split PR > 400 lines |
| Hallucinated config keys | `golangci-lint config verify` | Biome/ESLint config schema | yamllint + JSON Schema for CI YAML, actionlint | — |

**AI2. Review prompt for agent-written diffs** (run by a second model or human; each item answered with file:line evidence):
1. For each new function, type, interface, file: what complexity does it hide? If "none", inline it.
2. Does an equivalent helper already exist in the repo (search by verb and noun)?
3. Which comments restate the next line? Delete them. Which non-obvious decisions lack a "why"?
4. Which checks guard states the types already exclude?
5. Where is an error caught and not handled, or logged and returned?
6. Is anything stubbed, hard-coded, mocked in production code, or marked TODO without an issue?
7. Were any tests skipped, removed, or loosened? Were lint rules disabled?
8. Does every new dependency exist, and is it the canonical package?
9. Is the diff the smallest that does the job? What can be deleted?
10. Do error and log messages follow G7?

**AI3. Agent brief excerpt (to embed in CLAUDE.md/AGENTS.md of each repo).** "Prefer editing existing code over adding layers. Search before writing a helper. Add no option, interface or abstraction without a current caller. Comments explain why. Never swallow errors, never log-and-return. Never skip, delete or weaken a test, never add a blanket `nolint`/`eslint-disable`. Run the repo's linters and tests before declaring done, and report their output."

---

## Gaps and disagreements

1. **Function length (Martin vs Ousterhout).** Clean Code pushes very short functions; APOSD argues this creates shallow, entangled methods; the 2024–2025 debate did not converge. Recommendation: limit cognitive complexity (`gocognit` 20, ESLint `complexity` 15, ruff `C901` 10) and nesting, not line count; split only when the extracted piece has an independent name and meaning.

2. **Comments.** Clean Code treats comments as failures; APOSD and Google style require interface comments and "why" comments. Recommendation: mandatory doc comments on exported API, "why" comments for non-obvious decisions, zero restating comments. LLMs over-comment, so the practical gate is deletion, not addition.

3. **DRY vs AHA.** Pragmatic Programmer's DRY (knowledge) is compatible with Metz/Dodds (don't abstract text prematurely); naive DRY is not. GitClear and MSR 2026 show agents err toward duplication, not over-abstraction, while Zhu et al. show agents also over-couple. Recommendation: block clone blocks via `dupl`/`jscpd`, but in review require that a new shared helper encode one concept; inline wrong abstractions.

4. **Error wrapping everywhere.** `wrapcheck` demands context on every cross-package error; Google style says add context only when it adds information; Kubernetes says don't prefix with "failed to". Recommendation: enable `wrapcheck` with controller-runtime/apimachinery ignored, and forbid "failed to" prefixes by grep.

5. **`err113` (no dynamic errors) vs `fmt.Errorf`.** Uber and Google both allow `fmt.Errorf` with `%w`. Recommendation: keep `err113` off; require sentinels only where callers branch.

6. **Testing style.** Google Go style discourages assertion libraries; kubebuilder scaffolds Ginkgo/Gomega and much of the ecosystem uses testify. Recommendation: plain `testing` + `cmp` for new packages; keep Ginkgo in scaffolded envtest suites; `testifylint`/`ginkgolinter` where those libraries exist. Do not mix within one package.

7. **Biome vs ESLint+typescript-eslint vs Oxlint.** Biome is one fast tool but covers only part of typescript-eslint's type-aware rules; ESLint 10 + typescript-eslint is the most complete but slow and has unverified TS 7 / ESLint 10 compatibility at research date; Oxlint type-aware is stable but requires TS 7. Recommendation: Biome for small sites, typescript-eslint `strictTypeChecked` for logic-heavy apps, re-evaluate Oxlint in Q1 2027.

8. **`set -e`.** Many experts (BashFAQ/105) advise against relying on it; Google's guide does not mandate it. Recommendation: use `set -Eeuo pipefail` as a safety net plus explicit checks for expected failures, and keep scripts short enough that its edge cases are visible.

9. **Line length.** `lll`/`golines` vs "no limit" in Go (gofmt has none); Biome/Prettier default 80–100 in TS. Recommendation: no Go line limit; 100 in TS/Python formatters; never wrap manually what the formatter owns.

10. **Ruff defaults.** Ruff's default rule set expanded sharply (≈408 rules on the current default-rules page); release attribution to v0.16.0 is from a secondary source. Recommendation: use `extend-select` so the config stays additive and pin the ruff version per repo.

11. **Measuring "slop".** No validated benchmark exists for detecting over-commenting or defensive bloat automatically (as of 2026-12); practitioner detectors use unsourced thresholds. Recommendation: deterministic linters for everything they cover (table AI1), a fixed review prompt for the rest, and track per-PR metrics (net LOC, clone count, suppression count, complexity delta) to calibrate thresholds on the owner's repos before making them blocking.

12. **Unverified items to recheck before the framework ships:** typescript-eslint v8 support for ESLint 10 and TS 7; Biome 2.5 rule group names for type-aware rules; Oxlint type-aware rule count; ruff version that made expanded defaults stable; `ty` maturity; Helm 4 changes to `helm lint` behaviour.

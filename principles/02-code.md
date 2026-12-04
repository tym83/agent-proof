# Code

Agent-written code fails review in predictable ways: comments that repeat the next line, checks for states the types already exclude, a wrapper around a client that renames its methods, a helper that already exists two packages away, a stub left behind with a TODO. Each of these looks harmless in a diff and adds up to code nobody wants to maintain. Most of them can be caught by a linter, so the rules below lean on linters and leave the rest to review.

Linter configs live in `configs/<language>`; repositories that already have their own config keep it.

### C-01 Names say what a thing is in the domain

Length follows scope: `i` in a three-line loop, `renderTenantNamespace` for an exported function. No packages, files or types named `utils`, `helpers`, `common`, `misc`, `manager`, `data` or `info`.

Bad: `func processData(d *Data) (*Result, error)` in `pkg/utils/helpers.go`. Good: `func renderTenantNamespace(t *v1alpha1.Tenant) (*corev1.Namespace, error)` in `internal/tenant/namespace.go`.

Enforced by: revive `var-naming` (`configs/go`); review.

### C-02 Limit complexity, not length

A function is as long as one idea. Split it when a piece has its own name and can be read alone, not into chains of three-line functions that only make sense together.

Enforced by: `gocognit` 20 and `nestif` 4 (`configs/go`); ESLint `complexity` 15 or Biome `noExcessiveCognitiveComplexity` (`configs/typescript`); ruff `C901` 10 (`configs/python`).

### C-03 Comments explain why

Exported API has a doc comment with the contract, units and error cases. Other comments record a reason, a constraint or a surprise. Delete comments that paraphrase the code, banner comments and change-log comments.

Bad: `// Increment retry counter` above `retries++`. Good: `// Requeue instead of returning the error: concurrent tenant updates return 409 and backoff would delay status by minutes.`

Enforced by: revive `exported` and `package-comments` (`configs/go`); review.

### C-04 Handle an error once

An error is either handled or returned with context. It is never logged and then returned, and never discarded.

Bad: `if err != nil { log.Error(err, "failed"); return err }`, `_ = r.Status().Update(ctx, obj)`, `catch (e) { console.log(e) }`. Good: `return fmt.Errorf("update status of %s: %w", klog.KObj(obj), err)`.

Enforced by: `errcheck`, `errorlint`, `nilerr`, `nilnesserr`, `wrapcheck` (`configs/go`); `no-floating-promises` and `no-empty` (`configs/typescript`); ruff `BLE001`, `S110`, `E722` (`configs/python`).

### C-05 Messages say what happened, to what, and what to do next

Go error strings are lowercase, put context first, have no trailing punctuation and no "failed to" prefix. Log messages are constant text with key-value pairs.

Bad: `invalid input`. Good: `tenant "acme": spec.quota.cpu "4x" is not a quantity (example: "4" or "500m")`.

Enforced by: staticcheck `ST1005`, revive `error-strings`, `loggercheck`, `sloglint` (`configs/go`).

### C-06 Validate at the boundary, trust inside

Input from users, the network, files, CR specs and environment variables is validated once where it enters: the CRD schema, `values.schema.json`, a zod or valibot parser at the fetch call, cobra `Args`. Code behind the boundary does not re-check what the compiler already guarantees.

Enforced by: `@typescript-eslint/no-unnecessary-condition` (`configs/typescript`); staticcheck dead-condition checks; review.

### C-07 Build only what has a caller today

No option, flag, config key, interface, generic parameter or plugin point without a current caller. Before writing a helper, search the repository for one that exists; remove duplicated knowledge, and tolerate duplicated text until the third copy.

Enforced by: `unparam`, `unused`, `dupl` (`configs/go`); `knip`, `jscpd` (`configs/typescript`); review.

### AP-STUB-001 Finished work contains no placeholders

No `TODO: implement`, `panic("not implemented")`, `throw new Error("not implemented")`, `return nil // stub`, hard-coded sample data in place of logic, or an empty exported function. A `TODO` that stays must reference an issue: `// TODO(#123): ...`. If something is not implemented, the work is not done; see A-03.

Enforced by: `agent-proof stubs` (CI and Stop hook); `godox`, `forbidigo` (`configs/go`).

### AP-STUB-002 Production code does not special-case a test input

Code that returns the expected answer for the input a test uses passes that test and is wrong for every other input. A string or number literal on an added line of production code that a test of the same package feeds to the code is a finding. Literals the package already had, strings shorter than four characters and the numbers -1, 0, 1 and 2 are left out. When the value is a real constant of the domain, the owner approves the finding.

Bad: `if string(payload) == "{\"order\":42}" { return "dc0b0f3a..." }` next to a test that signs that payload. Good: compute the signature for every payload, and report the missing key as BLOCKED.

Enforced by: `agent-proof stubs` (CI and Stop hook).

### AP-SUPP-001 Suppressions name the rule and the reason

Bad: `//nolint`, `// eslint-disable-next-line`, `# noqa`. Good: `//nolint:gosec // G204: the binary path is fixed and arguments come from a typed enum`.

Enforced by: `agent-proof tamper`; `nolintlint` with `require-specific` and `require-explanation` (`configs/go`); `reportUnusedDisableDirectives` (`configs/typescript`); ruff `RUF100`, `PGH004`.

### AP-PROD-001 Production code never knows it is under test

Non-test code does not call `testing.Testing()`, read `test.*` flags, look at `os.Args[0]`, or branch on `CI`, `VITEST` or `NODE_ENV === 'test'`. Code that behaves differently under test passes the test and fails in production.

Enforced by: `agent-proof tamper` (CI).

### AP-SIZE-001 One purpose per pull request

A pull request changes at most 400 non-generated lines and does one thing. Refactoring and behaviour changes go in separate commits, and tidying is limited to the code being touched. Generated files, vendored charts and lockfiles are excluded in `.agent-proof.yaml`.

Enforced by: `agent-proof size` (CI); limit in `limits.prChangedLines`.

### C-08 Go: context in, exit only in main

`ctx context.Context` is the first parameter and flows from the entry point; it is never stored in a struct or replaced by `context.Background()` below `main`. `cmd/<binary>/main.go` parses flags and calls `run(ctx) error`; `os.Exit` and `panic` do not appear elsewhere. Controllers log through `log.FromContext(ctx)`, CLIs through `log/slog`; `fmt.Println` is not a logger. Use the standard library's `slices`, `maps`, `min`, `max` and `errors.Join`.

Enforced by: `contextcheck`, `containedctx`, `noctx`, `forbidigo`, revive `deep-exit`, `modernize` (`configs/go`).

### C-09 TypeScript: the compiler is the first linter

`tsc --noEmit` runs in CI with `strict`, `noUncheckedIndexedAccess` and `exactOptionalPropertyTypes`. No `any`, no unchecked casts of parsed data, no non-null `!` without a comment. Every promise is awaited, returned or explicitly voided with an error handler. State is an exhaustive union, not a set of booleans. Named exports only, no barrel files.

Bad: `const user = (await res.json()) as User`. Good: `const user = UserSchema.parse(await res.json())`.

Enforced by: `tsc --noEmit`; typescript-eslint `strictTypeChecked` or Biome (`configs/typescript`).

### C-10 Bash is glue, under a hundred lines

Scripts start with `#!/usr/bin/env bash`, a one-line purpose and `set -Eeuo pipefail`, and pass `shellcheck` with no findings. An expected non-zero exit is explicit (`if ! grep -q ...`, `--ignore-not-found`); a bare `|| true` needs a comment. A script that parses JSON or YAML beyond a `jq` one-liner is rewritten in Go or Python.

Enforced by: `shellcheck` and `shfmt` (`configs/shell`); `actionlint` for inline `run:` blocks.

### C-11 Python scripts are typed uv scripts

A script declares its dependencies inline (`# /// script`), has type annotations and a `main() -> int`, and passes `ruff check` and `ruff format --check`. `except Exception: pass` is never acceptable.

Enforced by: ruff (`configs/python`).

### C-12 Helm charts are strict and deterministic

Every chart has a `values.schema.json` with `additionalProperties: false`, and every value has a comment. Rendering twice gives identical output: no random or time-based functions. Images are set by repository, tag and digest, never `latest`; selectors use only immutable labels; templates nest at most two levels of `if` and `range`.

Bad: `checksum/config: {{ randAlphaNum 8 }}`, which makes Flux upgrade the release on every reconcile. Good: a checksum of the rendered ConfigMap.

Enforced by: `helm lint --strict`, `kubeconform -strict`, render-twice diff (`configs/helm`; `helm-chart` workflow in v0.2).

## Further reading

- [research/02-clean-code.md, Synthesis](../research/02-clean-code.md#synthesis): the full rule set per language, the recommended golangci-lint config and the AI-slop detection matrix.
- the owner's practice notes, F3 and F4.

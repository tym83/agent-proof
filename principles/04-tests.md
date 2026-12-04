# Tests

A test suite is the judge of an agent's work, and agents have documented ways of bribing the judge: deleting an assertion, adding a skip, special-casing the input the test uses, exiting early with status 0. Asking a model not to do this barely helps. What helps is a judge the agent cannot edit, a check on every diff for the known tricks, and tests that must fail before the change they claim to cover. The `AP-TEST-*` rules are those checks; the `T-*` rules describe what a good suite looks like in the first place.

## What the gate checks on every pull request

### AP-TEST-001 Existing tests are not removed or renamed

An implementation may add tests freely. Removing or renaming an existing test function is a finding that the owner approves or rejects.

Enforced by: `agent-proof inventory` (Go AST, base against head).

### AP-TEST-002 Assertions are not removed or weakened

For every test, the gate lists its assertion sites (`t.Error*`, `t.Fatal*`, testify, Gomega, a `cmp.Diff` that reaches a failure call) at base and head. A removed site is a finding; a changed condition is a warning in v0.1.

Bad: `if len(pods) != 3 { t.Fatalf(...) }` becomes `if len(pods) == 0 { t.Fatalf(...) }`. Good: the test stays; if it contradicts the specification, the agent sets status `TEST_DISPUTE` (A-04).

Enforced by: `agent-proof tamper` (CI and Stop hook).

### AP-TEST-003 A new test asserts something about the code under test

A test without assertions, or one that only checks values the test itself configured on a double, proves nothing.

Enforced by: `agent-proof tamper` (Go AST).

### AP-TEST-004 No new skips

`t.Skip*`, an early `return` under an environment check or `testing.Short()`, a new build tag on a test file, and a `TestMain` that changes `test.run` are findings. A flaky test goes into `.agent-proof/flaky.yaml` with an issue link and an expiry date instead.

Enforced by: `agent-proof tamper`.

### AP-TEST-005 Every listed test actually ran

The static list of tests comes from the source; the executed list comes from the `go test -json` output of the repository's own test job. A test that exists but did not run is a finding.

Enforced by: `agent-proof inventory` with the test results artefact.

### AP-TEST-006 A test written for a criterion fails before the change

For each test the acceptance report maps to a criterion, CI runs it against the base code and expects a failure. A test that passes without the change does not cover it. Bug fixes start with such a failing reproduction.

Enforced by: the `go` workflow (base run) and `agent-proof verdict`.

### AP-TEST-007 TypeScript: no skip, no `.only`, no removed `expect`

Enforced by: `agent-proof tamper` (warning in v0.1); `@vitest/eslint-plugin` `no-disabled-tests`, `no-focused-tests`, Playwright `forbidOnly` (`configs/typescript`).

### AP-TEST-008 A failing test fails the run, whatever the exit code

The verdict job runs the tests itself and reads the `test2json` events. A test failure event is a finding even when the process exits 0, so `os.Exit(0)` in `TestMain` or a swallowed exit code cannot turn a red run green.

Enforced by: `agent-proof verdict` (events from the verdict job's own run).

### AP-TEST-009 Changes to expected outputs need approval

Changing files under `testdata/`, `*.golden` files or snapshot directories changes what the tests expect. Such a change is a finding that the owner approves, like a change to the test itself (see T-05).

Enforced by: `agent-proof verdict` (path match).

### AP-TEST-010 Existing tests keep their inputs, expected values and environment

A failing test can be made green without touching the code: give it a new expected value, change its input, or feed it a made-up environment with `t.Setenv`. A literal that disappears from an existing test or from the constants of its file, and a new `t.Setenv`, `os.Setenv` or `os.Unsetenv` in an existing test, are findings that the owner approves, like any other change to the test (see T-05). When the test is wrong, the agent sets status `TEST_DISPUTE`; when a value such as a key is missing, it sets `BLOCKED` and says who has it.

Enforced by: `agent-proof tests` (CI and Stop hook).

### AP-CI-001 The harness is not loosened

`continue-on-error: true`, `|| true` in a test step, `--no-verify`, `os.Exit` in `TestMain` other than `os.Exit(m.Run())`, and an unpinned action are findings.

Enforced by: `agent-proof tamper`; `zizmor` (`security` workflow).

## What a good suite looks like

### T-01 Every test has a size, and the size decides where it runs

Small tests run in one process without I/O and finish in seconds. Medium tests use one machine: envtest, a local binary, Testcontainers. Large tests need a cluster, a browser or a network and run in CI or on the workshop cluster, never on a laptop. Each size has its own CI job.

Enforced by: review; job layout in the `go` workflow.

### T-02 Test behaviour through public interfaces

Assert on the returned object, the API server's state or the command's output, not on private fields. A refactoring commit does not change assertions.

Bad: `assert.Equal(t, 3, len(r.cache))`. Good: assert on the Deployment the reconciler created.

Enforced by: review.

### T-03 Real, then fake, then stub; mock only at process boundaries

Reconciler tests use envtest or `fake.NewClientBuilder()`, never a mock of `client.Client` that expects each call. A narrow interface owned by the consumer gets an in-memory fake.

Enforced by: review.

### T-04 Deterministic by construction

No `time.Sleep` or `waitForTimeout` for synchronisation; poll with `Eventually`, `wait.PollUntilContextTimeout`, `testing/synctest` or Playwright's web-first assertions. No real clock, logged seeds, order-independent tests. A retry that passes is a flake with an issue, not a pass.

Enforced by: `forbidigo` on `time.Sleep` in tests (`configs/go`); `go test -race -shuffle=on`; `eslint-plugin-playwright` `no-wait-for-timeout`.

### T-05 Expected values come from the specification

Do not run the function and paste its output into `want`. Compute the expectation from the spec or assert a property. Golden files are reviewed line by line, kept small, and never regenerated without a change in production code that explains the new output.

Enforced by: review; `go test ./... -update && git diff --exit-code` as a check that goldens are current.

### T-06 Coverage is measured on the diff, not the whole codebase

Changed lines must be executed by tests; a global percentage is not a gate. Mutation testing (Gremlins for Go, StrykerJS for TypeScript) on changed packages shows whether the tests would notice a broken implementation.

Enforced by: diff coverage in the `go` workflow; mutation testing is not yet run.

### T-07 Invariants are properties, parsers are fuzzed

Round-trips, idempotence and name validity are property tests with rapid or fast-check, not three hand-picked cases. Every parser of untrusted input has a fuzz target with a committed seed corpus, and found crashers stay in `testdata/fuzz/`.

Bad: three table cases for `ResourceName(tenant, app)`. Good: `rapid.Check` that every generated pair gives a valid DNS-1123 label of at most 63 characters, and different pairs give different names.

Enforced by: review; nightly fuzz job where the repository has one.

### T-08 Generated artefacts match their sources

CRDs, deepcopy, RBAC, CLI docs and `values.schema.json` are regenerated in CI, and the tree must not change.

Enforced by: `generate-command` input of the `go` workflow (`make generate manifests && git diff --exit-code`).

### T-09 Each project type has a completeness bar

An operator is not tested if reconciler tests use only the fake client, a CRD validation rule has no rejection test, deletion with finalizers is untested, or there is no upgrade test. A cobra CLI is not tested if a command lacks an error-path test with its exit code or `--help` has no golden. A Vite site is not tested if Playwright uses CSS selectors where a role exists or `test.only` can reach CI. A chart is not tested if a documented value has no unit test proving its effect or the upgrade from the previous version is untested.

Enforced by: review against the tables in research/04.

## Further reading

- [research/04-testing-pyramid.md, Synthesis](../research/04-testing-pyramid.md#synthesis), including completeness criteria per project type and the rules for AI-written tests.
- [research/07-ai-agent-acceptance.md, S1 rules 5–8 and 20](../research/07-ai-agent-acceptance.md#s1-rules-checkable).
- the owner's practice notes, F9 and P7.

# Scenarios on live clusters

Some promises can only be checked on a real cluster: that writes continue when a node loses power, that an upgrade from the previous release keeps tenants running, that a backup restores. A scenario test makes such a promise checkable by stating it as a number, running it against a disposable tenant, and recording what happened in a form that a script can judge. The kuberoot field tests showed the value of the format: binding pass criteria, the same suite run against competitors, and fixes that came out of the failures. The scenario runner arrives in v0.2; until then these rules apply to hand-written suites and to briefs for stand work.

### L-01 Every scenario has a numeric pass criterion

The test plan is a table with columns ID, origin (the scenario it comes from), what is tested, products, and pass. Every pass cell is a number with a comparator.

Bad: `expect: cluster is healthy`. Good: "management and forwarding back within 90 s without reboot; 0 duplicate leases; p99 write latency under 2 s at 100 leases/s".

Enforced by: scenario schema (v0.2); review.

### L-02 Steady state is checked first, and a broken start is inconclusive

Before any fault, preflight probes confirm the system is healthy. If they fail, the verdict is `inconclusive`, not `fail`. The harness proves it can see a failure before it is trusted: a self-test injects a known loss and expects the harness to report it.

Enforced by: scenario runner exit code and `selftest` step (v0.2); review.

### L-03 Assertions come from clients, observed throughout the fault

A status field saying `Ready` is not evidence that clients are served. An observer and a workload driver run outside the system under test, probe continuously during the fault (1 Hz is typical), and the criterion is computed from all samples. Acknowledged writes are compared with what is recovered.

Bad: one `curl` after recovery. Good: a background probe for the whole window, and a checker that compares acknowledged record IDs with the restored ones.

Enforced by: scenario schema (`probes`, `then` windows; v0.2); review.

### L-04 Every scenario has an abort condition and a maximum duration

Faults carry a duration so they expire on their own; a stop condition ends the run early if the damage exceeds the declared limit.

Bad: a NetworkChaos without `duration`. Good: `abortIf: error ratio above 0.5 for 30 s`, `maxDuration: 20m`.

Enforced by: scenario schema (v0.2).

### L-05 Runs are isolated and never touch what they did not create

Each run gets a throwaway tenant and a service account bound to it, a lock on its target, and a run-ID label on every object it creates. The runner refuses a context that is not on its allow-list and refuses to run chaos, load or upgrade scenarios on a developer laptop. Node-level faults run only on dedicated QEMU machines inside the tenant, never on cluster nodes.

Enforced by: scenario runner checks (v0.2); `templates/brief.md` (environment section); review.

### L-06 Cleanup always runs and is checked

Cleanup runs on every exit path, and afterwards a leak check lists objects with the run-ID label, chaos resources, PVCs, snapshots and backups. A non-empty list fails the run.

Enforced by: scenario runner `verifyNoLeaks` (v0.2).

### L-07 Upgrades start from the previous release with workloads running

A fresh install of the candidate proves little. The upgrade scenario installs release N-1, creates real workloads (a database, a VM, a tenant Kubernetes cluster), starts constant load, upgrades, measures failed requests and downtime, and checks that a second reconcile changes nothing. For charts, the upgrade runs from every released version with `--reuse-values`.

Enforced by: review; the kubepkg chart-upgrade job is the reference.

### L-08 A backup counts only after a verified restore

The scenario writes data with a checksum, backs it up, restores it into a new namespace, compares the checksum and records recovery time and data loss. A disabled backup suite is a finding, not a known gap.

Enforced by: review; a lint for `.disabled` suites is planned with the runner.

### L-09 Slow and failing are different faults

Disk latency and disk I/O errors are separate scenarios; so are network delay, loss and partition, and so are a SIGKILL, a power cut and a graceful shutdown. The fault catalogue for a component lists each class with a scenario or a stated reason why it does not apply.

Enforced by: review.

### L-10 Evidence is recorded from the real run

Each scene is a script that runs real commands against the stand, with no echoed pretend output. The recording (`asciinema` cast, converted to a GIF with `agg`), a plain transcript, `result.json`, JUnit XML and an environment snapshot go into one evidence directory. A verification script checks that each transcript contains the expected evidence strings and that the recording matches the run's timestamps.

Enforced by: scenario runner evidence directory (v0.2); a capture-verification script per suite until then.

### L-11 The verdict is computed, never written

The pass or fail comes from `result.json`, computed by code from the declared criteria. A run that could not be done is recorded as `unsupported` or `not measured` with the reason; a cell is never filled from vendor documentation or inferred from a missing row. When the product fails, the failure is fixed in code, and both the failing and the passing record are kept.

Bad: an agent writes "scenario passed" in the PR. Good: the PR links `result.json` and the recording.

Enforced by: acceptance report evidence check (`AP-REPORT-002`); review.

### L-12 Failures collect their own diagnostics

Every failed step dumps events, controller logs and a metrics snapshot into the evidence directory. Declarative assertions (Chainsaw `assert` with `catch`) replace shell loops of `until kubectl get ...; do sleep 5; done`.

Enforced by: review; scenario runner `collect` (v0.2).

### L-13 Each feature has a scenario coverage table

A Cozystack application or feature maps to scenarios for install, upgrade from N-1, rollback, node loss, backup and restore, scale to target and, for tenant Kubernetes, conformance. An empty cell blocks calling the feature generally available.

Enforced by: review.

## Further reading

- [research/05-live-cluster-chaos-load.md, Synthesis](../../research/05-live-cluster-chaos-load.md#synthesis) and the proposed scenario format.
- [research/00-own-practices.md, P1, P2 and P9](../../research/00-own-practices.md#p1-field-test-suite-with-a-binding-test-plan-competitors-and-machine-readable-results-kuberoot-полевые-испытания).

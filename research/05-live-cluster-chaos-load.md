# 05 — Scenario testing on live Kubernetes clusters, reliability, chaos, load and benchmarks

Research date: 2026-12-03. Scope: framework sections 5 (scenario tests on live clusters) and 7 (load, benchmarks, chaos). Versions are given only where a primary or near-primary source was found; otherwise marked "unverified".

Owner context used for examples:
- `cozystack/hack/e2e-chainsaw/` — Chainsaw suites per app, with `catch` diagnostics, `finally` cleanup and a JUnit report. Its `backup/` suite ships as `chainsaw-test.yaml.disabled`: backup/restore is not exercised in CI at all.
- kuberoot field tests (`test/field/edge/` in the kuberoot field-test repository) — numbered scenario scripts (`E-B1-scene.sh`, `E1-continue-after-api-failure.sh`), a `show` helper that types each command for asciinema, a `require_stand` guard that refuses to run outside the stand, QEMU block throttling and netem for fault injection, and results written to `$FIELD_ROOT/results/<scenario>`.

---

## Catalog

### A. Scenario, acceptance and exploratory testing

**Gherkin / Given-When-Then** (https://cucumber.io/docs/gherkin/reference/) — Structured natural-language scenarios: `Given` preconditions, `When` an action, `Then` observable outcomes. Originated in BDD (Dan North, "Introducing BDD", https://dannorth.net/introducing-bdd/).
- Rules: one behaviour per scenario; `Then` must name an observable fact, not an internal step; scenarios are written before implementation and reviewed by a non-author; backgrounds hold only shared preconditions.
- Tooling: Cucumber, godog for Go (https://github.com/cucumber/godog).
- Fit: the G-W-T *shape* is valuable for cluster scenarios; a full Cucumber step-definition layer is heavy for shell/kubectl-driven tests.
- Verdict: **ADAPT** — use G-W-T as the skeleton of our scenario YAML, not Cucumber runtime.

**Specification by Example** (Gojko Adzic, https://gojko.net/books/specification-by-example/) — Acceptance criteria as concrete examples agreed with stakeholders, kept as living documentation.
- Rules: every acceptance criterion has at least one concrete example with real numbers ("a 3-node etcd survives loss of 1 member within 60 s"), not adjectives ("is resilient").
- Verdict: **ADOPT** — forces measurable pass criteria.

**Exploratory testing, testing vs checking — Bach & Bolton, Rapid Software Testing** (https://developsense.com/blog/2009/08/testing-vs-checking, https://www.satisfice.com/download/session-based-test-management) — "Checking" is algorithmic confirmation; "testing" is the human investigation that finds what nobody scripted. Session-Based Test Management (SBTM) time-boxes exploration into chartered sessions with a debrief and a session sheet (charter, duration, bugs, issues, % on-charter).
- Rules: exploration is time-boxed (60–120 min) and chartered; each session produces a written sheet; findings are converted into automated checks afterwards.
- Fit: very good for new Cozystack features and for AI-agent acceptance: an agent can run a charter and must return a session sheet.
- Verdict: **ADOPT** — charters + session sheets as a scenario type `kind: exploration`.

**Elisabeth Hendrickson, "Explore It!"** (https://pragprog.com/titles/ehxta/explore-it/) — Charter template "Explore <target> with <resources> to discover <information>"; heuristics: vary sequences, interrupt, starve resources, boundaries, "Zero, One, Many", CRUD, state models. Also the Test Heuristics Cheat Sheet (https://www.qualityperspectives.com/resources/ — unverified current URL).
- Rules: charter must name target, resources and information sought; use state-model and interruption heuristics on controllers (delete mid-reconcile, restart operator mid-upgrade).
- Verdict: **ADOPT** — the charter template is the exploration-scenario header.

**James Whittaker, "Exploratory Software Testing" tours** (https://www.oreilly.com/library/view/exploratory-software-testing/9780321684080/) — "tours" (money tour, saboteur tour, garbage collector tour).
- Verdict: **ADAPT** — the saboteur tour maps directly to chaos-on-demand during exploration.

### B. Game days and disaster-recovery drills

**Google DiRT — "Weathering the Unexpected"** (Kripa Krishnan, ACM Queue 2012, https://queue.acm.org/detail.cfm?id=2371516) — Annual company-wide Disaster Recovery Testing: real failures (datacenter loss, key people unreachable) injected in production with test proctors, explicit abort criteria and written results.
- Rules: every drill has an owner, a written plan approved in advance, a "big red button" abort criterion, and a post-drill report with action items tracked to closure; test both systems and people/processes (runbooks, paging, access).
- Verdict: **ADOPT** — abort criteria and post-drill report become mandatory scenario fields.

**AWS Well-Architected — Reliability pillar, game days** (REL12-BP06 "Conduct game days regularly", https://docs.aws.amazon.com/wellarchitected/latest/reliability-pillar/rel_testing_resiliency_game_days_resiliency.html; AWS Fault Injection Service, https://docs.aws.amazon.com/fis/latest/userguide/what-is.html) — Scheduled exercises simulating failures against production-like environments; FIS experiments have *stop conditions* bound to CloudWatch alarms.
- Rules: every fault experiment has a stop condition evaluated continuously, not only at the end; restore-from-backup is part of game days.
- Verdict: **ADOPT** the stop-condition concept; **SKIP** FIS itself (AWS-only).

**Netflix — Chaos Monkey, Simian Army, ChAP** (https://netflix.github.io/chaosmonkey/, https://netflixtechblog.com/chap-chaos-automation-platform-53e6d528371f) — From random instance termination to ChAP: experiments run on a small slice of traffic, with a control group and an experiment group compared on key business metrics (SPS), auto-aborting on deviation.
- Rules: compare experiment vs control, not vs a fixed number, when traffic is noisy; minimise blast radius; automate abort.
- Verdict: **ADAPT** — control/experiment comparison is useful for benchmark A/B; production traffic slicing does not apply to our test stands.

**Google SRE Book — "Data Integrity: What You Read Is What You Wrote"** (https://sre.google/sre-book/data-integrity/) — "No one really wants backups; what people want are restores." Continuous restore testing, out-of-band data validation.
- Rules: a backup counts only after an automated restore into a fresh target passed a data check.
- Verdict: **ADOPT**.

**Wheel of Misfortune / DR training** (SRE Book ch. 28, https://sre.google/sre-book/accelerating-sre-on-call/) — Role-played incidents to train on-call.
- Verdict: **ADAPT** — useful for AI-agent acceptance: give an agent a broken cluster and a pager-style prompt; grade its diagnosis.

### C. Chaos engineering principles and tools

**Principles of Chaos Engineering** (https://principlesofchaos.org/) — Build a hypothesis around steady-state behaviour; vary real-world events; run in production; automate continuously; minimise blast radius.
- Rules: a chaos experiment without a measurable steady-state hypothesis is not an experiment; steady state is an output metric (success rate, latency), not a resource metric (CPU).
- Verdict: **ADOPT** — the hypothesis/steady-state fields of our format come from here.

**"Chaos Engineering: System Resiliency in Practice"** (Casey Rosenthal, Nora Jones, O'Reilly 2020, https://www.oreilly.com/library/view/chaos-engineering/9781492043850/) — Continuous verification, experiment selection by risk, socio-technical framing.
- Verdict: **ADOPT** as background reading; key rule: chaos targets known-unknowns ranked by impact, not random.

**Chaos Mesh** (CNCF incubating, https://chaos-mesh.org/, versions https://chaos-mesh.org/versions; 2.8.x line current per official page, exact patch dates inconsistent — unverified) — CRD-based faults: PodChaos, NetworkChaos (delay, loss, partition, bandwidth via tc), IOChaos (latency, errno, attribute override via FUSE), StressChaos, TimeChaos, KernelChaos, DNSChaos, HTTPChaos, JVMChaos; `Workflow` with serial/parallel steps and `StatusCheck` (HTTP probe with failure threshold that can abort the workflow); `Schedule`.
- Rules: every chaos object has a `duration`; selectors are namespace-scoped; use `StatusCheck` with `abortWithStatusCheck: true` as abort criterion.
- Fit: excellent for tenant Kubernetes clusters in Cozystack (installs via Helm, runs as DaemonSet). IOChaos and NetworkChaos need privileged daemon — allowed in a test tenant cluster, not in tenant-root.
- Verdict: **ADOPT** — primary fault injector for pod/network/IO faults inside tenant Kubernetes.

**LitmusChaos** (CNCF incubating since 2022; 3.x monthly releases, 3.30.0 in June 2026 per CNCF update https://www.cncf.io/blog/2026/08/06/litmuschaos-q1-q2-2026-update-community-contributions-and-project-progress/; docs https://docs.litmuschaos.io/) — ChaosCenter UI, ChaosHub experiments, and *probes* (httpProbe, cmdProbe, k8sProbe, promProbe) with modes SOT/EOT/Edge/Continuous/OnChaos that decide the verdict and a "resilience score".
- Rules: probes encode pass/fail; probe mode `Continuous` for SLO-type checks during fault.
- Fit: heavy (control plane + MongoDB); good probe model.
- Verdict: **ADAPT** — borrow the probe modes (before/during/after/continuous) into our format; do not deploy ChaosCenter.

**Krkn (krknChaos)** (CNCF sandbox since 2023-12-19, https://github.com/krkn-chaos/krkn, https://krkn-chaos.dev/, SLO validation doc https://github.com/krkn-chaos/krkn/blob/main/docs/SLOs_validation.md) — Red Hat's cluster-level chaos: node/zone outages, etcd/apiserver disruption, network, time skew, PVC fill, pod scenarios. SLOs are Prometheus alert expressions evaluated over the chaos window (`--alerts-profile`); Cerberus gives a go/no-go health signal; weighted resiliency score.
- Rules: verdict = "no SLO alert expression returned data during the window" + Cerberus go; critical alerts after chaos fail the run.
- Fit: very good for *infrastructure-level* scenarios (node kill, etcd member loss) of Cozystack management cluster and tenant clusters; kube-burner shares the alert-profile format.
- Verdict: **ADOPT** — node/zone/control-plane faults and Prometheus-expression SLO verdicts.

**Chaos Toolkit** (https://chaostoolkit.org/reference/api/experiment/) — Vendor-neutral JSON/YAML experiment: `steady-state-hypothesis` (probes with tolerances) checked before and after `method` (actions/probes), `rollbacks` always run, journal output.
- Rules: steady-state checked before the fault (if it fails, the experiment is not run) and after; rollbacks unconditional.
- Fit: the cleanest *experiment schema*; runtime is Python, extensions for Kubernetes exist.
- Verdict: **ADAPT** — our scenario format reuses its structure (hypothesis/method/rollbacks/journal); runner is our Bash/Go script.

**Toxiproxy** (Shopify, https://github.com/Shopify/toxiproxy) — TCP proxy with "toxics" (latency, bandwidth, slow_close, timeout, reset_peer, limit_data) controlled by HTTP API.
- Rules: deterministic network faults for a single dependency in integration tests.
- Fit: good in CI integration tests of Go operators/clients talking to S3, Postgres, apiserver.
- Verdict: **ADOPT** for integration level; Chaos Mesh for cluster level.

**tc netem** (https://man7.org/linux/man-pages/man8/tc-netem.8.html) — Kernel qdisc for delay, jitter, loss, duplication, reordering, corruption, rate.
- Rules: always pair `add` with a trap-registered `del`; record the exact qdisc in evidence; jitter needs a correlation/distribution, otherwise reordering surprises.
- Fit: already used in kuberoot field tests (gateway guests own NAT/netem). Underlies Chaos Mesh NetworkChaos and Pumba.
- Verdict: **ADOPT** for VM/node-level scenarios.

**Storage fault injection** — dm-flakey / dm-delay (https://docs.kernel.org/admin-guide/device-mapper/dm-flakey.html), QEMU block throttling and `werror/rerror` (https://www.qemu.org/docs/master/system/qemu-block-drivers.html), Chaos Mesh IOChaos, LINSTOR/DRBD node disconnect.
- Rules: test "slow disk" and "disk returns EIO" separately; verify fsync semantics after power-cut (kill -9 the VM, not graceful shutdown).
- Verdict: **ADOPT** — kuberoot already uses QEMU throttle groups; formalise as a fault type.

**Commercial: Gremlin, Steadybit, Harness CE, Azure Chaos Studio, AWS FIS** — **SKIP**: vendor lock-in; concepts (stop conditions, blast radius) already captured above.

### D. Upgrade, backup/restore and lifecycle testing

**Kubernetes version skew policy** (https://kubernetes.io/releases/version-skew-policy/) and kubeadm upgrade docs (https://kubernetes.io/docs/tasks/administer-cluster/kubeadm/kubeadm-upgrade/) — Control plane upgrades one minor at a time; kubelet may lag kube-apiserver by up to three minors (since 1.28); skipping minors is unsupported.
- Rules: upgrade matrix = {N-1 → N} always; {N-2 → N} only if the product claims it; never test only fresh installs. Test with workloads running and traffic flowing; measure disruption (downtime seconds, failed requests).
- Verdict: **ADOPT**.

**Cozystack upgrade/migrations** (owner stack; `cozy-review` skill Phase 5b) — Existing-customer upgrade and fresh install are both mandatory; migrations numbered and must be idempotent.
- Rules: an upgrade scenario installs the previous released version from its tag, creates representative tenant apps (Postgres, VM, tenant Kubernetes), upgrades to the candidate, then asserts apps are Ready, data intact, no HelmRelease stuck, and runs a second reconcile to prove idempotency.
- Verdict: **ADOPT** — first-class scenario type `kind: upgrade`.

**Velero** (https://velero.io/docs/main/), **Kanister** (https://kanister.io/), **kubestr** (https://kubestr.io/) — Backup/restore tools. Velero docs describe restore to a different namespace (`--namespace-mappings`) which enables non-destructive verification.
- Rules: backup scenario = write known data with checksum → backup → destroy or map to new namespace → restore → compare checksum and row counts → measure RTO and RPO.
- Owner example (bad): `hack/e2e-chainsaw/backup/chainsaw-test.yaml.disabled` — the restore path is never verified automatically. Good: run it nightly on a tenant stand with backup infra instead of disabling.
- Verdict: **ADOPT**.

### E. Conformance and Kubernetes e2e frameworks

**Sonobuoy** (https://github.com/vmware-tanzu/sonobuoy) — Runs conformance and plugins, collects results tarball. Still listed by CNCF k8s-conformance instructions (https://github.com/cncf/k8s-conformance/blob/master/instructions.md). Activity has slowed (last push seen April 2025 on a third-party index — unverified current status).
- Verdict: **ADAPT** — use only for formal certification submissions.

**Hydrophone** (SIG Testing, https://github.com/kubernetes-sigs/hydrophone, intro https://www.kubernetes.dev/blog/2024/05/23/introducing-hydrophone/) — Lightweight runner of the upstream conformance image; supports `--focus`, `--skip`, `--conformance`.
- Rules: tenant Kubernetes clusters created by Cozystack must pass conformance on every supported minor (`kubernetes-latest`, `kubernetes-previous` already exist as Chainsaw suites — add a conformance step).
- Verdict: **ADOPT**.

**kubernetes-sigs/e2e-framework** (https://github.com/kubernetes-sigs/e2e-framework) and **Ginkgo/Gomega** (https://onsi.github.io/ginkgo/) — Go libraries for e2e tests against real clusters: env setup/teardown, features with assess steps, `wait.For` conditions.
- Fit: best for Go operators where assertions need Go logic.
- Verdict: **ADOPT** for operator repos; Chainsaw for app/platform suites.

**Kyverno Chainsaw** (https://kyverno.github.io/chainsaw/, https://github.com/kyverno/chainsaw; v0.11.x in 2026 per pkg.go.dev, exact latest unverified) — Declarative YAML tests: steps of `try` (apply, assert, error, script, wait, delete), `catch` (events, logs, describe on failure), `finally`; JMESPath assertions; JUnit reports; replaces KUTTL.
- Rules: every step has `catch` with events+logs; every `script` has an explicit timeout; assertions on `status.conditions`, not on "kubectl wait" exit codes.
- Fit: already the Cozystack e2e standard.
- Verdict: **ADOPT** — the executable backend for most `kind: scenario` files.

**BATS** (https://github.com/bats-core/bats-core) — Bash test runner, Cozystack bootstrap still uses it.
- Verdict: **ADAPT** — keep for bootstrap; new scenarios in Chainsaw or scenario runner.

**Testkube** (https://testkube.io/) — Runs k6/Postman/Playwright/etc. as in-cluster test workflows.
- Verdict: **SKIP** — extra control plane; our runner is a script + CI.

### F. Evidence recording

**asciinema + agg** (https://docs.asciinema.org/, https://github.com/asciinema/agg) — Records terminal sessions as `.cast` (text, replayable, greppable) and renders GIF.
- Rules: record the scenario run itself, not a re-enactment; keep the `.cast` as the source of truth and GIF as presentation; print UTC timestamps at start/end; type commands visibly (kuberoot `show` helper) so the viewer sees what ran.
- Verdict: **ADOPT**.

**VHS** (Charm, https://github.com/charmbracelet/vhs) — Scripted terminal recordings from a `.tape` file; deterministic, good for CLI/TUI demos and golden GIFs.
- Verdict: **ADOPT** for CLI/TUI UX evidence; asciinema for live cluster runs (real timing matters).

**Playwright trace and video** (https://playwright.dev/docs/trace-viewer, https://playwright.dev/docs/videos) — `trace: 'retain-on-failure'` captures DOM snapshots, network, console; `video: 'retain-on-failure'`.
- Rules: UI steps of a scenario (Cozystack dashboard) always produce a trace; videos on failure and on demo runs.
- Verdict: **ADOPT**.

**Machine-readable results: JUnit XML, CTRF** (https://ctrf.io/) — Standard report formats for CI summaries.
- Verdict: **ADOPT** JUnit (Chainsaw emits it); CTRF optional.

### G. SRE: SLOs, error budgets, readiness

**Google SRE Book, ch. 4 "Service Level Objectives"** (https://sre.google/sre-book/service-level-objectives/) and **SRE Workbook "Implementing SLOs"** (https://sre.google/workbook/implementing-slos/), **"Alerting on SLOs"** (https://sre.google/workbook/alerting-on-slos/) — SLI as ratio of good events to valid events; SLO as target over a window; error budget = 1 − SLO; multiwindow multi-burn-rate alerts.
- Rules: pass criteria phrased as SLI ≥ target over the scenario window (e.g., "≥ 99.0 % of HTTP probes succeed during node loss; p99 < 800 ms"); define "valid events" explicitly.
- Tooling: Prometheus, Sloth (https://github.com/slok/sloth), Pyrra (https://github.com/pyrra-dev/pyrra).
- Verdict: **ADOPT**.

**Production Readiness Review** (SRE Book ch. 32 https://sre.google/sre-book/evolving-sre-engagement-model/; Kubernetes KEP PRR questionnaire https://github.com/kubernetes/community/blob/master/sig-architecture/production-readiness.md) — Checklist before GA: monitoring, rollout/rollback, scalability, dependencies, failure modes.
- Rules: the Kubernetes PRR questions ("How can an operator determine if the feature is in use?", "What happens on rollback?", "Does enabling increase API calls?") map 1:1 to required scenarios.
- Verdict: **ADOPT** — a feature is "GA" only when each PRR answer is backed by a scenario result.

**Site Reliability Engineering: "Release engineering", "Testing for reliability" (ch. 17)** (https://sre.google/sre-book/testing-reliability/) — Disaster tests, stress tests, canary tests, config tests.
- Verdict: **ADOPT** as taxonomy.

### H. Load generators

**Grafana k6** (https://grafana.com/docs/k6/latest/; 1.0 in May 2025 with semver, 2.0 GA in 2026, docs list v2.4.x — https://grafana.com/blog/k6-2-0-release/) — JS/TS scripts, scenarios with executors (constant-arrival-rate = open model; constant-vus = closed model), `checks`, `thresholds` that set exit code; k6-operator for distributed in-cluster runs (v1.0 GA 2025-09).
- Rules: use arrival-rate executors for latency SLO tests; thresholds encode pass/fail (`http_req_failed: ['rate<0.01']`, `http_req_duration: ['p(99)<800']`); `abortOnFail` for safety.
- Verdict: **ADOPT** — default HTTP/gRPC load tool.

**Vegeta** (https://github.com/tsenart/vegeta) — Go, constant-rate HTTP load, HDR histograms, library use.
- Verdict: **ADOPT** for quick constant-rate checks from Go tests and scripts.

**wrk2 and coordinated omission** (https://github.com/giltene/wrk2; Gil Tene, "How NOT to Measure Latency", https://www.infoq.com/presentations/latency-response-time/) — Closed-loop generators wait for slow responses and so stop sending, hiding stalls ("coordinated omission"). wrk2 issues requests at a constant rate and measures from intended send time; HdrHistogram.
- Rules: latency results from closed-model tools (wrk, ab, Locust users, k6 constant-vus) must not be used for percentile claims; report the rate at which latency was measured.
- Verdict: **ADOPT** the rule; tool optional.

**Locust** (https://docs.locust.io/) — Python, user-behaviour model, distributed.
- Verdict: **SKIP** for latency SLOs (closed model); fine for behavioural soak if a team already uses Python.

**ghz** (https://ghz.sh/) and **fortio** (https://github.com/fortio/fortio) — gRPC / HTTP load with constant QPS.
- Verdict: **ADAPT** — ghz for gRPC-only services.

### I. Kubernetes control-plane scale and performance

**kube-burner** (CNCF sandbox since 2023-12-18, https://github.com/kube-burner/kube-burner, docs https://kube-burner.github.io/kube-burner/) — Creates/deletes objects at a rate (QPS/burst), measures podLatency/serviceLatency/vmiLatency, scrapes Prometheus, evaluates alert profiles to fail runs; has KubeVirt workloads (relevant to Cozystack VMs).
- Rules: run with `--alerting` profile; record jobIterations, QPS and cluster size; compare against a stored baseline.
- Verdict: **ADOPT** — control-plane and VM density tests on Cozystack.

**clusterloader2** (https://github.com/kubernetes/perf-tests/tree/master/clusterloader2) — Upstream SIG Scalability tool; measures Kubernetes scalability SLOs (API call latency, pod startup latency — https://github.com/kubernetes/community/blob/master/sig-scalability/slos/slos.md).
- Rules: use upstream SLO definitions (e.g., pod startup p99 ≤ 5 s for stateless pods with pre-pulled images) as reference thresholds.
- Verdict: **ADAPT** — use the SLO definitions; tool is heavier than kube-burner.

### J. Infrastructure micro-benchmarks

**fio** (https://fio.readthedocs.io/) — Storage benchmark: rw patterns, block size, iodepth, numjobs, direct I/O, latency percentiles, JSON output.
- Rules: `direct=1`, `time_based` with ramp_time, test file ≥ 2× RAM or direct I/O, report bs/iodepth/numjobs, IOPS + p99/p99.9 latency, run inside the same pod/VM type a customer gets.
- Verdict: **ADOPT** (also via kubestr for PVC tests).

**iperf3** (https://github.com/esnet/iperf) and **netperf** (https://github.com/HewlettPackard/netperf), **k8s-netperf** (https://github.com/cloud-bulldozer/k8s-netperf) — Throughput (iperf3), request/response latency TCP_RR/TCP_CRR (netperf); k8s-netperf runs pod-to-pod, pod-to-service, host-network matrices.
- Rules: report MTU, CNI mode, parallel streams, same-node vs cross-node; iperf3 is single-threaded per stream (multiple processes for >40 Gbit/s, pre-3.16; 3.16+ is multi-threaded — unverified exact version).
- Verdict: **ADOPT** k8s-netperf for Cilium/Kube-OVN comparisons.

**pgbench** (https://www.postgresql.org/docs/current/pgbench.html), **sysbench** (https://github.com/akopytov/sysbench), **HammerDB** (https://www.hammerdb.com/), **YCSB** (https://github.com/brianfrankcooper/YCSB) — DB benchmarks: TPC-B-like (pgbench), OLTP (sysbench), TPROC-C (HammerDB, derived from TPC-C), key-value workloads A–F (YCSB).
- Rules: pgbench `-c/-j/-T`, scale factor so dataset exceeds shared_buffers when testing storage; use `--rate` with `--latency-limit` for latency SLOs (open model); report tps *excluding* connection time and latency percentiles via `--log`.
- Verdict: **ADOPT** pgbench (Cozystack Postgres), sysbench (MariaDB), YCSB for Redis/MongoDB/etc.

**GPU/ML: MLPerf** (MLCommons, https://mlcommons.org/benchmarks/; Inference v6.0 April 2026, Training v6.0 June 2026) — Standardised training and inference benchmarks with strict run rules, "closed" vs "open" divisions, audited submissions.
- Rules: never call an internal run "MLPerf result" unless submitted/reviewed ("MLPerf" is a trademark with usage rules); reuse its scenarios (Offline, Server, SingleStream) and run rules for internal comparisons.
- Verdict: **ADAPT**.

**inference-perf** (kubernetes-sigs, wg-serving, https://github.com/kubernetes-sigs/inference-perf) and **NCCL tests** (https://github.com/NVIDIA/nccl-tests) — LLM serving load (TTFT, TPOT, tokens/s, saturation sweeps) on Kubernetes; collective bandwidth for multi-GPU fabric.
- Verdict: **ADOPT** for Cozystack AI/ML platform validation.

### K. Benchmark methodology

**Brendan Gregg — Active Benchmarking** (https://www.brendangregg.com/activebenchmarking.html), **USE method** (https://www.brendangregg.com/usemethod.html), "Systems Performance" 2nd ed. (https://www.brendangregg.com/systems-performance-2nd-edition-book.html) — While the benchmark runs, analyse *what limits it* (CPU, disk, network, lock) with observability tools; a result without a known limiter is unverified. USE = Utilisation, Saturation, Errors for every resource.
- Rules: every published number states the limiting resource with evidence (e.g., "NVMe at 100 % util, iostat attached"); passive "run and report" is rejected.
- Verdict: **ADOPT**.

**RED method** (Tom Wilkie, https://grafana.com/blog/2018/08/02/the-red-method-how-to-instrument-your-services/) — Rate, Errors, Duration per service.
- Verdict: **ADOPT** — RED for services under load, USE for resources.

**Benchmarking crimes** (Gernot Heiser, https://gernot-heiser.org/benchmarking-crimes.html; van der Kouwe et al., "Benchmarking Crimes: An Emerging Threat in Systems Security", https://arxiv.org/abs/1801.02381) — Catalogue: selective benchmarks, no variance reported, improper baselines, relative numbers only, micro-benchmark claims about macro behaviour, unequal configurations.
- Verdict: **ADOPT** as a reviewer checklist.

**Statistical rigour** — Georges, Buytaert, Eeckhout, "Statistically Rigorous Java Performance Evaluation" (OOPSLA 2007, https://doi.org/10.1145/1297027.1297033); Kalibera & Jones, "Rigorous Benchmarking in Reasonable Time" (ISMM 2013, https://doi.org/10.1145/2464157.2464160); Mytkowicz et al., "Producing Wrong Data Without Doing Anything Obviously Wrong!" (ASPLOS 2009, https://doi.org/10.1145/1508244.1508275).
- Rules: multiple independent runs (≥ 5, ideally ≥ 10) with warmup discarded; report median and confidence interval or min/max; randomise order of A/B runs (interleave) to cancel drift; environment details (kernel, CPU governor, NUMA, noisy neighbours) recorded.
- Verdict: **ADOPT**.

**benchstat** (https://pkg.go.dev/golang.org/x/perf/cmd/benchstat) — Compares Go benchmark runs with Mann-Whitney U test; prints delta with p-value; "~" when not significant.
- Rules: `go test -bench . -count=10` on both old and new, `benchstat old.txt new.txt`; claim improvement only when p < 0.05 and the delta exceeds noise. Also usable for any tool whose output is converted to Go benchmark format.
- Verdict: **ADOPT**.

**Fair comparison and publishing** — SPEC run and reporting rules (https://www.spec.org/fairuse.html), TPC fair-use policy (https://www.tpc.org/information/about/documentation/tpc_policies_v5.17.htm — exact version unverified), "DeWitt clause" licence restrictions (https://en.wikipedia.org/wiki/David_DeWitt#DeWitt_clause), ClickHouse ClickBench as an example of open reproducible comparisons (https://github.com/ClickHouse/ClickBench).
- Rules: same hardware, same versions at their own recommended tuning (or both default), publish scripts + raw data + config, invite the competitor to review; check competitor EULA for benchmark-publication bans.
- Verdict: **ADOPT**.

**Continuous benchmarking / regression detection** — Mongo's change-point detection (Daly et al., ICPE 2020, https://arxiv.org/abs/2003.00584), Hunter/Apache Otava (https://github.com/apache/otava — status unverified), github-action-benchmark (https://github.com/benchmark-action/github-action-benchmark).
- Rules: store every nightly result; detect regressions by change-point on the series, not by comparing to a single previous run.
- Verdict: **ADAPT** — start with stored JSON + benchstat; add change-point later.

---

## Synthesis

Rules for the framework. "Verify" says how an agent or CI checks each rule mechanically.

1. **Every scenario has a measurable steady-state hypothesis.** Bad: `expect: cluster is healthy`. Good: `slo: http_success_ratio >= 0.99 over window; p99_latency_ms < 800`. Verify: schema validator rejects `expect` entries without a metric, comparator and number.

2. **Steady state is checked before the fault; if it fails, the run is ABORTED, not FAILED.** Bad: inject fault into an already broken cluster and blame the fault. Good: `preflight` probes gate the run; verdict `INCONCLUSIVE` if preflight fails. Verify: runner exits with a distinct code (e.g., 3) and the report shows `verdict: inconclusive`.

3. **Pass criteria are evaluated continuously during the fault, not only at the end** (Litmus Continuous probes, FIS stop conditions, Krkn alert window). Bad: one `curl` after recovery. Good: background probe at 1 Hz for the whole window, SLI computed from all samples. Verify: report contains the probe time series with sample count ≥ window/interval.

4. **Every scenario has an abort condition and a maximum duration.** Bad: a NetworkChaos without `duration`. Good: `abort_if: error_ratio > 0.2 for 30s`, `timeout: 15m`. Verify: schema requires both; Chaos Mesh objects must set `duration`.

5. **Cleanup always runs and is itself verified.** Bad: `tc qdisc add` with no trap; Velero objects left behind (owner's backup README admits manual pruning). Good: `trap cleanup EXIT`, Chainsaw `finally`, followed by an assertion that no qdisc/chaos CR/namespace with the run ID remains. Verify: post-run leak check lists objects labelled `test-run-id=<id>`; non-empty = FAIL.

6. **Everything created by a run carries a run-ID label and lives in a disposable tenant.** Verify: admission or a post-run scan finds no unlabelled objects created in the window; runner refuses to target contexts not matching `admin@workshop`/tenant pattern (like kuberoot `require_stand`).

7. **The runner refuses to run where it must not.** Good: kuberoot's `require_stand` (Linux only, fixed FIELD_ROOT). Verify: runner checks kube context against an allow-list and `uname`; no `--context` = exit 2.

8. **Blast radius is declared and minimal.** Bad: PodChaos selecting all namespaces. Good: `target: {namespace: tenant-test, labelSelector: app=pg, mode: one}`. Verify: lint rejects cluster-wide selectors unless `blast_radius: cluster` and `kind: gameday`.

9. **Backups count only after an automated restore verified data.** Bad: `chainsaw-test.yaml.disabled` for backup. Good: nightly scenario writes N rows with a checksum, backs up, restores into a new namespace, compares checksum, records RTO/RPO. Verify: CI schedule includes `kind: restore` scenarios; a `.disabled` suite older than 30 days fails a lint.

10. **Upgrades are tested from the previous released version with live workloads and traffic.** Bad: only fresh install of the candidate. Good: install tag N-1, create Postgres+VM+tenant Kubernetes, start k6 at constant rate, upgrade, measure failed requests and downtime, second reconcile is a no-op. Verify: matrix in CI has `from: [N-1]` (and `N-2` if claimed); report includes downtime seconds and diff of HelmRelease generations after second reconcile.

11. **Tenant Kubernetes clusters pass upstream conformance on every supported minor.** Verify: Hydrophone `--conformance` step in `kubernetes-latest` and `kubernetes-previous` suites; JUnit attached.

12. **Declarative assertions over shell polling.** Bad: `timeout 300 sh -c 'until kubectl get ...; do sleep 5; done'`. Good: Chainsaw `assert` on `status.conditions[?type=='Ready'].status == 'True'` with `catch` dumping events and logs. Verify: lint flags `until kubectl` loops in scenario files.

13. **Every failure produces diagnostics automatically.** Verify: each Chainsaw step has `catch` (events, pod logs, describe); runner always collects `kubectl get events -A`, controller logs and Prometheus snapshot into the evidence dir.

14. **Evidence is recorded from the real run, timestamped and machine-readable.** Good: asciinema `.cast` + GIF via agg, UTC timestamps at start/end, Playwright trace for UI steps, JUnit XML, `result.json` with verdict and SLI values. Verify: evidence dir must contain `run.cast`, `result.json`, `junit.xml`; `result.json` start/end match cast timestamps.

15. **Verdict is computed by code from declared criteria, never written by the agent.** Bad: an agent writes "test passed" in a PR. Good: `result.json.verdict` from the runner, linked in the PR. Verify: PR acceptance checks the artifact, not prose.

16. **Load latency is measured with an open model.** Bad: wrk or k6 `constant-vus` p99 used as SLO evidence. Good: k6 `constant-arrival-rate` or vegeta `-rate`, report the offered rate and the achieved rate; if achieved < offered, the result is saturation, not latency. Verify: lint rejects closed-model executors in scenarios with latency criteria; report compares offered vs achieved.

17. **Load tests encode pass/fail as thresholds that set the exit code.** Good: k6 `thresholds: { http_req_failed: ['rate<0.01'], http_req_duration: ['p(99)<800'] }`. Verify: CI uses exit code; no thresholds = lint error.

18. **Warmup is discarded and runs are repeated.** Bad: single 30 s pgbench run. Good: `ramp_time`/warmup 60 s excluded, ≥ 5 runs (≥ 10 for publication), median + CI or min/max. Verify: benchmark result schema requires `runs >= 5` and `warmup_s`.

19. **Comparisons are interleaved and tested for significance.** Good: ABABAB order, benchstat (or Mann-Whitney) with p < 0.05; "~" means no claim. Verify: report includes p-value; claims without it are rejected.

20. **Every benchmark number states its limiter (active benchmarking, USE).** Bad: "Postgres does 12 000 tps". Good: "12 000 tps, limited by WAL fsync latency on replicated volume (DRBD), iostat w_await 1.8 ms attached". Verify: result schema has `limiter` + `evidence` fields, non-empty.

21. **Full environment is recorded.** Kernel, CPU model, governor, NUMA, node count, storage class, CNI and mode, MTU, versions of Cozystack/Kubernetes/app, tool versions, exact command lines. Verify: runner captures an `env.json` automatically; manual entry not accepted.

22. **Competitor comparisons are fair and reproducible.** Same hardware, both at documented recommended config, scripts + raw data public, licence checked for DeWitt clauses, competitor's own best-practice guide cited. Verify: comparison report template has mandatory sections `config-diff`, `raw-data`, `licence-check`.

23. **Storage benchmarks bypass caches unless the cache is the subject.** fio `direct=1`, dataset > RAM, report IOPS and p99/p99.9 completion latency per bs/iodepth. Verify: fio job file lint.

24. **Network benchmarks state topology.** Same-node vs cross-node vs cross-zone, pod vs host network, streams, MTU, encryption. Verify: k8s-netperf output columns retained in the report.

25. **Slow and failing are different faults.** Test disk latency and disk EIO separately; network delay, loss and partition separately; process kill (SIGKILL) and node power loss separately from graceful shutdown. Verify: fault catalogue for a component lists each class with a scenario or an explicit "not applicable" reason.

26. **Infrastructure faults have SLO verdicts from Prometheus.** Krkn/kube-burner style: SLO = PromQL expression that must return empty over the window. Verify: scenario `criteria` may reference `promql:`; runner evaluates over `[start, end]`.

27. **Regression gates use stored baselines.** Nightly results are stored; a new run fails if it is significantly worse (benchstat/change-point) than the baseline, not if it is merely different from the last run. Verify: baseline file in repo or object storage; CI diff step.

28. **Exploration is chartered and produces a session sheet.** Charter "Explore <target> with <resources> to discover <information>", time box, notes, bugs, issues, follow-up checks. Verify: `kind: exploration` scenarios require `charter`, `timebox`, and the evidence dir contains `session-sheet.md`; each bug becomes an automated scenario or an issue link.

29. **Game days have owners, abort criteria and a written follow-up.** Verify: `kind: gameday` requires `owner`, `abort_if`, `report` path; action items tracked as issues.

30. **Each PRR question is backed by a scenario.** For a new Cozystack app/feature: install, upgrade from N-1, rollback, node loss, backup/restore, scale to target, conformance (for Kubernetes). Verify: a coverage table maps feature → scenario IDs; missing cells block "GA".

31. **Scenarios run off the Mac.** Runner executes in a workshop-cluster tenant pod or CI; heavy tools (kind, QEMU, fio) never local. Verify: runner refuses `uname -s = Darwin` for `kind: chaos|load|upgrade`.

### Proposed scenario format

One file per scenario, YAML (machine) with optional sidecar Markdown (human narrative). It borrows G-W-T for readability, Chaos Toolkit for hypothesis/method/rollbacks, Litmus probe modes, Krkn PromQL SLOs, k6 thresholds and Chainsaw for execution. A runner (`scenario run <file> --context <ctx>`) translates steps to Chainsaw/kubectl/k6/Chaos Mesh calls and emits the evidence directory.

```yaml
apiVersion: testsystem.dev/v1alpha1      # placeholder group
kind: Scenario
metadata:
  id: PG-HA-003
  title: Postgres primary loss under write load keeps writes available
  owner: tym83
  type: chaos            # one of: acceptance | chaos | upgrade | restore | load | benchmark | exploration | gameday
  tags: [postgres, ha, cozystack]
  maxDuration: 20m

target:
  context: admin@workshop          # allow-listed; runner refuses others
  tenant: tenant-test-run          # disposable tenant created by setup
  runIdLabel: test-run-id          # every created object gets this label

given:                             # preconditions, evaluated before anything changes
  versions: {cozystack: ">=1.7.0", kubernetes: "1.33.x"}
  setup:
    - chainsaw: setup/postgres-3-replicas.yaml     # creates Postgres app, waits Ready
    - script: setup/seed-data.sh --rows 1000000 --checksum-out $EVIDENCE/seed.sha256
  preflight:                       # steady state; failure => INCONCLUSIVE, not FAIL
    - promql: 'sum(cnpg_collector_up{namespace="$TENANT"}) == 3'
    - http: {url: "http://pg-probe.$TENANT.svc/write", expectStatus: 200}

load:                              # runs for the whole window, open model only
  tool: k6
  script: load/pg-writes.js
  executor: constant-arrival-rate
  rate: 200/s
  thresholds:
    http_req_failed: "rate<0.02"
    http_req_duration: "p(99)<1500"

when:                              # the action or fault
  - wait: 2m                       # baseline window
  - fault:
      engine: chaos-mesh
      kind: PodChaos
      action: pod-kill
      selector: {labelSelectors: {role: primary}, mode: one}
      duration: 30s
  - wait: 5m                       # recovery window

then:                              # measurable pass criteria over named windows
  - name: failover completes
    promql: 'max_over_time(cnpg_pg_replication_is_wal_receiver_up[5m])'   # example only
    window: recovery
  - name: new primary elected within 60s
    measure: script/time-to-primary.sh
    expect: "<= 60"                 # seconds
  - name: write availability during fault
    sli: http_success_ratio
    source: k6
    window: fault+recovery
    expect: ">= 0.98"
  - name: no data loss
    script: verify/checksum.sh --expected $EVIDENCE/seed.sha256
    expect: exit 0

probes:                            # Litmus-style modes
  - name: write-probe
    http: {url: "http://pg-probe.$TENANT.svc/write"}
    interval: 1s
    mode: continuous               # before | during | after | continuous

abortIf:                           # stop condition, checked every 5s
  - sli: http_success_ratio
    over: 30s
    below: 0.5
  - promql: 'ALERTS{alertstate="firing",severity="critical",namespace!~"tenant-test-run"} > 0'

evidence:
  record: asciinema               # run.cast + run.gif via agg
  playwright: false               # true => trace.zip + video for UI steps
  collect: [events, controller-logs, prometheus-snapshot, k6-summary, env]
  dir: results/${id}/${runId}/

cleanup:                           # always runs; then verified
  - chainsaw-finally: true
  - script: cleanup/delete-tenant.sh
  verifyNoLeaks:
    selector: "test-run-id=${runId}"
    kinds: [all, podchaos, networkchaos, pvc, helmrelease]

verdict:                           # computed by the runner
  pass: all(then) and k6.thresholds and not aborted
  inconclusive: preflight failed or load achieved-rate < 0.95 * offered
```

Evidence directory produced by the runner:

```
results/PG-HA-003/2026-12-03T10-15-00Z-a1b2/
  result.json        # verdict, per-criterion values, windows, offered/achieved rate
  junit.xml
  env.json           # versions, nodes, kernel, storage class, CNI, tool versions
  run.cast  run.gif
  k6-summary.json  probe-series.csv  prometheus-snapshot/
  events.txt  logs/  session-sheet.md (exploration only)
```

Benchmark scenarios extend the same format with a `benchmark` block:

```yaml
benchmark:
  tool: pgbench
  command: "pgbench -c 32 -j 8 -T 300 -P 10 --rate 4000 --latency-limit 50 -s 1000"
  warmup: 60s
  runs: 10
  order: interleaved               # ABAB when comparing variants
  compare: {baseline: baselines/pg-drbd-3x.json, test: benchstat, alpha: 0.05}
  report: [tps_median, tps_ci95, lat_p99_ms, limiter, limiter_evidence]
```

---

## Gaps and disagreements

1. **"Run chaos in production" vs test stands.** Principles of Chaos and Netflix insist on production; Google DiRT does too. For an open-source platform the "production" is customers' clusters, which we do not control. Recommendation: run continuous chaos on a long-lived staging Cozystack with synthetic tenants and constant background load, and run game days with consenting customers (disaster-recovery tests run with a provider) as separate `kind: gameday` with their own approval.

2. **Pass/fail vs resilience scores.** Litmus and Krkn compute weighted "resilience scores" (Red Hat 2026: "Beyond pass or fail", https://developers.redhat.com/articles/2026/09/30/beyond-pass-or-fail-the-new-era-of-chaos-engineering). Scores are good for trend dashboards but hide which promise broke. Recommendation: binary verdict per criterion is authoritative; scores optional for trends only.

3. **Chaos Mesh vs LitmusChaos vs Krkn.** All overlap. Chaos Mesh has the best in-cluster fault CRDs and lightest footprint; Litmus has the best probe model but a heavy control plane; Krkn has the best node/zone/control-plane faults and Prometheus SLO evaluation. Recommendation: Chaos Mesh for pod/network/IO faults in tenant clusters, Krkn for infrastructure faults, Litmus only as a source of ideas. Our scenario format hides the engine behind `fault.engine`.

4. **Declarative (Chainsaw) vs code (e2e-framework/Ginkgo).** Chainsaw README in Cozystack shows the value of declarative tests, but complex logic ends in `script` blocks (openbao, gateway). Recommendation: Chainsaw for platform/app suites, Go e2e-framework inside operator repos; a scenario with > 50 % `script` steps should move to Go.

5. **Sonobuoy vs Hydrophone.** Sonobuoy is still referenced for certification; Hydrophone is lighter and maintained by SIG Testing. Recommendation: Hydrophone in CI; Sonobuoy only for formal CNCF submissions if instructions still require its tarball.

6. **Number of runs and statistics.** Georges et al. and Kalibera-Jones argue for many runs and rigorous CIs; practical infra benchmarks (fio, pgbench on clusters) take minutes per run. Recommendation: ≥ 5 runs for internal gates, ≥ 10 interleaved for published comparisons, always report variance; benchstat for anything that fits.

7. **Coordinated omission vs "user-realistic" closed models.** Locust and k6 VUs model real users with think time, which closed systems legitimately have (connection pools, batch jobs). Tene's critique applies to latency percentiles. Recommendation: open model for latency SLOs, closed model allowed only for capacity/soak with no percentile claims.

8. **Publishing competitor benchmarks.** Some commercial licences forbid publishing benchmarks (DeWitt clause); vendors also dispute configs. Recommendation: check licence, use each product's documented recommended settings, publish raw data and scripts, invite review before publishing.

9. **Evidence: GIF vs raw.** GIFs (owner's convention for articles) are lossy and not searchable; asciinema `.cast` is. Recommendation: `.cast` is the evidence, GIF is the presentation; VHS only for deterministic CLI/TUI demos, never for cluster runs where real timing is the point.

10. **Versions and tool status not fully verified.** Chaos Mesh patch dates on its versions page are inconsistent; Sonobuoy maintenance status unclear; Chainsaw latest version beyond v0.11.1 not confirmed; MLPerf Inference v6.1 not confirmed by MLCommons. Pin versions in the runner and re-verify when implementing.

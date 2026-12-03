# Load and benchmarks

A benchmark number travels further than any other claim: into articles, sales decks and comparisons with competitors. It is also the easiest claim to get wrong without noticing, because a load generator that saturates first, a warm cache or a single lucky run all produce a clean, wrong number. The rules below make each number say what limited it, how often it was measured and on what, so that a reader can rerun it and a competitor cannot dismiss it. The benchmark block of the scenario format arrives with the runner in v0.2.

### B-01 Measure the generator before the system

First run the load generator and the network path with the system under test bypassed. If the generator or the bridge reaches its ceiling before the system does, the result measures the generator and is invalid.

Enforced by: review; benchmark schema field `ceiling` (v0.2).

### B-02 Latency is measured with an open model

A closed model (a fixed number of virtual users, `wrk`, k6 `constant-vus`) slows its requests down when the server slows down and hides the queueing delay users would see. Latency claims use a constant arrival rate (k6 `constant-arrival-rate`, `vegeta -rate`), and the report gives the offered and the achieved rate. If the achieved rate falls below the offered one, the result is saturation, not latency.

Bad: p99 from `constant-vus` quoted as an SLO. Good: 200 requests per second offered, 200 achieved, p99 1.2 s.

Enforced by: review; scenario lint rejects closed-model executors with latency criteria (v0.2).

### B-03 Pass and fail are thresholds that set the exit code

A load test declares its thresholds (`http_req_failed: rate<0.01`, `http_req_duration: p(99)<800`) and CI reads the exit code. A load test without thresholds is a demo.

Enforced by: k6 exit code in CI; review.

### B-04 Warm up, repeat, report the spread

Warmup is discarded. Internal gates use at least five runs, published comparisons at least ten; the report gives the median with a confidence interval or the minimum and maximum, and lists every failed run instead of dropping it. Boot and upgrade measurements are repeated ten times, power-cut tests thirty times with recorded seeds.

Bad: one 30-second pgbench run. Good: 60 s warmup excluded, ten runs, median and 95% interval, two failures listed with reasons.

Enforced by: benchmark schema fields `runs` and `warmup` (v0.2); review.

### B-05 Comparisons are interleaved and tested for significance

Variants run in alternating order (ABABAB), not all of A then all of B, so drift in the environment does not favour one. A difference is claimed only when a test (benchstat, Mann-Whitney) gives p < 0.05; otherwise the report says there is no measurable difference.

Enforced by: `benchstat` output in the report; review.

### B-06 Every number names what limited it

A throughput figure states the resource that capped it and the evidence. "12 000 tps" is incomplete. "12 000 tps, limited by WAL fsync latency on the replicated volume; `iostat` shows w_await 1.8 ms" can be checked and argued with.

Enforced by: benchmark schema fields `limiter` and `limiter_evidence` (v0.2); review.

### B-07 The environment is captured by the tool, not typed in

Kernel, CPU model and governor, node count, storage class, CNI and its mode, MTU, versions of Cozystack, Kubernetes and the application, tool versions and exact command lines are collected automatically into `env.json` for every run.

Enforced by: scenario runner `env` collection (v0.2); review.

### B-08 Results are rows with fixed columns, and gaps are explicit

Each run appends one JSON line with fixed columns: scenario ID, product, image digest, topology, CPU and memory, fault and seed, measured values, pass or fail, reason, artefact paths. Coverage of the test matrix is computed from those rows by a script. A cell that could not be measured is a row with `unsupported` or `not measured` and the reason; it is never filled from a vendor's documentation, and a missing row is never read as a pass.

Enforced by: review; coverage audit script per suite.

### B-09 Competitor comparisons are fair and reproducible

All products run on the same hardware with each vendor's documented recommended configuration and their own safety mechanisms. The report publishes the scripts, the raw data and the configuration differences, cites each vendor's tuning guide, and records that the licence allows publishing benchmarks.

Enforced by: review; comparison report sections `config-diff`, `raw-data` and `licence-check`.

### B-10 Storage and network numbers state what they bypass

Storage benchmarks use `fio` with `direct=1` and a dataset larger than RAM unless the cache is the subject, and report IOPS with p99 and p99.9 completion latency per block size and queue depth. Network benchmarks state same-node, cross-node or cross-zone, pod or host network, number of streams, MTU and encryption.

Enforced by: review.

### B-11 Regressions are judged against a stored baseline

Nightly results are stored. A new run fails when it is significantly worse than the baseline, not when it merely differs from the previous run. Go micro-benchmarks use `go test -bench -count=10` and `benchstat` against the baseline.

Enforced by: review; baseline comparison job where a repository has nightly benchmarks.

## Further reading

- [research/05-live-cluster-chaos-load.md, Synthesis rules 16–27](../../research/05-live-cluster-chaos-load.md#synthesis) and the benchmark block of the scenario format.
- [research/00-own-practices.md, P1](../../research/00-own-practices.md#p1-field-test-suite-with-a-binding-test-plan-competitors-and-machine-readable-results-kuberoot-полевые-испытания): the kuberoot field-test rules on generator ceilings, repetitions and unsupported cells.

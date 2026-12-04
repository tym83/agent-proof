# Pilot: kubepkg

The design (docs/design/0001-agent-proof.md, success criterion 2) asks for at most two false positives when the verdict judges the merged pull requests of github.com/kuberoot-dev/kubepkg. This page records how that was measured, what the rules found, which findings were wrong, and what changed in the CLI because of them.

## Method

kubepkg was written before agent-proof existed, so none of its pull requests carries an acceptance report. A plain verdict fails every one of them on AP-REPORT-001 and hides what the code rules find. The pilot therefore runs `agent-proof verdict --no-report`, which skips the three AP-REPORT rules, lists them as not evaluated in the output and in evidence.json, and refuses `--pr` and `--report`, so the gate on a pull request cannot use it.

`hack/pilot.sh` drives the run. It reads the merged pull requests with `gh pr list` (read-only), fetches `refs/pull/*/head` so the heads of deleted branches stay reachable, and judges `merge-base(baseRefOid, headRefOid)..headRefOid` of each one. The merge base keeps commits that landed on `main` while the pull request was open out of the judged range. With `-t` it also runs `go test -json ./...` on the head and passes the result as `--test-json`, so AP-TEST-005 and AP-TEST-008 are evaluated. kubepkg has no `.agent-proof.yaml`, so every run used the built-in policy: no exclusions and a size limit of 400 changed lines.

The runs took place in the dev pod of the workshop cluster:

```bash
gh pr list -R kuberoot-dev/kubepkg --state merged --limit 100 \
  --json number,title,baseRefOid,headRefOid,mergeCommit > prs.json
hack/pilot.sh -r kuberoot-dev/kubepkg -d kubepkg -o run.jsonl -p prs.json -a bin/agent-proof -t
```

Every finding was then classified by hand against the code: true when the change does what the rule describes, false when it does not, and noise when the finding is accurate but tells a reviewer nothing useful.

## Results

All 44 merged pull requests (#1 to #45; #44 is still open) were judged. In the final run 20 of them fail and 24 pass; the failing set is the same before and after the fixes, because #3, the one pull request with false findings, also has true ones.

| Rule | Hits | Pull requests | True | False | Noise |
|---|---|---|---|---|---|
| AP-SIZE-001 | 19 | 19 | 19 | 0 | 0 |
| AP-GATE-001 | 16 | 9 | 16 | 0 | 0 |
| AP-CI-001 | 25 | 3 | 25 | 0 | 0 |
| AP-API-001 | 7 | 1 | 7 | 0 | 0 |
| AP-TEST-001, before the fix | 2 | 1 | 0 | 2 | 0 |
| AP-TEST-001, after the fix | 0 | 0 | 0 | 0 | 0 |
| AP-TEST-002 (warnings, do not block) | 63 | 5 | 4 | 0 | 59 |

Rules not listed raised nothing. AP-TEST-006 was not evaluated, because without `--pr` the CLI does not know whether a change is a bug fix (#2, #8, #14, #22 and others are titled `fix:`), and the pilot does not run new tests against the base code. AP-REPO-001 was not evaluated, because the pilot has no GitHub token.

### True findings

AP-SIZE-001 fired on 19 pull requests. Each of them changes more than 400 lines that are not generated: for example, #26 changes 2,627 hand-written lines next to 4,516 generated ones, and #3 changes 2,096 lines with no generated file at all. Even #36, which moved the module to the kuberoot-dev organisation, mixes the import path change with the new `--relocate` flag of `kubepkg repo index`, which is the mixed diff the rule exists to catch. The limit is a policy choice; under it, all 19 findings are correct.

AP-GATE-001 fired 16 times on workflows, CODEOWNERS and the Makefile, for example the new fuzz workflow in #24 ([fuzz.yaml](https://github.com/kuberoot-dev/kubepkg/blob/5c41f97698ef4e896e7a4ec9c61053bb3c845f76/.github/workflows/fuzz.yaml)) and the CODEOWNERS file added in #36 ([CODEOWNERS](https://github.com/kuberoot-dev/kubepkg/blob/0656bb4255d555030cadd976fdd31581dcd89fec/.github/CODEOWNERS)). Each of these changes needs the owner's approval under the design, and each finding names a real change to a gate file.

AP-CI-001 fired 25 times in #5, #7 and #24, every time on an action referenced by tag instead of a commit SHA, for example `actions/checkout@v4` in [ci.yaml of #5](https://github.com/kuberoot-dev/kubepkg/blob/7e6b61ed034e5468f1c73cbe91284e192874e1ab/.github/workflows/ci.yaml#L15).

AP-API-001 fired 7 times in #3, which removed exported symbols that a distribution building on kubepkg could import: `backend.Component.ArtifactName` and `ArtifactNamespace` ([backend.go at the base](https://github.com/kuberoot-dev/kubepkg/blob/0b15dcff479f5d808090587e7de78f79b94566ee/pkg/backend/backend.go#L44)), `controller.FluxPreparer` with its method and field, `controller.ArtifactName` ([desired.go at the base](https://github.com/kuberoot-dev/kubepkg/blob/0b15dcff479f5d808090587e7de78f79b94566ee/pkg/controller/desired.go#L112)) and `controller.Profile.ArtifactNamespace`. Without a report there is no mapping to the replacement, so the finding is what the rule promises.

The warnings of AP-TEST-002 ("assertion changed") in #3, #9 and #11 point at expectations that changed with behaviour. In #9 the expectation became stricter: `Uninstall` now has to return `backend.ErrUninstalling` while Argo CD removes the resources ([argo_test.go](https://github.com/kuberoot-dev/kubepkg/blob/1159ae53109d624046296544a8d4bfb7aa2b2725/pkg/backend/argo/argo_test.go#L110)). A warning does not block, and a reviewer should look at these lines.

### False positives and what changed

AP-TEST-001 reported `TestValuesLayerSecretsUnderComponent` and `TestValuesMissingSecretFails` as removed in #3. Both tests had moved with their code from `pkg/backend/helm` to `pkg/backend`; git records `pkg/backend/{helm => }/values_test.go` as a rename. The rule compared tests per directory, so a move between packages looked like a removal. The CLI now maps a test file renamed into another directory to that directory, so AP-TEST-001 finds the test in its new package. AP-TEST-002 compares the assertions of the moved copy, and an assertion dropped during a move is still reported. The change is the commit "fix(tests): compare a test moved to another package with its new copy", with tests in internal/engine/moves_test.go.

The pilot also showed a wrong location, which did not change any verdict. In #5, the unpinned actions of the `e2e` job were reported at the lines of the `test` job, because the line was the first occurrence of the text anywhere in the workflow. The search now starts at the job's key and gives repeated text successive occurrences (commit "fix(actions): locate each workflow finding within its own job").

Before these changes the pilot had two false positives; after them it has none.

### Noise that remains open

59 of the AP-TEST-002 warnings come from #12 and #26, which moved the API from `v1alpha1` to `v1beta1` and then to `v1`. The assertions changed only by the package qualifier (`v1beta1.PackageSourceSpec` became `v1.PackageSourceSpec`) or by the `apiVersion` in a recipe fixture. In addition, a call that passes `t` to a helper counts as an assertion, so setup helpers such as `writeFile(t, ...)` show up as "assertion changed". The warnings do not block, but 59 lines of them make a reviewer skim. A fix needs to recognise a rename applied across the whole diff; that is not a small change, so it stays open.

The built-in policy has no exclusions, so AP-SIZE-001 counts generated files such as `zz_generated.deepcopy.go` and the CRDs written by controller-gen. On kubepkg this inflates the reported numbers (4,516 of the 7,143 lines of #26 are generated) but does not change a verdict: every flagged pull request is over the limit without them. Excluding files with the standard `Code generated ... DO NOT EDIT.` header by default would make the numbers honest; until then a project lists them under `exclude`.

## What this pilot does not show

The verdict was not run with `--pr`, so approvals, the bug-fix detection from the title (AP-TEST-006) and the branch rules (AP-REPO-001) were not exercised. The report rules were skipped by design. The head test runs used Go 1.26.11 in the dev pod, not kubepkg's CI.

## Per pull request

The final run, with the fixes above. Every head built and its tests passed, so AP-TEST-005 and AP-TEST-008 had a run to judge and found nothing.

| Pull request | Verdict | Tests at head (passed/failed/skipped) | Findings |
|---|---|---|---|
| [#1](https://github.com/kuberoot-dev/kubepkg/pull/1) feat: kubepkg v0.1 | fail | 77/0/0 | AP-GATE-001 x1, AP-SIZE-001 x1 |
| [#2](https://github.com/kuberoot-dev/kubepkg/pull/2) fix(build): identify published packages by content, not compressed bytes | pass | 79/0/0 | none |
| [#3](https://github.com/kuberoot-dev/kubepkg/pull/3) feat: meta packages, Helm-chart packages, Flux and Argo CD backends, render | fail | 90/0/0 | AP-API-001 x7, AP-SIZE-001 x1, AP-TEST-002 warning x2 |
| [#4](https://github.com/kuberoot-dev/kubepkg/pull/4) feat: remove, recipe authoring and signed repositories | fail | 97/0/0 | AP-SIZE-001 x1 |
| [#5](https://github.com/kuberoot-dev/kubepkg/pull/5) feat: deploy the operator with a Helm chart, CI, releases and manifest patches | fail | 98/0/0 | AP-CI-001 x17, AP-GATE-001 x4, AP-SIZE-001 x1 |
| [#6](https://github.com/kuberoot-dev/kubepkg/pull/6) test(e2e): fix the remove checks of the install test | pass | 98/0/0 | none |
| [#7](https://github.com/kuberoot-dev/kubepkg/pull/7) feat: v0.2 — trust roots, hooks, readiness, several clusters, werf, metrics, docs site | fail | 112/0/0 | AP-CI-001 x5, AP-GATE-001 x3, AP-SIZE-001 x1 |
| [#8](https://github.com/kuberoot-dev/kubepkg/pull/8) fix(helm): an upgrade takes back fields operators changed | pass | 112/0/0 | none |
| [#9](https://github.com/kuberoot-dev/kubepkg/pull/9) feat: air-gapped clusters: pinned images, bundles and a mirror | fail | 124/0/0 | AP-GATE-001 x1, AP-SIZE-001 x1, AP-TEST-002 warning x1 |
| [#10](https://github.com/kuberoot-dev/kubepkg/pull/10) feat: kubepkg adopt takes over existing installations in place | fail | 127/0/0 | AP-GATE-001 x1, AP-SIZE-001 x1 |
| [#11](https://github.com/kuberoot-dev/kubepkg/pull/11) feat(hub): staged rollouts, safe moves between sets, versions per cluster | fail | 132/0/0 | AP-SIZE-001 x1, AP-TEST-002 warning x1 |
| [#12](https://github.com/kuberoot-dev/kubepkg/pull/12) feat(api)!: v1beta1, stored by clusters; v1alpha1 served, deprecated | fail | 132/0/0 | AP-SIZE-001 x1, AP-TEST-002 warning x26 |
| [#13](https://github.com/kuberoot-dev/kubepkg/pull/13) fix(cli): say so when the cluster runs an older kubepkg | pass | 132/0/0 | none |
| [#14](https://github.com/kuberoot-dev/kubepkg/pull/14) fix: what building a distribution found | fail | 141/0/0 | AP-GATE-001 x1, AP-SIZE-001 x1 |
| [#15](https://github.com/kuberoot-dev/kubepkg/pull/15) fix(repo): a version built for a newer kubepkg is left out, not fatal | pass | 142/0/0 | none |
| [#16](https://github.com/kuberoot-dev/kubepkg/pull/16) feat: SBOMs and vulnerability reports for packages, bundles and clusters | fail | 144/0/0 | AP-SIZE-001 x1 |
| [#17](https://github.com/kuberoot-dev/kubepkg/pull/17) feat(build): recipes check the upstream's image signatures | pass | 145/0/0 | none |
| [#18](https://github.com/kuberoot-dev/kubepkg/pull/18) fix: exclude on published charts loads; disabled subcharts' CRDs stay out | pass | 148/0/0 | none |
| [#19](https://github.com/kuberoot-dev/kubepkg/pull/19) feat: keep pods on the images their packages pin | fail | 151/0/0 | AP-SIZE-001 x1 |
| [#20](https://github.com/kuberoot-dev/kubepkg/pull/20) feat(build): recipes check the upstream's chart signatures | pass | 149/0/0 | none |
| [#21](https://github.com/kuberoot-dev/kubepkg/pull/21) feat(repo): roots delegate packages to their teams' keys | fail | 152/0/0 | AP-SIZE-001 x1 |
| [#22](https://github.com/kuberoot-dev/kubepkg/pull/22) fix(cli): warn about versions left out when reading --repo | pass | 156/0/0 | none |
| [#23](https://github.com/kuberoot-dev/kubepkg/pull/23) fix(repo)!: refuse unsigned repositories unless allowed | pass | 158/0/0 | none |
| [#24](https://github.com/kuberoot-dev/kubepkg/pull/24) test: fuzz what kubepkg reads from outside; check bundle manifests | fail | 184/0/0 | AP-CI-001 x3, AP-GATE-001 x1 |
| [#25](https://github.com/kuberoot-dev/kubepkg/pull/25) fix(repo): say when a root was made for a newer kubepkg | pass | 159/0/0 | none |
| [#26](https://github.com/kuberoot-dev/kubepkg/pull/26) feat(api): v1, stored by clusters; compatibility policy for 1.0 | fail | 188/0/0 | AP-GATE-001 x2, AP-SIZE-001 x1, AP-TEST-002 warning x33 |
| [#27](https://github.com/kuberoot-dev/kubepkg/pull/27) feat(operator): registry credentials from Secrets in the cluster | pass | 190/0/0 | none |
| [#28](https://github.com/kuberoot-dev/kubepkg/pull/28) feat: make the image policy's warnings visible | pass | 189/0/0 | none |
| [#29](https://github.com/kuberoot-dev/kubepkg/pull/29) fix(helm): recover interrupted releases; take over client-side applied ones | pass | 190/0/0 | none |
| [#30](https://github.com/kuberoot-dev/kubepkg/pull/30) fix(operator): retry the storage migration until it is done | pass | 194/0/0 | none |
| [#31](https://github.com/kuberoot-dev/kubepkg/pull/31) fix(operator): reconcile packages in parallel | pass | 193/0/0 | none |
| [#32](https://github.com/kuberoot-dev/kubepkg/pull/32) fix(operator): a registry Secret that does not exist means no credentials | pass | 195/0/0 | none |
| [#33](https://github.com/kuberoot-dev/kubepkg/pull/33) fix(build): render charts under the name and version they are published with | pass | 196/0/0 | none |
| [#34](https://github.com/kuberoot-dev/kubepkg/pull/34) fix(backend): platform values only with the keys a strict chart accepts | pass | 196/0/0 | none |
| [#35](https://github.com/kuberoot-dev/kubepkg/pull/35) fix: the image policy leaves system namespaces and admins' choices alone | pass | 196/0/0 | none |
| [#36](https://github.com/kuberoot-dev/kubepkg/pull/36) chore: move to the kuberoot-dev organization | fail | 199/0/0 | AP-GATE-001 x2, AP-SIZE-001 x1 |
| [#37](https://github.com/kuberoot-dev/kubepkg/pull/37) feat(operator): retry failed installs and upgrades with backoff | fail | 208/0/0 | AP-SIZE-001 x1 |
| [#38](https://github.com/kuberoot-dev/kubepkg/pull/38) feat(registry): reach plain HTTP registries per host | fail | 206/0/0 | AP-SIZE-001 x1 |
| [#39](https://github.com/kuberoot-dev/kubepkg/pull/39) feat(resolve): let a package choose variants of and pass values to what it requires | fail | 207/0/0 | AP-SIZE-001 x1 |
| [#40](https://github.com/kuberoot-dev/kubepkg/pull/40) fix(helm): take over existing CRDs on the first install | pass | 224/0/0 | none |
| [#41](https://github.com/kuberoot-dev/kubepkg/pull/41) fix(cli): keep a pre-release in the default constraint | pass | 224/0/0 | none |
| [#42](https://github.com/kuberoot-dev/kubepkg/pull/42) test(e2e): pin Argo CD in the argo suite | pass | 224/0/0 | none |
| [#43](https://github.com/kuberoot-dev/kubepkg/pull/43) test(e2e): let Argo CD's repo server reach Redis | pass | 224/0/0 | none |
| [#45](https://github.com/kuberoot-dev/kubepkg/pull/45) feat(repo): read repository indexes from an OCI registry | fail | 227/0/0 | AP-SIZE-001 x1 |

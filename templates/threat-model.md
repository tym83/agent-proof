<!--
Threat model for a design doc (principles/06-security.md, S-10). Required for
any change that adds a trust boundary, endpoint, CRD, webhook, RBAC rule or
external integration. Put it in the design doc's Security section or next to
it as threat-model.md. It follows the four questions of the Threat Modeling
Manifesto, with STRIDE per trust boundary and attack trees for the worst
outcomes. Keep it short; go deep only on the multi-tenancy boundary.
-->

## Threat model

### 0. Metadata

- Component or feature: <name>
- Version or pull request: <link>
- Authors: <names>
- Reviewed by (security role): <name or agent>
- Date: YYYY-MM-DD
- Next review: when a new boundary, CRD, external call or RBAC rule is added, or in 12 months

### 1. What are we working on?

- Purpose and non-goals. State security non-goals explicitly, for example "does not protect against a malicious cluster administrator".
- Actors: <tenant user, tenant admin, platform admin, controller service account, external system, AI agent if any>.
- Assets: <secrets, tenant data, kubeconfigs, signing identity, billing data, availability of the control plane>.
- Data-flow diagram (Mermaid) with trust boundaries drawn, for example browser to API, tenant cluster to host cluster, controller to kube-apiserver, CI to registry, agent to tools.
- Entry points: <CRDs and fields, HTTP endpoints, webhooks, CLI flags, files read, network ports>.
- Privileges: <RBAC of each service account with a link to its golden file, Linux capabilities, host access>.
- Dependencies: <images by digest, charts, Go modules, npm packages, external services>.

### 2. What can go wrong?

One row per threat, grouped by trust boundary. STRIDE: Spoofing, Tampering, Repudiation, Information disclosure, Denial of service, Elevation of privilege. Likelihood and impact: L, M or H.

| ID | Boundary or element | STRIDE | Threat | Likelihood | Impact | Mitigation | Test that proves it | Status |
|----|---------------------|--------|--------|------------|--------|------------|---------------------|--------|
| T1 | <tenant to host API through an aggregated API> | I | <tenant reads another tenant's Secret> | M | H | <per-tenant RBAC filter in the API server> | <`e2e/isolation/secret_cross_read_test.go`> | mitigated |

Coverage prompts. Tick each, or mark it N/A with a reason:

- [ ] Kubernetes threat matrix tactics: initial access, execution, persistence, privilege escalation, defence evasion, credential access, discovery, lateral movement, impact.
- [ ] Supply chain: dependency, image, chart, GitHub Action, build system, signing identity.
- [ ] Privacy (LINDDUN GO), if personal data is processed.
- [ ] LLM and agents (OWASP LLM and Agentic Top 10, Rule of Two), if a model is in the flow: prompt injection through data, excessive agency, output that gets executed.
- [ ] Availability: quota exhaustion, reconcile storms, a webhook outage locking the cluster.

Attack trees for the one to three worst outcomes. The root is the attacker's goal, the leaves are concrete steps, and each leaf points to a threat ID above.

```
Goal: <read another tenant's database credentials>
├── <guess the kubeconfig Secret name in another namespace> → T1
└── <abuse a tenant-controlled value rendered into a Helm template> → T4
```

### 3. What are we going to do about it?

- For each threat: mitigate, eliminate, transfer or accept. An accepted risk has an owner and a review date.
- Security requirements this change adds, with ASVS 5.0 IDs for web and API work.
- Secure defaults: what is on by default, and what the user must opt into.

### 4. Did we do a good enough job?

- [ ] Every row with status "mitigated" links an automated test or a policy test that passes.
- [ ] Everything that cannot be automated is added to the pentest checklist for the next run.
- [ ] Residual risks that users can see are listed in the security section of the release notes.
- [ ] The security reviewer did not write the code, and their findings are resolved in the review log.

# Checking a change before pushing

Every push starts CI, and a CI run that fails on a lint finding costs a round trip of several minutes. `agent-proof check --local` runs the same linters, scanners, tests and gate on the working tree, so the agent or the developer sees the result before pushing.

## What it runs

The command compares the working tree with the merge base of the remote default branch, or with the revision given in `--base`. It runs every tool that applies to the repository and is installed:

- golangci-lint, with the repository's `.golangci.*` or the agent-proof config;
- govulncheck on the working tree and, when something vulnerable is called, on the base;
- osv-scanner on the lockfiles;
- zizmor on the changed workflow files;
- gitleaks on the change.

After the tools it runs `go test -json` and the verdict's code and test rules, the same ones that the local gate checks. `--skip-tests` leaves the tests and the gate out, and `--tools golangci-lint,govulncheck` narrows the run to the named tools.

As in CI, only what the change introduces counts. A lint finding counts when it sits on a line the change adds, and a vulnerability counts when the base does not have it. The command prints the existing findings as one count per tool, and lists the findings that only the repository owner can clear (for example a change to a gate file) separately. It exits 1 when anything new is found, in advisory mode as well as in strict mode, because a finding that the change introduced should be fixed before the push whatever the policy says. With `--scope all` every finding counts, which suits a repository that keeps no debt.

For a Go module below the repository root, pass its directory with `-C`: the tools and tests run there, and the findings carry paths from the root, as in CI with the `working-directory` input.

```bash
agent-proof check --local
agent-proof check --local --skip-tests --tools golangci-lint
```

## Running it in a cluster

The tools need several gigabytes of caches, and the race detector and govulncheck take a lot of processor time. The manifest [hack/local-check-pod.yaml](../hack/local-check-pod.yaml) creates a pod with every tool and keeps the tools and the Go and npm caches on a volume, so they survive a restart:

```bash
kubectl apply -n <namespace> -f hack/local-check-pod.yaml
kubectl wait -n <namespace> --for=condition=Ready pod/agent-proof-check --timeout=15m
```

The first start installs the tools, which takes a few minutes; the pod becomes Ready when they are in place. Copy the repository into the pod and run the check there:

```bash
tar --exclude=node_modules -cf - . |
  kubectl exec -i -n <namespace> agent-proof-check -- bash -c 'mkdir -p /cache/src && tar -xf - -C /cache/src'
kubectl exec -n <namespace> agent-proof-check -- bash -c 'git config --global --add safe.directory /cache/src && cd /cache/src && agent-proof check --local'
```

The files arrive with the owner from your machine, so git in the pod has to be told that the directory is safe; that is what the first command does.

When the work is finished, delete the pod; the volume can stay for the next change, or be deleted with `kubectl delete -n <namespace> pvc agent-proof-cache`.

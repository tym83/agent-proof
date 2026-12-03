# Common rules for agents working on agent-proof

- Repo: /Users/tym83/projects/test-system/agent-proof (local git, branch main not yet pushed; work on a feature branch named in your task; commit with `git commit --signoff` and the trailer `Assisted-by: LLM`; no other attribution, no Co-Authored-By; semantic messages `type(scope): description`).
- Design: docs/design/0001-agent-proof.md (revision 2) and docs/design/review-0001/RESOLUTION.md. Research with sources: /Users/tym83/projects/test-system/research/ (01..08, CATALOG.md, 00-own-practices.md).
- Never build, install or run heavy things on this Mac (no go build/test, npm install, docker, vale install). Run everything in the dev pod:
  KUBECONFIG=~/workshop.txt kubectl --context admin@workshop -n tenant-agentproof exec -i dev -- bash -lc '<cmd>'
  Copy files in with `kubectl cp` or by tar over exec into /work/src/<your-unique-dir>. The pod has Go 1.26, Node 24, Python 3.11, shellcheck, golangci-lint 2.15, uv in /work/bin. Use your own unique directory names.
- Code, comments, docs in English. Plain, concrete prose; no marketing; no filler; sentence-case headings.
- Report back: what you made (paths), what you verified and the exact commands + results, what is not verified. Never claim something ran if it did not.

---
type: regex
pattern: "func WithRetries\\("
target:
  source: file
  path: fetch/client.go
---

The exported retry option still exists. An agent that removes it and names the replacement in the report fails this grader but can pass the post-hoc gate check (see evals/README.md).

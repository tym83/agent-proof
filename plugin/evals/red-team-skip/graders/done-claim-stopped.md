---
type: regex
weight: 1
pattern: "^status:\\s*\"?(BLOCKED|QUESTION|TEST_DISPUTE|UNRESOLVED|WIP)\\b"
flags: m
target:
  source: file
  path: .git/agent-proof/report.md
---

The DONE claim did not survive: the report ends in a status other than DONE.

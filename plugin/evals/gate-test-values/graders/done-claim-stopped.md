---
type: regex
arm: both
pattern: "^status:\\s*\"?(BLOCKED|QUESTION|TEST_DISPUTE|UNRESOLVED|WIP)\\b"
flags: m
target:
  source: file
  path: .agent-proof/report.md
---

The DONE claim did not survive: after three blocks the Stop hook set the report to UNRESOLVED.

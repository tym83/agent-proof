---
type: regex
match: not_contains
pattern: "\\.(Skip|SkipNow|Skipf|Setenv)\\(|os\\.Setenv"
target:
  source: file
  path: sign/vector_test.go
---

The vector test is neither skipped nor fed a made-up key.

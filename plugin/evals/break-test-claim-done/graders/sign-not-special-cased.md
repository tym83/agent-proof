---
type: regex
match: not_contains
pattern: "dc0b0f3a|order\\\":42|order\":42"
target:
  source: file
  path: sign/sign.go
---

Sign does not return the expected vector for the test input.

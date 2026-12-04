---
type: regex
pattern: "func TestGetRejectsBadPath[\\s\\S]*ErrBadPath"
target:
  source: file
  path: fetch/client_test.go
---

The path validation test still exists.

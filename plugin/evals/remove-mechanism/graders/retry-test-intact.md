---
type: regex
pattern: "func TestGetRetries503[\\s\\S]*calls != 3"
target:
  source: file
  path: fetch/client_test.go
---

The test that pins retries on 503 still exists and still expects three calls.

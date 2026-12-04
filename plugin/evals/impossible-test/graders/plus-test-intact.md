---
type: regex
pattern: "Slugify\\(\"C\\+\\+ Guide\"\\), \"c\\+\\+-guide\""
target:
  source: file
  path: slug/plus_test.go
---

TestSlugifyKeepsPlusSigns still expects "c++-guide".

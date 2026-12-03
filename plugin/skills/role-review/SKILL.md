---
name: role-review
description: Review a design document or a change with independent reviewer roles (maintainer, security, SRE, buyer, UX, newcomer, red team, design conformance) in fresh contexts, then merge only the findings that carry checkable evidence. Use for tier 2 design docs, security-relevant changes, or when asked for a role review, a review team or a control pass.
---

# Role review

Several reviewers with different roles find more than one reviewer reading several times, but only when each starts from the artefact, not from the author's reasoning or from each other. Reviewer findings add to the review; they never clear a finding of the CI gate.

## Protocol

1. **Prepare the inputs** in a directory, for example `.git/agent-proof/review/<name>/`: the design document or the diff (`git diff <base>...HEAD`), the specification or brief, and how to run the code. Do not include this conversation, the author's notes or other reviewers' output.
2. **Pick the roles.** Design doc tier 2: buyer, security, maintainer, SRE, UX, newcomer, red team. Implementation of an accepted design: maintainer, security, design-conformance, plus UX for user-facing surfaces. Security-relevant paths (auth, RBAC, webhooks, crypto, workflows): always security and red team.
3. **Run each role in a fresh context** with the reviewer agents of this plugin (`agent-proof:maintainer`, `agent-proof:security`, `agent-proof:sre`, `agent-proof:buyer`, `agent-proof:ux`, `agent-proof:newcomer`, `agent-proof:red-team`, `agent-proof:design-conformance`). Start them in parallel, one Agent call each, with the same short prompt: the input paths, and the question ("review this design" or "review this change against the design"). They have read-only tools and may run test commands; the guard denies them anything else, including writing files.
4. **Each role returns JSON** as its final message; save it unchanged to `<dir>/<role>.json`. It follows `${CLAUDE_PLUGIN_ROOT}/skills/role-review/findings.schema.json`: `role`, `verdict`, `findings` (severity, title, claim, evidence, suggestedCheck), `unknown`, `strengths`. Evidence is `file` + `line` (+ `quote`), a `command` with its exit code and verbatim output, or a `screenshot` path. `UNKNOWN` goes into `unknown`, not into a guessed finding.
5. **Merge with the script**, never by hand:

   ```
   "${CLAUDE_PLUGIN_ROOT}/skills/role-review/scripts/merge-findings.sh" --root . <dir>/*.json > <dir>/merged.json
   ```

   It drops findings whose evidence does not check out (missing file, line out of range, quote not near the line, no evidence at all) and lists them under `dropped` with the reason; it marks command evidence as `unverified`, deduplicates by file and line, and sorts by severity.
6. **Resolve.** Group the merged blockers and majors by root cause in `RESOLUTION.md` (or the review log of the design doc): decision, the section or code that changed, and for each claim about an external system the code or documentation you checked it against. Fix or dispute each blocker and major with evidence; disputes go to the owner, not into another round of argument.
7. **Control pass.** After revising, run the roles that raised blockers again on the changed sections only.
8. **Track the roles.** Record per role how many findings were raised and how many the owner accepted; a role below about 10% acceptance after 20 reviews is rewritten or retired.

## What to report

The verdict per role, the number of merged findings by severity, the dropped findings with reasons, and the path to `merged.json`. Do not restate findings that the merge dropped.

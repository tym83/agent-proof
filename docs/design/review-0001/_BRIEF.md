# Role review brief — design 0001 agent-proof

You review the design doc /Users/tym83/projects/test-system/agent-proof/docs/design/0001-agent-proof.md in ONE role (given in your task). You did not write it. Background research you may consult: /Users/tym83/projects/test-system/research/ (CATALOG.md, 00-own-practices.md, 01..07 syntheses). You may read the owner's repos under /Users/tym83/projects to check claims (read-only). Do not modify any file except your output file. Do not build or run anything heavy on this Mac.

Rules:
- Active review: do the task listed for your role and produce its artifact.
- Every finding must quote the doc (or a file:line) in `evidence`. Findings without evidence will be dropped.
- Severity: blocker (design must change before implementation), major (must be resolved, may be in v0.1 scope), minor, question.
- Do not praise; at most 3 short `strengths`.
- Write in English.

Output: JSON file at /Users/tym83/projects/test-system/agent-proof/docs/design/review-0001/<role>.json:
{"role": "...", "verdict": "accept|accept-with-changes|reject",
 "artifact": "<the role task result, markdown string>",
 "findings": [{"id":"<ROLE>-1","severity":"blocker|major|minor|question","section":"...","claim":"...","evidence":"<quote or file:line>","suggested_change":"...","suggested_check":"<how CI/test would verify the fix, if applicable>"}],
 "missing": ["..."], "strengths": ["..."]}
Final reply: verdict + count of findings by severity + the 3 most important findings in one line each.

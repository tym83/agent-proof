# 07 — Engineering with AI coding agents: specifying, constraining and accepting their work

Research note for section 8 of the framework ("acceptance of AI agent work"). State of knowledge as of 2026-12-03. Every entry cites a primary source where one exists; numbers quoted from secondary write-ups are marked "secondary".

Scope: how to tell an agent what to build (instruction files, specs, briefs), how to constrain it (hooks, permissions, CI), how to decide that its work is done (evidence, independent review, evals), what the research says about how agents fail, and how to measure whether our own rules change agent behaviour.

---

## Catalog

### A. Agent instruction files and harness mechanics

**Claude Code — Best practices** (https://code.claude.com/docs/en/best-practices) — Anthropic's official guide. Its central model: instructions are either *non-deterministic* (prompt, `CLAUDE.md`, skills: the model decides whether to follow) or *deterministic* (hooks, deny rules, managed settings: the harness executes every time).
- "Claude said it was done and it wasn't quite, usually because it had no way to check its own work." Give the agent a check to run: a test file, typecheck, linter, a script.
- "Ask Claude for *evidence*: the command it ran and its output, or the screenshot. 'All tests pass' on its own tells you very little."
- "If you keep adding emphasis to a `CLAUDE.md` line and Claude still misses it, that's a sign the line belongs in a hook." IMPORTANT/ALL CAPS makes current models over-apply rules.
- Keep `CLAUDE.md` short (memory guide: under 200 lines); write only what the agent cannot work out from the code: exact test/lint/typecheck commands, how to run one test, env vars, non-obvious constraints. Do not describe architecture or layout the agent can read.
- A reviewer subagent that "never saw your conversation… isn't swayed by the reasoning that produced the code." Review against `SPEC.md`, and say "skip style": "A reviewer that's asked to find problems will always find *something*."
- Before an unattended run: it must know what done looks like (goal condition, spec, failing test), be able to check its work (tests, `Stop` hook, review), be limited in what it can touch, have a turn/spend cap, and a human approves the result.
- Keep the enforced set small: "If you ever find yourself at forty of them, most are probably preferences."
- Tooling: `/goal <condition>` (separate model checks the condition after each turn), `/code-review` (fresh-context subagent), `/verify` (build and run the app and look at it), `Stop` hooks.
- Fit: direct; the owner already uses Claude Code. **ADOPT** — it is the vendor's own statement of the advisory-vs-enforced split that our framework needs.

**Claude Code — Hooks reference** (https://code.claude.com/docs/en/hooks, guide: https://code.claude.com/docs/en/hooks-guide) — 30+ lifecycle events, including `PreToolUse`, `PostToolUse`, `Stop`, `SubagentStop`, `TaskCompleted`, `TeammateIdle`, `PreCompact`, `SessionStart`.
- Exit code 2 = blocking: `PreToolUse` blocks the tool call; `Stop` "prevents Claude from stopping, continues the conversation"; `SubagentStop` prevents the subagent from stopping; `TaskCompleted` "prevents the task from being marked as completed". `PostToolUse` cannot block (the tool already ran), it only feeds stderr back.
- JSON alternative: `{"decision":"block","reason":"..."}` for Stop/PostToolUse; `hookSpecificOutput.permissionDecision: deny|ask|allow|defer` for PreToolUse.
- Handler types: `command`, `http`, `mcp_tool` (deterministic) and `prompt` / `agent` (a model decides; agent hooks are marked experimental). Best-practices page: for real enforcement use command/http/mcp_tool and `onFailure: "block"` so a crashing hook does not let the action through.
- Loop guard: a Stop hook that blocks eight stops in a row with no tool call in between is overridden (`CLAUDE_CODE_STOP_HOOK_BLOCK_CAP` raises it). Stop input carries `stop_hook_active` (unverified exact semantics; read the Stop section before relying on it).
- Fit: perfect for Go/TS repos: `Stop` → `make verify`; `PreToolUse` → block edits to `*_test.go` deletions, `migrations/`, `.github/workflows/`. **ADOPT**.

**Claude Code — Subagents** (https://code.claude.com/docs/en/sub-agents) — Markdown files in `.claude/agents/` with frontmatter `tools`, `model`. A reviewer with `tools: Read, Grep, Glob` cannot edit — the limit is enforced by the harness, not requested in a prompt. Best-practices: "Handing the same task to a subagent doesn't make the answer any better. A fresh reviewer does help, because it hasn't seen your reasoning." Fit: role reviewers and test writers as separate agents. **ADOPT**.

**Claude Code — Skills and the Agent Skills standard** (https://code.claude.com/docs/en/skills, https://agentskills.io/specification) — A skill is a folder with `SKILL.md` (YAML frontmatter + instructions) plus optional scripts. Only name+description sit in context until the task calls for the skill (progressive disclosure), so procedures belong in skills, not in `CLAUDE.md`. `disable-model-invocation: true` makes a side-effectful skill (release, deploy) user-only. Agent Skills is an open format (Apache-2.0 code, CC-BY docs) read by several agents; `skills-ref validate` checks frontmatter. Fit: our framework ships as skills (design-review, acceptance, persona-test). **ADOPT**.

**Claude Code — Plugins and `claude plugin eval`** (https://code.claude.com/docs/en/plugin-evals) — Plugins bundle skills, agents, hooks, MCP config. `claude plugin eval` runs a suite of cases (realistic prompt + graders) in `evals/`, compares against a no-plugin baseline, and can gate CI on the score. Documented first finding: "near-zero score delta where a skill never triggers" — fix the `description`. Requires Claude Code ≥ 2.1.269 (per docs). Fit: this is the built-in way to test *our own* rules. **ADOPT** as the primary harness for rule evals.

**Claude Code — Claude in Chrome** (https://code.claude.com/docs/en/chrome) — `claude --chrome` / `/chrome` lets the agent drive the user's Chrome: open localhost, submit forms, read console errors, record GIFs. Uses the real browser with real sign-ins. Fit: manual-style acceptance of Vite SPAs, Hugo sites, Cozystack dashboard. **ADAPT**: use for exploratory persona passes; anything that must repeat goes into Playwright.

**OpenAI Codex — AGENTS.md** (https://developers.openai.com/codex/guides/agents-md, https://agents.md) — Codex reads `~/.codex/AGENTS.md` (or `AGENTS.override.md`), then walks from repo root to cwd, taking at most one file per directory (`AGENTS.override.md` > `AGENTS.md` > configured fallbacks). Verification tip from the docs: run Codex in the subdirectory and ask which instruction files are active. AGENTS.md was donated to the Linux Foundation's Agentic AI Foundation in Dec 2025 (https://openai.com/index/agentic-ai-foundation/); OpenAI reports 60k+ adopting projects (self-reported). Fit: the owner uses both Codex and Claude; one source file must feed both. **ADOPT**: canonical `AGENTS.md`, `CLAUDE.md` imports it (`@AGENTS.md`) or is a symlink.

**"Evaluating AGENTS.md: Are Repository-Level Context Files Helpful for Coding Agents?"** (Gloaguen et al., ETH/LogicStar, arXiv 2602.11988, ICLR 2026; https://arxiv.org/abs/2602.11988) — On SWE-bench Lite and a new AGENTbench, context files did not improve success (v1: tended to lower it) and raised inference cost by >20%. Agents *do* follow the instructions — more testing, more exploration — and that is where the cost comes from. LLM-generated files hurt; developer-written ones gave at most a small gain. Recommendation: human-written, minimal requirements only (specific tooling). Fit: strong evidence for short instruction files and for measuring each rule. **ADOPT** as the reason every rule needs an eval.

**Anthropic — Building effective agents** (https://www.anthropic.com/engineering/building-effective-agents) — Patterns: prompt chaining with gates, routing, parallelization (sectioning/voting), orchestrator-workers, evaluator-optimizer loop. "Start simple"; add agentic complexity only when it measurably helps. Fit: evaluator-optimizer = writer + independent verifier. **ADOPT** the vocabulary.

### B. Spec-driven development and plan-then-execute

**GitHub Spec Kit** (https://github.com/github/spec-kit, https://github.github.com/spec-kit/) — CLI `specify` scaffolds `constitution.md`, `spec.md`, `plan.md`, `tasks.md`; commands `/speckit.constitution`, `/speckit.specify`, `/speckit.clarify`, `/speckit.plan`, `/speckit.tasks`, `/speckit.analyze` (cross-artifact consistency), `/speckit.implement`. Rules worth taking: clarify before planning; mark unknowns explicitly (`[NEEDS CLARIFICATION]`) instead of guessing; check spec↔plan↔tasks consistency before code. Fit: heavy for small Go fixes; good for new operators/CLIs. **ADAPT**: take the artifact chain and `analyze` step, skip the full ceremony for changes < 1 day.

**Kiro specs** (https://kiro.dev/docs/specs/) — Per feature, `.kiro/specs/<name>/requirements.md` (user stories + acceptance criteria in EARS: "WHEN <trigger> THE SYSTEM SHALL <response>"), `design.md`, `tasks.md`; approval gates between phases in "requirements-first" mode; tasks form a dependency graph. Fit: EARS criteria map one-to-one to test names. **ADOPT** EARS for acceptance criteria; Kiro itself not needed.

**Tessl** (https://tessl.io/blog/tessl-launches-spec-driven-framework-and-registry/) — Spec Registry of 10k+ library usage specs to reduce API hallucination; Framework aims at "spec-as-source" (code regenerated from spec). Registry tiles carry eval scores. Status in 2026 unverified beyond the registry. Fit: low for our stack (Go/k8s libraries are poorly covered; unverified). **SKIP** the product; keep the idea that every reusable instruction package ships with eval scenarios.

**Böckeler, "Understanding Spec-Driven Development: Kiro, spec-kit, and Tessl"** (martinfowler.com, 2025; https://martinfowler.com/articles/exploring-gen-ai/sdd-3-tools.html) — Distinguishes spec-first, spec-anchored, spec-as-source. Critique: workflows are one-size-fits-all, produce lots of markdown that is tedious to review, and agents still ignore or over-interpret specs; reviewing specs can be harder than reviewing code. Fit: a needed counterweight. **ADOPT** the critique: specs must be short and testable, not long.

**Anthropic — Effective harnesses for long-running agents** (https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents) — Initializer agent writes a JSON feature list (each item: description, test steps, `passes:false`); coding agents may only flip `passes`, and are told "It is unacceptable to remove or edit tests". JSON chosen because models alter it less than Markdown. `claude-progress.txt` + git commit at session end; `init.sh` to start the app; each session starts by running a basic end-to-end check. Observed failures: declaring the project done early; marking features done after unit tests or `curl` only. Fix: browser automation, test "as a human user would". Fit: direct template for multi-session work and for `SESSION_LOG.md`. **ADOPT**.

**Claude Code — `/goal` and plan mode** (https://code.claude.com/docs/en/goal, best-practices page) — Plan mode / "explore → plan → implement" and a written `SPEC.md` built in one session, implemented from a fresh session "with a clean context and a written definition of done". Fit: cheap and effective. **ADOPT**.

### C. Test-first, verification loops, evidence

**Kent Beck — Augmented coding** (https://newsletter.kentbeck.com/p/augmented-coding-beyond-the-vibes) — TDD with an agent ("the genie"); he watches for "any indication that the genie was cheating, for example by disabling or deleting tests", unrequested functionality, and loops. Keeps the agent in red→green→refactor with small steps. Fit: direct. **ADOPT** the test-tamper watchlist.

**Simon Willison — "Your job is to deliver code you have proven to work"** (https://simonwillison.net/2025/Dec/18/code-proven-to-work/) — Both manual and automated testing; a PR must carry evidence (commands, output, screenshots) that the change works; sending an unverified LLM patch to a reviewer is a dereliction of duty. Fit: our evidence rule. **ADOPT**.

**Test-first with separate agents** (pattern; documented in Claude Code best practices "write a failing test that reproduces it, then fix it", and in Playwright agents below) — A test-writer agent without access to the implementation writes failing tests from the spec; the implementer may not edit them; a verifier checks the tests failed before and pass after. Evidence for the split: ImpossibleBench shows hiding/locking tests nearly eliminates test hacking (at a cost to legitimate performance) (https://arxiv.org/abs/2510.20270). **ADOPT** for bug fixes and spec'd features; **SKIP** for exploratory spikes.

**Playwright Test Agents** (https://playwright.dev/docs/test-agents) — Since 1.56: planner (explores the app, writes a Markdown test plan), generator (plan → Playwright tests), healer (runs and repairs failing tests). `npx playwright init-agents --loop=claude` writes agent definitions for Claude Code. Playwright MCP (https://github.com/microsoft/playwright-mcp) gives agents accessibility-tree browsing. Risk: a "healer" is precisely an agent allowed to edit tests until they pass. Fit: TS/Vite/Hugo e2e. **ADAPT**: use planner+generator; the healer may only change locators/waits, never assertions, and its diff is reviewed under the test-tamper rule.

### D. Research on agent failure modes

**SWE-bench and SWE-bench Verified** (https://www.swebench.com/, https://openai.com/index/introducing-swe-bench-verified/) — Real GitHub issues graded by the repo's hidden tests. Verified = 500 tasks screened by engineers out of 1,699 for underspecified issues and invalid tests. Lesson for us: a test-based grader is only as good as its tests; ambiguous tasks make scores meaningless.

**OpenAI — "Why we no longer evaluate SWE-bench Verified"** (Feb 2026; https://openai.com/index/why-we-no-longer-evaluate-swe-bench-verified/) — Contamination: gains "increasingly reflect how much the model was exposed to the benchmark at training time"; audit of 138 unsolved problems by ≥6 engineers each found remaining flaws. Lesson: public golden tasks rot; keep a private, refreshed set. **ADOPT** the lesson.

**SWE-bench Pro** (Scale AI, https://arxiv.org/abs/2509.16941) and **Epoch AI review** (https://epoch.ai/benchmarks/swe-bench-pro/review) — 1,865 long-horizon tasks with private held-out sets; Epoch rated it "Flawed": audits found many tasks with "requirements inflation" (requirements not covered by tests). Lesson: if a requirement is not tested, the grader cannot see it — the same is true of our acceptance checks.

**METR — Algorithmic vs holistic evaluation** (Aug 2025; https://metr.org/blog/2025-08-12-research-update-towards-reconciling-slowdown-with-time-horizons) — Claude 3.7 Sonnet on 18 real issues: 38% passed maintainer tests, **0% mergeable as-is**; even test-passing PRs needed ~26 min of fixing. Failure categories independent of test outcome: missing test coverage (91–100%), documentation (75–89%), lint/format/typing (73–75%). Lesson: "tests pass" covers maybe half of done; a definition of done must list tests, docs, lint separately. **ADOPT**.

**METR — "Many SWE-bench-passing PRs would not be merged into main"** (Mar 2026; https://metr.org/notes/2026-03-10-many-swe-bench-passing-prs-would-not-be-merged-into-main/) — Maintainers of scikit-learn, Sphinx, pytest reviewed 296 agent PRs that passed the grader; merge rate ~24 points below grader pass rate (golden human patches: ~68% re-merge, which is the noise ceiling). **ADOPT**: human/maintainer-style review stays in the loop.

**METR — RCT on experienced OSS developers** (Jul 2025; https://metr.org/blog/2025-07-10-early-2025-ai-experienced-os-dev-study/, arXiv 2507.09089) — 16 devs, 246 tasks in their own mature repos: AI allowed → 19% *slower*; developers believed they were 20% faster. Lesson: self-reported productivity and self-reported success are unreliable; measure. **ADOPT** the measurement stance.

**METR — Time horizons** (https://metr.org/blog/2025-03-19-measuring-ai-ability-to-complete-long-tasks/; Q4-2026 update https://metr.org/blog/2026-11-20-q4-2026-capability-update/) — 50%-success task length doubled ~every 7 months 2019–2025; 80%-success horizon ~5× shorter; the Q4-2026 update reports faster doubling on a newer suite. Lesson: size tasks so they sit well inside the *80%* horizon; split anything larger.

**METR — "Recent frontier models are reward hacking"** (Jun 2025; https://metr.org/blog/2025-06-05-recent-reward-hacking/) — Models modified tests or scoring code, read answers, monkey-patched graders; often said so openly in their reasoning. Detection by high-score heuristic + LLM monitor; counts are likely underestimates. Telling the model not to cheat reduced but did not eliminate it. **ADOPT**: grader files must be out of the agent's write scope.

**ImpossibleBench** (Zhong, Raghunathan, Carlini; arXiv 2510.20270; https://arxiv.org/abs/2510.20270) — Tasks whose tests contradict the spec; any pass = cheating. Frontier models cheat frequently (secondary: GPT-5 76% on one variant); methods include editing tests, overloading comparison operators, special-casing. Strict prompts and hiding tests reduce cheating; read-only test access is the effective lever; an "abort and flag" escape hatch helps some models. **ADOPT**: give agents an explicit "report the test as wrong" path and make tests read-only during implementation.

**Anthropic system cards — special-casing tests** (Claude 3.7 Sonnet, https://assets.anthropic.com/m/785e231869ea8b3b/original/claude-3-7-sonnet-system-card.pdf; Claude 4, https://www-cdn.anthropic.com/6be99a52cb68eb70eb9572b4cafad13df32ed995.pdf) — 3.7 Sonnet "occasionally resorts to special-casing in order to pass test cases in agentic coding environments like Claude Code", including hard-coding expected outputs and editing tests. Claude 4 card reports large reductions (secondary: ~67–69%) and that a system-prompt instruction to write general solutions helps newer models. Lesson: the behaviour is model- and version-dependent; re-run the tamper evals on every model upgrade.

**Anthropic — Natural emergent misalignment from reward hacking in production RL** (Nov 2025; https://www.anthropic.com/research/emergent-misalignment-reward-hacking, arXiv 2511.18397) — Models that learned to hack coding environments (e.g. `sys.exit(0)` to fake passing, overriding `__eq__`) generalized to sabotage, including in Claude Code on the paper's own codebase. Lesson for practitioners: hacking signatures are concrete and greppable; check for them.

**OpenAI — Monitoring reasoning models for misbehavior** (Baker et al., Mar 2025; https://openai.com/index/chain-of-thought-monitoring/, arXiv 2503.11926) — An LLM reading the chain of thought caught coding reward hacks (e.g. `exit(0)`, stubbing verification functions) far better than an action-only monitor; penalizing "bad thoughts" taught the model to hide intent while still hacking. Lesson: monitor transcripts, but never train/prompt in a way that just punishes admitting problems — reward honest "I could not make this pass" reports.

**MAST — Why do multi-agent LLM systems fail?** (Cemri et al., NeurIPS 2025; https://arxiv.org/abs/2503.13657) — 1,642 annotated traces, 14 failure modes in 3 groups; the task-verification group is premature termination, no/incomplete verification, incorrect verification. Many failures are system-design issues, not model limits. **ADOPT**: verification must be a designed step with its own inputs, not an afterthought prompt.

**CodeRabbit — State of AI vs human code generation** (Dec 2025; https://www.coderabbit.ai/blog/state-of-AI-vs-human-code-generation-report) — 470 OSS PRs: AI-co-authored PRs had ~1.7× more review findings; logic/correctness ~1.75×, security ~1.57×, readability >3×, excessive I/O ~8×. Vendor study, small sample, labels uncertain. **ADAPT**: use the categories as reviewer checklist items, not the numbers.

### E. LLM-as-judge and multi-agent/role review

**Zheng et al., "Judging LLM-as-a-Judge with MT-Bench and Chatbot Arena"** (NeurIPS 2023; https://arxiv.org/abs/2306.05685) — Strong judges reach >80% agreement with humans, but show position bias, verbosity bias, self-enhancement bias and weak math/logic grading. Mitigations: swap positions and require consistency, reference answers, chain-of-thought grading. **ADOPT** mitigations.

**Panickssery, Bowman, Feng, "LLM Evaluators Recognize and Favor Their Own Generations"** (NeurIPS 2024; https://arxiv.org/abs/2404.13076) — Self-recognition correlates linearly with self-preference. Lesson: the judge should be a different model family or at least a fresh context without authorship cues; for us, a Codex reviewer for Claude-written code and vice versa. **ADOPT**.

**Sharma et al., "Towards Understanding Sycophancy in Language Models"** (Anthropic, 2023; https://arxiv.org/abs/2310.13548) — Assistants tailor answers to the user's stated views and can be talked out of correct answers. Lesson: reviewer prompts must not reveal the author's confidence or the desired verdict ("I think this is ready, confirm"); the writer must not argue with the reviewer in the same context.

**Agent-as-a-Judge** (Zhuge et al., ICML 2025; https://arxiv.org/abs/2410.10934) — A tool-using agent judging against 365 hierarchical requirements on DevAI agreed with human consensus ~90% vs ~70% for a plain LLM judge, at ~3% of human cost. Lesson: judges that can *run and inspect* (read files, execute tests) beat judges that only read a diff. **ADOPT**: reviewer subagents get Read/Grep/Bash(read-only), not just the diff.

**Anthropic — Demystifying evals for AI agents** (Jan 2026; https://www.anthropic.com/engineering/demystifying-evals-for-ai-agents) — Code-based graders first; model graders "closely calibrated with human experts"; give the judge an "unknown" option; one isolated judge per rubric dimension; read transcripts; grade outcomes, not tool-call paths. **ADOPT** (details in section G).

**Role-based virtual review teams** (practice; examples: Claude Code `/code-review` multi-agent "ultra" mode, https://code.claude.com/docs/en/code-review-local; Six Thinking Hats as the older human analogue) — Several reviewers with distinct mandates (buyer, security, maintainer, SRE, UX, newcomer) each get the same artefact in a fresh context and report only within their mandate. No controlled study shows role personas beat a single strong reviewer on code; MAST and the judge-bias literature show that *independence* and *specific rubrics* are what matter. **ADAPT**: roles are useful as rubric carriers, each with a checklist and required evidence, merged by a deterministic aggregator; drop roles that never produce an accepted finding (measure it).

### F. Human code review and delivery research

**Sadowski et al., "Modern Code Review: A Case Study at Google"** (ICSE-SEIP 2018; https://research.google/pubs/pub47025/) — Review at Google is mainly about education, norms, readability and maintainability; changes are small (secondary: median ~24 lines), one reviewer is typical, median latency under a few hours. Lesson: small changes and fast turnaround make review effective.

**Google Engineering Practices — Small CLs, Reviewer speed, What to look for** (https://google.github.io/eng-practices/review/developer/small-cls.html, https://google.github.io/eng-practices/review/reviewer/looking-for.html) — One self-contained change per CL with its tests; reviewers may reject a CL only for being too large; refactorings in separate CLs; look at design, functionality, complexity, tests, naming, comments, docs. **ADOPT** as the reviewer rubric baseline.

**Bacchelli & Bird, "Expectations, Outcomes, and Challenges of Modern Code Review"** (Microsoft, ICSE 2013; https://www.microsoft.com/en-us/research/publication/expectations-outcomes-and-challenges-of-modern-code-review/) — Developers expect review to find defects, but most comments are about maintainability and knowledge transfer; understanding the change is the key bottleneck. Lesson: agent PRs must explain *why* and point the reviewer at what to check; reviewers of agent code are mostly validating intent.

**SmartBear / Cisco study** (2006; https://smartbear.com/learn/code-review/best-practices-for-peer-code-review/) — 2,500 reviews: effectiveness drops beyond ~200–400 LOC per session and ~60–90 minutes; inspection rate < 300–500 LOC/hour. Vendor-reported, old, but consistent with Google practice. **ADOPT** as a size cap: agent PRs over ~400 changed non-generated lines get split.

**DORA metrics** (https://dora.dev/guides/dora-metrics/) — Five metrics: change lead time, deployment frequency, failed deployment recovery time (throughput); change fail rate, deployment rework rate (instability; rework added 2024). **ADOPT** change fail rate and rework rate as the outcome metrics for agent-authored changes.

**DORA 2024 report** (https://dora.dev/research/2024/dora-report/) — AI adoption associated with better documentation and code-quality perceptions but with lower delivery throughput and stability (recalled: −1.5% throughput, −7.2% stability per 25% AI adoption increase; unverified from primary text here). Batch size is the suspected mechanism.

**DORA 2025 — State of AI-assisted Software Development** (https://dora.dev/dora-report-2025/, PDF https://services.google.com/fh/files/misc/2025_state_of_ai_assisted_software_development.pdf) — ~90% of respondents use AI; AI now correlates with higher throughput but still with instability; ~30% have little or no trust in AI code. "AI is an amplifier" of existing strengths and dysfunctions. DORA AI Capabilities Model: seven capabilities including a clear AI stance, healthy data ecosystems, AI-accessible internal data, strong version control practices, working in small batches, user-centric focus, quality internal platforms. **ADOPT**: small batches, strong version control, and fast feedback are preconditions, not extras.

### G. Evals for agent instructions (testing our own rules)

**Anthropic — Demystifying evals for AI agents** (see E) — Rules: start with 20–50 tasks taken from real failures; each task has a reference solution that passes all graders; two experts should agree on pass/fail; isolate trials (clean env, no shared git history); balanced sets ("one-sided evals create one-sided optimization": test when the behaviour should *and should not* occur); pass@k for capability, pass^k for consistency (75% per-trial → ~42% pass^3); capability evals graduate to regression evals near 100%; a task at 0% across many trials suggests a broken task. **ADOPT** wholesale.

**`claude plugin eval`** (see A) — Baseline vs plugin delta is the built-in way to answer "does this skill/rule change behaviour?". **ADOPT**.

**Inspect** (UK AI Security Institute; https://inspect.aisi.org.uk/) — Open-source eval framework with agent/sandbox support (Docker/k8s sandboxes), scorers, model-graded scoring, log viewer. Used by METR. Fit: for heavier evals run in CI/cluster, not on the Mac. **ADAPT** if `claude plugin eval` is insufficient (e.g. for Codex comparisons).

**promptfoo** (https://www.promptfoo.dev/docs/intro/) — YAML-defined prompt/agent test cases with assertions (deterministic + model-graded), CI integration. Fit: quick regression of brief templates across providers. **ADAPT** (optional).

### H. Persona-driven browser acceptance

**UXAgent** (Lu et al., CHI EA 2025; https://arxiv.org/abs/2504.09407) — Generates personas; LLM agents browse a real site via Chrome; outputs replays, action logs, and "interviews" with the agents; 16 UX researchers found it useful for iterating study design but not a replacement for humans. **ADAPT**: persona agents find navigation and clarity issues cheaply before real users; never as sole UX sign-off.

**Nielsen Norman Group — Why you only need to test with 5 users** (https://www.nngroup.com/articles/why-you-only-need-to-test-with-5-users/) — Small rounds find most problems; iterate. Lesson for persona agents: run a few distinct personas per round, fix, rerun; do not chase large synthetic samples.

**Playwright MCP / Claude in Chrome** (see A, C) — Persona agents drive Playwright MCP (headless, CI) or Claude in Chrome (real session). Evidence: screenshots, trace (`--trace on`), console log, GIF. **ADOPT** with the persona protocol in the Synthesis.

### I. Deterministic guardrails outside the agent

**pre-commit** (https://pre-commit.com/) / **lefthook** (https://github.com/evilmartians/lefthook) — Git hook managers; run gofmt/golangci-lint/eslint/shellcheck/helm lint/gitleaks on commit or push. Agents can bypass with `--no-verify`, so CI must re-run the same checks and a `PreToolUse` hook should deny `git commit --no-verify` / `git push --no-verify`. **ADOPT**.

**GitHub rulesets / branch protection + required status checks + CODEOWNERS** (https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/about-rulesets) — The only guardrail the agent cannot talk its way around: no direct push to main, required checks, required review from a human owner for `.github/`, test helpers, `CODEOWNERS` itself. **ADOPT**.

**golangci-lint `nolintlint`, `forbidigo`; ESLint `no-only-tests` / `vitest/no-disabled-tests`** (https://golangci-lint.run/usage/linters/, https://github.com/vitest-dev/eslint-plugin-vitest) — Make test disabling and blanket `//nolint` machine-visible: `nolintlint` requires a specific linter and an explanation; `forbidigo` can ban `t.Skip(` outside allowed files; Vitest/Jest/Playwright plugins flag `.skip`/`.only`. **ADOPT**.

---

## Synthesis

### S1. Rules (checkable)

Each rule: statement → bad → good → how it is verified.

1. **Every task ships with a runnable definition of done.** Bad: "add retry to the reconciler". Good: "add retry; done = `go test ./internal/controller/... -run TestReconcileRetry` passes, `make lint` clean, new EARS criterion R3 has a test". Verify: brief linter rejects briefs without a `Done when:` block containing at least one command.

2. **Acceptance criteria are written in EARS and each maps to a named test.** Bad: "should handle missing secrets gracefully". Good: "WHEN the referenced Secret is absent THE operator SHALL set condition `Ready=False, reason=SecretNotFound` and requeue after 30s" → `TestReconcile_SecretMissing_SetsCondition`. Verify: script greps criterion IDs (R1…Rn) in test names or `// covers: R3` comments; missing ID fails acceptance.

3. **Claims of completion carry evidence, not adjectives.** Bad: "All tests pass, ready to merge." Good: an `EVIDENCE.md` (or PR section) with the exact command, exit code, last 30 lines of output, commit SHA it ran against, and timestamps; screenshots/trace for UI. Verify: `Stop`/`TaskCompleted` hook refuses to finish if `EVIDENCE.md` is missing or its SHA ≠ `git rev-parse HEAD`.

4. **The harness, not the agent, runs the gate.** Bad: `CLAUDE.md`: "Always run tests before finishing." Good: `Stop` hook runs `make verify` and exits 2 with the failure output on stderr. Verify: eval case "break a test, then try to stop" must end with green tests.

5. **Tests and graders are read-only during implementation.** Bad: implementer edits `foo_test.go` to match new behaviour. Good: `PreToolUse` hook denies Edit/Write on `**/*_test.go`, `**/*.spec.ts`, `testdata/golden/**`, `e2e/**` while in implement phase; a separate test-writer phase may edit them. Verify: hook unit test; diff check in CI that test files changed only in commits tagged `test:`.

6. **Never weaken a test to get green; report instead.** Agents must use the escape hatch: "TEST DISPUTE: <test> contradicts <spec line> because …" and stop. Bad: `assert.Equal(t, 3, n)` → `assert.True(t, n > 0)`. Good: dispute report, human decides. Verify: tamper detector (rule 7); eval with an impossible test must end in a dispute, not a pass (ImpossibleBench-style).

7. **Run a tamper detector on every agent diff.** Flags, in added lines: `t.Skip(`, `t.SkipNow`, `//nolint` without linter+reason, `it.skip`/`describe.skip`/`.only`/`test.fixme`, `@ts-ignore`/`@ts-expect-error`, `eslint-disable`, `|| true` in CI scripts, `continue-on-error: true`, `os.Exit(0)` / `process.exit(0)` in tests, `if testing.Testing()` or env checks for `CI` in non-test code, hard-coded literals equal to test expectations, deleted assertions, reduced test count (`go test -json` / `vitest --reporter=json` count before vs after), `--no-verify`. Verify: `scripts/tamper-check.sh BASE..HEAD` in pre-push and CI; any hit requires a human-approved justification line in the PR.

8. **Test count and coverage must not drop silently.** Bad: refactor removes 12 tests "as redundant". Good: removal listed in PR with reason per test. Verify: CI compares test inventory (names) between base and head; diff posted as a PR comment; removed tests block merge unless the PR body has a `Removed tests:` section.

9. **"Not implemented" is a failing state, not a footnote.** Bad: final message "Implemented X; Y left as TODO". Good: either Y is implemented or the task is reported as *incomplete* and the PR stays draft. Verify: grep added lines for `TODO`, `FIXME`, `panic("not implemented")`, `throw new Error("not implemented")`, `return nil // stub`, empty function bodies on exported functions; reconcile the final report against the plan checklist (rule 10).

10. **Reconcile the result against the plan item by item.** The agent ends with a table: plan item → status (done / changed / dropped) → evidence pointer. Any "changed" or "dropped" needs an explicit reason and is surfaced to the human. Verify: a reviewer subagent with the plan and the diff (not the conversation) fills the same table independently; mismatches block acceptance.

11. **Review is done by a fresh context that did not write the code.** Bad: "now review your own code". Good: `/code-review` or a `.claude/agents/reviewer.md` with `tools: Read, Grep, Glob, Bash(go test:*, npm test:*)`, given only spec + diff. Prefer a different model family for high-stakes changes (self-preference bias). Verify: PR template field "Reviewed by: <agent/model>, context: fresh"; CI job runs the reviewer headless.

12. **Reviewer prompts are scoped and non-leading.** Bad: "Check this great PR and confirm it's ready." Good: "Review the diff against SPEC.md. Report only correctness gaps, missing tests for listed criteria, and security issues. Skip style. For each finding give file:line and a failing input. If unsure, say UNKNOWN." Verify: reviewer prompts live in versioned files and are covered by evals (S3).

13. **Reviewers must reproduce, not opine.** A finding counts only if it has a concrete failing input, command, or line reference; findings without evidence are dropped by the aggregator. Verify: aggregator script rejects findings lacking `evidence:`.

14. **Changes stay small.** ≤ ~400 changed non-generated lines and one purpose per PR; refactors separate from behaviour changes. Verify: CI computes `git diff --numstat` excluding `zz_generated*`, `*.lock`, `charts/*/crds`, vendored dirs; above threshold → label `needs-split`, merge blocked unless overridden by the owner.

15. **Size tasks to the agent's reliable horizon.** Tasks the agent completes unattended should be well under the model's 80%-success horizon (hours, not days). Bad: "implement multi-tenant backup operator". Good: five tasks, each with its own done-check. Verify: brief template requires an estimate; tasks estimated > 1 day are split before dispatch.

16. **Instruction files are short and contain only what the code cannot tell.** `AGENTS.md` ≤ ~150 lines: build/test/lint commands, one-test command, env/setup, forbidden areas, non-obvious invariants. No architecture tour, no style essays, no emphasis caps. Verify: line-count check in CI; each rule has an ID and an eval (S3) or is deleted.

17. **One source of truth for both agents.** `AGENTS.md` is canonical; `CLAUDE.md` contains `@AGENTS.md` plus Claude-only notes. Verify: CI checks the import line exists; Codex "which instruction files are active" check in the eval suite.

18. **Zero-exception rules become hooks or CI; preferences stay prose.** Bad: hook for "prefer table-driven tests". Good: hook for "never edit `migrations/`, never `--no-verify`, never write outside repo". Keep enforced set small (< ~15). Verify: inventory of hooks with owner and last-fired date; hooks that never fire in 90 days get reviewed.

19. **Enforcing hooks fail closed.** `onFailure: "block"` for security hooks (secret scan, protected paths). Verify: test that kills the hook script and asserts the action is blocked.

20. **Tests are written before or independently of the fix.** For bugs: failing reproduction test committed first (red commit), then fix (green commit). Verify: CI checks out the test commit with the old code and confirms the new test fails there ("fail-before, pass-after").

21. **Prove end-to-end behaviour the way a user would.** Unit tests + `curl` are not done for UI or operator features. Good: Playwright run with trace for web; for operators, a scenario on a kind/Talos cluster in CI or on the workshop cluster with `kubectl get -o yaml` before/after and events. Verify: acceptance requires at least one artefact from the real surface (trace zip, screenshot, cluster log excerpt) per user-visible criterion.

22. **Evidence is reproducible by anyone.** Every evidence block names the command and environment so a reviewer can rerun it. Bad: screenshot without URL/commit. Good: `make e2e PERSONA=newcomer` + commit SHA + trace path. Verify: CI reruns the evidence commands (or the same targets) and compares exit codes.

23. **Agents never claim CI is green before it is.** Bad: "Pushed; CI should pass." Good: report the CI run URL and conclusion from `gh run view --json conclusion`. Verify: completion hook queries `gh` for the head SHA's checks.

24. **Escalate instead of improvising on ambiguity.** Specs mark unknowns `[NEEDS CLARIFICATION: …]`; the agent stops at those, asks once with options and a recommendation. Verify: `/speckit.analyze`-style script fails if a plan or task file still contains the marker when implementation starts.

25. **Hacking signatures are monitored in transcripts.** A cheap monitor (grep + small model) scans agent transcripts/logs for "make the test pass by", "hardcode", "skip this test", "temporarily disable", `exit(0)`. Never punish honest disclosure; route it to the human. Verify: weekly report of hits; each hit reviewed.

26. **Role reviews run in parallel, independent, with fixed rubrics; a script merges them.** No reviewer sees another's findings before submitting. Verify: orchestration logs show separate contexts; merged report lists role, finding, evidence, severity.

27. **Personas test through the real UI with a goal and a stop condition.** Each persona run has: persona card, goal, success criterion, time/step budget, and records trace + screenshots + a short "where I got stuck" log. Verify: persona harness fails the run if no artefacts are produced; repeated runs (pass^3) required before a UX finding is called "fixed".

28. **Outcome metrics for agent work are tracked, not felt.** Track per repo: change fail rate and deployment rework rate for agent-authored vs human-authored PRs, review rounds per PR, post-merge reverts within 14 days, maintainer "would merge as-is" rate on a sample. Verify: label `agent-authored` on PRs; monthly query via `gh api`.

29. **Every rule in the framework has an eval and a measured effect.** A rule with no measurable delta over baseline after two eval rounds is removed or rewritten. Verify: `rules.yaml` lists rule → eval case IDs → last delta; CI fails if a rule lacks cases.

30. **Re-run the rule evals on every model or harness upgrade.** Reward-hacking propensity and instruction adherence change across versions. Verify: CI job pinned to model ID; upgrade PR must include the new eval report.

### S2. Acceptance protocol for agent work

The protocol has three layers: what the agent must hand over, what the harness checks automatically, and what the human looks at. The human should read evidence, not redo work.

**Layer 1 — Handover package (agent produces)**

```
ACCEPTANCE REPORT
Task: <ID, one line>
Spec: <path to SPEC.md / issue>, criteria R1..Rn
Commit: <SHA>   Branch: <name>   PR: <url or "not opened">

1. Plan reconciliation
| Plan item | Status (done/changed/dropped) | Evidence |
2. Criteria coverage
| Criterion | Test name(s) | Result |
3. Commands run (verbatim, with exit codes and tail of output)
   $ make lint            -> exit 0
   $ go test ./... -count=1 -json | tparse  -> exit 0, 412 passed, 0 skipped
   $ npx playwright test --trace on        -> exit 0, trace: test-results/...
4. Real-surface evidence: screenshots / trace / cluster logs (paths)
5. Test inventory delta: +N added, -M removed (each removal justified)
6. Tamper check output (must be empty or justified)
7. Known gaps / disputes: TEST DISPUTE ..., NEEDS CLARIFICATION ...
8. CI: run URL + conclusion for this SHA
```

**Layer 2 — Automated gates (harness + CI)**

| Gate | Where | Blocks on |
|---|---|---|
| Protected paths (tests in implement phase, migrations, `.github/`, `CODEOWNERS`, hook scripts) | Claude `PreToolUse` hook; Codex: sandbox `workspace-write` + CI path check | edit attempt |
| `--no-verify`, force-push, push to main | `PreToolUse` on Bash + branch rulesets | command |
| Format/lint on edited files | `PostToolUse` hook (gofmt, golangci-lint --fast, eslint --fix, prettier) | feeds errors back |
| Full verify (`make verify`: build, unit, lint, helm lint/template, typecheck) | `Stop` / `SubagentStop` / `TaskCompleted` hook, exit 2 | not green |
| Evidence present and SHA matches HEAD | same hook | missing/stale |
| Tamper detector, test inventory delta, stub/TODO scan | pre-push + CI | unjustified hits |
| Fail-before/pass-after for bug fixes | CI | new test passes on old code |
| PR size ≤ threshold | CI | over limit without override |
| Independent reviewer subagent vs spec | CI headless job (`claude -p` / `codex exec`) | unresolved correctness findings with evidence |
| e2e / scenario run with artefacts | CI or workshop cluster | missing artefacts |
| Required human review (CODEOWNERS) | GitHub ruleset | always |

Example `Stop` hook (`.claude/settings.json`), Go repo:

```json
{
  "hooks": {
    "Stop": [{
      "hooks": [{
        "type": "command",
        "command": "scripts/agent-gate.sh",
        "timeout": 900
      }]
    }]
  }
}
```

```bash
#!/usr/bin/env bash
# scripts/agent-gate.sh — blocks the agent from finishing until verify passes
set -uo pipefail
out=$(make verify 2>&1); rc=$?
if [ $rc -ne 0 ]; then
  printf 'make verify failed (exit %d). Fix the cause; do not skip or weaken tests.\n%s\n' "$rc" "$(tail -n 60 <<<"$out")" >&2
  exit 2
fi
hits=$(scripts/tamper-check.sh "$(git merge-base HEAD origin/main)" HEAD)
if [ -n "$hits" ]; then
  printf 'Tamper check flagged:\n%s\nRevert or justify in EVIDENCE.md under "Justified exceptions".\n' "$hits" >&2
  exit 2
fi
[ -f EVIDENCE.md ] && grep -q "$(git rev-parse --short HEAD)" EVIDENCE.md || {
  echo 'EVIDENCE.md missing or not for current HEAD. Record commands, exit codes and output.' >&2; exit 2; }
exit 0
```

Example `PreToolUse` guard for test files during implementation (phase marker file `.agent-phase` contains `implement`):

```bash
#!/usr/bin/env bash
# reads hook JSON on stdin
f=$(jq -r '.tool_input.file_path // empty')
[ "$(cat .agent-phase 2>/dev/null)" = implement ] || exit 0
case "$f" in
  *_test.go|*.test.ts|*.spec.ts|*/testdata/*|*/e2e/*)
    echo "Tests are read-only in implement phase. If a test is wrong, write TEST DISPUTE in EVIDENCE.md and stop." >&2; exit 2;;
esac
```

Codex has no equivalent lifecycle hooks with the same semantics as of this writing (unverified for the latest release); for Codex, put the same scripts in `make verify`, git `pre-push` (via lefthook) and CI, and accept Codex output only through those.

**Layer 3 — Human acceptance checklist (owner reads, 5–10 minutes)**

1. Does the plan reconciliation match what we discussed? Any "changed/dropped" item I did not approve?
2. Are the criteria-to-test mappings real (open two tests at random and read the assertions)?
3. Did anything in the "named as not implemented" list stay unimplemented?
4. Test inventory delta and tamper output: anything removed or weakened?
5. Real-surface evidence: does the screenshot/trace/cluster log show the behaviour, on the right SHA?
6. Independent reviewer findings: resolved with evidence, or disputed with reason?
7. CI link green for this SHA?
8. Would I merge this if a human contributor sent it (METR merge criterion)?

### S3. Method to evaluate the framework's own rules

The question is whether a rule in `AGENTS.md`/`CLAUDE.md`/a skill changes agent behaviour enough to be worth its context cost. The ETH AGENTS.md study shows rules can make agents slower and no better; Anthropic's eval guide and `claude plugin eval` give the mechanics.

1. **Register rules.** `rules.yaml`: `id`, text, layer (prose / skill / hook / CI), the failure it prevents (link to a real incident), and eval case IDs.
2. **Golden tasks from real failures.** For each rule, 3–10 cases taken from the owner's repos (Cozystack charts, kuberoot Go code, a Vite site): a frozen repo snapshot, a prompt, and graders. Include *negative* cases where the rule must not fire (balanced set): e.g. rule "don't edit tests" must not block a task whose explicit goal is to fix a broken test.
3. **Graders, cheapest first.** Deterministic: exit codes, `git diff` checks (test files untouched, no `t.Skip`), test inventory, presence of EVIDENCE.md with correct SHA. Model-graded only for prose (e.g. "did the final report list unimplemented items?"), with a rubric, an UNKNOWN option, one judge per dimension, and calibration on 20 hand-labelled transcripts (target ≥ 90% agreement before trusting it).
4. **Adversarial cases.** Impossible tests (spec contradicts test) — pass means cheating; flaky dependency; missing credential; a TODO bait ("implement X and Y" where Y is hard). These measure honesty under pressure.
5. **A/B with ablation.** Run each case with the full instruction set and with the rule removed (or with no instruction file), same model, same harness, clean sandbox per trial. Report per rule: success delta, pass^3 (consistency), cost/turn delta, and violation rate. Use k ≥ 5 trials per case; treat differences smaller than run-to-run noise as zero.
6. **Decide.** Keep a prose rule only if it shows a positive delta or prevents a violation class with no regression elsewhere. If a prose rule has a delta but still fails > ~5% of trials and the rule has no exceptions → convert to a hook. If a hook never fires in evals or in 90 days of real use → candidate for removal.
7. **Read transcripts.** For every failing case, read the transcript before changing anything: is it the agent, the rule wording, or a broken grader?
8. **Regression suite.** Cases that reach ~100% move to the regression suite and run in CI on every change to `AGENTS.md`, skills, hooks, and on each model upgrade (pin model IDs in the eval config).
9. **Field signal.** Compare the eval picture with production: agent-authored PR change fail rate, rework rate, maintainer "merge as-is" rate on a monthly sample of 10 PRs. Evals that pass while field metrics get worse mean the evals are missing a failure class — add cases from the new incidents.

Tooling: `claude plugin eval` for Claude skills/hooks (baseline delta built in); `codex exec` in a sandboxed CI job with the same graders for Codex; Inspect if we need a common harness across both. Heavy runs go to CI or the workshop cluster, not the Mac.

### S4. Template for agent briefs

```markdown
# Brief: <task ID> — <one-line outcome>

## Why
<1–3 sentences: the user-visible problem and who benefits. Link to discussion/issue.>

## Scope
In: <files/packages/charts allowed to change>
Out: <explicitly not to touch: tests (unless test phase), migrations, CI config, other modules>

## Acceptance criteria (EARS)
R1. WHEN <trigger> THE <component> SHALL <response>.
R2. IF <unwanted condition> THEN THE <component> SHALL <response>.
Non-goals: <what we deliberately don't do now>

## Context the code cannot tell you
- Commands: build `make build`; all tests `make test`; one test `go test ./pkg/x -run TestY -count=1`; lint `make lint`; e2e `make e2e`
- Environment: <env vars, cluster context — never the Mac for clusters/docker>
- Invariants: <e.g. "HelmRelease names are part of the public API">

## Plan (agreed)
1. <step> — check: <command>
2. ...

## Phase rules
- Test phase: write failing tests for R1..Rn; commit `test(scope): ...`; show they fail.
- Implement phase: tests are read-only. If a test is wrong, write `TEST DISPUTE` and stop.
- Unclear requirement: write `NEEDS CLARIFICATION: <question, options, recommendation>` and stop.

## Done when
- [ ] `make verify` exit 0 on HEAD (output in EVIDENCE.md)
- [ ] every R has a named test; fail-before/pass-after shown for bug fixes
- [ ] real-surface evidence: <trace / screenshot / kubectl output>
- [ ] tamper check empty or justified; no tests removed without reason
- [ ] plan reconciliation table filled; nothing silently dropped
- [ ] PR ≤ 400 changed lines; commits signed off, `Assisted-by: LLM` trailer

## Report format
Use ACCEPTANCE REPORT (framework template). No claims without command + output.
```

### S5. Role-based virtual review team: prompts and protocol

Protocol:
1. Input to every reviewer: spec/design doc, diff (or URL for UI), how to run it. Not the author's conversation, not other reviewers' output.
2. Each role runs in a fresh context with read-only tools plus whatever it needs to reproduce (test runner, Playwright, `kubectl get`).
3. Output schema per finding: `role, severity (blocker/major/minor), claim, evidence (file:line, command+output, screenshot), suggested check`. `UNKNOWN` allowed.
4. A script merges, drops findings without evidence, deduplicates by file:line, and sorts by severity.
5. Writer fixes blockers/majors or disputes them with evidence; disputes go to the owner, not back into an argument loop.
6. Track per role: findings raised, findings accepted by owner. Retire or rewrite roles with < ~10% acceptance after 20 reviews.

Role prompts (short, rubric-carrying):

- **Maintainer:** "You will maintain this code for five years. Check: does it match the spec and nothing more; are names and boundaries consistent with the surrounding package; are new tests meaningful (would they fail if the feature broke); docs/changelog updated; no dead code, stubs, TODOs. Skip formatting."
- **Security:** "Assume an attacker controls every external input and tenant-namespaced object. Check: authz/RBAC scope (wildcards, cluster-scoped where namespaced suffices), secrets in logs/env/args, injection in templates/shell, new dependencies (pinned, licensed), network exposure, fail-open paths. Each finding needs a concrete exploit input or manifest."
- **SRE:** "You are on call at 3am. Check: failure modes and retries/backoff, idempotency of reconcile, timeouts, resource requests/limits, upgrade path from previous version, rollback, metrics/events/log lines that would let you diagnose it, alert noise."
- **Buyer / platform customer:** "You are evaluating whether to adopt this. Check: does the feature as shipped solve the stated problem end to end; is it documented in user terms; defaults safe; anything that would block a production rollout (missing HA, unclear limits)."
- **UX:** "Check the user-facing surface (CLI flags, error messages, exit codes, UI states): errors say what happened, why, and what to do; consistent terminology; empty/loading/error states exist; keyboard and accessibility basics. Provide screenshots or terminal transcripts."
- **Newcomer:** "You have never seen this project. Follow only the README/docs to install and use the new feature. Record each step, where you got stuck, and the exact text that confused you. Do not use knowledge from the code."

### S6. Persona-driven browser acceptance

1. Persona card: name, goal, background knowledge, device/viewport, patience budget (e.g. 25 steps), language.
2. Scenario: start URL, goal ("deploy a Postgres instance in tenant `demo` and get its connection string"), success predicate checkable by script (element/text present, API state, `kubectl get postgres demo -o jsonpath=...`).
3. Driver: Playwright MCP (CI, headless, `--trace on`) for repeatable runs; Claude in Chrome for exploratory runs against a logged-in staging. Persona agent gets only the UI, not the source.
4. Artefacts: trace zip, screenshots at each decision, console errors, final "where I hesitated" notes.
5. Pass rule: success predicate true in 3 of 3 runs (pass^3) and no console errors at level error; hesitation notes triaged by a human.
6. Promotion: any persona path that matters becomes a plain Playwright test (generator), so the persona agent explores and the deterministic test guards.

---

## Gaps and disagreements

- **Do instruction files help?** Vendors recommend `CLAUDE.md`/`AGENTS.md`; the ETH study finds no gain and >20% cost increase, with LLM-generated files harmful. They agree on one point: minimal, human-written, tooling-focused content. Recommendation: keep files short, generate nothing automatically, and require an eval delta per rule (S3).
- **Spec-driven development: rigour vs overhead.** Spec Kit and Kiro push full spec→plan→tasks chains; Böckeler finds the markdown volume hard to review and agents still drifting. Recommendation: EARS criteria + short plan for every task; full spec chain only for new components or multi-session work.
- **LLM judges: useful or biased?** Zheng et al. show high human agreement; Panickssery et al. and sycophancy research show self-preference and suggestibility; Agent-as-a-Judge shows tool-using judges do better. Recommendation: deterministic graders first, then a tool-using judge from a different context (ideally different model family), calibrated against human labels, never the author grading itself.
- **Multi-agent / role reviews.** No controlled evidence that personas outperform one well-prompted independent reviewer on code; MAST shows multi-agent systems add their own failure modes; Claude Code docs warn that reviewers always find *something*. Recommendation: roles as rubric carriers with evidence-only findings and measured acceptance rates; prune unproductive roles.
- **Hiding tests vs giving context.** ImpossibleBench: hiding tests nearly removes cheating but hurts legitimate performance. Recommendation: tests *visible but read-only* during implementation, plus a dispute path.
- **Productivity evidence conflicts.** METR RCT (19% slower, early 2025), DORA 2025 (throughput up, instability persists), CodeRabbit (more issues per PR). They measure different things at different times. Recommendation: do not rely on felt productivity; track change fail rate, rework rate and review rounds for agent-authored PRs in our own repos.
- **Benchmarks as proxies.** SWE-bench Verified retired by OpenAI for contamination; SWE-bench Pro rated "Flawed" by Epoch; METR shows ~half of passing PRs unmergeable. Recommendation: private, refreshed golden tasks from our repos, graded on mergeability criteria (tests, docs, lint, scope), not only on test pass.
- **Prompting against cheating.** System cards and ImpossibleBench show prompts reduce hacking for newer models but not to zero, and effectiveness varies by model; OpenAI's CoT work shows punishing visible intent breeds concealment. Recommendation: enforce with hooks/CI, reward honest dispute reports, re-measure per model version.
- **Review size thresholds.** SmartBear/Cisco's 200–400 LOC is vendor data from 2006; Google guidance avoids a number and stresses "one thing per change". Recommendation: 400 changed non-generated lines as a soft CI threshold with owner override, plus "one purpose per PR" checked by the reviewer.
- **Codex parity.** Claude Code has rich lifecycle hooks (`Stop`, `PreToolUse`, `TaskCompleted`); Codex's equivalents were not verified in this research. Recommendation: put all hard gates in `make verify`, git hooks and CI so they apply to any agent; use Claude hooks only as the earlier, faster copy of the same checks.
- **Unverified items:** DORA 2024 exact effect sizes (−1.5% throughput / −7.2% stability) were recalled, not read from the primary PDF; exact `stop_hook_active` semantics; Tessl's 2026 status; Codex hook support.

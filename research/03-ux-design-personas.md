# 03 — UX principles and UX/design testing: CLI, TUI, GUI and virtual personas

Research date: 2026-12-03. Scope: section 3 (UX and design tests) and the persona part of section 8 (acceptance of AI agent work). Stack filter: Go CLIs with cobra, TUIs with bubbletea, Vite/TS static sites and SPAs (sometimes React), Hugo sites, Playwright, GitHub Actions.

Verdict legend: **ADOPT** means take as is into the framework; **ADAPT** means take the core and change it for our stack; **SKIP** means do not use, with the reason.

---

## Catalog

### A. Command-line interfaces

**Command Line Interface Guidelines, clig.dev** (https://clig.dev/) — the most complete modern guide to CLI design (Prasad, Firshman, Tashian, Parish; 2020, maintained on GitHub). It updates UNIX conventions for humans-first tools.
- Rules: exit 0 on success, non-zero on failure; primary and machine-readable output to stdout, logs/errors/progress to stderr. `-h`/`--help` everywhere, `myapp` with missing args prints concise help (description, 1–2 examples, pointer to `--help`). Help leads with examples and links to web docs and an issue tracker. Offer `--json` and `--plain`; keep success output short; `-q` to silence. When state changes, say what changed and suggest the next command. Disable color when the stream is not a TTY (check stdout and stderr separately), when `NO_COLOR` is non-empty, when `TERM=dumb`, or with `--no-color`. No animations when not a TTY. Errors: rewrite expected errors in plain language with a next step, put the key information last, group repeated errors, unexpected errors get a debug log file and a pre-filled bug-report URL. Flags over positional args, long form for every flag, standard names (`-f/--force`, `-n/--dry-run`, `-o/--output`, `--no-input`, `-q/--quiet`, `--version`; avoid `-v`). Prompt only when stdin is a TTY, never require a prompt, `--no-input` fails with the name of the flag to pass. Confirm destructive actions scaled by severity (severe: type the resource name or pass `--confirm=<name>`). Never take secrets via flags or env vars; use `--password-file` or stdin. Print something within 100 ms; print before a network call; progress for long operations; on failure, show logs the progress UI hid. Ctrl-C exits immediately, second Ctrl-C skips cleanup; crash-only design, re-run resumes. Treat flags, subcommands, env vars, config as public API with deprecation warnings; no catch-all default subcommand, no automatic prefix abbreviations. Config precedence: flags > env > project config > user config > system config; follow XDG. Telemetry only with consent.
- Tooling: none ships with it; enforceable by a CLI conformance harness (see Synthesis S-CLI-*).
- Fit: direct fit for cobra CLIs and Bash scripts.
- Verdict: **ADOPT** — the base document for our CLI rules.

**12 Factor CLI Apps** (Jeff Dickey, Heroku/oclif, 2018; https://medium.com/@jdxcode/12-factor-cli-apps-dd3c227a0e46) — twelve rules distilled from building the Heroku CLI.
- Rules: great help (`--help`, `help`, examples), prefer flags to args, `--version`/`-V`, stdout for output and stderr for messaging, errors with code, title, description, fix and URL, be fancy only on TTY, prompt only when TTY, tables with `--columns`/`--sort`/`--no-header`/`--csv`/`--json`, speed (show something within ~100 ms), encourage contributions, subcommand naming consistency, follow XDG.
- Tooling: oclif (Node) implements most of it; not our stack.
- Fit: rules transfer to cobra.
- Verdict: **ADAPT** — subsumed by clig.dev; keep its error anatomy (code + title + description + fix + URL).

**Heroku CLI style guide** (https://devcenter.heroku.com/articles/cli-style-guide) — company style guide for one large CLI: topic:command naming, stdout/stderr split, JSON output, no color in piped output, confirmation for destructive actions.
- Verdict: **ADAPT** — useful as a worked example; clig.dev is more complete.

**Atlassian, "10 design principles for delightful CLIs"** (https://www.atlassian.com/blog/it-teams/10-design-principles-for-delightful-clis) — principles from the Atlassian CLI: align with conventions, build help into the CLI, show progress visually, create a reaction for every action, craft human-readable errors, support skill levels, create a timeless product.
- Verdict: **ADAPT** — "a reaction for every action" (every successful mutating command prints one confirming line) is a checkable rule worth keeping.

**POSIX Utility Syntax Guidelines** (POSIX.1-2024, XBD chapter 12; https://pubs.opengroup.org/onlinepubs/9799919799/basedefs/V1_chap12.html) — 14 guidelines on argument syntax.
- Rules: option names are single alphanumeric characters preceded by `-`; options without arguments may be grouped (`-abc`); `--` ends options; `-` alone means stdin/stdout; options precede operands; option order should not matter.
- Tooling: Go's `pflag` (used by cobra) implements POSIX/GNU style (`-abc`, `--`, `--flag=value`).
- Verdict: **ADOPT** — free with cobra/pflag; test that `--` and `-` work.

**GNU Coding Standards, "Standards for Command Line Interfaces"** (https://www.gnu.org/prep/standards/html_node/Command_002dLine-Interfaces.html) — GNU conventions.
- Rules: every program supports `--version` and `--help`; long options for every short option; `--help` output ends with where to report bugs; table of standard long option names (`--verbose`, `--quiet`, `--output`, `--dry-run`, `--force`...). Behavior must not depend on the program's invocation name.
- Verdict: **ADOPT** for `--version`/`--help` and option names; ignore GNU-specific info-manual rules.

**Exit status conventions** — Bash manual (https://www.gnu.org/software/bash/manual/html_node/Exit-Status.html): 126 not executable, 127 not found, 128+N killed by signal N (130 = SIGINT). BSD `sysexits.h` (https://man.freebsd.org/cgi/man.cgi?query=sysexits): 64 EX_USAGE, 65 EX_DATAERR, 69 EX_UNAVAILABLE, 70 EX_SOFTWARE, 75 EX_TEMPFAIL, 77 EX_NOPERM, 78 EX_CONFIG. Common de facto: 1 general error, 2 usage error (grep, Bash builtins, Go's `flag` package).
- Verdict: **ADAPT** — use 0/1/2 plus a small documented app-specific set; do not adopt full sysexits (few tools honor it and readers do not know it).

**Kubernetes kubectl conventions** (https://kubernetes.io/docs/reference/kubectl/conventions/ and https://kubernetes.io/docs/reference/kubectl/) — the reference CLI for our users.
- Rules: verb-noun (`kubectl get pods`), `-o json|yaml|wide|name|jsonpath=|go-template=|custom-columns=`, `--dry-run=none|client|server`, `kubectl diff` before apply, `apply` is declarative and idempotent, `delete --ignore-not-found`, `--wait`/`--timeout`, `-A` all namespaces, `--context`/`--namespace`. In scripts, specify `--output` explicitly and fully-qualified resource versions.
- Tooling: cobra + `k8s.io/cli-runtime` gives `genericclioptions.PrintFlags` (the same `-o` set) and `--dry-run`.
- Fit: perfect for Cozystack-adjacent tools and kubectl plugins.
- Verdict: **ADOPT** — tools that operate on clusters mimic kubectl flags so users do not relearn.

**GitHub CLI (gh) conventions** (https://cli.github.com/manual/gh_help_formatting, https://cli.github.com/manual/gh_help_environment) — Go/cobra CLI, good model for our stack.
- Rules: `--json <fields>` with `--jq` and `--template`; plain tab-separated output when piped; `NO_COLOR`, `CLICOLOR`, `CLICOLOR_FORCE`, `GH_PROMPT_DISABLED`, `GH_PAGER`; exit code 4 for "authentication required" and 8 for "checks pending" are documented. Accessibility work in 2025 added an accessible prompter and colors restricted to the 4-bit terminal palette that users theme themselves (https://github.blog/engineering/user-experience/building-a-more-accessible-github-cli/ — current flag names unverified).
- Verdict: **ADOPT** as the reference implementation to copy from (`github.com/cli/cli`, packages `pkg/iostreams`, `pkg/cmdutil`).

**Cobra** (https://cobra.dev, https://github.com/spf13/cobra) — Go command framework.
- Rules for us: every command sets `Use`, `Short`, `Long`, `Example`; use `RunE` (not `Run`) and return errors; set `SilenceUsage: true` so runtime errors do not dump usage; set `SilenceErrors` and print errors yourself in one place; positional validation with `Args: cobra.ExactArgs(n)`/`MatchAll`; `MarkFlagRequired`, `MarkFlagsMutuallyExclusive`, `MarkFlagsRequiredTogether`; built-in "did you mean" suggestions (`SuggestionsMinimumDistance`); generated shell completion (`completion` command) and `ValidArgsFunction` for dynamic completion; `cobra/doc` generates man pages and markdown. Cobra returns exit 1 for usage errors unless you map them; wrap with a typed error to return 2.
- Verdict: **ADOPT** with the listed settings as a lint checklist.

**NO_COLOR** (https://no-color.org/) and **FORCE_COLOR/CLICOLOR** (https://force-color.org/, https://bixense.com/clicolors/) — informal standards: if `NO_COLOR` is present and non-empty, do not emit ANSI color; `FORCE_COLOR` forces it in non-TTY (CI logs).
- Tooling: `muesli/termenv` and Lip Gloss detect color profile and honor `NO_COLOR`; `mattn/go-isatty`.
- Verdict: **ADOPT**.

**Error message guidance (cross-platform)** — NN/g "Error-message guidelines" (https://www.nngroup.com/articles/error-message-guidelines/), Google technical writing "Writing helpful error messages" (https://developers.google.com/tech-writing/error-messages), Microsoft Windows UX guidelines, "Error messages" (https://learn.microsoft.com/en-us/windows/win32/uxguide/mess-error).
- Rules: say what happened, why (the cause the user can act on), and how to fix it; identify the exact input at fault; do not blame the user; no jargon or raw codes alone (codes are fine as a suffix for search); be specific ("Port 8080 is already in use by process 4412" not "Bind failed"); keep the user's input; place the message next to the problem (GUI) or as the last line (CLI); preserve the original error for debugging (`--debug`).
- Verdict: **ADOPT** — the three-part anatomy is the core checkable rule for both CLI and GUI.

**Charm ecosystem: Bubble Tea, Bubbles, Lip Gloss, Huh, VHS** (https://github.com/charmbracelet/bubbletea, https://charm.land/blog/v2/) — Go TUI stack; v2 released 23 Feb 2026 with new import paths under `charm.land/...`, a new renderer, and the recommendation to upgrade Bubble Tea, Bubbles and Lip Gloss together. Huh v2 has a built-in accessible mode on forms (plain sequential prompts, readable by screen readers) controlled at form level.
- Rules: Elm architecture (Model/Update/View) keeps state testable; always provide a non-interactive path (flags) for everything a TUI form asks; show key help (`bubbles/help`) on screen; `q`/`Esc`/`Ctrl-C` always exit; respect terminal size (`tea.WindowSizeMsg`) down to 80×24; do not rely on color alone (Lip Gloss adaptive colors for light/dark terminals); offer an accessible/plain mode via env var or flag that disables redraw and spinners.
- Tooling: `teatest` (`github.com/charmbracelet/x/exp/teatest`) for golden-output tests of models; VHS (https://github.com/charmbracelet/vhs) records terminal sessions from `.tape` scripts to GIF and to text golden files — doubles as visual regression for TUIs and as documentation GIFs.
- Verdict: **ADOPT** — teatest and VHS fit the owner's GIF-recording rule.

**Accessibility of command-line interfaces** — Sampath, Merrick, Macvean, "Accessibility of Command Line Interfaces", CHI 2021 (https://dl.acm.org/doi/10.1145/3411764.3445544). Screen-reader users struggle with unstructured output, tables, progress spinners that redraw lines, and long help text; they rely on copying output to an editor.
- Rules: provide structured output (`--json`) so users can process it with tools; avoid redrawing lines and ASCII art in non-interactive or accessible mode; keep tables optional; state errors in text, never only in color or symbols.
- Verdict: **ADOPT** — cheap to honor via `--plain`, `--json` and a no-animation mode.

**Testing CLIs in Go: testscript** (`github.com/rogpeppe/go-internal/testscript`, https://pkg.go.dev/github.com/rogpeppe/go-internal/testscript) — txtar-based script tests used by the Go toolchain itself; assert stdout, stderr and exit status per command.
- Verdict: **ADOPT** — the natural home for CLI UX rules as executable tests (help text, exit codes, JSON output, NO_COLOR).

### B. GUI and web: principles

**Nielsen's 10 usability heuristics** (1994, wording refreshed 2020; https://www.nngroup.com/articles/ten-usability-heuristics/) — visibility of system status; match with the real world; user control and freedom; consistency and standards; error prevention; recognition rather than recall; flexibility and efficiency; aesthetic and minimalist design; help users recognize, diagnose and recover from errors; help and documentation.
- Tooling: heuristic evaluation (manual or LLM-assisted), severity scale 0–4 (https://www.nngroup.com/articles/how-to-rate-the-severity-of-usability-problems/).
- Verdict: **ADOPT** — the shared vocabulary for every friction report (each finding cites one heuristic).

**Shneiderman's Eight Golden Rules** (Designing the User Interface, 6th ed. 2016; https://www.cs.umd.edu/users/ben/goldenrules.html) — strive for consistency; seek universal usability; offer informative feedback; design dialogs to yield closure; prevent errors; permit easy reversal; keep users in control; reduce short-term memory load.
- Verdict: **ADOPT** — overlaps Nielsen; "design dialogs to yield closure" and "permit easy reversal" (undo over confirm) are worth explicit rules.

**Don Norman, The Design of Everyday Things** (revised 2013; https://jnd.org/the-design-of-everyday-things-revised-and-expanded-edition/) — affordances, signifiers, mapping, feedback, constraints, conceptual models; gulfs of execution and evaluation; slips vs mistakes.
- Verdict: **ADAPT** — use the gulfs as review questions: "Can the user tell what to do?" and "Can the user tell what happened?"

**Laws of UX** (Jon Yablonski; https://lawsofux.com/) — Fitts's law, Hick's law, Jakob's law (users expect your site to work like others), Miller's law, Doherty threshold (<400 ms response), Tesler's law, Postel's law, peak-end rule, aesthetic-usability effect, etc.
- Verdict: **ADAPT** — use Fitts (target size) and Doherty (feedback under 400 ms) as testable thresholds; the rest are review prompts, not tests.

**ISO 9241-11:2018 and 9241-110:2020** (https://www.iso.org/standard/63500.html, https://www.iso.org/standard/75258.html) — usability = effectiveness, efficiency and satisfaction for specified users, goals and context; seven interaction principles (suitability for the task, self-descriptiveness, conformity with user expectations, learnability, controllability, use error robustness, user engagement).
- Verdict: **ADAPT** — use the 9241-11 triad to define task success criteria in scenarios (completed? how long/how many steps? rating?).

**Apple Human Interface Guidelines** (https://developer.apple.com/design/human-interface-guidelines/) — platform guidance: clarity, deference, depth; minimum hit target 44×44 pt; Dynamic Type; dark mode; Liquid Glass design language since 2025.
- Fit: only for web pages viewed on iOS; we ship no native apps.
- Verdict: **SKIP** except the 44 pt target and Dynamic Type ideas, which are covered by WCAG target size and text resize.

**Material Design 3** (https://m3.material.io/) — Google's design system: design tokens (color roles, type scale, shape, elevation), dynamic color, 48×48 dp touch targets, state layers, accessible color roles with guaranteed contrast pairs. "M3 Expressive" update in 2025.
- Verdict: **ADAPT** — borrow the token architecture (reference → system → component tokens, paired "on-" colors) for our sites; do not adopt the visual style.

**GOV.UK Design System and Service Manual** (https://design-system.service.gov.uk/, https://www.gov.uk/service-manual) — the best-evidenced public design system; every pattern is user-researched and accessibility-tested.
- Rules: one thing per page for complex forms; error message next to the field plus an error summary at the top that links to each field, focus moves to the summary, and the page title starts with "Error: " (https://design-system.service.gov.uk/components/error-summary/); error text says what went wrong and how to fix it, specific to the field ("Enter a date of birth in the past", not "Invalid input"); labels are questions or nouns, hint text under labels; no placeholder-as-label; plain English at reading age ~9; content style guide (https://www.gov.uk/guidance/style-guide); service standard point 5 "make sure everyone can use the service".
- Verdict: **ADOPT** — the error pattern and writing rules are directly checkable by Playwright and by text linting.

**WCAG 2.2** (W3C Recommendation, Oct 2023, updated Dec 2024; https://www.w3.org/TR/WCAG22/) — the legal baseline (EU EN 301 549 and the European Accessibility Act, in force since 28 June 2025; US Section 508/ADA). Level AA is the target.
- Key checkable success criteria: 1.1.1 text alternatives; 1.3.1 info and relationships (semantic headings, labels); 1.4.3 contrast 4.5:1 (3:1 for large text ≥24 px or ≥18.66 px bold); 1.4.10 reflow at 320 CSS px without two-dimensional scrolling; 1.4.11 non-text contrast 3:1 (borders of inputs, focus rings, icons); 1.4.12 text spacing; 1.4.4 resize text 200%; 2.1.1 keyboard; 2.4.3 focus order; 2.4.7 focus visible; new in 2.2: 2.4.11 focus not obscured (AA), 2.5.7 dragging movements (AA, single-pointer alternative), 2.5.8 target size minimum 24×24 CSS px (AA), 3.2.6 consistent help (A), 3.3.7 redundant entry (A), 3.3.8 accessible authentication (AA, no cognitive tests such as transcribing codes without paste). 4.1.1 Parsing was removed.
- Tooling: axe-core covers a subset automatically; reflow, target size and focus-not-obscured need custom Playwright checks or manual review.
- Verdict: **ADOPT** (AA).

**WCAG 3.0** (Working Draft, latest September 2026; https://www.w3.org/TR/wcag-3.0/, intro https://www.w3.org/WAI/WCAG3) — new structure of requirements and assertions with maturity labels (Exploratory, Developing, Mature). W3C says it will not be complete for a few more years and will not deprecate WCAG 2; a candidate recommendation is projected by secondary sources for Q4 2027 (https://abilitynet.org.uk/resources/digital-accessibility/what-expect-wcag-30-web-content-accessibility-guidelines — unverified). The contrast algorithm (APCA was discussed) is not settled.
- Verdict: **SKIP** for conformance; track. Do not adopt APCA as a gate until WCAG 3 contrast is final.

**Inclusive design** — Microsoft Inclusive Design toolkit (https://inclusive.microsoft.design/): recognize exclusion, learn from diversity, solve for one and extend to many; permanent/temporary/situational disability spectrum (one arm / arm injury / new parent holding a baby). Kat Holmes, *Mismatch* (MIT Press 2018).
- Verdict: **ADOPT** — this is the input for persona diversity (situational constraints: one hand, bright sun, slow network, noisy room).

**Content design and UX writing** — Sarah Richards, *Content Design* (2017; https://contentdesign.london/); Torrey Podmajersky, *Strategic Writing for UX* (O'Reilly 2019); Kinneret Yifrah, *Microcopy: The Complete Guide*; Mailchimp Content Style Guide (https://styleguide.mailchimp.com/); NN/g on empty states (https://www.nngroup.com/articles/empty-state-interface-design/).
- Rules: buttons are verbs describing the outcome ("Create cluster", not "Submit"/"OK"); same term for the same thing everywhere (a glossary file); front-load the important words; sentence case; empty states explain what will appear here and give the primary action to create the first item; loading states say what is loading; destructive confirmations name the object and the consequence ("Delete cluster prod-eu? This removes 3 nodes and all volumes."); success messages say what happened and what's next; no "Oops", no blame, no humor in errors.
- Tooling: Vale (https://vale.sh/) with a project style (terms, banned words), runnable on extracted UI strings and docs; for Russian there is no comparable rule set (gap).
- Verdict: **ADOPT** — glossary + Vale on string files is cheap CI.

**Dark mode and theming** — `prefers-color-scheme`, `color-scheme` CSS property, `prefers-reduced-motion`, `prefers-contrast`, `forced-colors` (Windows High Contrast). MDN: https://developer.mozilla.org/en-US/docs/Web/CSS/@media/prefers-color-scheme.
- Rules: every color comes from a token with light and dark values; contrast is verified in both themes; images/logos have dark variants or transparent backgrounds; respect `prefers-reduced-motion`; UI stays usable in `forced-colors: active` (no information carried only by background color).
- Tooling: Playwright `colorScheme`, `reducedMotion`, `forcedColors` options on the browser context (https://playwright.dev/docs/emulation).
- Verdict: **ADOPT**.

**Responsive design** — WCAG 1.4.10 reflow (320 CSS px), Material/HIG breakpoints, Ethan Marcotte's original article (https://alistapart.com/article/responsive-web-design/).
- Rules: no horizontal scroll at 320–360 px width (except data tables, maps, code blocks which scroll in their own container); tap targets ≥24 px (we use 44 px for primary actions); text does not overflow its container; layout tested at 360, 768, 1280, 1920.
- Verdict: **ADOPT** — fully automatable.

### C. Methods

**Usability testing with real users** — Nielsen, "Why you only need to test with 5 users" (2000; https://www.nngroup.com/articles/why-you-only-need-to-test-with-5-users/), Krug, *Rocket Surgery Made Easy* (2010) — small, frequent think-aloud sessions on concrete tasks. Faulkner (2003, https://doi.org/10.3758/BF03195514) showed 5 users find on average ~85% of problems but some samples of 5 found only ~55%; more users reduce variance.
- Verdict: **ADOPT** — 5 users per round per user group, repeated; this is the ground truth for validating synthetic personas.

**Heuristic evaluation** (Nielsen & Molich 1990; https://www.nngroup.com/articles/how-to-conduct-a-heuristic-evaluation/) — 3–5 evaluators independently inspect against heuristics, then merge; severity 0–4.
- Verdict: **ADOPT** — the method LLMs do best (see section E).

**Cognitive walkthrough** (Wharton, Rieman, Lewis, Polson 1994; streamlined version Spencer CHI 2000, https://doi.org/10.1145/332040.332456) — for each step of a task ask: will the user know what to do; will they see how to do it; will they understand the feedback? Streamlined form: two questions per step ("Will the user know what to do at this step?" "If they do the right thing, will they know they made progress?").
- Verdict: **ADOPT** — the per-step question loop is the backbone of the persona-walkthrough protocol.

**Task-based scenarios** — scenario = persona + goal + starting state + success criterion + no UI instructions ("You need a Postgres database for a test app. Get a connection string." not "Click Databases → Create").
- Verdict: **ADOPT**.

**SUS, UMUX-Lite, UX-Lite, SEQ** — SUS: Brooke 1996, 10 items, mean ~68 across ~450 studies, SD ~12.5 (https://measuringu.com/sus/); UMUX-Lite (Lewis, Utesch, Maher 2013): 2 items, correlates closely with SUS; MeasuringU's UX-Lite scores run ~3 points higher than SUS (https://measuringu.com/grading-scales-for-the-ux-lite/); SEQ: single 7-point "how easy was this task" after each task.
- Verdict: **ADAPT** — SEQ after each task and UMUX-Lite at session end for real users; never compute SUS from synthetic personas and report it as a usability score.

**Personas and Jobs-to-be-Done** — Alan Cooper, *The Inmates Are Running the Asylum* (1999) introduced goal-directed personas; JTBD (Christensen, *Competing Against Luck* 2016; Klement, *When Coffee and Kale Compete* 2016); job stories format "When [situation], I want to [motivation], so I can [outcome]" (https://www.intercom.com/blog/using-job-stories-design-features-ui-ux/). NN/g on persona types (https://www.nngroup.com/articles/persona-types/).
- Verdict: **ADOPT** both: the job story is the scenario goal; the persona adds skills, constraints and context that change behavior. Demographic decoration (name, photo) without behavioral variables is noise.

### D. Automated design tests

**Playwright visual comparisons** (`expect(page).toHaveScreenshot()`, https://playwright.dev/docs/test-snapshots) — pixel diff via pixelmatch against baselines stored next to tests.
- Rules: generate baselines in the same OS/browser/font stack as CI (official Docker image `mcr.microsoft.com/playwright:v<version>`), otherwise font rendering differs; use `animations: 'disabled'`, `caret: 'hide'`, `mask` for dynamic regions, `stylePath` to hide volatile elements, `maxDiffPixelRatio` small (e.g. 0.001–0.01); fix dates and random seeds (`page.clock`); one screenshot per page × viewport × theme; update with `--update-snapshots` only in a dedicated commit that is reviewed visually.
- Verdict: **ADOPT** — free, no SaaS, baselines in git.

**Playwright ARIA snapshots** (`toMatchAriaSnapshot`, since v1.49; https://playwright.dev/docs/aria-snapshots) — YAML snapshot of the accessibility tree (roles, names, levels).
- Verdict: **ADOPT** — catches structural regressions (lost headings, unlabeled buttons) that pixel diffs miss and is stable across fonts.

**Argos** (https://argos-ci.com/, MIT repo https://github.com/argos-ci/argos) — visual review service with Playwright/Storybook SDKs, odiff-based diffing, PR review UI, baselines held by the service, free tier.
- Verdict: **ADAPT** — use if git-stored baselines become painful; self-hostable code is a hedge against vendor exit.

**Lost Pixel** (https://github.com/lost-pixel/lost-pixel) — open-source visual regression; the company joined Figma and the repository was archived on 22 April 2026 (per https://argos-ci.com/blog/lost-pixel-alternatives).
- Verdict: **SKIP** — discontinued.

**Chromatic** (https://www.chromatic.com/) — Storybook-centric visual and interaction testing SaaS by the Storybook maintainers.
- Verdict: **SKIP** for now — we do not use Storybook; consider only if a React component library appears.

**BackstopJS** (https://github.com/garris/BackstopJS) — self-hosted visual regression with JSON scenarios and an HTML report.
- Verdict: **SKIP** — duplicates Playwright snapshots with a second browser harness.

**Percy (BrowserStack)** (https://percy.io/) — commercial visual testing with AI-assisted diff grouping.
- Verdict: **SKIP** — paid SaaS; no need for our sites.

**axe-core and @axe-core/playwright** (https://github.com/dequelabs/axe-core, https://playwright.dev/docs/accessibility-testing) — rule engine for automated WCAG checks with a strong no-false-positives policy. Deque's own study of 2,000+ audits found automated axe rules detected ~57% of issues by count (https://www.deque.com/automated-accessibility-coverage-report/), though only 16 of 50 WCAG 2.1 AA criteria produced automated findings — vendor data.
- Rules: run `new AxeBuilder({ page }).withTags(['wcag2a','wcag2aa','wcag21a','wcag21aa','wcag22aa']).analyze()` on every page and on every significant state (open menu, open dialog, form with errors, dark theme); zero violations as gate; review `incomplete` results (color contrast over images/gradients) manually or by LLM.
- Verdict: **ADOPT**.

**pa11y / pa11y-ci** (https://github.com/pa11y/pa11y-ci) — CLI that runs axe or HTML_CodeSniffer over a URL list or sitemap.
- Verdict: **ADAPT** — useful for Hugo sites: crawl the built sitemap in CI without writing Playwright tests; for SPAs use @axe-core/playwright.

**Lighthouse CI** (https://github.com/GoogleChrome/lighthouse-ci) — runs Lighthouse per URL with assertions (`categories:accessibility` minScore, performance budgets, SEO, best practices).
- Verdict: **ADOPT** for static sites, as a coarse gate (accessibility ≥ 0.95/1.0, performance budget); its a11y score is a subset of axe, so not the only check.

**Design tokens** — W3C Design Tokens Community Group format, first stable version 2025.10 (published 28 Oct 2025; https://www.designtokens.org/tr/2025.10/; a Community Group report, not a W3C standard). Style Dictionary (https://styledictionary.com/) transforms DTCG tokens into CSS variables/TS; Terrazzo (https://terrazzo.app/) is a DTCG-native token compiler with lint rules (contrast checks among them; exact rule names unverified).
- Rules: tokens in one `tokens.json` (DTCG); CSS uses only `var(--token)` for color, spacing, radius, font size; no raw hex/px in component CSS.
- Tooling: Stylelint with `stylelint-declaration-strict-value` (https://github.com/AndyOGo/stylelint-declaration-strict-value) to forbid raw values for `color`, `background-color`, `border-color`, `font-size`, `z-index`; `color-no-hex` core rule as a blunt alternative; a script computing WCAG contrast for every declared foreground/background token pair in both themes.
- Verdict: **ADOPT** — cheap, deterministic, catches the "AI added #3b82f6 inline" class of drift.

**Layout tests in Playwright** (custom, no library needed) — assertions such as `document.documentElement.scrollWidth <= window.innerWidth` at 360 px; every interactive element's bounding box ≥24×24 px; no two interactive elements overlap; no text element with `scrollWidth > clientWidth` and `overflow: hidden` (clipped text); focused element not covered by sticky headers (WCAG 2.4.11); zoom 200% via `deviceScaleFactor`/CSS zoom still reflows.
- Verdict: **ADOPT** — fills the gap between axe and pixel diffs.

**Screenshot review by a multimodal LLM** — Duan et al., "Generating Automatic Feedback on UI Mockups with LLMs" (CHI 2024; https://arxiv.org/abs/2403.13139): GPT-4 guideline checks judged useful but sometimes inaccurate, best on visual design heuristics, weak on semantic grouping. UICrit (UIST 2024; https://arxiv.org/abs/2407.08850): 3,059 designer critiques of 983 screens; few-shot and visual prompting improved LLM critique quality by 55%. "Synthetic Heuristic Evaluation" (2025; https://arxiv.org/abs/2507.02306): a multimodal LLM found 73% and 77% of known issues in two apps versus 57% and 63% for five human experts combined; strong on layout, weak on recognizing some components/conventions and on issues spanning multiple screens.
- Rules: give the model a rubric (heuristics + our design rules), the screenshot, the DOM/ARIA snapshot and the intended task; require each finding to cite a region/element and a rule; treat findings as candidates that a human or a deterministic test confirms.
- Verdict: **ADAPT** — useful as a reviewer of screenshot sets in PRs, never as a gate by itself.

### E. Virtual personas and role-based testing with AI

**UXAgent** (Lu, Wang et al.; CHI EA 2025 https://arxiv.org/abs/2502.12561; system paper https://arxiv.org/abs/2504.09407) — generates many LLM personas from a demographic distribution, drives a real browser through a "universal browser connector", records action traces, reasoning traces, video and post-hoc "interviews" with the agents. Evaluated with 16 UX researchers on a shopping site with 20 agents; researchers found it useful for piloting study design but raised concerns about replacing real participants. Userbrain's comparison notes agents follow clean paths while humans wander and give up (https://userbrain.com/blog/synthetic-users-experiment/).
- Verdict: **ADAPT** — architecture (persona generator → browser agent with memory and reflection → trace + interview) is the right shape; we implement it with Playwright MCP/Claude rather than their codebase.

**Synthetic Cognitive Walkthrough** (Dec 2025; https://arxiv.org/abs/2512.03568) — LLM-run cognitive walkthroughs completed tasks more often than humans (GPT-4 100%, Gemini 2.5 Pro 97.2% vs humans 88.2%) and, aggregated, identified 3 of 10 failure points that humans hit. Conclusion: LLMs do not simulate human struggle well.
- Verdict: **ADOPT as a constraint** — persona agents systematically under-report friction; protocol must push them to notice confusion rather than solve the puzzle.

**"What Would GPT Click"** (2026; https://arxiv.org/abs/2605.18302) — measures behavioral misalignment between GPT-simulated and human participants and the practical cost of decisions based on synthetic participants (details not verified beyond abstract).
- Verdict: **ADOPT as a constraint** — reinforces "hypothesis, not evidence".

**NN/g, "Synthetic Users: If, When, and How to Use AI-Generated Research"** (Rosala, Moran, June 2024; https://www.nngroup.com/articles/synthetic-users/) — synthetic interviewees were sycophantic, gave shallow unprioritized needs, misreported past behavior (claimed to finish all courses when real users finished 3 of 7; claimed to use forums that real users avoid), and are weak for niche groups. Useful for desk research, hypotheses, piloting interview guides; never present as real research.
- Verdict: **ADOPT as policy**: personas walk the product (behavioral evidence with screenshots), they are not interviewed for opinions.

**LLM populations and identity flattening** — Park et al., "Generative Agent Simulations of 1,000 People" (2024; https://arxiv.org/abs/2411.10109): agents built from 2-hour interviews replicated participants' General Social Survey answers about 85% as well as participants replicate themselves two weeks later — fidelity came from rich individual data, not demographic labels. Wang, Morgenstern, Dickerson, "LLMs that replace human participants can harmfully misportray and flatten identity groups" (https://arxiv.org/abs/2402.01908; Nature Machine Intelligence 2025): demographic prompting yields stereotyped, low-variance portrayals. Studies of disability portrayal (e.g. AccessEval https://arxiv.org/abs/2509.22703) find bias toward stereotypes.
- Rule consequence: specify personas by behavior-relevant variables (skills, prior tools, constraints, goals, patience), not by gender/age/ethnicity alone; gender and age are included for coverage of context (device, time, vocabulary) and never used to predict competence; disability constraints are simulated mechanically (keyboard-only, zoom, screen-reader view) rather than by asking the model to "act blind".
- Verdict: **ADOPT**.

**Playwright MCP** (https://github.com/microsoft/playwright-mcp, docs https://playwright.dev/mcp/introduction) — MCP server that lets an agent drive a browser through accessibility-tree snapshots with element refs (no vision model needed); opt-in vision mode `--caps=vision` adds coordinate tools for canvas/charts; screenshots, console, network, tabs, file upload; isolated or persistent profiles; device emulation.
- Fit: works with Claude Code and Codex; headless in CI or on a workshop-cluster pod.
- Verdict: **ADOPT** — primary engine for persona walkthroughs; the accessibility-tree view itself is a screen-reader proxy (if the agent cannot find a control by role and name, neither can a screen reader).

**Playwright Test Agents: planner, generator, healer** (Playwright 1.56+, Oct 2025; https://playwright.dev/docs/test-agents) — `npx playwright init-agents --loop=claude` writes three agent definitions into `.claude/agents/` plus MCP config. Planner explores the app and writes a Markdown test plan into `specs/`; generator turns plans into test files, verifying selectors live; healer runs failing tests and repairs them.
- Rules for us: planner output is reviewed before generation; healer may change locators and waits, never weaken assertions or delete tests (consistent with our "no disabling failing tests" rule); healed diffs go through PR review.
- Verdict: **ADOPT** — turns persona findings into permanent regression tests.

**Claude in Chrome** (generally available 26 Aug 2026 on paid plans; https://claude.com/blog/claude-in-chrome-generally-available) — extension acting in the user's real Chrome: navigation, clicks, forms, screenshots, GIF recording, console and network reading; safety classifier per action; prompt-injection risk acknowledged by Anthropic.
- Fit: walkthroughs that need a real logged-in session (Cozystack dashboard behind OIDC, Google services), GIF evidence for reports, and checking production sites.
- Verdict: **ADOPT** for interactive, logged-in, evidence-recording walkthroughs; Playwright MCP for repeatable CI runs.

**Chrome DevTools MCP** (Google, 2025; https://github.com/ChromeDevTools/chrome-devtools-mcp) — MCP server exposing DevTools: performance traces, network, console, emulation (CPU/network throttling).
- Verdict: **ADAPT** — add to persona runs that simulate "slow phone on 3G" or need performance evidence.

**browser-use** (https://github.com/browser-use/browser-use, MIT; 1.0 line in 2026, CDP-based, Python) — open-source agent library for autonomous browsing with any LLM.
- Verdict: **SKIP** — Python agent loop duplicates what Claude Code + Playwright MCP gives us; consider only for model-agnostic benchmarks.

**Stagehand** (Browserbase; https://github.com/browserbase/stagehand; v3 Oct 2025 moved to CDP, 4.x in 2026 per changelog https://www.browserbase.com/changelog) — TypeScript SDK mixing code and natural-language steps (`act`, `extract`, `observe`, `agent`) with action caching.
- Verdict: **ADAPT** — good when a persona script must be partly deterministic and partly natural language inside a TS test repo; not needed for the first version.

**Anthropic computer use** (https://docs.claude.com/en/docs/agents-and-tools/tool-use/computer-use-tool) and OpenAI's computer-using agent — screenshot-and-pointer control of a full desktop.
- Verdict: **ADAPT** — only for native/desktop UIs or canvas-heavy pages the accessibility tree cannot see (e.g. noVNC VM consoles in Cozystack); slower and less deterministic than Playwright.

**Commercial synthetic-user products** (Synthetic Users, Uxia, etc.) — interview-style synthetic participants.
- Verdict: **SKIP** — opinion generation without product interaction; the NN/g critique applies.

---

## Synthesis

The rules below are phrased so that an agent or CI can check them. Each has a short bad → good example and the verifier. Numbering: S-CLI (command line and TUI), S-GUI (web), S-PER (personas), S-SUITE (automated suite).

### CLI and TUI rules

**S-CLI-1. Streams.** Results go to stdout; errors, warnings, progress and logs go to stderr.
Bad: `fmt.Println("Fetching releases...")` before printing JSON. Good: `fmt.Fprintln(cmd.ErrOrStderr(), "Fetching releases...")`.
Verify: testscript runs `mytool list --output json` and asserts `stdout` parses with `jq` and contains no prose; progress lines appear only in `stderr`.

**S-CLI-2. Exit codes.** 0 success; 1 runtime failure; 2 usage error (unknown flag, bad args); further codes documented in `--help` and the README; 130 on SIGINT.
Bad: cobra default returns 1 for `--frobnicate`. Good: wrap flag/arg errors in a `usageError` type and `os.Exit(2)` in `main`.
Verify: testscript `! exec mytool --nope` + check exit status 2, `stderr` non-empty, `stdout` empty.

**S-CLI-3. Error anatomy: what happened, why, how to fix.** Expected errors are rewritten; the last line is the actionable one; raw upstream errors only with `--debug`.
Bad: `Error: Post "https://...": dial tcp 10.0.0.5:6443: connect: connection refused`.
Good: `error: cannot reach the Kubernetes API at 10.0.0.5:6443 (connection refused).`
`Check that the cluster is running and that --context points to it: kubectl --context admin@workshop get nodes`.
Verify: golden tests for each known failure (no network, no auth, not found, conflict); an LLM reviewer checks new error strings against the three-part template in PR diffs (grep for `errors.New`/`fmt.Errorf` in `cmd/`).

**S-CLI-4. Help is complete and example-led.** Every cobra command has `Short`, `Long` and at least one `Example`; root help links docs and issue tracker; `-h`, `--help` and `help <cmd>` all work; `--version` prints version, commit and build date.
Verify: a Go test walks `rootCmd.Commands()` recursively and fails on empty `Short`/`Example`; testscript asserts `mytool --help` exit 0.

**S-CLI-5. Machine output is explicit and stable.** Any command that lists or shows data supports `-o/--output json|yaml` (kubectl names) and `--plain` or `-o name`; JSON field names are a versioned API; no ANSI codes ever in JSON/YAML.
Bad: scripts parse a padded table. Good: `mytool get clusters -o json | jq -r '.items[].name'`.
Verify: JSON-schema test per command (`-o json` validated against a committed schema); grep output for `\x1b[`.

**S-CLI-6. Color and decoration only for humans.** Color, spinners, box drawing and emoji are emitted only when the target stream is a TTY and `NO_COLOR` is unset/empty and `TERM != dumb` and `--no-color` not given; `FORCE_COLOR` overrides for CI logs. Meaning never rides on color alone (prefix `error:`/`warning:`).
Verify: run each golden test twice, with `NO_COLOR=1` and piped stdout; assert no `\x1b[`; with a pseudo-TTY (`script -q` or Go `creack/pty`) assert color appears.

**S-CLI-7. Never block on a prompt.** Prompts only when stdin is a TTY; `--no-input` (and `CI=true`) disables them; missing required input then fails with the flag to pass.
Bad: `mytool delete` waits forever in CI. Good: `error: refusing to delete without confirmation in non-interactive mode; pass --yes or --confirm=prod-eu`.
Verify: testscript with stdin from `/dev/null` must finish under a timeout with exit 2.

**S-CLI-8. Destructive actions are confirmed in proportion and are previewable.** Mild: no confirm, but undo or clear message; moderate: confirm + `--dry-run`; severe (deleting a cluster, tenant, volume): type the name or `--confirm=<name>`. Commands that change cluster state support `--dry-run=client|server` like kubectl and print a diff.
Verify: test matrix: every mutating command has a `--dry-run` that performs zero API writes (assert with a fake client/envtest audit).

**S-CLI-9. Idempotent and resumable.** Re-running a successful command is a no-op with a clear message (`cluster prod-eu already exists, nothing to do`); `create` has `--if-not-exists` or the command is declarative (`apply`); `delete` has `--ignore-not-found`; interrupted runs resume.
Verify: scenario test runs each mutating command twice and asserts second exit 0 and no changes; kill with SIGINT mid-run then re-run succeeds.

**S-CLI-10. Responsive and interruptible.** Something prints within 100 ms (to stderr); long operations show progress with elapsed time or ETA only on TTY and a line per stage otherwise; Ctrl-C exits promptly with 130, a second Ctrl-C skips cleanup; network timeouts configurable via flag.
Verify: testscript with a fake slow server; signal test sends SIGINT and asserts exit within 2 s.

**S-CLI-11. A reaction for every action, with the next step.** Every successful mutation prints one line saying what changed and, where useful, the next command.
Bad: silence after `mytool tenant create dev`. Good: `Tenant "dev" created. Get its kubeconfig: mytool tenant kubeconfig dev > dev.yaml`.
Verify: golden output tests.

**S-CLI-12. Flags follow conventions.** Long form for every flag; standard names (`--output`, `--force`, `--dry-run`, `--quiet`, `--yes`, `--context`, `--namespace`); no `-v` for version; no secrets in flags (use `--token-file` or stdin); `--` and `-` work; no auto prefix-matching of subcommands.
Verify: a test enumerates flags and fails on a short-only flag or a flag whose name matches `password|token|secret` without `-file`.

**S-CLI-13. TUI has a non-TUI twin and a plain mode.** Everything a bubbletea/huh form collects can be passed as flags; `q`, `Esc`, `Ctrl-C` exit; works at 80×24; key help visible; `ACCESSIBLE=1` or `--plain` switches huh to accessible mode and disables spinners/redraws.
Verify: `teatest` golden tests at 80×24 and 200×50; VHS tape renders the main flow to a GIF and to text golden; CI runs the same flow with flags only.

**S-CLI-14. Config precedence and locations are standard.** Flags > env > project file > user file (`$XDG_CONFIG_HOME/mytool/config.yaml`) > system; `mytool config view` shows the effective config and where each value came from.
Verify: table-driven test setting each layer.

### GUI and web rules

**S-GUI-1. WCAG 2.2 AA, zero automated violations.** axe with tags `wcag2a, wcag2aa, wcag21a, wcag21aa, wcag22aa` reports no violations on every route and key state, in light and dark themes.
Verify: @axe-core/playwright in the e2e suite; `incomplete` items go to the LLM/human review queue.

**S-GUI-2. Reflow at 360 px.** No page-level horizontal scroll at 360×800 (and 320 for WCAG 1.4.10); wide content (tables, code, maps) scrolls inside its own container.
Bad: a `<pre>` with `white-space: pre` pushes the body to 900 px. Good: `pre { overflow-x: auto; max-width: 100%; }`.
Verify: Playwright evaluates `document.documentElement.scrollWidth <= innerWidth` per route at 360 and 320.

**S-GUI-3. Targets and focus.** Interactive targets ≥24×24 CSS px (44 px for primary actions on mobile); visible focus indicator with ≥3:1 contrast; focused element not hidden by sticky headers/cookie bars; tab order follows visual order; everything reachable by keyboard.
Verify: Playwright loop: press Tab through the page, record `document.activeElement` boxes; assert box size, visibility (not overlapped by `position: fixed|sticky` elements via `elementFromPoint`), and monotonic order; screenshot each focus step for the LLM reviewer.

**S-GUI-4. Contrast by construction.** All colors come from design tokens; every text/background and UI-boundary token pair meets 4.5:1 (text) / 3:1 (large text, non-text) in both themes.
Bad: `color: #9ca3af` on `#ffffff` (2.5:1). Good: `color: var(--color-text-muted)` whose light/dark values are checked by the token test.
Verify: Stylelint `stylelint-declaration-strict-value` forbids raw colors; a Node script computes contrast for declared token pairs; axe `color-contrast` on rendered pages.

**S-GUI-5. Errors: what, why, how to fix, where.** Form errors appear next to the field and in a summary at the top that links to fields; focus moves to the summary; `document.title` starts with "Error: "; fields keep the user's input; messages are specific to the field.
Bad: red border plus "Invalid input". Good: "Enter a cluster name using lowercase letters, digits and hyphens, for example dev-eu-1".
Verify: Playwright submits each form empty and with an invalid value; asserts summary, `aria-invalid`, `aria-describedby` linking to the message, title prefix, preserved values; Vale bans "invalid", "error occurred", "oops", "something went wrong" without a following instruction.

**S-GUI-6. Every state is designed: empty, loading, error, partial, success.** Each data view has an empty state with an explanation and primary action, a loading state that says what is loading, and an error state with retry.
Verify: Playwright mocks API responses (`page.route`) for empty list, slow response, 500 and partial data; screenshot each; assert presence of the primary action in empty state and a retry button in error state.

**S-GUI-7. Feedback within 400 ms; long operations show progress.** Any click that starts work changes UI within 400 ms (Doherty threshold): button disabled with spinner and label "Creating…"; operations over ~10 s show progress or a background-task indicator.
Verify: Playwright with `page.route` delaying the API by 3 s; assert visible state change within 400 ms of click.

**S-GUI-8. Undo over confirm; confirm names consequences.** Reversible actions offer undo; irreversible ones use a dialog naming the object and the consequence, with a specific verb on the button ("Delete cluster"), and for severe actions require typing the name.
Verify: LLM review of dialogs from screenshots + Vale rule banning bare "OK"/"Yes" on destructive dialogs.

**S-GUI-9. Words: one term per concept, verbs on buttons, sentence case.** A glossary file lists approved terms (for Cozystack: "tenant", "application", "marketplace"); the UI never mixes synonyms; buttons describe the outcome.
Verify: Vale with a `Vocab` and `Substitution` rule over extracted UI strings (i18n JSON) and Hugo content.

**S-GUI-10. Themes and preferences honored.** Light and dark themes both pass S-GUI-1/4 and visual tests; `prefers-reduced-motion: reduce` removes non-essential animation; `forced-colors: active` keeps controls visible.
Verify: Playwright projects for `colorScheme: 'dark'`, `reducedMotion: 'reduce'`, `forcedColors: 'active'`; screenshots and axe in each.

**S-GUI-11. Semantic structure is a tested artifact.** Each page has one `h1`, landmarks (`header`, `nav`, `main`, `footer`), labeled form controls, buttons that are `<button>`, links that are `<a href>`.
Verify: `toMatchAriaSnapshot` per route; diff reviewed like code.

**S-GUI-12. Visual changes are intentional.** Screenshot baselines per route × viewport (360, 768, 1280) × theme; any diff fails CI until baselines are updated in a separate commit labelled `test(visual): update baselines` with before/after images in the PR.
Verify: `toHaveScreenshot` in the Playwright Docker image; the agent must attach the diff images when proposing the update.

### Persona-walkthrough protocol (Playwright MCP + Claude in Chrome)

**S-PER-1. Personas are behavioral briefs, not demographics.** A brief has: name, age, gender (vary across the set), role and job story; prior tools and mental model ("uses AWS console daily, never used kubectl"); domain and technical skill (1–5); language and reading level; device and environment (phone 360 px on 3G, laptop 1280, 200% zoom); access constraints (keyboard-only, screen-reader view = accessibility tree only, color-vision deficiency, one hand); patience budget (max steps or minutes before giving up); what they would never do ("does not read docs before trying"). Each product has 4–8 personas covering: novice/expert, admin/end user, buyer/operator, at least one accessibility constraint, at least one non-native English speaker, mixed genders and ages from early 20s to 60s.
Example brief (YAML):
```yaml
id: p3-olga
name: Olga, 52, infrastructure lead at a regional bank
job_story: When a team asks for a database, I want to give them one with backups in minutes, so I don't open a ticket with the vendor.
background: 20 years VMware vSphere; reads English well, writes it rarely; knows SQL, never used kubectl.
skills: {domain: 4, web_ui: 3, kubernetes: 1}
device: {viewport: 1280x800, zoom: 1.5}
constraints: [prefers mouse, distrusts anything that says "beta"]
patience: {max_steps: 25, gives_up_if: "needs a terminal"}
tasks: [T1-create-postgres, T2-find-backup-schedule]
```

**S-PER-2. Tasks are goal-based with success oracles.** Each task: starting URL and state, goal in the persona's words, no UI hints, a machine-checkable success criterion (an API object exists, a URL is reached, a value is visible), and time/step budget.
Bad: "Click Marketplace, then Postgres, fill the form". Good: "Your team needs a Postgres database called reports with daily backups. Get them the connection details." Oracle: `kubectl get postgres reports -n tenant-x` exists and backup schedule is set.

**S-PER-3. The agent sees only what the persona would.** Low-skill personas get no DOM source and no devtools; screen-reader personas use only the Playwright MCP accessibility snapshot (no screenshots); low-vision personas run at 200% zoom; color-vision personas run with CDP `Emulation.setEmulatedVisionDeficiency`; slow-network personas with throttling (Chrome DevTools MCP or CDP). The agent may not read the repo or docs unless the persona would.

**S-PER-4. Per-step think-aloud using the cognitive-walkthrough questions.** Before each action the agent writes: what it is looking for, what it expects to happen; after each action: did the result match, is it closer to the goal, what was confusing. It takes a screenshot at every step and at every moment of hesitation. Instruction to counter the known optimism bias: "Act at the persona's skill level. If a label or step would be unclear to this person, record the confusion even if you can infer the answer. Do not use knowledge the persona lacks. If you exceed the patience budget, give up and record why."

**S-PER-5. Output is a structured friction report with evidence.** Per finding: id, persona, task, step, screenshot path(s), what the persona tried, what happened, expected, Nielsen heuristic or WCAG criterion violated, severity 0–4, confidence (low/med/high), suggested fix, and a deterministic reproduction (Playwright steps). Per task: success (oracle result), steps, time, gave-up flag, SEQ-style ease rating with reason (labelled synthetic). The run ends with a short GIF of the main path (Claude in Chrome `gif_creator`, or Playwright video converted with ffmpeg).
Verify: JSON schema validation of the report; every finding must reference an existing screenshot file.

**S-PER-6. Two engines, one protocol.** Repeatable runs (CI, nightly, pre-release) use Playwright MCP in headless Chromium against a preview deployment, one isolated browser context per persona, seeded data. Exploratory runs on real logged-in environments (Cozystack dashboard behind OIDC, production sites) use Claude in Chrome in a dedicated Chrome profile with a test account, never the owner's personal sessions; actions limited to a site allowlist.

**S-PER-7. Repeat and diversify to reduce noise.** Each persona × task runs at least 3 times (different seeds/temperatures) and, for release gates, with two different models; a finding counts if it appears in ≥2 runs or is confirmed by a deterministic test.

**S-PER-8. Every confirmed finding becomes a test.** The Playwright planner/generator turns the reproduction into a regression test (layout, a11y, copy or flow assertion); the healer may only fix locators and waits, never weaken assertions.

**S-PER-9. Validate synthetic findings against real users.** Synthetic results are hypotheses. Each quarter (or per major release) run a 5-user moderated test per primary persona group on the same tasks; compute (a) precision: share of synthetic findings real users also hit; (b) recall: share of real-user problems the personas found; (c) task-success gap. Persona briefs and prompts are revised when recall drops; expect personas to over-report success (published gaps: 97–100% synthetic vs 88% human completion) and to miss struggle. Never report synthetic SUS/SEQ as user satisfaction; never use personas for concept validation or pricing opinions (NN/g).

**S-PER-10. Acceptance of agent work includes a persona pass.** For UI changes, the agent that wrote the code runs the relevant persona tasks and attaches the friction report and GIF to the PR; open severity ≥3 findings block merge unless the owner accepts them.

Runner sketch for repeatable runs (brief handed to Claude Code with Playwright MCP):
```text
You are running persona walkthrough p3-olga, task T1-create-postgres, run 2/3.
Environment: https://preview.example.test, test account in env TEST_USER/TEST_PASS.
Tools: Playwright MCP only (browser_navigate, browser_snapshot, browser_click, browser_type,
browser_take_screenshot). Viewport 1280x800, zoom 150%.
Persona brief: <YAML>. Rules: S-PER-3, S-PER-4.
Save screenshots to reports/personas/p3-olga/T1/run2/step-NN.png.
Finish with reports/personas/p3-olga/T1/run2/report.json matching schemas/friction-report.json.
Stop when the oracle is met, the patience budget is exceeded, or the persona would give up.
```

### Automated design-test suite for a Vite/TS site

**S-SUITE-1. Layout of the suite.**
```text
tests/
  routes.ts                 # list of routes and states (from sitemap or router)
  a11y.spec.ts              # axe per route × theme × viewport
  layout.spec.ts            # no h-scroll, target size, clipped text, focus visibility
  visual.spec.ts            # toHaveScreenshot per route × viewport × theme
  aria.spec.ts              # toMatchAriaSnapshot per route
  states.spec.ts            # empty/loading/error states via page.route mocks
  keyboard.spec.ts          # tab order and focus-not-obscured
scripts/check-contrast.ts   # token pair contrast, both themes
tokens/tokens.json          # DTCG 2025.10
.stylelintrc.json           # strict-value for colors/spacing/font-size
.vale.ini + styles/         # glossary and banned phrases for UI strings
lighthouserc.json           # LHCI assertions for built site
```

**S-SUITE-2. Playwright config.** Projects for `mobile-360` (360×800, `isMobile`, `hasTouch`), `tablet-768`, `desktop-1280`, each in light and dark (`colorScheme`), plus one `reduced-motion` and one `forced-colors` project; `webServer` runs `vite preview` on the production build; `use: { trace: 'retain-on-failure', screenshot: 'only-on-failure' }`; snapshot path template includes project name; CI runs in `mcr.microsoft.com/playwright:v<same version as package.json>`; `--workers=1` on shared runners.

**S-SUITE-3. Core checks (illustrative code).**
```ts
// a11y.spec.ts
for (const route of routes) test(`a11y ${route}`, async ({ page }) => {
  await page.goto(route);
  const r = await new AxeBuilder({ page })
    .withTags(['wcag2a','wcag2aa','wcag21a','wcag21aa','wcag22aa']).analyze();
  expect(r.violations, JSON.stringify(r.violations, null, 2)).toEqual([]);
});
// layout.spec.ts
const hScroll = await page.evaluate(() =>
  document.documentElement.scrollWidth - window.innerWidth);
expect(hScroll).toBeLessThanOrEqual(0);
const small = await page.$$eval('a,button,input,select,textarea,[role=button]', els =>
  els.filter(e => { const b = e.getBoundingClientRect();
    return b.width > 0 && (b.width < 24 || b.height < 24); }).map(e => e.outerHTML.slice(0, 80)));
expect(small).toEqual([]);
// visual.spec.ts
await expect(page).toHaveScreenshot({ fullPage: true, animations: 'disabled',
  mask: [page.locator('[data-volatile]')], maxDiffPixelRatio: 0.002 });
```
(Inline links inside paragraphs are exempt from the 24 px rule per WCAG 2.5.8; filter `p a`.)

**S-SUITE-4. Static gates before the browser.** `stylelint` (no raw colors/sizes), `check-contrast.ts` over tokens, `vale` over UI strings, `eslint-plugin-jsx-a11y` when React is used, `tsc --noEmit`.

**S-SUITE-5. Built-site gates.** Lighthouse CI on the 5–10 key URLs: `categories:accessibility` = 1, performance budget (LCP < 2.5 s, CLS < 0.1 on mobile emulation); for Hugo sites, `pa11y-ci --sitemap` over the full built sitemap.

**S-SUITE-6. LLM screenshot review on PRs.** A CI job collects the changed-route screenshots (all viewports/themes) and asks a multimodal model to review against the rubric (Nielsen heuristics, S-GUI rules, brand tokens), returning findings with coordinates; it posts as a non-blocking PR comment. Findings confirmed by a human become deterministic tests.

**S-SUITE-7. Run location.** All browser runs in GitHub Actions or a pod on the workshop cluster, never on the Mac; Playwright `--workers=1` on shared runners; baselines generated only in the CI container.

---

## Gaps and disagreements

1. **`-v`: verbose or version?** GNU and many tools use `-v` for verbose; others (node, many Go CLIs) for version; clig.dev says avoid it. Recommendation: `--version` and `-V` for version, `-v`/`--verbose` only if unambiguous, prefer `--log-level` or `--debug`.

2. **Exit codes: sysexits vs 1/2 vs rich codes.** sysexits.h defines 64–78; most modern CLIs (kubectl, cobra defaults) use 1 for everything; gh documents a few specific codes. Recommendation: 0/1/2/130 everywhere, plus up to a handful of documented domain codes (e.g. 3 "not found" for scripted checks) when scripts need to branch.

3. **Usage dump on error.** Cobra prints full usage on any error by default; clig.dev prefers a concise message plus pointer to `--help`. Recommendation: `SilenceUsage: true`, print usage only for argument-count errors, and even then only the "Usage:" line and an example.

4. **Confirmation vs undo.** Shneiderman/Norman favor reversibility; clig.dev and kubectl favor confirmation and dry-run because CLI actions rarely can be undone. Recommendation: GUI prefers undo where the backend supports it; CLI and cluster operations use dry-run + severity-scaled confirmation.

5. **HTML5 validation.** GOV.UK disables native browser validation (`novalidate`) for consistent accessible messages; many teams keep `required` for free behavior. Recommendation: follow GOV.UK on forms with custom error messaging; keep native `type="email"` etc. for input modes.

6. **Contrast metric.** WCAG 2.x ratio is the legal baseline but misjudges dark-mode and thin fonts; APCA is better perceptually but not standardized and WCAG 3 contrast is unsettled. Recommendation: gate on WCAG 2.2 ratios; optionally report APCA as information.

7. **How much automation catches.** Deque reports ~57% of issues found automatically (vendor data, counted by issue frequency); older community estimates say 20–40% of success criteria. Both are true under different counting. Recommendation: automated checks are necessary but never sufficient; keyboard walkthrough and screen-reader-view persona runs cover part of the rest; periodic manual audit for releases with legal exposure.

8. **LLMs as evaluators: good inspectors, poor simulators.** Synthetic heuristic evaluation found more issues than five experts (73–77% vs 57–63%), while synthetic cognitive walkthroughs found only 3 of 10 human failure points and over-reported task success. Reconciliation: LLMs are strong at static inspection of a screen against explicit rules (layout, contrast, wording) and weak at reproducing human confusion, hesitation and abandonment. Recommendation: use LLMs as heuristic inspectors with rubrics; use persona walkthroughs mainly to find blockers and dead ends, with explicit skill-limiting instructions; calibrate against real users (S-PER-9).

9. **Personas with demographics.** Persona tradition (Cooper) attaches names, ages, genders; research on LLM simulation shows demographic prompting flattens and stereotypes groups. Recommendation: keep gender and age for coverage and empathy, but drive behavior by explicit skills, constraints and goals; simulate disability mechanically, not by role-play.

10. **Personas vs JTBD.** JTBD proponents argue personas are fiction and jobs are what matter. Recommendation: combine — job story defines the task, persona defines the constraints under which it is attempted.

11. **Baselines in git vs SaaS.** Playwright keeps PNGs in git (repo growth, OS-specific rendering); services (Argos, Chromatic, Percy) store baselines and offer review UIs. Lost Pixel's shutdown in April 2026 shows vendor risk. Recommendation: start with Playwright baselines in git, generated only in the Playwright Docker image; move to self-hostable Argos only if review volume demands it.

12. **Pixel diff vs AI diff.** AI-assisted visual diffing (Percy, Applitools) reduces noise but hides the decision rule; pixel diff is deterministic but noisy. Recommendation: deterministic diff with masks and tight thresholds as the gate; LLM review as an advisory comment.

13. **Sample size for real tests.** Nielsen's "5 users" vs Faulkner's variance finding. Recommendation: 5 per user group per round, repeated each release; more when the decision is expensive.

14. **Synthetic satisfaction scores.** Some tools report SUS computed from agent answers. NN/g's findings on sycophancy make this meaningless. Recommendation: forbidden in our reports.

15. **Gaps with no good source.** There is no maintained lint tool for CLI UX conventions (our testscript harness fills it); no Vale style for Russian UI copy; no published validation numbers for persona agents on developer/infra tools (all studies are consumer web: shopping, courses); TUI accessibility for screen readers has little research beyond CHI 2021 and Charm's accessible mode. Our framework should publish its own precision/recall numbers from S-PER-9 once collected.

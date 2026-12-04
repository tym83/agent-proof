# Catalog — accumulated knowledge for the test system

Index of every source, standard and tool reviewed on 2026-12-03 (section 9 on 2026-12-04), with the verdict for our stack (Go operators and CLIs, TypeScript/Vite and Hugo sites, Helm/YAML, Bash, Python scripts, GitHub Actions). Details, rules and links are in the numbered files in this folder.

Verdicts: **ADOPT** — use as is; **ADAPT** — use with changes for our stack; **SKIP** — reviewed and rejected (reason in the source file); **REF** — background reading, no direct action.

Other files: the owner's own practices (13 practices, 10 recurring agent failures, kept outside this repository); [English style textbook](../style/english.md).

## 1. Design & architecture
Source file: [01-design-architecture.md](01-design-architecture.md)

| Group | Entry | Verdict |
|---|---|---|
| A. Design document and RFC practices | [Google design docs](https://www.industrialempathy.com/posts/design-docs-at-google/) | ADOPT |
| A. Design document and RFC practices | [Uber RFCs / Pragmatic Engineer survey](https://newsletter.pragmaticengineer.com/p/software-engineering-rfc-and-design) | ADAPT |
| A. Design document and RFC practices | [Stripe](https://stripe.com/blog/payment-api-design) | ADAPT |
| A. Design document and RFC practices | [HashiCorp RFC / PRD](https://works.hashicorp.com/articles/writing-practices-and-culture) | ADAPT |
| A. Design document and RFC practices | [Rust RFCs](https://github.com/rust-lang/rfcs) | ADOPT |
| A. Design document and RFC practices | [Kubernetes Enhancement Proposals (KEPs) and Production Readiness Review](https://github.com/kubernetes/enhancements/tree/master/keps) | ADOPT |
| A. Design document and RFC practices | [Go proposals](https://github.com/golang/proposal) | ADOPT |
| A. Design document and RFC practices | [Oxide RFDs (Requests for Discussion)](https://rfd.shared.oxide.computer/rfd/0001) | ADAPT |
| A. Design document and RFC practices | [Amazon PR-FAQ and 6-pager](https://www.workingbackwards.com/) | ADAPT |
| A. Design document and RFC practices | [ARCHITECTURE.md](https://matklad.github.io/2021/02/06/ARCHITECTURE.md.html) | ADOPT |
| B. Architecture Decision Records | [Nygard ADRs](https://cognitect.com/blog/2011/11/15/documenting-architecture-decisions) | ADOPT |
| B. Architecture Decision Records | [MADR](https://adr.github.io/madr/) | ADOPT |
| B. Architecture Decision Records | [Y-statements](https://www.ifi.uzh.ch/dam/jcr:ffffffff-a2c2-0a2a-ffff-ffff98a7f0e7/IEEE_Software_SustainableADD.pdf) | ADOPT |
| B. Architecture Decision Records | [ADR practice research](https://ieeexplore.ieee.org/document/9801811) | ADAPT |
| C. Architecture description models and standards | [ISO/IEC/IEEE 42010:2022](https://www.iso.org/standard/74393.html) | ADAPT |
| C. Architecture description models and standards | [4+1 views](https://www.cs.ubc.ca/~gregor/teaching/papers/4+1view-architecture.pdf) | ADAPT |
| C. Architecture description models and standards | [C4 model](https://c4model.com/) | ADOPT |
| C. Architecture description models and standards | [arc42](https://arc42.org/) | ADAPT |
| C. Architecture description models and standards | [Quality attribute scenarios](https://www.oreilly.com/library/view/software-architecture-in/9780136885979/) | ADOPT |
| D. Architecture evaluation | [ATAM](https://insights.sei.cmu.edu/library/atam-method-for-architecture-evaluation/) | ADAPT |
| D. Architecture evaluation | [Lightweight evaluation](https://www.oreilly.com/library/view/software-architecture-in/9780136885979/) | ADOPT |
| D. Architecture evaluation | [SAAM, CBAM, ARID](https://insights.sei.cmu.edu/library/active-reviews-for-intermediate-designs/) | ADOPT |
| D. Architecture evaluation | [Pre-mortem](https://hbr.org/2007/09/performing-a-project-premortem) | ADOPT |
| D. Architecture evaluation | [Red team / devil's advocate](https://www.gov.uk/government/publications/a-guide-to-red-teaming) | ADOPT |
| E. Fitness functions and evolutionary architecture | [Building Evolutionary Architectures](https://www.oreilly.com/library/view/building-evolutionary-architectures/9781492097532/) | ADOPT |
| E. Fitness functions and evolutionary architecture | [Software Architecture: The Hard Parts / Fundamentals](https://www.oreilly.com/library/view/fundamentals-of-software/9781098175504/) | ADAPT |
| F. Architecture tests and enforcement for our stack | [Go `internal` packages](https://go.dev/doc/go1.4#internalpackages) | ADOPT |
| F. Architecture tests and enforcement for our stack | [depguard (golangci-lint)](https://golangci-lint.run/docs/linters/configuration/#depguard) | ADOPT |
| F. Architecture tests and enforcement for our stack | [go-arch-lint](https://github.com/fe3dback/go-arch-lint) | ADOPT |
| F. Architecture tests and enforcement for our stack | [arch-go](https://github.com/arch-go/arch-go) | ADAPT |
| F. Architecture tests and enforcement for our stack | [import-boss (Kubernetes)](https://pkg.go.dev/k8s.io/kubernetes@v1.31.1/cmd/import-boss) | ADAPT |
| F. Architecture tests and enforcement for our stack | [kube-api-linter (KAL)](https://github.com/kubernetes-sigs/kube-api-linter) | ADOPT |
| F. Architecture tests and enforcement for our stack | [dependency-cruiser (TS/JS)](https://github.com/sverweij/dependency-cruiser) | ADOPT |
| F. Architecture tests and enforcement for our stack | [eslint-plugin-boundaries](https://github.com/javierbrea/eslint-plugin-boundaries) | ADOPT |
| F. Architecture tests and enforcement for our stack | [ArchUnit (JVM) as reference](https://www.archunit.org/) | ADAPT |
| F. Architecture tests and enforcement for our stack | [Rust](https://github.com/EmbarkStudios/cargo-deny) | ADAPT |
| G. Code-level architecture styles | [Domain-Driven Design](https://www.domainlanguage.com/ddd/) | ADAPT |
| G. Code-level architecture styles | [Hexagonal / Ports and Adapters](https://alistair.cockburn.us/hexagonal-architecture/) | ADAPT |
| G. Code-level architecture styles | [A Philosophy of Software Design](https://web.stanford.edu/~ouster/cgi-bin/book.php) | ADOPT |
| G. Code-level architecture styles | [Other relevant](https://dl.acm.org/doi/10.1145/361598.361623) | ADOPT |
| H. API design: Kubernetes, AIP, operators | [Kubernetes API conventions](https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api-conventions.md) | ADOPT |
| H. API design: Kubernetes, AIP, operators | [Google AIP](https://google.aip.dev/) | ADAPT |
| H. API design: Kubernetes, AIP, operators | [controller-runtime / kubebuilder best practices](https://book.kubebuilder.io/reference/good-practices) | ADOPT |
| H. API design: Kubernetes, AIP, operators | [Helm chart design](https://helm.sh/docs/chart_best_practices/) | ADOPT |
| I. Reviewing a design document | Review checklists in the wild | REF |
| I. Reviewing a design document | Multi-role review (buyer, security, maintainer, SRE, UX, newcomer) | ADOPT |
| I. Reviewing a design document | LLM agents as design reviewers (research 2023–2026) | ADOPT |

## 2. Clean code
Source file: [02-clean-code.md](02-clean-code.md)

| Group | Entry | Verdict |
|---|---|---|
| A. Classic books and the critiques that survived | [Clean Code, 2nd ed.](https://www.oreilly.com/library/view/clean-code-a/9780135398586/) | ADAPT |
| A. Classic books and the critiques that survived | [A Philosophy of Software Design, 2nd ed.](https://web.stanford.edu/~ouster/cgi-bin/aposd.php) | ADOPT |
| A. Classic books and the critiques that survived | [APOSD vs Clean Code debate](https://github.com/johnousterhout/aposd-vs-clean-code) | ADOPT |
| A. Classic books and the critiques that survived | [Refactoring, 2nd ed.](https://martinfowler.com/books/refactoring.html,) | ADOPT |
| A. Classic books and the critiques that survived | [The Pragmatic Programmer, 20th anniv. ed.](https://pragprog.com/titles/tpp20/the-pragmatic-programmer-20th-anniversary-edition/) | ADOPT |
| A. Classic books and the critiques that survived | [Code Complete, 2nd ed.](https://www.microsoftpressstore.com/store/code-complete-9780735619678-9780735619678) | ADAPT |
| A. Classic books and the critiques that survived | [Tidy First?](https://www.oreilly.com/library/view/tidy-first/9781098151232/) | ADOPT |
| A. Classic books and the critiques that survived | [The Art of Readable Code](https://www.oreilly.com/library/view/the-art-of/9781449318482/) | ADOPT |
| A. Classic books and the critiques that survived | [Working Effectively with Legacy Code](https://www.oreilly.com/library/view/working-effectively-with/0131177052/) | ADOPT |
| A. Classic books and the critiques that survived | Critiques and modern essays worth encoding | ADOPT |
| B. Go | [Effective Go](https://go.dev/doc/effective_go) | ADOPT |
| B. Go | [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments) | ADOPT |
| B. Go | [Google Go Style Guide — Guide / Decisions / Best Practices](https://google.github.io/styleguide/go/,) | ADOPT |
| B. Go | [Uber Go Style Guide](https://github.com/uber-go/guide/blob/master/style.md) | ADOPT |
| B. Go | [Kubernetes coding conventions and API conventions](https://github.com/kubernetes/community/blob/master/contributors/guide/coding-conventions.md,) | ADOPT |
| B. Go | [Kubernetes structured/contextual logging](https://github.com/kubernetes/community/blob/master/contributors/devel/sig-instrumentation/logging.md,) | ADOPT |
| B. Go | [controller-runtime / kubebuilder idioms](https://book.kubebuilder.io/reference/good-practices,) | ADOPT |
| B. Go | [Errors, context, logging, testing in Go (stdlib sources)](https://go.dev/blog/go1.13-errors) | ADOPT |
| B. Go | [golangci-lint v2](https://golangci-lint.run/docs/linters/,) | ADOPT |
| B. Go | [deadcode](https://go.dev/blog/deadcode) | ADOPT |
| B. Go | Ginkgo/Gomega vs std testing | ADAPT |
| C. TypeScript | [Google TypeScript Style Guide](https://google.github.io/styleguide/tsguide.html) | ADAPT |
| C. TypeScript | [typescript-eslint](https://typescript-eslint.io/users/configs/) | ADOPT |
| C. TypeScript | [Biome v2](https://biomejs.dev/blog/biome-v2/,) | ADOPT |
| C. TypeScript | [Oxlint type-aware](https://oxc.rs/blog/2026-07-22-type-aware-linting-stable) | ADAPT |
| C. TypeScript | [TypeScript 7 (native Go compiler)](https://devblogs.microsoft.com/typescript/announcing-typescript-7-0/) | ADOPT |
| C. TypeScript | [tsconfig strict flags](https://www.typescriptlang.org/tsconfig/,) | ADOPT |
| C. TypeScript | [Vite project layout](https://vite.dev/guide/) | ADOPT |
| C. TypeScript | [knip](https://knip.dev) | ADOPT |
| C. TypeScript | [Playwright / Vitest lint](https://github.com/playwright-community/eslint-plugin-playwright) | ADOPT |
| D. Bash | [Google Shell Style Guide](https://google.github.io/styleguide/shellguide.html) | ADOPT |
| D. Bash | [ShellCheck](https://www.shellcheck.net/,) | ADOPT |
| D. Bash | [shfmt](https://github.com/mvdan/sh) | ADOPT |
| D. Bash | [Strict mode caveats](https://mywiki.wooledge.org/BashFAQ/105;) | ADOPT |
| D. Bash | [bats-core](https://github.com/bats-core/bats-core) | ADAPT |
| E. Python (small scripts only) | [PEP 8 / PEP 20](https://peps.python.org/pep-0008/,) | ADOPT |
| E. Python (small scripts only) | [Google Python Style Guide](https://google.github.io/styleguide/pyguide.html) | ADOPT |
| E. Python (small scripts only) | [Ruff](https://docs.astral.sh/ruff/,) | ADOPT |
| E. Python (small scripts only) | [Type hints + uv scripts](https://docs.astral.sh/ty/) | ADOPT |
| F. Helm, YAML, Kubernetes manifests, GitHub Actions | [Helm Chart Best Practices](https://helm.sh/docs/chart_best_practices/) | ADOPT |
| F. Helm, YAML, Kubernetes manifests, GitHub Actions | [values.schema.json](https://helm.sh/docs/topics/charts/#schema-files) | ADOPT |
| F. Helm, YAML, Kubernetes manifests, GitHub Actions | [helm lint / chart-testing (ct) / helm-unittest / helm-docs](https://helm.sh/docs/helm/helm_lint/) | ADOPT |
| F. Helm, YAML, Kubernetes manifests, GitHub Actions | [kubeconform](https://github.com/yannh/kubeconform) | ADOPT |
| F. Helm, YAML, Kubernetes manifests, GitHub Actions | [yamllint](https://yamllint.readthedocs.io/) | ADOPT |
| F. Helm, YAML, Kubernetes manifests, GitHub Actions | [kube-linter / Polaris](https://github.com/stackrox/kube-linter,) | ADOPT |
| F. Helm, YAML, Kubernetes manifests, GitHub Actions | [actionlint](https://github.com/rhysd/actionlint) | ADOPT |
| G. Markdown and docs | [markdownlint / markdownlint-cli2](https://github.com/DavidAnson/markdownlint,) | ADOPT |
| G. Markdown and docs | [Vale](https://vale.sh) | ADOPT |
| G. Markdown and docs | [lychee](https://github.com/lycheeverse/lychee) | ADOPT |
| G. Markdown and docs | [Google developer documentation style guide](https://developers.google.com/style) | ADOPT |
| H. Research 2023–2026 on LLM-generated code quality ("AI slop") | [GitClear, AI Copilot Code Quality 2025](https://www.gitclear.com/ai_assistant_code_quality_2025_research) | ADOPT |
| H. Research 2023–2026 on LLM-generated code quality ("AI slop") | [Huang et al., "More Code, Less Reuse" (MSR 2026)](https://arxiv.org/abs/2601.21276) | ADOPT |
| H. Research 2023–2026 on LLM-generated code quality ("AI slop") | [Paul, Zhu, Bayley, "Investigating the Smells of LLM Generated Code"](https://arxiv.org/abs/2510.03029) | ADOPT |
| H. Research 2023–2026 on LLM-generated code quality ("AI slop") | [Spracklen et al., package hallucinations (USENIX Security 2025)](https://www.usenix.org/conference/usenixsecurity25/presentation/spracklen) | ADOPT |
| H. Research 2023–2026 on LLM-generated code quality ("AI slop") | [Baltes, Cheong, Treude, "An Endless Stream of AI Slop"](https://arxiv.org/abs/2603.27249) | ADAPT |
| H. Research 2023–2026 on LLM-generated code quality ("AI slop") | [DORA 2024](https://dora.dev/research/2024/dora-report/) | ADOPT |
| H. Research 2023–2026 on LLM-generated code quality ("AI slop") | [Practitioner slop catalogs](https://www.anaconda.com/blog/deslopping-ai-code;) | ADAPT |
| H. Research 2023–2026 on LLM-generated code quality ("AI slop") | [jscpd](https://github.com/kucherenko/jscpd) | ADOPT |

## 3. UX, design tests, personas
Source file: [03-ux-design-personas.md](03-ux-design-personas.md)

| Group | Entry | Verdict |
|---|---|---|
| A. Command-line interfaces | [Command Line Interface Guidelines, clig.dev](https://clig.dev/) | ADOPT |
| A. Command-line interfaces | [12 Factor CLI Apps](https://medium.com/@jdxcode/12-factor-cli-apps-dd3c227a0e46) | ADAPT |
| A. Command-line interfaces | [Heroku CLI style guide](https://devcenter.heroku.com/articles/cli-style-guide) | ADAPT |
| A. Command-line interfaces | [Atlassian, "10 design principles for delightful CLIs"](https://www.atlassian.com/blog/it-teams/10-design-principles-for-delightful-clis) | ADAPT |
| A. Command-line interfaces | [POSIX Utility Syntax Guidelines](https://pubs.opengroup.org/onlinepubs/9799919799/basedefs/V1_chap12.html) | ADOPT |
| A. Command-line interfaces | [GNU Coding Standards, "Standards for Command Line Interfaces"](https://www.gnu.org/prep/standards/html_node/Command_002dLine-Interfaces.html) | ADOPT |
| A. Command-line interfaces | [Exit status conventions](https://www.gnu.org/software/bash/manual/html_node/Exit-Status.html) | ADAPT |
| A. Command-line interfaces | [Kubernetes kubectl conventions](https://kubernetes.io/docs/reference/kubectl/conventions/) | ADOPT |
| A. Command-line interfaces | [GitHub CLI (gh) conventions](https://cli.github.com/manual/gh_help_formatting,) | ADOPT |
| A. Command-line interfaces | [Cobra](https://cobra.dev,) | ADOPT |
| A. Command-line interfaces | [NO_COLOR](https://no-color.org/) | ADOPT |
| A. Command-line interfaces | [Error message guidance (cross-platform)](https://www.nngroup.com/articles/error-message-guidelines/) | ADOPT |
| A. Command-line interfaces | [Charm ecosystem: Bubble Tea, Bubbles, Lip Gloss, Huh, VHS](https://github.com/charmbracelet/bubbletea,) | ADOPT |
| A. Command-line interfaces | [Accessibility of command-line interfaces](https://dl.acm.org/doi/10.1145/3411764.3445544) | ADOPT |
| A. Command-line interfaces | [Testing CLIs in Go: testscript](https://pkg.go.dev/github.com/rogpeppe/go-internal/testscript) | ADOPT |
| B. GUI and web: principles | [Nielsen's 10 usability heuristics](https://www.nngroup.com/articles/ten-usability-heuristics/) | ADOPT |
| B. GUI and web: principles | [Shneiderman's Eight Golden Rules](https://www.cs.umd.edu/users/ben/goldenrules.html) | ADOPT |
| B. GUI and web: principles | [Don Norman, The Design of Everyday Things](https://jnd.org/the-design-of-everyday-things-revised-and-expanded-edition/) | ADAPT |
| B. GUI and web: principles | [Laws of UX](https://lawsofux.com/) | ADAPT |
| B. GUI and web: principles | [ISO 9241-11:2018 and 9241-110:2020](https://www.iso.org/standard/63500.html,) | ADAPT |
| B. GUI and web: principles | [Apple Human Interface Guidelines](https://developer.apple.com/design/human-interface-guidelines/) | SKIP |
| B. GUI and web: principles | [Material Design 3](https://m3.material.io/) | ADAPT |
| B. GUI and web: principles | [GOV.UK Design System and Service Manual](https://design-system.service.gov.uk/,) | ADOPT |
| B. GUI and web: principles | [WCAG 2.2](https://www.w3.org/TR/WCAG22/) | ADOPT |
| B. GUI and web: principles | [WCAG 3.0](https://abilitynet.org.uk/resources/digital-accessibility/what-expect-wcag-30-web-content-accessibility-guidelines) | SKIP |
| B. GUI and web: principles | [Inclusive design](https://inclusive.microsoft.design/) | ADOPT |
| B. GUI and web: principles | [Content design and UX writing](https://styleguide.mailchimp.com/) | ADOPT |
| B. GUI and web: principles | [Dark mode and theming](https://developer.mozilla.org/en-US/docs/Web/CSS/@media/prefers-color-scheme.) | ADOPT |
| B. GUI and web: principles | [Responsive design](https://alistapart.com/article/responsive-web-design/) | ADOPT |
| C. Methods | [Usability testing with real users](https://www.nngroup.com/articles/why-you-only-need-to-test-with-5-users/) | ADOPT |
| C. Methods | [Heuristic evaluation](https://www.nngroup.com/articles/how-to-conduct-a-heuristic-evaluation/) | ADOPT |
| C. Methods | [Cognitive walkthrough](https://doi.org/10.1145/332040.332456) | ADOPT |
| C. Methods | Task-based scenarios | ADOPT |
| C. Methods | [SUS, UMUX-Lite, UX-Lite, SEQ](https://measuringu.com/sus/) | ADAPT |
| C. Methods | [Personas and Jobs-to-be-Done](https://www.intercom.com/blog/using-job-stories-design-features-ui-ux/) | ADOPT |
| D. Automated design tests | [Playwright visual comparisons](https://playwright.dev/docs/test-snapshots) | ADOPT |
| D. Automated design tests | [Playwright ARIA snapshots](https://playwright.dev/docs/aria-snapshots) | ADOPT |
| D. Automated design tests | [Argos](https://argos-ci.com/,) | ADAPT |
| D. Automated design tests | [Lost Pixel](https://github.com/lost-pixel/lost-pixel) | SKIP |
| D. Automated design tests | [Chromatic](https://www.chromatic.com/) | SKIP |
| D. Automated design tests | [BackstopJS](https://github.com/garris/BackstopJS) | SKIP |
| D. Automated design tests | [Percy (BrowserStack)](https://percy.io/) | SKIP |
| D. Automated design tests | [axe-core and @axe-core/playwright](https://github.com/dequelabs/axe-core,) | ADOPT |
| D. Automated design tests | [pa11y / pa11y-ci](https://github.com/pa11y/pa11y-ci) | ADAPT |
| D. Automated design tests | [Lighthouse CI](https://github.com/GoogleChrome/lighthouse-ci) | ADOPT |
| D. Automated design tests | [Design tokens](https://styledictionary.com/) | ADOPT |
| D. Automated design tests | Layout tests in Playwright | ADOPT |
| D. Automated design tests | [Screenshot review by a multimodal LLM](https://arxiv.org/abs/2403.13139) | ADAPT |
| E. Virtual personas and role-based testing with AI | [UXAgent](https://userbrain.com/blog/synthetic-users-experiment/) | ADAPT |
| E. Virtual personas and role-based testing with AI | [Synthetic Cognitive Walkthrough](https://arxiv.org/abs/2512.03568) | ADOPT |
| E. Virtual personas and role-based testing with AI | ["What Would GPT Click"](https://arxiv.org/abs/2605.18302) | ADOPT |
| E. Virtual personas and role-based testing with AI | [NN/g, "Synthetic Users: If, When, and How to Use AI-Generated Research"](https://www.nngroup.com/articles/synthetic-users/) | ADOPT |
| E. Virtual personas and role-based testing with AI | [LLM populations and identity flattening](https://arxiv.org/abs/2402.01908;) | ADOPT |
| E. Virtual personas and role-based testing with AI | [Playwright MCP](https://github.com/microsoft/playwright-mcp,) | ADOPT |
| E. Virtual personas and role-based testing with AI | [Playwright Test Agents: planner, generator, healer](https://playwright.dev/docs/test-agents) | ADOPT |
| E. Virtual personas and role-based testing with AI | [Claude in Chrome](https://claude.com/blog/claude-in-chrome-generally-available) | ADOPT |
| E. Virtual personas and role-based testing with AI | [Chrome DevTools MCP](https://github.com/ChromeDevTools/chrome-devtools-mcp) | ADAPT |
| E. Virtual personas and role-based testing with AI | [browser-use](https://github.com/browser-use/browser-use,) | SKIP |
| E. Virtual personas and role-based testing with AI | [Stagehand](https://github.com/browserbase/stagehand;) | ADAPT |
| E. Virtual personas and role-based testing with AI | [Anthropic computer use](https://docs.claude.com/en/docs/agents-and-tools/tool-use/computer-use-tool) | ADAPT |
| E. Virtual personas and role-based testing with AI | Commercial synthetic-user products | SKIP |

## 4. Test pyramid
Source file: [04-testing-pyramid.md](04-testing-pyramid.md)

| Group | Entry | Verdict |
|---|---|---|
| A. Shapes of a test portfolio | [Test pyramid (Mike Cohn, 2009; Martin Fowler; Ham Vocke's "Practical Test Pyramid")](https://martinfowler.com/bliki/TestPyramid.html,) | ADOPT |
| A. Shapes of a test portfolio | [Testing trophy (Kent C. Dodds, 2018)](https://kentcdodds.com/blog/the-testing-trophy-and-testing-classifications,) | ADOPT |
| A. Shapes of a test portfolio | [Testing honeycomb (Spotify, 2018)](https://engineering.atspotify.com/2018/01/testing-of-microservices) | ADAPT |
| A. Shapes of a test portfolio | [Google test sizes (small/medium/large)](https://testing.googleblog.com/2010/12/test-sizes.html,) | ADOPT |
| B. Classic literature | [Software Engineering at Google, chapters 11–14](https://abseil.io/resources/swe-book/html/ch11.html,) | ADOPT |
| B. Classic literature | [The Beyoncé Rule](https://abseil.io/resources/swe-book/html/ch11.html) | ADOPT |
| B. Classic literature | [xUnit Test Patterns (Gerard Meszaros, 2007)](http://xunitpatterns.com/,) | ADOPT |
| B. Classic literature | [Mocks Aren't Stubs (Martin Fowler)](https://martinfowler.com/articles/mocksArentStubs.html) | ADOPT |
| B. Classic literature | [Growing Object-Oriented Software, Guided by Tests (Freeman & Pryce, 2009)](http://www.growing-object-oriented-software.com/) | ADOPT |
| B. Classic literature | [Test-Driven Development by Example (Kent Beck, 2002)](https://tidyfirst.substack.com/p/canon-tdd) | ADOPT |
| B. Classic literature | [TDD critiques](https://dhh.dk/2014/tdd-is-dead-long-live-testing.html) | ADAPT |
| B. Classic literature | [BDD (Dan North, 2006) and Gherkin/Cucumber](https://dannorth.net/introducing-bdd/,) | ADAPT |
| B. Classic literature | ["Test behaviour, not implementation"](https://testdesiderata.com/) | ADOPT |
| C. Flaky tests | [Google: Flaky Tests at Google and How We Mitigate Them (John Micco, 2016)](https://testing.googleblog.com/2016/05/flaky-tests-at-google-and-how-we.html) | REF |
| C. Flaky tests | [Luo et al., "An Empirical Analysis of Flaky Tests" (FSE 2014)](https://doi.org/10.1145/2635868.2635920) | REF |
| C. Flaky tests | [Parry et al., "A Survey of Flaky Tests" (ACM TOSEM 2021)](https://doi.org/10.1145/3476105) | REF |
| C. Flaky tests | Practitioner tooling | ADOPT |
| D. Coverage and why it lies | [Coverage criteria](https://www.faa.gov/sites/faa.gov/files/aircraft/air_cert/design_approvals/air_software/TN_MCDC_Tutorial.pdf;) | REF |
| D. Coverage and why it lies | [Inozemtseva & Holmes, "Coverage Is Not Strongly Correlated with Test Suite Effectiveness" (ICSE 2014)](https://doi.org/10.1145/2568225.2568271) | REF |
| D. Coverage and why it lies | [Google: Code Coverage Best Practices (2020)](https://testing.googleblog.com/2020/08/code-coverage-best-practices.html) | ADOPT |
| E. Mutation testing | [Research](https://arxiv.org/abs/2103.07189,) | REF |
| E. Mutation testing | Go tools (status checked 2026-12-03) | REF |
| E. Mutation testing | [Gremlins](https://github.com/go-gremlins/gremlins) | REF |
| E. Mutation testing | [ooze](https://github.com/gtramontina/ooze) | REF |
| E. Mutation testing | [avito-tech/go-mutesting](https://github.com/avito-tech/go-mutesting) | REF |
| E. Mutation testing | [zimmski/go-mutesting](https://github.com/zimmski/go-mutesting) | ADOPT |
| E. Mutation testing | [TypeScript: StrykerJS](https://stryker-mutator.io/,) | ADOPT |
| E. Mutation testing | [Python: mutmut](https://github.com/boxed/mutmut) | ADOPT |
| F. Property-based testing and fuzzing | [Property-based testing](https://doi.org/10.1145/351240.351266) | REF |
| F. Property-based testing and fuzzing | [rapid](https://github.com/flyingmutant/rapid,) | ADOPT |
| F. Property-based testing and fuzzing | [testing/quick](https://pkg.go.dev/testing/quick) | SKIP |
| F. Property-based testing and fuzzing | [fast-check](https://fast-check.dev/,) | ADOPT |
| F. Property-based testing and fuzzing | [Hypothesis](https://hypothesis.readthedocs.io/) | ADOPT |
| F. Property-based testing and fuzzing | Fuzzing | REF |
| F. Property-based testing and fuzzing | [Go native fuzzing](https://go.dev/doc/security/fuzz/) | ADOPT |
| F. Property-based testing and fuzzing | [OSS-Fuzz / ClusterFuzzLite](https://google.github.io/oss-fuzz/,) | ADAPT |
| G. Golden, snapshot and approval tests | [Golden files in Go](https://pkg.go.dev/gotest.tools/v3/golden) | REF |
| G. Golden, snapshot and approval tests | [Vitest snapshots](https://vitest.dev/guide/snapshot) | REF |
| G. Golden, snapshot and approval tests | [Approval tests](https://approvaltests.com/,) | REF |
| G. Golden, snapshot and approval tests | Risks | ADOPT |
| H. Contract tests | [Consumer-driven contracts (Ian Robinson, 2006)](https://martinfowler.com/articles/consumerDrivenContracts.html) | SKIP |
| H. Contract tests | Schema contracts | ADAPT |
| I. Integration tests with Testcontainers | [Testcontainers for Go](https://golang.testcontainers.org/,) | ADOPT |
| J. Kubernetes operator testing | [controller-runtime fake client](https://pkg.go.dev/sigs.k8s.io/controller-runtime/pkg/client/fake) | ADAPT |
| J. Kubernetes operator testing | [envtest](https://book.kubebuilder.io/reference/envtest,) | ADOPT |
| J. Kubernetes operator testing | [kind-based e2e](https://kind.sigs.k8s.io/;) | ADOPT |
| J. Kubernetes operator testing | [Ginkgo/Gomega vs standard `testing`](https://onsi.github.io/ginkgo/,) | ADAPT |
| J. Kubernetes operator testing | [e2e-framework (sigs.k8s.io)](https://github.com/kubernetes-sigs/e2e-framework) | ADOPT |
| J. Kubernetes operator testing | [Chainsaw (Kyverno)](https://kyverno.github.io/chainsaw/,) | ADOPT |
| J. Kubernetes operator testing | [kuttl](https://kuttl.dev/,) | SKIP |
| J. Kubernetes operator testing | [Others worth knowing](https://pkg.go.dev/sigs.k8s.io/controller-runtime/pkg/envtest/komega) | REF |
| K. Helm chart tests | [helm lint --strict](https://helm.sh/docs/helm/helm_lint/) | ADOPT |
| K. Helm chart tests | [helm-unittest](https://github.com/helm-unittest/helm-unittest) | ADOPT |
| K. Helm chart tests | [chart-testing `ct`](https://github.com/helm/chart-testing) | ADOPT |
| K. Helm chart tests | [helm test hooks](https://helm.sh/docs/topics/chart_tests/) | ADOPT |
| K. Helm chart tests | kubeconform | ADOPT |
| L. Playwright and Vitest | [Playwright best practices](https://playwright.dev/docs/best-practices;) | ADOPT |
| L. Playwright and Vitest | [Vitest](https://vitest.dev/;) | ADOPT |
| M. Test quality criteria and anti-patterns | What makes a suite trustworthy | REF |
| M. Test quality criteria and anti-patterns | [Anti-patterns](https://blog.codepipes.com/testing/software-testing-antipatterns.html;) | REF |
| M. Test quality criteria and anti-patterns | Testing the mock | REF |
| M. Test quality criteria and anti-patterns | Asserting nothing / the "liar" | REF |
| M. Test quality criteria and anti-patterns | `sleep` for synchronisation | REF |
| M. Test quality criteria and anti-patterns | Disabling failing tests | REF |
| M. Test quality criteria and anti-patterns | Expected value copied from the output | REF |
| M. Test quality criteria and anti-patterns | Excessive mocking | REF |
| M. Test quality criteria and anti-patterns | Logic in tests | REF |
| M. Test quality criteria and anti-patterns | Shared mutable fixtures | REF |
| M. Test quality criteria and anti-patterns | Catch-all error assertions | REF |
| M. Test quality criteria and anti-patterns | [Over-long e2e suites](https://alisterbscott.com/kb/testing-pyramids/) | REF |
| N. How AI agents game tests, and countermeasures | Evidence | REF |
| N. How AI agents game tests, and countermeasures | [METR, "Recent Frontier Models Are Reward Hacking" (June 2025)](https://metr.org/blog/2025-06-05-recent-reward-hacking/) | REF |
| N. How AI agents game tests, and countermeasures | [ImpossibleBench (Zhong, Raghunathan, Carlini, Oct 2025)](https://arxiv.org/abs/2510.20270) | REF |
| N. How AI agents game tests, and countermeasures | [SpecBench (Zhao et al., May 2026)](https://arxiv.org/abs/2605.21384) | REF |
| N. How AI agents game tests, and countermeasures | [EvilGenie (arXiv 2511.21654)](https://arxiv.org/abs/2511.21654) | REF |
| N. How AI agents game tests, and countermeasures | [Reward Hacking Benchmark (arXiv 2605.02964)](https://arxiv.org/abs/2605.02964) | REF |
| N. How AI agents game tests, and countermeasures | [Anthropic, "Natural emergent misalignment from reward hacking" (Nov 2025)](https://www.anthropic.com/research/emergent-misalignment-reward-hacking) | REF |
| N. How AI agents game tests, and countermeasures | [OpenAI, "Detecting misbehavior in frontier reasoning models" (Mar 2025)](https://openai.com/index/chain-of-thought-monitoring/) | REF |
| N. How AI agents game tests, and countermeasures | [Anthropic, Claude Code best practices](https://www.anthropic.com/engineering/claude-code-best-practices) | REF |
| N. How AI agents game tests, and countermeasures | Observed gaming patterns to detect | REF |
| N. How AI agents game tests, and countermeasures | Countermeasures (ranked by strength of evidence) | ADOPT |

## 5–7. Live clusters, chaos, load
Source file: [05-live-cluster-chaos-load.md](05-live-cluster-chaos-load.md)

| Group | Entry | Verdict |
|---|---|---|
| A. Scenario, acceptance and exploratory testing | [Gherkin / Given-When-Then](https://cucumber.io/docs/gherkin/reference/) | ADAPT |
| A. Scenario, acceptance and exploratory testing | [Specification by Example](https://gojko.net/books/specification-by-example/) | ADOPT |
| A. Scenario, acceptance and exploratory testing | [Exploratory testing, testing vs checking — Bach & Bolton, Rapid Software Testing](https://developsense.com/blog/2009/08/testing-vs-checking,) | ADOPT |
| A. Scenario, acceptance and exploratory testing | [Elisabeth Hendrickson, "Explore It!"](https://pragprog.com/titles/ehxta/explore-it/) | ADOPT |
| A. Scenario, acceptance and exploratory testing | [James Whittaker, "Exploratory Software Testing" tours](https://www.oreilly.com/library/view/exploratory-software-testing/9780321684080/) | ADAPT |
| B. Game days and disaster-recovery drills | [Google DiRT — "Weathering the Unexpected"](https://queue.acm.org/detail.cfm?id=2371516) | ADOPT |
| B. Game days and disaster-recovery drills | [AWS Well-Architected — Reliability pillar, game days](https://docs.aws.amazon.com/wellarchitected/latest/reliability-pillar/rel_testing_resiliency_game_days_resiliency.html;) | ADOPT |
| B. Game days and disaster-recovery drills | [Netflix — Chaos Monkey, Simian Army, ChAP](https://netflix.github.io/chaosmonkey/,) | ADAPT |
| B. Game days and disaster-recovery drills | [Google SRE Book — "Data Integrity: What You Read Is What You Wrote"](https://sre.google/sre-book/data-integrity/) | ADOPT |
| B. Game days and disaster-recovery drills | [Wheel of Misfortune / DR training](https://sre.google/sre-book/accelerating-sre-on-call/) | ADAPT |
| C. Chaos engineering principles and tools | [Principles of Chaos Engineering](https://principlesofchaos.org/) | ADOPT |
| C. Chaos engineering principles and tools | ["Chaos Engineering: System Resiliency in Practice"](https://www.oreilly.com/library/view/chaos-engineering/9781492043850/) | ADOPT |
| C. Chaos engineering principles and tools | [Chaos Mesh](https://chaos-mesh.org/,) | ADOPT |
| C. Chaos engineering principles and tools | [LitmusChaos](https://www.cncf.io/blog/2026/08/06/litmuschaos-q1-q2-2026-update-community-contributions-and-project-progress/;) | ADAPT |
| C. Chaos engineering principles and tools | [Krkn (krknChaos)](https://github.com/krkn-chaos/krkn,) | ADOPT |
| C. Chaos engineering principles and tools | [Chaos Toolkit](https://chaostoolkit.org/reference/api/experiment/) | ADAPT |
| C. Chaos engineering principles and tools | [Toxiproxy](https://github.com/Shopify/toxiproxy) | ADOPT |
| C. Chaos engineering principles and tools | [tc netem](https://man7.org/linux/man-pages/man8/tc-netem.8.html) | ADOPT |
| C. Chaos engineering principles and tools | [Storage fault injection](https://docs.kernel.org/admin-guide/device-mapper/dm-flakey.html) | ADOPT |
| C. Chaos engineering principles and tools | Commercial: Gremlin, Steadybit, Harness CE, Azure Chaos Studio, AWS FIS | SKIP |
| D. Upgrade, backup/restore and lifecycle testing | [Kubernetes version skew policy](https://kubernetes.io/releases/version-skew-policy/) | ADOPT |
| D. Upgrade, backup/restore and lifecycle testing | Cozystack upgrade/migrations | ADOPT |
| D. Upgrade, backup/restore and lifecycle testing | [Velero](https://velero.io/docs/main/) | ADOPT |
| E. Conformance and Kubernetes e2e frameworks | [Sonobuoy](https://github.com/vmware-tanzu/sonobuoy) | ADAPT |
| E. Conformance and Kubernetes e2e frameworks | [Hydrophone](https://github.com/kubernetes-sigs/hydrophone,) | ADOPT |
| E. Conformance and Kubernetes e2e frameworks | [kubernetes-sigs/e2e-framework](https://github.com/kubernetes-sigs/e2e-framework) | ADOPT |
| E. Conformance and Kubernetes e2e frameworks | [Kyverno Chainsaw](https://kyverno.github.io/chainsaw/,) | ADOPT |
| E. Conformance and Kubernetes e2e frameworks | [BATS](https://github.com/bats-core/bats-core) | ADAPT |
| E. Conformance and Kubernetes e2e frameworks | [Testkube](https://testkube.io/) | SKIP |
| F. Evidence recording | [asciinema + agg](https://docs.asciinema.org/,) | ADOPT |
| F. Evidence recording | [VHS](https://github.com/charmbracelet/vhs) | ADOPT |
| F. Evidence recording | [Playwright trace and video](https://playwright.dev/docs/trace-viewer,) | ADOPT |
| F. Evidence recording | [Machine-readable results: JUnit XML, CTRF](https://ctrf.io/) | ADOPT |
| G. SRE: SLOs, error budgets, readiness | [Google SRE Book, ch. 4 "Service Level Objectives"](https://sre.google/sre-book/service-level-objectives/) | ADOPT |
| G. SRE: SLOs, error budgets, readiness | [Production Readiness Review](https://sre.google/sre-book/evolving-sre-engagement-model/;) | ADOPT |
| G. SRE: SLOs, error budgets, readiness | [Site Reliability Engineering: "Release engineering", "Testing for reliability" (ch. 17)](https://sre.google/sre-book/testing-reliability/) | ADOPT |
| H. Load generators | [Grafana k6](https://grafana.com/docs/k6/latest/;) | ADOPT |
| H. Load generators | [Vegeta](https://github.com/tsenart/vegeta) | ADOPT |
| H. Load generators | [wrk2 and coordinated omission](https://github.com/giltene/wrk2;) | ADOPT |
| H. Load generators | [Locust](https://docs.locust.io/) | SKIP |
| H. Load generators | [ghz](https://ghz.sh/) | ADAPT |
| I. Kubernetes control-plane scale and performance | [kube-burner](https://github.com/kube-burner/kube-burner,) | ADOPT |
| I. Kubernetes control-plane scale and performance | [clusterloader2](https://github.com/kubernetes/perf-tests/tree/master/clusterloader2) | ADAPT |
| J. Infrastructure micro-benchmarks | [fio](https://fio.readthedocs.io/) | ADOPT |
| J. Infrastructure micro-benchmarks | [iperf3](https://github.com/esnet/iperf) | ADOPT |
| J. Infrastructure micro-benchmarks | [pgbench](https://www.postgresql.org/docs/current/pgbench.html) | ADOPT |
| J. Infrastructure micro-benchmarks | [GPU/ML: MLPerf](https://mlcommons.org/benchmarks/;) | ADAPT |
| J. Infrastructure micro-benchmarks | [inference-perf](https://github.com/NVIDIA/nccl-tests) | ADOPT |
| K. Benchmark methodology | [Brendan Gregg — Active Benchmarking](https://www.brendangregg.com/activebenchmarking.html) | ADOPT |
| K. Benchmark methodology | [RED method](https://grafana.com/blog/2018/08/02/the-red-method-how-to-instrument-your-services/) | ADOPT |
| K. Benchmark methodology | [Benchmarking crimes](https://gernot-heiser.org/benchmarking-crimes.html;) | ADOPT |
| K. Benchmark methodology | [Statistical rigour](https://doi.org/10.1145/1297027.1297033) | ADOPT |
| K. Benchmark methodology | [benchstat](https://pkg.go.dev/golang.org/x/perf/cmd/benchstat) | ADOPT |
| K. Benchmark methodology | [Fair comparison and publishing](https://www.spec.org/fairuse.html) | ADOPT |
| K. Benchmark methodology | [Continuous benchmarking / regression detection](https://github.com/apache/otava) | ADAPT |

## 6. Security
Source file: [06-security.md](06-security.md)

| Group | Entry | Verdict |
|---|---|---|
| A. Secure development frameworks and maturity models | [NIST SSDF, SP 800-218 v1.1](https://csrc.nist.gov/pubs/sp/800/218/final) | ADOPT |
| A. Secure development frameworks and maturity models | [NIST SP 800-218A, SSDF Community Profile for Generative AI and Dual-Use Foundation Models](https://csrc.nist.gov/pubs/sp/800/218/a/final) | ADAPT |
| A. Secure development frameworks and maturity models | [OWASP SAMM v2](https://owaspsamm.org/model/) | ADAPT |
| A. Secure development frameworks and maturity models | [BSIMM16](https://www.blackduck.com/resources/analyst-reports/bsimm.html) | SKIP |
| A. Secure development frameworks and maturity models | [Microsoft SDL](https://www.microsoft.com/en-us/securityengineering/sdl) | ADAPT |
| A. Secure development frameworks and maturity models | [OpenSSF OSPS Baseline](https://baseline.openssf.org/) | ADOPT |
| A. Secure development frameworks and maturity models | [OpenSSF Best Practices badge](https://www.bestpractices.dev/) | ADOPT |
| A. Secure development frameworks and maturity models | [OpenSSF Scorecard](https://github.com/ossf/scorecard) | ADOPT |
| A. Secure development frameworks and maturity models | [CNCF TAG Security and Compliance — self-assessment](https://tag-security.cncf.io/community/assessments/guide/self-assessment/) | ADOPT |
| B. Supply-chain integrity: provenance, signing, attestations, SBOM | [SLSA v1.2](https://slsa.dev/spec/v1.2/) | ADOPT |
| B. Supply-chain integrity: provenance, signing, attestations, SBOM | [Sigstore: cosign, Fulcio, Rekor, keyless signing](https://www.sigstore.dev/) | ADOPT |
| B. Supply-chain integrity: provenance, signing, attestations, SBOM | [in-toto attestations](https://in-toto.io/) | ADOPT |
| B. Supply-chain integrity: provenance, signing, attestations, SBOM | [GitHub artifact attestations and immutable releases](https://github.blog/changelog/2024-06-25-artifact-attestations-is-generally-available/) | ADOPT |
| B. Supply-chain integrity: provenance, signing, attestations, SBOM | [SBOM formats: SPDX and CycloneDX](https://spdx.dev/) | ADOPT |
| B. Supply-chain integrity: provenance, signing, attestations, SBOM | [syft](https://github.com/anchore/syft) | ADOPT |
| B. Supply-chain integrity: provenance, signing, attestations, SBOM | [VEX (OpenVEX, CSAF VEX)](https://openvex.dev/) | ADOPT |
| C. Vulnerability scanning | [govulncheck](https://go.dev/doc/tutorial/govulncheck) | ADOPT |
| C. Vulnerability scanning | [osv-scanner](https://google.github.io/osv-scanner/) | ADOPT |
| C. Vulnerability scanning | [grype](https://github.com/anchore/grype) | ADOPT |
| C. Vulnerability scanning | [Trivy](https://trivy.dev/) | ADAPT |
| C. Vulnerability scanning | [npm audit / pnpm audit](https://docs.npmjs.com/cli/v10/commands/npm-audit) | ADAPT |
| C. Vulnerability scanning | [GitHub Dependabot alerts / dependency review](https://github.com/actions/dependency-review-action) | ADOPT |
| D. Dependency policy | [Renovate / Dependabot](https://docs.renovatebot.com/) | ADOPT |
| D. Dependency policy | [Pinning](https://docs.github.com/en/actions/reference/security/secure-use) | ADOPT |
| D. Dependency policy | [Minimal dependencies and install-script control](https://github.blog/security/supply-chain-security/our-plan-for-a-more-secure-npm-supply-chain/) | ADOPT |
| D. Dependency policy | [Socket / package reputation tools](https://socket.dev/) | ADAPT |
| E. Secrets | [gitleaks](https://github.com/gitleaks/gitleaks) | ADOPT |
| E. Secrets | [TruffleHog](https://github.com/trufflesecurity/trufflehog) | ADOPT |
| E. Secrets | [GitHub secret scanning and push protection](https://docs.github.com/en/code-security/secret-scanning/introduction/about-push-protection) | ADOPT |
| E. Secrets | [Secrets in GitOps (SOPS, Sealed Secrets, External Secrets)](https://getsops.io/) | ADOPT |
| F. Static analysis (SAST) | [CodeQL](https://codeql.github.com/) | ADOPT |
| F. Static analysis (SAST) | [Semgrep](https://semgrep.dev/docs/) | ADOPT |
| F. Static analysis (SAST) | [gosec](https://github.com/securego/gosec) | ADOPT |
| F. Static analysis (SAST) | [Other linters](https://www.npmjs.com/package/eslint-plugin-security) | ADAPT |
| G. GitHub Actions hardening | [GitHub "Security hardening / secure use" reference](https://docs.github.com/en/actions/reference/security/secure-use) | REF |
| G. GitHub Actions hardening | [SHA pinning enforcement policy](https://github.blog/changelog/2025-08-15-github-actions-policy-now-supports-blocking-and-sha-pinning-actions/) | ADOPT |
| G. GitHub Actions hardening | [`pull_request_target` and `workflow_run` pitfalls](https://docs.github.com/en/actions/reference/security/securely-using-pull_request_target) | ADOPT |
| G. GitHub Actions hardening | [zizmor](https://docs.zizmor.sh/audits/) | ADOPT |
| G. GitHub Actions hardening | [StepSecurity harden-runner](https://github.com/step-security/harden-runner) | ADOPT |
| G. GitHub Actions hardening | Other CI controls | ADOPT |
| H. Container hardening | [Distroless / minimal base images](https://github.com/GoogleContainerTools/distroless) | ADOPT |
| H. Container hardening | [Runtime settings](https://kubernetes.io/docs/concepts/security/pod-security-standards/) | ADOPT |
| H. Container hardening | [Dockerfile/Helm config scanners: hadolint, kube-linter, Checkov, Polaris, conftest](https://github.com/stackrox/kube-linter) | ADAPT |
| I. Kubernetes security | [Pod Security Standards and Pod Security Admission](https://kubernetes.io/docs/concepts/security/pod-security-standards/) | ADOPT |
| I. Kubernetes security | [CIS Kubernetes Benchmark and kube-bench](https://www.cisecurity.org/benchmark/kubernetes) | ADAPT |
| I. Kubernetes security | [NSA/CISA Kubernetes Hardening Guide v1.2](https://media.defense.gov/2022/Aug/29/2003066362/-1/-1/0/CTR_KUBERNETES_HARDENING_GUIDANCE_1.2_20220829.PDF) | ADOPT |
| I. Kubernetes security | [Kubescape](https://kubescape.io/) | ADOPT |
| I. Kubernetes security | [RBAC review tools](https://kubernetes.io/docs/reference/access-authn-authz/authorization/#checking-api-access) | ADOPT |
| I. Kubernetes security | [NetworkPolicy testing](https://docs.cilium.io/en/stable/observability/visibility/) | ADOPT |
| I. Kubernetes security | [Admission policies: Kyverno and ValidatingAdmissionPolicy (VAP)](https://kyverno.io/) | ADOPT |
| I. Kubernetes security | [Multi-tenancy isolation](https://kubernetes.io/docs/concepts/security/multi-tenancy/) | ADOPT |
| J. Threat modeling | [Threat Modeling Manifesto](https://www.threatmodelingmanifesto.org/) | ADOPT |
| J. Threat modeling | [STRIDE](https://learn.microsoft.com/en-us/azure/security/develop/threat-modeling-tool-threats) | ADOPT |
| J. Threat modeling | [LINDDUN](https://linddun.org/) | ADAPT |
| J. Threat modeling | [Attack trees](https://www.schneier.com/academic/archives/1999/12/attack_trees.html) | ADOPT |
| J. Threat modeling | PASTA, OCTAVE, VAST | SKIP |
| J. Threat modeling | [Microsoft Threat Matrix for Kubernetes](https://microsoft.github.io/Threat-Matrix-for-Kubernetes/) | ADOPT |
| J. Threat modeling | [Threat modeling tools: OWASP Threat Dragon, pytm, threagile](https://owasp.org/www-project-threat-dragon/) | ADAPT |
| K. Penetration testing methodologies and practice targets | [OWASP Web Security Testing Guide (WSTG)](https://owasp.org/www-project-web-security-testing-guide/) | ADOPT |
| K. Penetration testing methodologies and practice targets | [OWASP ASVS 5.0.0](https://owasp.org/www-project-application-security-verification-standard/) | ADOPT |
| K. Penetration testing methodologies and practice targets | [PTES](http://www.pentest-standard.org/) | ADAPT |
| K. Penetration testing methodologies and practice targets | [OSSTMM 3](https://www.isecom.org/OSSTMM.3.pdf) | SKIP |
| K. Penetration testing methodologies and practice targets | [NIST SP 800-115](https://csrc.nist.gov/pubs/sp/800/115/final) | SKIP |
| K. Penetration testing methodologies and practice targets | [kube-hunter and successors](https://github.com/aquasecurity/kube-hunter) | SKIP |
| K. Penetration testing methodologies and practice targets | [Practice ranges: Kubernetes Goat, kubernetes-simulator](https://madhuakula.com/kubernetes-goat/) | ADAPT |
| K. Penetration testing methodologies and practice targets | [CNCF security audits (OSTIF/Trail of Bits/Ada Logics)](https://ostif.org/) | ADAPT |
| K. Penetration testing methodologies and practice targets | [Fuzzing: Go native fuzzing, OSS-Fuzz](https://go.dev/doc/security/fuzz/) | ADOPT |
| L. AI-specific security | Vulnerability rates of LLM-written code | ADOPT |
| L. AI-specific security | [Package hallucination and slopsquatting](https://www.usenix.org/conference/usenixsecurity25/presentation/spracklen) | ADOPT |
| L. AI-specific security | [Malware targeting AI agents on developer machines](https://github.com/nrwl/nx/security/advisories/GHSA-cxm3-wv7p-598c) | ADOPT |
| L. AI-specific security | Prompt injection against agents with tools | ADOPT |
| L. AI-specific security | [OWASP Top 10 for LLM Applications](https://genai.owasp.org/llm-top-10/) | ADOPT |
| L. AI-specific security | [OWASP Top 10 for Agentic Applications 2026](https://genai.owasp.org/resource/owasp-top-10-for-agentic-applications-for-2026/) | ADOPT |
| L. AI-specific security | [OpenSSF Security-Focused Guide for AI Code Assistant Instructions](https://best.openssf.org/Security-Focused-Guide-for-AI-Code-Assistant-Instructions) | ADAPT |

## 8. AI agent acceptance
Source file: [07-ai-agent-acceptance.md](07-ai-agent-acceptance.md)

| Group | Entry | Verdict |
|---|---|---|
| A. Agent instruction files and harness mechanics | [Claude Code — Best practices](https://code.claude.com/docs/en/best-practices) | ADOPT |
| A. Agent instruction files and harness mechanics | [Claude Code — Hooks reference](https://code.claude.com/docs/en/hooks,) | ADOPT |
| A. Agent instruction files and harness mechanics | [Claude Code — Subagents](https://code.claude.com/docs/en/sub-agents) | ADOPT |
| A. Agent instruction files and harness mechanics | [Claude Code — Skills and the Agent Skills standard](https://code.claude.com/docs/en/skills,) | ADOPT |
| A. Agent instruction files and harness mechanics | [Claude Code — Plugins and `claude plugin eval`](https://code.claude.com/docs/en/plugin-evals) | ADOPT |
| A. Agent instruction files and harness mechanics | [Claude Code — Claude in Chrome](https://code.claude.com/docs/en/chrome) | ADAPT |
| A. Agent instruction files and harness mechanics | [OpenAI Codex — AGENTS.md](https://developers.openai.com/codex/guides/agents-md,) | ADOPT |
| A. Agent instruction files and harness mechanics | ["Evaluating AGENTS.md: Are Repository-Level Context Files Helpful for Coding Agents?"](https://arxiv.org/abs/2602.11988) | ADOPT |
| A. Agent instruction files and harness mechanics | [Anthropic — Building effective agents](https://www.anthropic.com/engineering/building-effective-agents) | ADOPT |
| B. Spec-driven development and plan-then-execute | [GitHub Spec Kit](https://github.com/github/spec-kit,) | ADAPT |
| B. Spec-driven development and plan-then-execute | [Kiro specs](https://kiro.dev/docs/specs/) | ADOPT |
| B. Spec-driven development and plan-then-execute | [Tessl](https://tessl.io/blog/tessl-launches-spec-driven-framework-and-registry/) | SKIP |
| B. Spec-driven development and plan-then-execute | [Böckeler, "Understanding Spec-Driven Development: Kiro, spec-kit, and Tessl"](https://martinfowler.com/articles/exploring-gen-ai/sdd-3-tools.html) | ADOPT |
| B. Spec-driven development and plan-then-execute | [Anthropic — Effective harnesses for long-running agents](https://www.anthropic.com/engineering/effective-harnesses-for-long-running-agents) | ADOPT |
| B. Spec-driven development and plan-then-execute | [Claude Code — `/goal` and plan mode](https://code.claude.com/docs/en/goal,) | ADOPT |
| C. Test-first, verification loops, evidence | [Kent Beck — Augmented coding](https://newsletter.kentbeck.com/p/augmented-coding-beyond-the-vibes) | ADOPT |
| C. Test-first, verification loops, evidence | [Simon Willison — "Your job is to deliver code you have proven to work"](https://simonwillison.net/2025/Dec/18/code-proven-to-work/) | ADOPT |
| C. Test-first, verification loops, evidence | [Test-first with separate agents](https://arxiv.org/abs/2510.20270) | ADOPT |
| C. Test-first, verification loops, evidence | [Playwright Test Agents](https://playwright.dev/docs/test-agents) | ADAPT |
| D. Research on agent failure modes | [SWE-bench and SWE-bench Verified](https://www.swebench.com/,) | REF |
| D. Research on agent failure modes | [OpenAI — "Why we no longer evaluate SWE-bench Verified"](https://openai.com/index/why-we-no-longer-evaluate-swe-bench-verified/) | ADOPT |
| D. Research on agent failure modes | [SWE-bench Pro](https://epoch.ai/benchmarks/swe-bench-pro/review) | REF |
| D. Research on agent failure modes | [METR — Algorithmic vs holistic evaluation](https://metr.org/blog/2025-08-12-research-update-towards-reconciling-slowdown-with-time-horizons) | ADOPT |
| D. Research on agent failure modes | [METR — "Many SWE-bench-passing PRs would not be merged into main"](https://metr.org/notes/2026-03-10-many-swe-bench-passing-prs-would-not-be-merged-into-main/) | ADOPT |
| D. Research on agent failure modes | [METR — RCT on experienced OSS developers](https://metr.org/blog/2025-07-10-early-2025-ai-experienced-os-dev-study/,) | ADOPT |
| D. Research on agent failure modes | [METR — Time horizons](https://metr.org/blog/2025-03-19-measuring-ai-ability-to-complete-long-tasks/;) | REF |
| D. Research on agent failure modes | [METR — "Recent frontier models are reward hacking"](https://metr.org/blog/2025-06-05-recent-reward-hacking/) | ADOPT |
| D. Research on agent failure modes | [ImpossibleBench](https://arxiv.org/abs/2510.20270) | ADOPT |
| D. Research on agent failure modes | [Anthropic system cards — special-casing tests](https://assets.anthropic.com/m/785e231869ea8b3b/original/claude-3-7-sonnet-system-card.pdf;) | REF |
| D. Research on agent failure modes | [Anthropic — Natural emergent misalignment from reward hacking in production RL](https://www.anthropic.com/research/emergent-misalignment-reward-hacking,) | REF |
| D. Research on agent failure modes | [OpenAI — Monitoring reasoning models for misbehavior](https://openai.com/index/chain-of-thought-monitoring/,) | REF |
| D. Research on agent failure modes | [MAST — Why do multi-agent LLM systems fail?](https://arxiv.org/abs/2503.13657) | ADOPT |
| D. Research on agent failure modes | [CodeRabbit — State of AI vs human code generation](https://www.coderabbit.ai/blog/state-of-AI-vs-human-code-generation-report) | ADAPT |
| E. LLM-as-judge and multi-agent/role review | [Zheng et al., "Judging LLM-as-a-Judge with MT-Bench and Chatbot Arena"](https://arxiv.org/abs/2306.05685) | ADOPT |
| E. LLM-as-judge and multi-agent/role review | [Panickssery, Bowman, Feng, "LLM Evaluators Recognize and Favor Their Own Generations"](https://arxiv.org/abs/2404.13076) | ADOPT |
| E. LLM-as-judge and multi-agent/role review | [Sharma et al., "Towards Understanding Sycophancy in Language Models"](https://arxiv.org/abs/2310.13548) | REF |
| E. LLM-as-judge and multi-agent/role review | [Agent-as-a-Judge](https://arxiv.org/abs/2410.10934) | ADOPT |
| E. LLM-as-judge and multi-agent/role review | [Anthropic — Demystifying evals for AI agents](https://www.anthropic.com/engineering/demystifying-evals-for-ai-agents) | ADOPT |
| E. LLM-as-judge and multi-agent/role review | [Role-based virtual review teams](https://code.claude.com/docs/en/code-review-local;) | ADAPT |
| F. Human code review and delivery research | [Sadowski et al., "Modern Code Review: A Case Study at Google"](https://research.google/pubs/pub47025/) | REF |
| F. Human code review and delivery research | [Google Engineering Practices — Small CLs, Reviewer speed, What to look for](https://google.github.io/eng-practices/review/developer/small-cls.html,) | ADOPT |
| F. Human code review and delivery research | [Bacchelli & Bird, "Expectations, Outcomes, and Challenges of Modern Code Review"](https://www.microsoft.com/en-us/research/publication/expectations-outcomes-and-challenges-of-modern-code-review/) | REF |
| F. Human code review and delivery research | [SmartBear / Cisco study](https://smartbear.com/learn/code-review/best-practices-for-peer-code-review/) | ADOPT |
| F. Human code review and delivery research | [DORA metrics](https://dora.dev/guides/dora-metrics/) | ADOPT |
| F. Human code review and delivery research | [DORA 2024 report](https://dora.dev/research/2024/dora-report/) | REF |
| F. Human code review and delivery research | [DORA 2025 — State of AI-assisted Software Development](https://dora.dev/dora-report-2025/,) | ADOPT |
| G. Evals for agent instructions (testing our own rules) | Anthropic — Demystifying evals for AI agents | ADOPT |
| G. Evals for agent instructions (testing our own rules) | `claude plugin eval` | ADOPT |
| G. Evals for agent instructions (testing our own rules) | [Inspect](https://inspect.aisi.org.uk/) | ADAPT |
| G. Evals for agent instructions (testing our own rules) | [promptfoo](https://www.promptfoo.dev/docs/intro/) | ADAPT |
| H. Persona-driven browser acceptance | [UXAgent](https://arxiv.org/abs/2504.09407) | ADAPT |
| H. Persona-driven browser acceptance | [Nielsen Norman Group — Why you only need to test with 5 users](https://www.nngroup.com/articles/why-you-only-need-to-test-with-5-users/) | REF |
| H. Persona-driven browser acceptance | Playwright MCP / Claude in Chrome | ADOPT |
| I. Deterministic guardrails outside the agent | [pre-commit](https://pre-commit.com/) | ADOPT |
| I. Deterministic guardrails outside the agent | [GitHub rulesets / branch protection + required status checks + CODEOWNERS](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/about-rulesets) | ADOPT |
| I. Deterministic guardrails outside the agent | [golangci-lint `nolintlint`, `forbidigo`; ESLint `no-only-tests` / `vitest/no-disabled-tests`](https://golangci-lint.run/usage/linters/,) | ADOPT |

## 9. Visual design and composition
Source file: [09-visual-design-composition.md](09-visual-design-composition.md)

| Group | Entry | Verdict |
|---|---|---|
| A. Grids, alignment and spacing | [Josef Müller-Brockmann, Grid Systems in Graphic Design](https://www.niggli.ch/en/produkt/grid-systems-in-graphic-design/) | ADAPT |
| A. Grids, alignment and spacing | [Timothy Samara, Making and Breaking the Grid](https://www.quarto.com/books/9781631593260/making-and-breaking-the-grid-second-edition-updated-and-expanded) | ADOPT |
| A. Grids, alignment and spacing | [Ellen Lupton, Thinking with Type](https://thinkingwithtype.com/) | ADOPT |
| A. Grids, alignment and spacing | [8-point grid](https://m3.material.io/foundations/layout/understanding-layout/spacing) | ADAPT |
| A. Grids, alignment and spacing | [Baseline grid and vertical rhythm](https://drafts.csswg.org/css-inline-3/#leading-trim) | ADAPT |
| A. Grids, alignment and spacing | [Gestalt grouping](https://www.nngroup.com/articles/gestalt-proximity/) | ADOPT |
| B. Typography | Robert Bringhurst, The Elements of Typographic Style | ADOPT |
| B. Typography | [Matthew Butterick, Practical Typography](https://practicaltypography.com/) | ADOPT |
| B. Typography | [Refactoring UI](https://www.refactoringui.com/) | ADOPT |
| B. Typography | [Modular type scale](https://alistapart.com/article/more-meaningful-typography/) | ADAPT |
| B. Typography | [Font pairing and weights](https://practicaltypography.com/mixing-fonts.html) | ADAPT |
| B. Typography | Line height for headings vs body | ADOPT |
| B. Typography | [Wrapping and rag](https://drafts.csswg.org/css-text-4/#text-wrap-style) | ADOPT |
| C. Visual hierarchy, density and focal point | [Donis A. Dondis, A Primer of Visual Literacy](https://mitpress.mit.edu/9780262540292/a-primer-of-visual-literacy/) | ADOPT |
| C. Visual hierarchy, density and focal point | [Rudolf Arnheim, Art and Visual Perception](https://www.ucpress.edu/books/art-and-visual-perception/paper) | ADAPT |
| C. Visual hierarchy, density and focal point | [Focal point and reading paths](https://www.nngroup.com/articles/f-shaped-pattern-reading-web-content/) | ADAPT |
| C. Visual hierarchy, density and focal point | [Edward Tufte, The Visual Display of Quantitative Information](https://www.edwardtufte.com/book/the-visual-display-of-quantitative-information/) | ADAPT |
| D. Colour | [Josef Albers, Interaction of Color](https://yupnet.org/interactionofcolor/) | ADOPT |
| D. Colour | Johannes Itten, The Art of Color | ADAPT |
| D. Colour | [Measured colour harmony and preference](https://doi.org/10.1073/pnas.0913110107) | ADAPT |
| D. Colour | 60-30-10 rule | ADAPT |
| D. Colour | [Perceptual colour spaces and palettes](https://bottosson.github.io/posts/oklab/) | ADOPT |
| D. Colour | [Colour roles](https://m3.material.io/styles/color/roles) | ADOPT |
| E. Composition laws and proportion | [Rule of thirds](https://doi.org/10.1163/22134913-00002024) | SKIP |
| E. Composition laws and proportion | [Golden ratio and modular proportions](https://doi.org/10.1068/p240937) | ADAPT |
| E. Composition laws and proportion | Balance, symmetry, rhythm, unity and variety, figure-ground, scale contrast, negative space | ADAPT |
| E. Composition laws and proportion | [When breaking the rules works](https://carbondesignsystem.com/elements/typography/overview/) | ADOPT |
| F. Design systems as references | [Apple Human Interface Guidelines](https://developer.apple.com/design/human-interface-guidelines/) | ADAPT |
| F. Design systems as references | [Material Design 3](https://m3.material.io/) | ADAPT |
| F. Design systems as references | [IBM Carbon](https://carbondesignsystem.com/) | ADOPT |
| F. Design systems as references | [GOV.UK Design System](https://design-system.service.gov.uk/) | ADOPT |
| F. Design systems as references | [Vercel Geist](https://vercel.com/geist/introduction) | ADAPT |
| G. Style specification and currency | [Style tiles](https://styletil.es/) | ADOPT |
| G. Style specification and currency | [Era markers and dated styles](https://www.nngroup.com/articles/flat-design/) | ADAPT |
| G. Style specification and currency | [Awwwards](https://www.awwwards.com/) | ADAPT |
| H. Research on aesthetics and computational metrics | [Aesthetic-usability effect](https://doi.org/10.1145/223355.223680) | ADOPT |
| H. Research on aesthetics and computational metrics | [First impressions](https://doi.org/10.1080/01449290500330448) | ADOPT |
| H. Research on aesthetics and computational metrics | [Visual complexity and colourfulness](https://kgajos.seas.harvard.edu/papers/reinecke13aesthetics.pdf) | ADAPT |
| H. Research on aesthetics and computational metrics | [Computational aesthetics metrics](https://doi.org/10.1145/2702123.2702575) | ADAPT |
| H. Research on aesthetics and computational metrics | [Aalto Interface Metrics (AIM)](https://doi.org/10.1145/3266037.3266087) | ADAPT |
| I. LLM and VLM design critique | [Duan, Warner, Li & Hartmann, "Generating automatic feedback on UI mockups with large language models"](https://doi.org/10.1145/3613904.3642782) | ADOPT |
| I. LLM and VLM design critique | [UICrit](https://arxiv.org/abs/2407.08850) | ADOPT |
| I. LLM and VLM design critique | [UIClip](https://arxiv.org/abs/2404.12500) | ADAPT |
| I. LLM and VLM design critique | [LLM-as-judge reliability](https://arxiv.org/abs/2306.05685) | ADOPT |

# Linter configurations

These files turn the rules from the research into settings that linters enforce. A repository copies the files it needs, or the agent-proof workflows pass them to the tools with a `--config` flag. Each file names the research rule behind every setting, so a reader can tell why a check exists before deciding to change it.

The configurations do not repeat what the agent-proof CLI checks in a pull request diff: skipped tests, stubs, removed tests, blanket suppressions and production code that detects tests. Those findings come from the CLI with their own approval flow, and a linter that reported them as well would only double the noise.

All files were checked with the tool versions listed below. Newer versions may rename keys; run the config check named for each tool after an upgrade.

## Go

`go/.golangci.yml` is a golangci-lint v2 configuration. It enables linters for error handling, context flow, logging, complexity and test hygiene, and it lists the linters that are off on purpose with the reason for each, so nobody turns them on by accident. `nolintlint` requires every `//nolint` to name a linter and give a reason.

A repository either copies the file to its root or runs `golangci-lint run -c path/to/.golangci.yml ./...`. Paths in findings and in exclusion rules are resolved from the git root (`relative-path-mode: gitroot`), so the command must run inside a git checkout; otherwise golangci-lint stops with `get git root: exit status 128`. Set `formatters.settings.goimports.local-prefixes` to the repository's module prefix. Run `golangci-lint config verify` in CI so that an invented key fails at once. A relative `--output.json.path` is also resolved from the config file's directory, not the working directory, so pass `stdout` or an absolute path.

An existing repository adopts the config for new code first: CI runs `golangci-lint run --new-from-merge-base=origin/main ./...`, so a pull request answers only for the lines it changes. On kubepkg the full config reports 737 findings on the existing code, almost half of them from `wrapcheck`; those are paid down in separate pull requests, and the flag is removed once the full run is clean.

Checked with golangci-lint 2.15.0 and Go 1.26.

## TypeScript

`typescript/tsconfig.strict.json` is the base compiler configuration for Vite apps and libraries. The compiler is the first linter, so `tsc --noEmit` runs in CI even though Vite does not type-check. A repository extends it and adds only what is specific to it:

```json
{
  "extends": "./tsconfig.strict.json",
  "compilerOptions": { "types": ["vite/client"] },
  "include": ["src", "e2e", "vite.config.ts"]
}
```

`typescript/eslint.config.mjs` is the ESLint flat configuration for applications with real business logic. It uses typescript-eslint `strictTypeChecked` and `stylisticTypeChecked`, forbids type assertions in application code, requires exhaustive `switch` statements and descriptions on every disable comment. For Vitest and Playwright files it rejects skipped and focused tests, tests without assertions, fixed waits and assertions that do not retry. Adjust the `unitTests` and `e2eTests` globs to the repository layout. It needs `eslint`, `@eslint/js`, `typescript-eslint`, `@vitest/eslint-plugin`, `eslint-plugin-playwright` and `@eslint-community/eslint-plugin-eslint-comments`.

`typescript/biome.json` is the lighter alternative for small sites: one tool formats and lints, and `tsc --noEmit` still runs next to it. Biome covers fewer type-aware rules than typescript-eslint; `noFloatingPromises` and `noMisusedPromises` are still in the nursery group in Biome 2.6. Run `biome migrate` after a Biome upgrade.

Checked with TypeScript 6.0.3, ESLint 10.16.0, typescript-eslint 8.74.0, @vitest/eslint-plugin 1.6.28, eslint-plugin-playwright 2.12.2, Biome 2.6.10 and Vite 8.4.1.

## CSS

`css/stylelint.config.mjs` holds the Stylelint rules of [principle 9](../principles/09-visual-design.md) (V-23 and V-24). Colours, font sizes and weights, z-index and spacing must come from design tokens through custom properties, so a raw `13px` or `#3a3f47` is reported (`scale-unlimited/declaration-strict-value`, `color-no-hex`, `color-named`). Selectors may not use IDs or exceed a specificity of `0,3,0`, and `!important` is refused. Physical properties such as `margin-left` must be written as logical ones (`margin-inline-start`), so the layout also holds in right-to-left locales. Floats, negative margin literals and pixel `translate` nudges are refused as layout tools. The tokens file is the one place where raw values are allowed; set `tokenFiles` at the top of the config to its path.

A repository installs `stylelint`, `stylelint-declaration-strict-value` and `stylelint-use-logical`, copies the file and runs `npx stylelint "src/**/*.css"`. An existing site adopts it for changed files first, as with golangci-lint: the full report on old stylesheets is a list of signals to pay down, not a gate. `css/test.sh` checks that `testdata/bad.css` breaks every rule and that `testdata/good.css` and `testdata/tokens.css` pass.

Checked with stylelint 17.16.0, stylelint-declaration-strict-value 1.13.0 and stylelint-use-logical 2.1.3.

## Python

`python/ruff.toml` is for the small uv scripts in our repositories. It adds bug, simplification, exception-handling, pathlib and annotation rules to ruff's defaults with `extend-select`, so the defaults stay in force. `PGH004` and `RUF100` reject a `# noqa` that names no rule or suppresses nothing. A repository copies the file to its root, or runs `ruff check --config ruff.toml` and `ruff format --check --config ruff.toml`. Pin the ruff version, because its default rule set changes between releases.

Checked with ruff 0.17.6.

## Shell

`shell/.shellcheckrc` turns on every optional ShellCheck check except required braces around variables, and follows `source` statements relative to the script. ShellCheck reads the file from the script's directory or any parent, so a repository puts it at the root.

`shell/.editorconfig` holds the shfmt settings, equal to `shfmt -i 2 -ci -bn -sr`: two-space indent, indented `case` branches, binary operators at the start of a continued line and a space after redirections. shfmt reads `.editorconfig` by itself, so a repository adds this section to its root `.editorconfig` and runs `shfmt -d .` in CI. Without the file, pass the flags explicitly.

Checked with ShellCheck 0.9.0 and shfmt 3.15.0.

## YAML

`yaml/.yamllint.yml` lints plain YAML: manifests, workflows, values files and configuration. It forbids duplicate keys, `yes`/`no` booleans and implicit octal numbers, and it skips Helm templates, which are not valid YAML. Lines over 120 characters are a warning, because URLs and digests cannot be wrapped. Run `yamllint -c .yamllint.yml .`.

Checked with yamllint 1.38.0.

## Helm

`helm/ct.yaml` configures chart-testing. `ct lint --config ct.yaml` checks that every changed chart has a new version, runs `helm lint --strict`, lints `Chart.yaml` and the values files with the repository's `.yamllint.yml`, and runs `hack/kubeconform.sh` on each chart. ct also needs its `chart_schema.yaml`: the `helm/chart-testing-action` installs it, and elsewhere pass it with `--chart-yaml-schema`.

`helm/kubeconform.sh` renders a chart with each `ci/*-values.yaml` file (or `values.yaml` when there are none) and validates the output with `kubeconform -strict`, which rejects fields that do not exist in the Kubernetes schema. Schemas for custom resources are read from `<chart>/crds-schemas/{Kind}_{apiVersion}.json`; set `CRD_SCHEMAS` to use another directory and `KUBERNETES_VERSION` to validate against a different release. The core of the script is one pipeline, which a workflow can also run directly:

```bash
helm template check charts/<name> --values charts/<name>/ci/default-values.yaml \
  | kubeconform -strict -summary -kubernetes-version 1.34.0 \
    -schema-location default \
    -schema-location 'charts/<name>/crds-schemas/{{.ResourceKind}}_{{.ResourceAPIVersion}}.json'
```

Checked with ct 3.15.0, Helm 4.3.2 and kubeconform 0.8.0.

## GitHub Actions

`actions/zizmor.yml` keeps every zizmor audit on and tightens two of them: every action, including `actions/*`, must be pinned to a full commit SHA, and Dependabot must wait at least seven days before taking a new release. Run `zizmor --config zizmor.yml --persona regular .github/`; without a GitHub token, add `--offline`, which skips the audits that query GitHub.

Checked with zizmor 1.33.1.

## English prose

The Vale style lives in `../styles/AgentProof/`, and `../.vale.ini` is the example configuration. The style flags words and sentence templates that make text sound machine-written, hype words, Title Case and emoji in headings, closing summary sections, and the calques, prepositions and punctuation typical of Russian speakers. Most rules suggest a replacement in the message. A repository copies `styles/AgentProof` and `.vale.ini`, then runs `vale docs/ README.md`; `styles/AgentProof/tests/run.sh` checks that every rule still fires on the bad fixtures and that `good.md` stays clean.

The Russian-speaker rules can be switched off in `.vale.ini` for authors who do not need them. The style does not check spelling; add Vale's own `Vale` style with a project vocabulary for that.

Checked with Vale 3.29.0.

#!/usr/bin/env bash
# Runs persona walkthroughs headless with `claude -p` and Playwright MCP, then
# checks the reports with `agent-proof persona check` (principles U-15, U-16).
#
# Each run gets its own directory, a fresh in-memory browser profile
# (--isolated, no stored logins), the persona's viewport, and the persona
# agent of the agent-proof plugin as the only agent. The agent may use only
# the Playwright browser tools; built-in tools, user settings and other MCP
# servers are off. Its final message is the report, saved as report.json.
#
# Usage:
#   runners/persona/run.sh --persona personas/novice-student.yaml [--persona ...] \
#     --url https://example.com/ --goal "Find a course and open its first lesson" \
#     --success-kind url --success "#/block/" [--success-description TEXT] \
#     [--runs 3] [--out persona-runs] [--site-version V | --head-sha SHA] \
#     [--model MODEL] [--web-result agent-proof-web/web-result.json]
#
# Environment: CLAUDE (default claude), AGENT_PROOF (default agent-proof),
# PLAYWRIGHT_MCP (default @playwright/mcp@0.0.86), PERSONA_BROWSER (passed to
# Playwright MCP as --browser when set, for example chromium or chrome).
#
# Exit codes: those of `agent-proof persona check` (0 nothing confirmed and
# every report valid, 1 findings or rejected reports), 2 usage error, 3 when a
# run produced no report.
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
claude=${CLAUDE:-claude}
agent_proof=${AGENT_PROOF:-agent-proof}
mcp_package=${PLAYWRIGHT_MCP:-@playwright/mcp@0.0.86}

usage() {
  sed -n '/^# Usage:/,/^# Environment/p' "$0" | sed '$d; s/^# \{0,1\}//' >&2
  exit 2
}

die() {
  echo "run.sh: $*" >&2
  exit 2
}

personas=()
url='' goal='' success_kind='' success='' success_description=''
runs=3 out=persona-runs site_version='' head_sha='' model='' web_result=''
while [[ $# -gt 0 ]]; do
  case $1 in
    --persona) personas+=("${2:?}"); shift 2 ;;
    --url) url=${2:?}; shift 2 ;;
    --goal) goal=${2:?}; shift 2 ;;
    --success-kind) success_kind=${2:?}; shift 2 ;;
    --success) success=${2:?}; shift 2 ;;
    --success-description) success_description=${2:?}; shift 2 ;;
    --runs) runs=${2:?}; shift 2 ;;
    --out) out=${2:?}; shift 2 ;;
    --site-version) site_version=${2:?}; shift 2 ;;
    --head-sha) head_sha=${2:?}; shift 2 ;;
    --model) model=${2:?}; shift 2 ;;
    --web-result) web_result=${2:?}; shift 2 ;;
    -h | --help) usage ;;
    *) die "unknown argument '$1'; run with --help" ;;
  esac
done

[[ "${#personas[@]}" -gt 0 ]] || die "give at least one --persona"
[[ $url =~ ^https?:// ]] || die "--url must be an http(s) URL"
[[ "${#goal}" -ge 10 ]] || die "--goal must say what the persona wants, in its words"
case $success_kind in url | text | element | script) ;; *) die "--success-kind must be url, text, element or script" ;; esac
[[ -n "$success" ]] || die "--success must give the expected URL part, text or element"
[[ $runs =~ ^[1-9][0-9]?$ ]] || die "--runs must be a number from 1 to 99"
[[ -z "$head_sha" ]] || [[ $head_sha =~ ^[0-9a-f]{40}$ ]] || die "--head-sha must be a full commit SHA"
[[ -n "$head_sha" ]] || [[ -n "$site_version" ]] || site_version="live $(date -u +%Y-%m-%dT%H:%MZ)"
[[ -n "$success_description" ]] || success_description="$success_kind check: $success"
command -v jq > /dev/null || die "jq is required"
claude=$(command -v "$claude") || die "claude not found; set CLAUDE"
command -v "$agent_proof" > /dev/null || die "agent-proof not found; set AGENT_PROOF"

persona_dir=$(cd "$(dirname "${personas[0]}")" && pwd)
for p in "${personas[@]}"; do
  [[ -f "$p" ]] || die "persona brief $p does not exist"
  p_dir=$(cd "$(dirname "$p")" && pwd)
  [[ "$p_dir" = "$persona_dir" ]] || die "all persona briefs must be in one directory"
done

# yaml_value <file> <key> reads a scalar "key: value" from a persona brief,
# top-level or nested one level ("device: {viewport: 390x844}" or a block).
yaml_value() {
  { grep -E "(^|[ {,])$2:[[:space:]]*" "$1" || true; } | head -1 |
    sed -E "s/.*(^|[ {,])$2:[[:space:]]*\"?([^\",}]*)\"?.*/\2/" | sed -E 's/[[:space:]]+$//'
}

agent_prompt=$(awk 'BEGIN { n = 0 } /^---$/ { n++; next } n >= 2' "$root/plugin/agents/persona.md")
agent_tools=$(awk -F': ' '/^tools: / { print $2; exit }' "$root/plugin/agents/persona.md")
agents_json=$(jq -n --arg prompt "$agent_prompt" --arg tools "$agent_tools" \
  '{persona: {description: "Persona walkthrough agent of agent-proof", prompt: $prompt, tools: ($tools | split(", "))}}')
read -ra allowed <<< "${agent_tools//,/}"
schema=$(cat "$root/schemas/persona-report.v1.json")
goal_slug=$(printf '%s' "$goal" | tr '[:upper:]' '[:lower:]' | tr -cs 'a-z0-9' '-' | cut -c1-40 | sed 's/-$//')
stamp=$(date -u +%Y%m%dT%H%M%SZ)
mkdir -p "$out"
# Absolute, because claude runs from each run directory (see below).
out=$(cd "$out" && pwd -P)
missing=0

for p in "${personas[@]}"; do
  id=$(yaml_value "$p" id)
  [[ "$id.yaml" = "$(basename "$p")" ]] || die "$p: the file must be named <id>.yaml (id is '$id')"
  viewport=$(yaml_value "$p" viewport)
  zoom=$(yaml_value "$p" zoom)
  threshold=$(yaml_value "$p" irritationThreshold)
  # attentionBudget.steps, in flow style or in a block on the next lines.
  budget=$(awk '/^attentionBudget:/ { on = 1 } on && /steps:/ { sub(/.*steps:[[:space:]]*/, ""); sub(/[^0-9].*/, ""); print; exit }' "$p")
  [[ $viewport =~ ^[0-9]+x[0-9]+$ ]] || die "$p: device.viewport must look like 390x844"
  [[ $threshold =~ ^[0-9]+$ && $budget =~ ^[0-9]+$ ]] || die "$p: irritationThreshold and attentionBudget.steps must be numbers"

  for i in $(seq "$runs"); do
    run_id="$id-$goal_slug-$i-$stamp"
    dir="$out/$id/$goal_slug/run-$i"
    mkdir -p "$dir"
    dir=$(cd "$dir" && pwd)

    mcp_args=(-y "$mcp_package" --isolated --headless --viewport-size "$viewport" --output-dir "$dir")
    [[ -z "${PERSONA_BROWSER:-}" ]] || mcp_args+=(--browser "$PERSONA_BROWSER")
    # A screen-reader persona decides from the accessibility tree only.
    if grep -qE '^accessibility:.*screen-reader' "$p"; then mcp_args+=(--image-responses omit); fi
    if grep -qE '^accessibility:.*zoom-200' "$p"; then zoom=2; fi
    if [[ -n "$zoom" ]] && [[ "$zoom" != 1 ]]; then
      printf "addEventListener('DOMContentLoaded', () => { document.documentElement.style.zoom = '%s'; });\n" "$zoom" > "$dir/zoom.js"
      mcp_args+=(--init-script "$dir/zoom.js")
    fi
    printf '%s\n' "${mcp_args[@]}" | jq -R . | jq -s '{mcpServers: {playwright: {command: "npx", args: .}}}' > "$dir/mcp.json"

    prompt="You are running persona walkthrough run $i of $runs.

Run ID: $run_id
Persona ID: $id
Irritation threshold: $threshold
Attention budget: $budget steps
Start URL: $url
Site: ${head_sha:+headSha $head_sha}${site_version:+version $site_version}
Goal, in the persona's words: $goal
Success check: kind $success_kind, expected \"$success\" ($success_description). You evaluate it yourself after each step and record the step where it first passed as metAtStep.

Persona brief:
$(cat "$p")

Save the screenshot of step N as step-NN.png. Return the report as JSON matching this schema:
$schema"

    claude_args=(-p "$prompt" --output-format json --agents "$agents_json" --agent persona
      --tools "" --restricted --strict-mcp-config --mcp-config "$dir/mcp.json"
      --allowedTools "${allowed[@]}" --permission-mode dontAsk --no-session-persistence)
    [[ -z "$model" ]] || claude_args+=(--model "$model")

    echo "run $run_id"
    # Playwright MCP saves a screenshot with a bare file name relative to its
    # working directory, not to --output-dir, so claude (and the MCP server it
    # starts) runs from the run directory.
    if ! (cd "$dir" && "$claude" "${claude_args[@]}") > "$dir/claude.json" 2> "$dir/claude.err"; then
      echo "  claude failed; see $dir/claude.err" >&2
      missing=$((missing + 1))
      continue
    fi
    # The report is the fenced JSON block of the final message, or the whole message.
    jq -r '.result // ""' "$dir/claude.json" |
      awk '/^```json[[:space:]]*$/ { inside = 1; found = 1; next } inside && /^```[[:space:]]*$/ { inside = 0; next } inside { print } END { if (!found) exit 1 }' > "$dir/report.raw" ||
      jq -r '.result // ""' "$dir/claude.json" > "$dir/report.raw"
    if jq . "$dir/report.raw" > "$dir/report.json" 2> /dev/null; then
      rm -f "$dir/report.raw"
    else
      rm -f "$dir/report.json"
      echo "  the final message is not a JSON report; see $dir/report.raw" >&2
      missing=$((missing + 1))
    fi
  done
done

check_args=(persona check --personas "$persona_dir")
[[ -z "$web_result" ]] || check_args+=(--web-result "$web_result")
rc=0
"$agent_proof" "${check_args[@]}" "$out" || rc=$?
if [[ "$missing" -gt 0 ]]; then
  echo "run.sh: $missing run(s) produced no report" >&2
  exit 3
fi
exit "$rc"

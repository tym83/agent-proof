#!/usr/bin/env bash
# Runs the art-director judgement (principle 9, V-22) headless with
# `claude -p`: the screenshot of a page is compared with the screenshot of
# each reference product of its site type, axis by axis, in both orders and
# in several runs, then aggregate.mjs writes the advisory report.
#
# The judge gets the two images, the rubric and the site type. It never gets
# the results of the deterministic checks, so it cannot score compliance.
# Each call runs in its own directory with the art-director agent as the
# only agent and the Read tool as the only tool.
#
# Usage:
#   runners/art-director/run.sh --subject shots/example-1280.png --name "example.com home" \
#     --site-type devtool --reference-dir refs [--reference ID ...] [--width 1280] [--runs 3] \
#     [--model MODEL ...] [--max-budget-usd N] [--out art-director-runs]
#
# --reference-dir is a directory written by
#   node runners/web/src/capture.mjs --references runners/art-director/references.yaml --out refs
# with <id>-<width>.png per reference and captured.json, which carries each
# reference's product, URL, site types and dates. Without --reference, every
# captured reference of the site type is used.
#
# Environment: CLAUDE (default claude), NODE (default node).
#
# Exit codes: 0 the report was written (it is advisory and never fails),
# 2 usage error, 3 when a call produced no verdict (the report is still written).
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
claude=${CLAUDE:-claude}
node=${NODE:-node}

usage() {
  sed -n '/^# Usage:/,/^# Environment/p' "$0" | sed '$d; s/^# \{0,1\}//' >&2
  exit 2
}

die() {
  echo "run.sh: $*" >&2
  exit 2
}

subject='' name='' site_type='' reference_dir=''
width=1280 runs=3 out=art-director-runs budget=''
models=()
only=()
while [[ $# -gt 0 ]]; do
  case $1 in
    --subject) subject=${2:?}; shift 2 ;;
    --name) name=${2:?}; shift 2 ;;
    --site-type) site_type=${2:?}; shift 2 ;;
    --reference-dir) reference_dir=${2:?}; shift 2 ;;
    --reference) only+=("${2:?}"); shift 2 ;;
    --width) width=${2:?}; shift 2 ;;
    --runs) runs=${2:?}; shift 2 ;;
    --model) models+=("${2:?}"); shift 2 ;;
    --max-budget-usd) budget=${2:?}; shift 2 ;;
    --out) out=${2:?}; shift 2 ;;
    -h | --help) usage ;;
    *) die "unknown argument '$1'; run with --help" ;;
  esac
done

[[ -f "$subject" ]] || die "--subject must be a screenshot file"
[[ -n "$name" ]] || die "--name must say what the subject is"
[[ $site_type =~ ^[a-z-]+$ ]] || die "--site-type must name a site type of the references, such as devtool"
[[ -d "$reference_dir" ]] || die "--reference-dir must be a directory of reference screenshots"
[[ -f "$reference_dir/captured.json" ]] || die "$reference_dir has no captured.json; capture the references with runners/web/src/capture.mjs"
[[ $width =~ ^[0-9]+$ ]] || die "--width must be a number of pixels"
[[ $runs =~ ^[1-9]$ ]] || die "--runs must be a number from 1 to 9"
[[ -z "$budget" ]] || [[ $budget =~ ^[0-9]+(\.[0-9]+)?$ ]] || die "--max-budget-usd must be a number"
[[ "${#models[@]}" -gt 0 ]] || models=(default)
command -v jq > /dev/null || die "jq is required"
claude=$(command -v "$claude") || die "claude not found; set CLAUDE"

# The captured references of the site type at the width, as JSON.
only_json=$(printf '%s\n' "${only[@]}" | jq -R 'select(. != "")' | jq -s .)
refs_json=$(jq -c --arg type "$site_type" --argjson width "$width" --argjson only "$only_json" '
  [.captured[] | select(.width == $width and ((.siteTypes // []) | index($type)) != null)
    | select(($only | length) == 0 or (.id as $id | $only | index($id)) != null)
    | {id, product, url, chosen, captured: .at}]' "$reference_dir/captured.json") ||
  die "cannot read $reference_dir/captured.json"
ref_count=$(jq length <<< "$refs_json")
[[ "$ref_count" -gt 0 ]] || die "no reference captured at $width px in $reference_dir has site type '$site_type'${only:+ and one of the IDs given with --reference}"
for id in $(jq -r '.[].id' <<< "$refs_json"); do
  [[ -f "$reference_dir/$id-$width.png" ]] || die "missing reference screenshot $reference_dir/$id-$width.png; capture it with runners/web/src/capture.mjs"
done

agent_prompt=$(awk 'BEGIN { n = 0 } /^---$/ { n++; next } n >= 2' "$root/plugin/agents/art-director.md")
agents_json=$(jq -n --arg prompt "$agent_prompt" '{"art-director": {description: "Art-director judgement of agent-proof", prompt: $prompt, tools: ["Read"]}}')
rubric=$(cat "$here/rubric.md")
mkdir -p "$out"
out=$(cd "$out" && pwd -P)
models_json=$(printf '%s\n' "${models[@]}" | jq -R . | jq -s .)
subject_dir=$(cd "$(dirname "$subject")" && pwd)
subject_abs="$subject_dir/${subject##*/}"
jq -n --arg name "$name" --arg image "$subject_abs" \
  --argjson width "$width" --arg type "$site_type" --argjson runs "$runs" \
  --argjson models "$models_json" --argjson refs "$refs_json" \
  '{subject: {name: $name, image: $image, width: $width, siteType: $type}, runs: $runs, models: $models, references: $refs}' > "$out/run.json"

missing=0
for id in $(jq -r '.[].id' <<< "$refs_json"); do
  for model in "${models[@]}"; do
    model_dir=$(printf '%s' "$model" | tr -c 'A-Za-z0-9.-' '-')
    for i in $(seq "$runs"); do
      for order in subject-first reference-first; do
        dir="$out/$id/$model_dir/run-$i/$order"
        mkdir -p "$dir"
        if [[ $order = subject-first ]]; then
          cp "$subject" "$dir/a.png"
          cp "$reference_dir/$id-$width.png" "$dir/b.png"
          a=subject
        else
          cp "$reference_dir/$id-$width.png" "$dir/a.png"
          cp "$subject" "$dir/b.png"
          a=reference
        fi
        jq -n --arg ref "$id" --arg model "$model" --argjson run "$i" --arg order "$order" --arg a "$a" \
          '{reference: $ref, model: $model, run: $run, order: $order, a: $a}' > "$dir/meta.json"

        # The prompt names neither which image is the subject nor any check result.
        prompt="Compare two screenshots of web pages, a.png (image A) and b.png (image B), both ${width} px wide, first screen only.
Both pages are of the kind '$site_type'.

Judge the result, not compliance with grid, scale or proportion rules. A layout that breaks a convention on purpose and works better should win.

Rubric:
$rubric"
        claude_args=(-p "$prompt" --output-format json --agents "$agents_json" --agent art-director
          --tools Read --restricted --strict-mcp-config --allowedTools Read
          --permission-mode dontAsk --no-session-persistence)
        [[ $model = default ]] || claude_args+=(--model "$model")
        [[ -z "$budget" ]] || claude_args+=(--max-budget-usd "$budget")

        echo "judge $id $model run $i $order"
        if ! (cd "$dir" && "$claude" "${claude_args[@]}") > "$dir/claude.json" 2> "$dir/claude.err"; then
          echo "  claude failed; see $dir/claude.err" >&2
          missing=$((missing + 1))
          continue
        fi
        # The verdict is the fenced JSON block of the final message, or the whole message.
        jq -r '.result // ""' "$dir/claude.json" |
          awk '/^```json[[:space:]]*$/ { inside = 1; found = 1; next } inside && /^```[[:space:]]*$/ { inside = 0; next } inside { print } END { if (!found) exit 1 }' > "$dir/verdict.raw" ||
          jq -r '.result // ""' "$dir/claude.json" > "$dir/verdict.raw"
        if jq -e '.axes | type == "array"' "$dir/verdict.raw" > /dev/null 2>&1; then
          jq . "$dir/verdict.raw" > "$dir/verdict.json"
          rm -f "$dir/verdict.raw"
        else
          echo "  the final message is not a verdict; see $dir/verdict.raw" >&2
          missing=$((missing + 1))
        fi
      done
    done
  done
done

"$node" "$here/aggregate.mjs" "$out"
if [[ "$missing" -gt 0 ]]; then
  echo "run.sh: $missing call(s) produced no verdict" >&2
  exit 3
fi

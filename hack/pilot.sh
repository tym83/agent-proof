#!/usr/bin/env bash
# Run the agent-proof verdict over the merged pull requests of a repository,
# in history mode (--no-report), and write one JSON line per pull request.
# The pilot measures how many findings the code rules raise on changes that
# were already reviewed and merged; docs/pilots/ records the results.
#
# GitHub is only read: the pull request list comes from `gh pr list`, or from
# a file written by it when the machine running the pilot has no gh.
#
# Usage: hack/pilot.sh -r owner/name -d clone-dir -o out.jsonl [-p prs.json]
#                      [-a agent-proof] [-t] [-n number]
#   -r  repository on GitHub
#   -d  clone directory; cloned when missing, fetched otherwise
#   -o  output file, one JSON line per pull request
#   -p  output of: gh pr list -R owner/name --state merged --limit 100
#                  --json number,title,baseRefOid,headRefOid,mergeCommit
#   -a  agent-proof binary (default: agent-proof on PATH)
#   -t  run `go test -json ./...` on each head and pass it as --test-json
#   -n  judge only this pull request
set -euo pipefail

usage() {
  sed -n '9,19s/^# \{0,1\}//p' "$0" >&2
  exit 2
}

repo="" dir="" out="" prs="" ap="agent-proof" run_tests=0 only=""
while getopts "r:d:o:p:a:tn:" opt; do
  case "$opt" in
    r) repo=$OPTARG ;;
    d) dir=$OPTARG ;;
    o) out=$OPTARG ;;
    p) prs=$OPTARG ;;
    a) ap=$OPTARG ;;
    t) run_tests=1 ;;
    n) only=$OPTARG ;;
    *) usage ;;
  esac
done
if [[ -z "$repo" || -z "$dir" || -z "$out" ]]; then
  usage
fi
ap=$(command -v "$ap") || { echo "pilot: agent-proof binary not found" >&2; exit 2; }

work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT

if [[ -z "$prs" ]]; then
  prs="$work/prs.json"
  gh pr list -R "$repo" --state merged --limit 100 \
    --json number,title,baseRefOid,headRefOid,mergeCommit > "$prs"
fi

if [[ ! -d "$dir/.git" ]]; then
  git clone -q "https://github.com/$repo" "$dir"
fi
# Branches of merged pull requests are often deleted; their heads stay
# reachable under refs/pull/<n>/head.
git -C "$dir" fetch -q origin '+refs/pull/*/head:refs/remotes/pr/*' '+refs/heads/*:refs/remotes/origin/*'

# judge_pr prints the JSON line of one pull request.
judge_pr() { # number title base head merge
  local number=$1 title=$2 base=$3 head=$4 merge=$5 note=""
  if ! git -C "$dir" cat-file -e "$head^{commit}" 2>/dev/null; then
    head=$(git -C "$dir" rev-parse "refs/remotes/pr/$number")
    note="head taken from refs/pull/$number/head"
  fi
  if ! git -C "$dir" cat-file -e "$base^{commit}" 2>/dev/null; then
    base=$(git -C "$dir" rev-parse "$merge^1")
    note="${note:+$note; }base taken from the merge commit's first parent"
  fi
  # The pull request base is the branch tip when it was last updated; the
  # merge base keeps commits that landed on the branch meanwhile out of the
  # judged range.
  base=$(git -C "$dir" merge-base "$base" "$head")

  local args=(verdict -C "$dir" --no-report --base "$base" --head "$head" -o json
    --evidence "$work/evidence.json")
  if [[ "$run_tests" == 1 ]]; then
    local tree="$work/head-$number"
    git -C "$dir" worktree add -q --detach "$tree" "$head"
    (cd "$tree" && timeout 900 go test -json ./... > "$work/head.json" 2> "$work/go-test.err") || true
    git -C "$dir" worktree remove -f "$tree"
    args+=(--test-json "$work/head.json")
  fi

  local code=0
  "$ap" "${args[@]}" > "$work/result.json" 2> "$work/stderr.txt" || code=$?
  if [[ "$code" -gt 1 ]]; then
    jq -cn --argjson pr "$number" --arg title "$title" --arg base "$base" --arg head "$head" \
      --argjson exit "$code" --rawfile stderr "$work/stderr.txt" \
      '{pr: $pr, title: $title, base: $base, head: $head, exit: $exit, error: $stderr}'
    return
  fi
  jq -c --argjson pr "$number" --arg title "$title" --argjson exit "$code" --arg note "$note" \
    --slurpfile ev "$work/evidence.json" '{
      pr: $pr, title: $title, base: .base, head: .head, exit: $exit, verdict: .verdict,
      counts: .counts, note: $note,
      tests: ($ev[0].tests // null | if . then {passed, failed, skipped} else null end),
      notEvaluated: $ev[0].rules.notEvaluated,
      notes: ($ev[0].notes // []),
      findings: [.findings[] | {id, rule, file, line, message}]
    }' "$work/result.json"
}

: > "$out"
jq -c '.[] | [.number, .title, .baseRefOid, .headRefOid, (.mergeCommit.oid // "")]' "$prs" |
  while read -r row; do
    number=$(jq -r '.[0]' <<< "$row")
    if [[ -n "$only" && "$number" != "$only" ]]; then
      continue
    fi
    title=$(jq -r '.[1]' <<< "$row")
    base=$(jq -r '.[2]' <<< "$row")
    head=$(jq -r '.[3]' <<< "$row")
    merge=$(jq -r '.[4]' <<< "$row")
    echo "pilot: #$number $title" >&2
    judge_pr "$number" "$title" "$base" "$head" "$merge" >> "$out"
  done
lines=$(wc -l < "$out")
echo "pilot: wrote $lines lines to $out" >&2

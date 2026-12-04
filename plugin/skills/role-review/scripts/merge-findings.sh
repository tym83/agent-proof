#!/usr/bin/env bash
# Merge role review outputs into one list of findings that carry evidence.
#
# Usage: merge-findings.sh --root <repo> <role.json>... > merged.json
#
# A finding counts only when at least one evidence item checks out:
#   file        the file exists under --root, the line exists, and the quote
#               (when given) appears within two lines of it
#   command     command and verbatim output are present (marked unverified:
#               the script does not re-run commands)
#   screenshot  the file exists under --root
# Findings without such evidence are dropped and listed under "dropped" with
# the reason. The rest are deduplicated by their first file:line (the most
# severe copy wins and the roles are joined) and sorted by severity.
#
# Exit codes: 0 merged, 2 usage error, 3 unreadable input.
# Written for bash 3.2 (macOS /bin/bash).
set -o pipefail

root=""
files=()
while [[ $# -gt 0 ]]; do
  case "$1" in
    --root) root=$2; shift 2 ;;
    -h|--help) sed -n '2,16p' "$0"; exit 0 ;;
    *) files+=("$1"); shift ;;
  esac
done
if [[ -z "$root" ]] || [[ "${#files[@]}" -eq 0 ]]; then
  echo "usage: merge-findings.sh --root <repo> <role.json>..." >&2
  exit 2
fi
[[ -d "$root" ]] || { echo "merge-findings: --root $root is not a directory" >&2; exit 2; }

# One finding per line: role and verdict attached.
all=$(jq -c '. as $doc | (.findings // [])[] | . + {role: $doc.role}' "${files[@]}") || {
  echo "merge-findings: an input is not valid JSON" >&2
  exit 3
}

# check_item <evidence json>: prints "ok", "unverified" or "bad: <reason>".
check_item() {
  local kind file line quote count lo hi window
  kind=$(jq -r '.kind // empty' <<<"$1")
  case "$kind" in
    file)
      file=$(jq -r '.file // empty' <<<"$1")
      line=$(jq -r '.line // 0' <<<"$1")
      case "$file" in ''|/*|*..*) echo "bad: file path must be relative to the repository"; return ;; *) ;; esac
      [[ -f "$root/$file" ]] || { echo "bad: $file does not exist"; return; }
      count=$(wc -l < "$root/$file" | tr -d ' ')
      if [[ "$line" -lt 1 ]] || [[ "$line" -gt "$((count + 1))" ]]; then echo "bad: $file has no line $line"; return; fi
      quote=$(jq -r '.quote // empty' <<<"$1" | tr -s '[:space:]' ' ' | sed 's/^ //; s/ $//')
      if [[ -n "$quote" ]]; then
        lo=$((line > 2 ? line - 2 : 1)); hi=$((line + 2))
        window=$(sed -n "${lo},${hi}p" "$root/$file" | tr -s '[:space:]' ' ')
        case "$window" in *"$quote"*) ;; *) echo "bad: quote not found near $file:$line"; return ;; esac
      fi
      echo ok
      ;;
    command)
      local command output
      command=$(jq -r '.command // empty' <<<"$1") || command=""
      output=$(jq -r '.output // empty' <<<"$1") || output=""
      if [[ -n "$command" ]] && [[ -n "$output" ]]; then
        echo unverified
      else
        echo "bad: command evidence needs the command and its output"
      fi
      ;;
    screenshot)
      file=$(jq -r '.path // empty' <<<"$1")
      if [[ -n "$file" ]] && [[ -f "$root/$file" ]]; then echo ok; else echo "bad: screenshot $file does not exist"; fi
      ;;
    *) echo "bad: unknown evidence kind '$kind'" ;;
  esac
}

kept=()
dropped=()
while IFS= read -r finding; do
  [[ -n "$finding" ]] || continue
  status=bad reasons=""
  items=$(jq -c '(.evidence // [])[]' <<<"$finding") || items=""
  while IFS= read -r item; do
    [[ -n "$item" ]] || continue
    r=$(check_item "$item")
    case "$r" in
      ok) status=ok ;;
      unverified) [[ "$status" = ok ]] || status=unverified ;;
      *) reasons="${reasons:+$reasons; }${r#bad: }" ;;
    esac
  done <<<"$items"
  if [[ "$status" = bad ]]; then
    dropped+=("$(jq -c --arg why "${reasons:-no evidence}" '{role, title, reason: $why}' <<<"$finding")")
  else
    kept+=("$(jq -c --arg s "$status" '. + {evidenceStatus: (if $s == "ok" then "checked" else "unverified" end)}' <<<"$finding")")
  fi
done <<<"$all"

unknown=$(jq -c '[. as $doc | (.unknown // [])[] | {role: $doc.role, question: .}]' "${files[@]}" | jq -cs 'add // []')

{
  printf '%s\n' ${kept[@]+"${kept[@]}"} | jq -cs '.'
  printf '%s\n' ${dropped[@]+"${dropped[@]}"} | jq -cs '.'
  printf '%s\n' "$unknown"
} | jq -s '
  {"blocker": 0, "major": 1, "minor": 2, "question": 3} as $rank |
  (.[0] | map(select(. != null))) as $kept |
  {
    findings: (
      $kept
      | map(. + {key: ((.evidence | map(select(.kind == "file")) | first | if . then "\(.file):\(.line)" else null end) // ("title:" + .title))})
      | group_by(.key)
      | map(sort_by($rank[.severity]) | .[0] + {roles: (map(.role) | unique)} | del(.key, .role))
      | sort_by($rank[.severity], (.evidence[0].file // ""), (.evidence[0].line // 0))
    ),
    dropped: (.[1] | map(select(. != null))),
    unknown: .[2]
  }'

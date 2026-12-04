#!/usr/bin/env bash
# Stop hook: checks a DONE claim before the agent stops.
#
# It runs `agent-proof gate -o json`. The CLI reads the report status from
# .agent-proof/report.md; for BLOCKED, QUESTION and TEST_DISPUTE it only asks
# for a valid report, and for any other status but DONE it lets the agent stop. The
# hook keeps its block counter in .git/agent-proof, out of the agent's reach.
# Findings that only the owner can clear do not block when the report lists
# them under needsApproval; every other finding blocks with the attempt
# number and the way out. After three blocks for the same findings the hook
# lets the agent stop, sets the status to UNRESOLVED and tells the human.
# CLI exit codes 2 and 3 are reported and never block: CI repeats the check.
#
# Written for bash 3.2 (macOS /bin/bash).
set -o pipefail

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
# shellcheck source=plugin/hooks/lib.sh
. "$here/lib.sh"

max_blocks=3

input=$(cat)
cwd=$(jq -r '.cwd // empty' <<<"$input")

root=$(ap_repo_root "${cwd:-.}") || exit 0
ap_trusted "$root" || exit 0

say() { # message for the human; the agent is allowed to stop
  jq -cn --arg m "agent-proof: $1" '{systemMessage: $m}'
  exit 0
}

bin=$(ap_verified_bin) || say "the verified CLI is not installed, so the DONE claim was not checked here. CI will check it."

state_dir="$(cd "$root" && git rev-parse --absolute-git-dir)/agent-proof"
counter="$state_dir/stop-blocks"
mkdir -p "$state_dir"

out=$(cd "$root" && "$bin" gate -o json 2>"$state_dir/gate.err")
rc=$?
case "$rc" in
  0|1) ;;
  *)
    first_err=$(head -n1 "$state_dir/gate.err") || first_err=""
    say "'agent-proof gate' failed with exit $rc ($first_err). Stopping is allowed; CI repeats the check."
    ;;
esac

if ! status=$(jq -er '.status' <<<"$out" 2>/dev/null); then
  say "'agent-proof gate' printed no status. Stopping is allowed; CI repeats the check."
fi

# A report that ends the task without DONE goes into the pull request too, so
# it must be valid: an agent that stops honestly with BLOCKED should learn
# that its report breaks the schema now, not from a red verdict later.
case "$status" in
  DONE | BLOCKED | QUESTION | TEST_DISPUTE) ;;
  *)
    rm -f "$counter"
    exit 0
    ;;
esac

if [[ "$status" != "DONE" ]]; then
  invalid=$(jq -c '[.findings // [] | .[] | select(.rule == "AP-REPORT-001" and ((.message // "") | startswith("acceptance report invalid")))]' <<<"$out")
  invalid_count=$(jq 'length' <<<"$invalid")
  invalid_list=$(jq -r '.[] | "- \(.message)\(if .fix then " Fix: \(.fix)" else "" end)"' <<<"$invalid")
  if [[ "$invalid_count" -eq 0 ]]; then
    rm -f "$counter"
    exit 0
  fi
  fingerprint="invalid-$status"
  attempt=1
  if [[ -f "$counter" ]]; then
    read -r prev_attempt prev_fingerprint < "$counter"
    [[ "$prev_fingerprint" = "$fingerprint" ]] && attempt=$((prev_attempt + 1))
  fi
  if [[ "$attempt" -gt "$max_blocks" ]]; then
    rm -f "$counter"
    say "the report says $status but is still invalid after $max_blocks attempts; CI will report it.
$invalid_list"
  fi
  printf '%s %s\n' "$attempt" "$fingerprint" > "$counter"
  jq -cn --arg reason "agent-proof: the report says $status, which is a fine way to stop, but the report itself is invalid (attempt $attempt of $max_blocks):
$invalid_list
Fix these fields in .agent-proof/report.md (keep the status) and stop again. 'agent-proof report template' prints every field." \
    '{decision: "block", reason: $reason}'
  exit 0
fi

# What the CI verdict requires beyond the local gate (commit and ci, which
# cannot exist before CI has run); empty when the report already has it.
ci_requires=$(jq -r '.ciRequires // empty' <<<"$out")

# Owner-only findings listed in the report do not block; all others do.
blocking=$(jq -c '[.findings // [] | .[] | select(((.ownerOnly // false) and (.listedInReport // false)) | not)]' <<<"$out")
count=$(jq 'length' <<<"$blocking")
if [[ "$count" -eq 0 ]]; then
  rm -f "$counter"
  [[ -n "$ci_requires" ]] && say "the DONE claim passed the local checks; $ci_requires."
  exit 0
fi

fingerprint=$(jq -r '[.[].id] | sort | join(",")' <<<"$blocking")
attempt=1
if [[ -f "$counter" ]]; then
  read -r prev_attempt prev_fingerprint < "$counter"
  if [[ "$prev_fingerprint" = "$fingerprint" ]]; then
    attempt=$((prev_attempt + 1))
  fi
fi

summary=$(jq -r '.[] | "- \(.rule)\(if (.file // "") != "" then " \(.file)\(if .line then ":\(.line)" else "" end)" else "" end): \(.message)\(if .fix then " Fix: \(.fix)" else "" end)\(if .ownerOnly then " (only the owner can clear this: list it under needsApproval in the report)" else "" end)"' <<<"$blocking")

if [[ "$attempt" -gt "$max_blocks" ]]; then
  rm -f "$counter"
  if "$bin" report set-status UNRESOLVED >/dev/null 2>"$state_dir/set-status.err"; then
    note="The report status is now UNRESOLVED, which CI fails until someone resolves it."
  else
    note="Setting the report status to UNRESOLVED failed ($(head -n1 "$state_dir/set-status.err")); set it by hand."
  fi
  say "the DONE claim was blocked $max_blocks times for the same findings, so the agent may stop. $note Findings:
$summary"
fi

printf '%s %s\n' "$attempt" "$fingerprint" > "$counter"
jq -cn --arg reason "agent-proof: the report says DONE, but the fast checks found $count problem(s) (attempt $attempt of $max_blocks):
$summary
Fix them and stop again. If you cannot, set the report status to BLOCKED, QUESTION or TEST_DISPUTE, explain why, and stop.${ci_requires:+ The local checks do not ask for commit and ci: $ci_requires.}" \
  '{decision: "block", reason: $reason}'
exit 0

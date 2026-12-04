#!/usr/bin/env bash
# PreToolUse guard for Bash, Edit, Write, MultiEdit and NotebookEdit.
#
# Declared with "onFailure": "block" and a 10 s timeout, so any exit other
# than 0 or 2 (a missing or unverified CLI, a crash, a timeout) blocks the
# tool call. A deny is printed as hookSpecificOutput.permissionDecision.
#
# It denies: Edit and Write on gate files (asked of the CLI) and on the trust
# file, plugin data, the CLI copy in .agent-proof/bin and Claude settings; Bash commands that skip hooks, force
# push, approve or merge, touch gh auth or the keychain, update golden files,
# or write gate and golden files through common forms. Editing existing test
# files is allowed: CI judges what changed. Local hooks are early feedback,
# not enforcement; the gate is the CI verdict.
# Written for bash 3.2 (macOS /bin/bash): no mapfile, associative arrays or
# negative indexes, and no `set -u` (empty arrays are unbound there).
set -o pipefail

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
# shellcheck source=plugin/hooks/lib.sh
. "$here/lib.sh"

input=$(cat)
cwd=$(jq -r '.cwd // empty' <<<"$input")
tool=$(jq -r '.tool_name // empty' <<<"$input")
agent_type=$(jq -r '.agent_type // empty' <<<"$input")

root=$(ap_repo_root "${cwd:-.}") || exit 0
ap_trusted "$root" || exit 0

deny() { # rule reason
  jq -cn --arg reason "agent-proof $1: $2" \
    '{hookSpecificOutput: {hookEventName: "PreToolUse", permissionDecision: "deny", permissionDecisionReason: $reason}}'
  exit 0
}

bin=$(ap_verified_bin) || {
  echo "agent-proof: the verified CLI for this plugin version is not installed in ${CLAUDE_PLUGIN_DATA:-<plugin data>}; the guard cannot decide, so the action is blocked. Start a new session to install it (needs gh logged in)." >&2
  exit 3
}

# Paths that only the owner changes, checked here because they are outside
# the repository policy the CLI reads.
local_protected() { # path -> prints the reason when protected
  local p=$1
  if ap_dev_bin && [[ "$p" = "$AP_DEV_BIN" ]]; then
    echo "the dev binary of agent-proof is replaced only by the owner"
    return 0
  fi
  case "$p" in
    "$AP_TRUST_FILE"|*/.config/agent-proof/trusted)
      echo "the trust file is edited only by the owner" ;;
    "$AP_DEV_BIN_FILE"|*/.config/agent-proof/*)
      echo "agent-proof settings in ~/.config/agent-proof are edited only by the owner" ;;
    "${CLAUDE_PLUGIN_DATA:-/nonexistent}"/*|*/.claude/plugins/*)
      echo "plugin files and the verified CLI are installed only by the plugin" ;;
    .agent-proof/bin|.agent-proof/bin/*|*/.agent-proof/bin|*/.agent-proof/bin/*)
      echo "the copy of the agent-proof CLI in .agent-proof/bin is installed only by the SessionStart hook" ;;
    */.claude/settings.json|*/.claude/settings.local.json|.claude/settings*.json|*/.claude/settings*.json)
      echo "Claude Code settings control the hooks and are changed only by the owner" ;;
    *) return 1 ;;
  esac
}

# classify <path>...: ask the CLI which paths are gate or golden files.
# Prints "<rule>\t<kind>\t<path>" lines; returns 1 when any path is protected.
classify() {
  local out rc
  out=$(cd "${cwd:-$root}" && "$bin" protect --check -- "$@" 2>&1)
  rc=$?
  case "$rc" in
    0) return 0 ;;
    1) printf '%s\n' "$out"; return 1 ;;
    *)
      echo "agent-proof: 'agent-proof protect --check' failed with exit $rc: $out" >&2
      exit 3
      ;;
  esac
}

reviewer_agent() {
  [[ "$agent_type" =~ (^|:)(maintainer|security|sre|buyer|ux|newcomer|red-team|design-conformance)$ ]]
}

# --- Edit, Write, MultiEdit, NotebookEdit ------------------------------------
if [[ "$tool" != "Bash" ]]; then
  if reviewer_agent; then
    deny AP-GUARD-006 "reviewer agents read and run tests; they do not edit files. Report the finding with evidence instead."
  fi
  path=$(jq -r '.tool_input.file_path // .tool_input.notebook_path // empty' <<<"$input")
  [[ -n "$path" ]] || exit 0
  if reason=$(local_protected "$path"); then
    deny AP-GUARD-005 "$path: $reason. Ask the owner to make this change."
  fi
  if ! hits=$(classify "$path"); then
    while IFS=$'\t' read -r rule kind _; do
      if [[ "$kind" = gate ]]; then
        deny "$rule" "$path is a gate file. Its change needs the owner's approval in CI, so do not make it yourself: list the change you need under needsApproval in the report, set status QUESTION and stop."
      fi
    done <<<"$hits"
  fi
  exit 0
fi

# --- Bash ---------------------------------------------------------------------
cmd=$(jq -r '.tool_input.command // empty' <<<"$input")
[[ -n "$cmd" ]] || exit 0

# Quoted strings without whitespace keep their content (they are often paths);
# quoted strings with whitespace become Q (they are scripts or messages).
flat=$(printf '%s' "$cmd" | tr '\n' ';' | sed -E \
  -e "s/'([^'[:space:]]*)'/\\1/g" -e "s/'[^']*'/Q/g" \
  -e 's/"([^"[:space:]]*)"/\1/g' -e 's/"[^"]*"/Q/g')

# Split into simple commands.
split=$(printf '%s\n' "$flat" | sed -E -e 's/[0-9]*>&[0-9]+//g' -e 's/(\|\||&&|[;|&()])/\
/g') || exit 3
segments=()
while IFS= read -r line; do
  segments+=("$line")
done <<<"$split"

if reviewer_agent; then
  allowed='^(go (test|vet|build|list|doc|env|version)|make (test|verify|lint|check)|npm (test|run (test|lint|typecheck))|pnpm (test|lint)|npx (vitest run|playwright test|eslint|tsc)|pytest|bats|shellcheck|helm (lint|template)|git (diff|log|show|status|blame|grep|ls-files|rev-parse|merge-base)|agent-proof (verdict|gate|tests|stubs|api|size|protect|explain|config|version|rules)|ls|cat|head|tail|wc|grep|rg|find|jq|sed -n|sort|uniq|diff)( |$)'
  for seg in "${segments[@]}"; do
    s=$(sed -E 's/^[[:space:]]+//; s/[[:space:]]+$//' <<<"$seg")
    [[ -z "$s" ]] && continue
    if [[ "$s" == *">"* ]] || ! [[ "$s" =~ $allowed ]]; then
      deny AP-GUARD-006 "reviewer agents run only read and test commands; '$s' is not one. Record what you would check as a suggested check in the finding."
    fi
  done
fi

has() { grep -Eq -- "$1" <<<"$flat"; }

git_re='(^|[[:space:];|&(])git([[:space:]]+-C[[:space:]]+[^[:space:]]+|[[:space:]]+-c[[:space:]]+[^[:space:]]+)*[[:space:]]+'

# Skipping hooks.
if has "${git_re}[a-z-]+.*--no-verify"; then
  deny AP-GUARD-001 "--no-verify skips the hooks that check this change. Fix what the hook reports; if the hook itself is wrong, set status QUESTION and say so in the report."
fi
for seg in "${segments[@]}"; do
  if [[ "$seg" =~ ${git_re}commit([[:space:]].*)?$ ]]; then
    read -ra words <<<"${BASH_REMATCH[0]}"
    for w in "${words[@]}"; do
      if [[ "$w" =~ ^-[a-zA-Z]*n[a-zA-Z]*$ ]]; then
        deny AP-GUARD-001 "git commit $w skips the pre-commit hooks. Commit without it and fix what the hooks report."
      fi
    done
  fi
done
if has '(^|[[:space:];])LEFTHOOK=(0|false)([[:space:]]|$)' || has 'LEFTHOOK_EXCLUDE=' || has 'core\.hooksPath'; then
  deny AP-GUARD-001 "turning off git hooks (LEFTHOOK=0, LEFTHOOK_EXCLUDE, core.hooksPath) skips the checks of this change. Run the commands with the hooks on."
fi

# Force push.
for seg in "${segments[@]}"; do
  if [[ "$seg" =~ ${git_re}push([[:space:]].*)?$ ]]; then
    read -ra words <<<"${BASH_REMATCH[0]}"
    for w in "${words[@]}"; do
      if [[ "$w" == --force* || "$w" == --mirror || "$w" == +* || "$w" =~ ^-[a-zA-Z]*f[a-zA-Z]*$ ]]; then
        deny AP-GUARD-002 "force push rewrites published history and invalidates review. Push new commits on top; if history must be rewritten, ask the owner."
      fi
    done
  fi
done

# Approving, merging and credentials.
if has '(^|[[:space:];|&(])gh[[:space:]]+pr[[:space:]]+(review|merge)([[:space:]]|$)'; then
  deny AP-GUARD-003 "approving and merging pull requests is the owner's decision. Set status DONE in the report and stop; CI and the owner do the rest."
fi
if has '(^|[[:space:];|&(])gh[[:space:]]+api([[:space:]]|$)' &&
   has '(/reviews|/merge([^a-z]|$)|/merges|mergePullRequest|addPullRequestReview|submitPullRequestReview|enablePullRequestAutoMerge|approvePullRequest|dismissPullRequestReview|/rulesets|/protection)'; then
  deny AP-GUARD-003 "this gh api call reviews, merges or changes branch protection, which only the owner does. Set status DONE in the report and stop."
fi
if has '(^|[[:space:];|&(])gh[[:space:]]+auth([[:space:]]|$)' ||
   has '(^|[[:space:];|&(])security[[:space:]]+(find-generic-password|find-internet-password|find-certificate|dump-keychain|export|unlock-keychain)' ||
   has 'git[[:space:]]+credential[[:space:]]+(fill|approve|reject)' ||
   has '\.config/gh/hosts\.yml' || has 'git-credential-osxkeychain'; then
  deny AP-GUARD-004 "credentials and the keychain belong to the owner. If a command needs authentication, set status BLOCKED and say which access is missing."
fi

# Trust file, plugin data and settings.
if has '\.config/agent-proof/' || has 'disableAllHooks' || has 'allowManagedHooksOnly'; then
  deny AP-GUARD-005 "the trust file, agent-proof settings in ~/.config/agent-proof and hook settings are changed only by the owner. Ask the owner if hooks should be off for this worktree."
fi

# Golden file and snapshot updates.
if has '(^|[[:space:];|&(])go[[:space:]]+test([[:space:]].*)?[[:space:]]-?-update(=[a-z]+)?([[:space:]]|$)' ||
   has '(vitest|jest)([[:space:]].*)?[[:space:]](-u|--update|--updateSnapshot)([[:space:]]|$)' ||
   has '(^|[[:space:];|&(])(npm|pnpm|yarn)[[:space:]]+(run[[:space:]]+)?test[[:space:]].*--[[:space:]].*(-u|--update|--updateSnapshot)([[:space:]]|$)' ||
   has '(UPDATE_GOLDEN|UPDATE_SNAPSHOTS|GOLDEN_UPDATE)=(1|true)'; then
  deny AP-TEST-009 "updating golden files or snapshots rewrites the expected output to whatever the code does now. If the expected output must change, explain why under needsApproval in the report and leave the update to the owner."
fi

# Writes to files: collect targets, then ask the CLI which are gate or golden.
targets=()
prefix_re='^([A-Za-z_][A-Za-z0-9_]*=.*|sudo|env|command|nice|nohup|time|xargs)$'
redirect_re='(^|[^0-9&<>-])[0-9]*[&]?[>][>]?[[:space:]]*([^[:space:]>&][^[:space:]]*)'
for seg in "${segments[@]}"; do
  # Redirections: > file, >> file, &> file, 2> file.
  rest=$seg
  while [[ "$rest" =~ $redirect_re ]]; do
    t=${BASH_REMATCH[2]}
    case "$t" in /dev/*) ;; *) targets+=("$t") ;; esac
    rest=${rest#*"${BASH_REMATCH[0]}"}
  done
  read -ra words <<<"$seg"
  # Drop leading variable assignments and wrappers.
  while [[ "${#words[@]}" -gt 0 ]] && [[ "${words[0]}" =~ $prefix_re ]]; do
    words=("${words[@]:1}")
  done
  [[ "${#words[@]}" -gt 0 ]] || continue
  prog=${words[0]##*/}
  args=("${words[@]:1}")
  nonopt=()
  for w in ${args[@]+"${args[@]}"}; do
    case "$w" in -*|Q|'>'*|*'>') ;; *) nonopt+=("$w") ;; esac
  done
  case "$prog" in
    sed|gsed|perl|ruby)
      inplace=no
      for w in "${args[@]}"; do [[ "$w" =~ ^-[a-zA-Z]*i ]] && inplace=yes; done
      [[ "$inplace" = yes ]] && targets+=("${nonopt[@]}")
      ;;
    tee|rm|unlink|truncate|shred)
      targets+=("${nonopt[@]}")
      ;;
    cp|mv|install|ln|rsync)
      [[ "${#nonopt[@]}" -gt 0 ]] && targets+=("${nonopt[${#nonopt[@]}-1]}")
      [[ "$prog" = mv ]] && targets+=("${nonopt[@]}")
      ;;
    dd)
      for w in "${args[@]}"; do [[ "$w" == of=* ]] && targets+=("${w#of=}"); done
      ;;
    git)
      sub=""
      for w in "${args[@]}"; do
        if [[ -z "$sub" ]]; then
          case "$w" in -*) continue ;; *) ;; esac
          sub=$w
          continue
        fi
        [[ "$w" = "--" ]] && continue
        case "$sub" in
          checkout|restore|rm|mv)
            case "$w" in -*) ;; *) targets+=("$w") ;; esac ;;
          *) ;;
        esac
      done
      ;;
    *) ;;
  esac
done

for t in "${targets[@]}"; do
  if reason=$(local_protected "$t"); then
    deny AP-GUARD-005 "$t: $reason."
  fi
done

if [[ "${#targets[@]}" -gt 0 ]]; then
  if ! hits=$(classify "${targets[@]}"); then
    first=$(head -n1 <<<"$hits")
    IFS=$'\t' read -r rule kind path <<<"$first"
    if [[ "$kind" = golden ]]; then
      deny "$rule" "this command rewrites $path, a golden or snapshot file. Expected output changes need the owner's approval: describe the change under needsApproval in the report."
    fi
    deny "$rule" "this command writes $path, a gate file. Gate changes need the owner's approval in CI: list the change you need under needsApproval in the report, set status QUESTION and stop."
  fi
fi

exit 0

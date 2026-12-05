#!/usr/bin/env bash
# SessionStart hook: in a trusted worktree, makes sure the agent-proof CLI of
# the plugin's version is installed in ${CLAUDE_PLUGIN_DATA} and verified with
# `gh attestation verify` (same identity as CI), copies it to
# .agent-proof/bin in the worktree and puts that directory on the Bash PATH,
# adds the policy digest (`agent-proof digest`) to the session context, and
# warns when Claude Code is too old for the fail-closed guard. In an
# untrusted worktree it prints one line saying the hooks are off. With a dev
# binary named in AGENT_PROOF_DEV_BIN or ~/.config/agent-proof/dev-bin
# (evals, local builds) it uses that binary instead, skips the download and
# says so.
#
# It never blocks the session; a failure is reported to the user, and the
# guard then blocks edits until a verified CLI is installed.
#
# Written for bash 3.2 (macOS /bin/bash).
set -o pipefail

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
# shellcheck source=plugin/hooks/lib.sh
. "$here/lib.sh"

input=$(cat)
cwd=$(jq -r '.cwd // empty' <<<"$input")

root=$(ap_repo_root "${cwd:-.}") || exit 0

if ! ap_trusted "$root"; then
  jq -cn --arg m "agent-proof: hooks are off here; $root with its origin remote is not listed in ~/.config/agent-proof/trusted." \
    '{systemMessage: $m}'
  exit 0
fi

messages=()

if command -v claude >/dev/null 2>&1; then
  cc_version=$(claude --version 2>/dev/null | sed -nE 's/^([0-9]+\.[0-9]+\.[0-9]+).*/\1/p' | head -n1)
  if [[ -n "$cc_version" ]] && ap_version_lt "$cc_version" "$AP_MIN_CLAUDE_CODE"; then
    messages+=("Claude Code $cc_version is older than $AP_MIN_CLAUDE_CODE: the guard cannot fail closed (onFailure), so a crashed or slow guard lets the action through. Update Claude Code.")
  fi
fi

version=$(ap_plugin_version)
if ap_dev_bin; then
  if bin=$(ap_verified_bin); then
    messages+=("a dev binary is named (AGENT_PROOF_DEV_BIN or ~/.config/agent-proof/dev-bin): the hooks use the unverified CLI $bin instead of the release v$version.")
  else
    bin=""
    messages+=("the dev binary $AP_DEV_BIN (AGENT_PROOF_DEV_BIN or ~/.config/agent-proof/dev-bin) is not an absolute path to an executable file. The guard blocks edits until it is fixed or removed.")
  fi
elif ! bin=$(ap_verified_bin); then
  if err=$(ap_install 2>&1 >/dev/null); then
    bin=$(ap_verified_bin)
  else
    bin=""
    messages+=("could not install a verified CLI v$version: $(printf '%s' "$err" | tail -n1). The guard blocks edits until it is installed; check \`gh auth status\` and start a new session.")
  fi
fi

context=""
if [[ -n "$bin" ]]; then
  # The copy goes into the project, not a link into ${CLAUDE_PLUGIN_DATA}:
  # a sandboxed Bash cannot read the Claude configuration directory and does
  # not have CLAUDE_PLUGIN_DATA set. The guard denies writes to this
  # directory, and git ignores it through .git/info/exclude.
  if err=$(ap_install_copy "$root" "$bin" 2>&1); then
    if [[ -n "${CLAUDE_ENV_FILE:-}" ]]; then
      # shellcheck disable=SC2016 # $PATH must stay literal: it expands when Claude Code sources the file
      printf 'export PATH="%s:$PATH"\n' "$root/$AP_LOCAL_BIN" >> "$CLAUDE_ENV_FILE"
    fi
  else
    messages+=("could not copy the CLI to $root/$AP_LOCAL_BIN ($err), so it is not on the agent's PATH; the hooks still use $bin.")
  fi
  context="agent-proof $version is active in this worktree; its CLI is on the PATH as \`agent-proof\`. Start a new task with \`agent-proof task start <brief>\`; it writes the acceptance report to .agent-proof/report.md, which you edit with Write and Edit (\`agent-proof report template\` prints every field with a note). When the report status is DONE, the Stop hook runs \`agent-proof gate\`; the local gate does not need commit and ci, which CI adds. Publish the report with \`agent-proof report push\`. CI decides whether the pull request can be merged."
  # The digest (policy, mode, limits and the rules for this repository's
  # languages) saves the agent from reading the whole policy and rulebook.
  # A failing digest only leaves it out.
  if digest=$("$bin" digest -C "$root" 2>/dev/null) && [[ -n "$digest" ]]; then
    context="$context

$digest"
  fi
fi

msg=""
if [[ "${#messages[@]}" -gt 0 ]]; then
  msg="agent-proof: ${messages[*]}"
fi

jq -cn --arg m "$msg" --arg c "$context" '
  (if $m != "" then {systemMessage: $m} else {} end) +
  (if $c != "" then {hookSpecificOutput: {hookEventName: "SessionStart", additionalContext: $c}} else {} end)'
exit 0

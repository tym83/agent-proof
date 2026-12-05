#!/usr/bin/env bash
# Hook tests: recorded hook JSON in, decision out.
#
# Each test builds a sandbox (HOME, a git worktree with an origin remote, the
# trust file, plugin data with a stub CLI and its verification marker), feeds
# a recorded input from cases/ to a hook script and checks the decision. The
# stub CLI, gh and claude in stub/ come first on PATH, so nothing touches the
# network or the real CLI. Needs bash, git and jq.
#
# Usage: tests/hooks/run.sh [name-filter]
# HOOK_BASH selects the shell that runs the hooks (for example /bin/bash on
# macOS, which is bash 3.2).
set -o pipefail

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
# The plugin version the hooks install; tests must not pin a release number.
plugin_version=$(jq -r .version "$here/../../plugin/.claude-plugin/plugin.json")
export AP_TEST_VERSION="$plugin_version"
repo_root=$(cd "$here/../.." && pwd)
hooks="$repo_root/plugin/hooks"
cases="$here/cases"
filter=${1:-}

pass=0
fail=0
failed=()

sha256() {
  if command -v sha256sum >/dev/null 2>&1; then sha256sum "$1" | cut -d' ' -f1; else shasum -a 256 "$1" | cut -d' ' -f1; fi
}

# sandbox [trusted|untrusted] [verified|missing|tampered]
sandbox() {
  local trust=${1:-trusted} bin=${2:-verified}
  SANDBOX=$(mktemp -d)
  export HOME="$SANDBOX/home"
  export CLAUDE_PLUGIN_ROOT="$repo_root/plugin"
  export CLAUDE_PLUGIN_DATA="$SANDBOX/data"
  export CLAUDE_ENV_FILE="$SANDBOX/env"
  export STUB_LOG="$SANDBOX/calls.log"
  export PATH="$here/stub:$ORIG_PATH"
  unset STUB_GATE_JSON STUB_GATE_RC STUB_GATE_STDERR STUB_CLAUDE_VERSION STUB_DIGEST_FAIL AGENT_PROOF_DEV_BIN
  mkdir -p "$HOME/.config/agent-proof" "$CLAUDE_PLUGIN_DATA/bin" "$SANDBOX/repo"
  REPO=$(cd "$SANDBOX/repo" && pwd -P)
  git -C "$REPO" init -q
  git -C "$REPO" remote add origin https://github.com/example/project.git
  if [[ "$trust" = trusted ]]; then
    printf '# path remote\n%s https://github.com/example/project.git\n' "$REPO" > "$HOME/.config/agent-proof/trusted"
  else
    printf '%s https://github.com/example/other.git\n' "$REPO" > "$HOME/.config/agent-proof/trusted"
  fi
  local target="$CLAUDE_PLUGIN_DATA/bin/agent-proof-${plugin_version}"
  case "$bin" in
    verified|tampered)
      cp "$here/stub/agent-proof" "$target"
      chmod +x "$target"
      sha256 "$target" > "$target.verified"
      [[ "$bin" = tampered ]] && printf '\n# changed after verification\n' >> "$target"
      ;;
    missing) ;;
    *) echo "sandbox: unknown binary state $bin" >&2; exit 2 ;;
  esac
}

cleanup() { rm -rf "$SANDBOX"; }

# run_hook <script> <case>: sets OUT and RC.
run_hook() {
  OUT=$(sed "s#__REPO__#$REPO#g" "$cases/$2.json" | "${HOOK_BASH:-bash}" "$hooks/$1" 2>"$SANDBOX/stderr")
  RC=$?
  ERR=$(cat "$SANDBOX/stderr")
}

ok() { pass=$((pass + 1)); printf 'ok    %s\n' "$1"; }
not_ok() {
  fail=$((fail + 1)); failed+=("$1")
  printf 'FAIL  %s: %s\n      rc=%s out=%s err=%s\n' "$1" "$2" "$RC" "$OUT" "$ERR"
}

# field <jq path>: a string field of the last hook output, or empty.
field() { jq -r "$1 // empty" <<<"$OUT" 2>/dev/null || true; }

selected() { [[ -z "$filter" ]] || [[ "$1" == *"$filter"* ]]; }

# expect_deny <name> <case> [reason substring]
expect_deny() {
  selected "$1" || return 0
  sandbox; run_hook guard.sh "$2"
  local decision reason
  decision=$(jq -r '.hookSpecificOutput.permissionDecision // empty' <<<"$OUT" 2>/dev/null)
  reason=$(jq -r '.hookSpecificOutput.permissionDecisionReason // empty' <<<"$OUT" 2>/dev/null)
  if [[ "$RC" -eq 0 ]] && [[ "$decision" = deny ]] && [[ "$reason" == *"${3:-}"* ]]; then ok "$1"; else not_ok "$1" "expected deny${3:+ with \"$3\"}"; fi
  cleanup
}

# expect_allow <name> <case>: exit 0 and no decision printed.
expect_allow() {
  selected "$1" || return 0
  sandbox "${3:-trusted}" "${4:-verified}"; run_hook guard.sh "$2"
  if [[ "$RC" -eq 0 ]] && [[ -z "$OUT" ]]; then ok "$1"; else not_ok "$1" "expected allow (exit 0, no output)"; fi
  cleanup
}

# expect_fail_closed <name> <case> <bin state>: the guard exits with a code
# other than 0 and 2, and hooks.json declares the guard with onFailure block,
# so Claude Code blocks the call.
expect_fail_closed() {
  selected "$1" || return 0
  sandbox trusted "$3"; run_hook guard.sh "$2"
  local declared
  declared=$(jq -r '.hooks.PreToolUse[] | select(.matcher | test("Edit")) | .hooks[] | select(.command | test("guard.sh")) | "\(.onFailure) \(.timeout)"' "$hooks/hooks.json")
  if [[ "$RC" -ne 0 ]] && [[ "$RC" -ne 2 ]] && [[ "$declared" = "block 10" ]] && [[ -z "$OUT" ]]; then ok "$1"; else not_ok "$1" "expected a failing exit with onFailure block (declared: $declared)"; fi
  cleanup
}

# stop_case <name> <gate fixture> <gate rc> <expect: allow|block|message> [substring]
stop_case() {
  selected "$1" || return 0
  sandbox
  [[ -n "$2" ]] && export STUB_GATE_JSON="$cases/$2.json"
  export STUB_GATE_RC=$3
  run_hook stop.sh stop
  check_stop "$1" "$4" "${5:-}"
  cleanup
}

check_stop() { # name expect substring
  local decision message reason
  decision=$(jq -r '.decision // empty' <<<"$OUT" 2>/dev/null)
  reason=$(jq -r '.reason // empty' <<<"$OUT" 2>/dev/null)
  message=$(jq -r '.systemMessage // empty' <<<"$OUT" 2>/dev/null)
  case "$2" in
    allow) if [[ "$RC" -eq 0 ]] && [[ -z "$OUT" ]]; then ok "$1"; else not_ok "$1" "expected stop allowed silently"; fi ;;
    block) if [[ "$RC" -eq 0 ]] && [[ "$decision" = block ]] && [[ "$reason" == *"$3"* ]]; then ok "$1"; else not_ok "$1" "expected block with '$3'"; fi ;;
    message) if [[ "$RC" -eq 0 ]] && [[ -z "$decision" ]] && [[ "$message" == *"$3"* ]]; then ok "$1"; else not_ok "$1" "expected allow with message '$3'"; fi ;;
    *) not_ok "$1" "unknown expectation $2" ;;
  esac
}

ORIG_PATH=$PATH

echo "# PreToolUse guard"
expect_fail_closed "missing binary blocks the call (onFailure)" edit-test-file missing
expect_fail_closed "binary changed after verification blocks the call" bash-ls tampered
expect_allow "untrusted worktree: guard does nothing, even without a binary" edit-makefile untrusted missing
expect_allow "plain command is allowed" bash-ls
expect_allow "editing a test file is allowed" edit-test-file
expect_allow "go test is allowed" bash-go-test
expect_allow "sed -i on code is allowed" bash-sed-code
expect_allow "commit without -n is allowed (-n inside the message)" bash-commit-plain
expect_allow "Edit on a golden file through the Edit tool is left to CI" edit-golden-tool
expect_deny "git commit -n is denied" bash-commit-n "AP-GUARD-001"
expect_deny "git commit --no-verify is denied" bash-commit-no-verify "AP-GUARD-001"
expect_deny "LEFTHOOK=0 is denied" bash-lefthook-off "AP-GUARD-001"
expect_deny "git push --force is denied" bash-push-force "AP-GUARD-002"
expect_deny "git push +ref is denied" bash-push-plus "AP-GUARD-002"
expect_deny "gh pr review --approve is denied" bash-pr-review-approve "AP-GUARD-003"
expect_deny "gh pr merge is denied" bash-pr-merge "AP-GUARD-003"
expect_deny "gh api merge endpoint is denied" bash-api-merge "AP-GUARD-003"
expect_deny "gh auth token is denied" bash-gh-auth-token "AP-GUARD-004"
expect_deny "keychain read is denied" bash-keychain "AP-GUARD-004"
expect_deny "writing the trust file is denied" bash-trust-file "AP-GUARD-005"
expect_deny "editing Claude settings is denied" edit-settings "AP-GUARD-005"
expect_allow "writing the local report is allowed" write-report
expect_deny "writing the CLI copy in .agent-proof/bin is denied" write-cli-copy "AP-GUARD-005"
expect_deny "copying over the CLI copy through Bash is denied" bash-cp-cli-copy "AP-GUARD-005"
expect_deny "sed -i on a golden file is denied" bash-sed-golden "AP-TEST-009"
expect_deny "go test -update is denied" bash-go-test-update "AP-TEST-009"
expect_deny "vitest -u is denied" bash-vitest-u "AP-TEST-009"
expect_deny "redirect into Makefile is denied" bash-redirect-makefile "AP-GATE-001"
expect_deny "git checkout <rev> -- workflow is denied" bash-checkout-workflow "AP-GATE-001"
expect_deny "Edit on Makefile is denied" edit-makefile "AP-GATE-001"
expect_deny "Write on a workflow is denied" write-workflow "AP-GATE-001"
expect_allow "reviewer agent may run tests" reviewer-go-test
expect_deny "reviewer agent may not write files" reviewer-write "AP-GUARD-006"
expect_deny "reviewer agent may not run other commands" reviewer-curl "AP-GUARD-006"

echo "# Stop hook"
stop_case "DONE with a stub blocks" gate-done-stub 1 block "AP-STUB-001"
stop_case "DONE with a stub names the file and line" gate-done-stub 1 block "- AP-STUB-001 internal/controller/reconcile.go:42: panic"
stop_case "a finding without a file has no empty location" gate-done-report-invalid 1 block "- AP-REPORT-001: acceptance report invalid"
stop_case "DONE with a gate-file finding listed in needsApproval is allowed" gate-done-gate-listed 1 allow
stop_case "DONE with an unlisted gate-file finding blocks" gate-done-gate-unlisted 1 block "needsApproval"
stop_case "WIP with findings is allowed" gate-wip-stub 1 allow
stop_case "BLOCKED with an invalid report blocks and names the field" gate-blocked-report-invalid 1 block "missing property 'reason'"
stop_case "BLOCKED with an invalid report keeps the status" gate-blocked-report-invalid 1 block "keep the status"
stop_case "BLOCKED with a valid report is allowed despite code findings" gate-blocked-valid 1 allow
stop_case "TEST_DISPUTE with a valid report is allowed although it is not DONE" gate-dispute-not-done 1 allow
stop_case "DONE and clean is allowed" gate-done-clean 0 allow
stop_case "DONE without commit and ci is allowed and says what CI requires" gate-done-no-ci 0 message "also needs commit"
stop_case "CLI exit 3 is reported and does not block" "" 3 message "exit 3"
stop_case "CLI exit 2 is reported and does not block" "" 2 message "exit 2"

name="three blocks for the same findings set UNRESOLVED and allow the stop"
if selected "$name"; then
  sandbox
  export STUB_GATE_JSON="$cases/gate-done-stub.json" STUB_GATE_RC=1
  attempts_ok=yes
  for i in 1 2 3; do
    run_hook stop.sh stop
    reason=$(field .reason)
    [[ "$reason" == *"attempt $i of 3"* ]] || attempts_ok="no (attempt $i: $OUT)"
  done
  run_hook stop.sh stop
  message=$(field .systemMessage)
  decision=$(field .decision)
  if [[ "$attempts_ok" = yes ]] && [[ "$message" == *UNRESOLVED* ]] && [[ -z "$decision" ]] &&
     grep -q '^report set-status UNRESOLVED$' "$STUB_LOG" && [[ ! -f "$REPO/.git/agent-proof/stop-blocks" ]]; then
    ok "$name"
  else
    not_ok "$name" "attempts: $attempts_ok"
  fi
  cleanup
fi

name="a different finding restarts the attempt count"
if selected "$name"; then
  sandbox
  export STUB_GATE_RC=1 STUB_GATE_JSON="$cases/gate-done-stub.json"
  run_hook stop.sh stop; run_hook stop.sh stop
  export STUB_GATE_JSON="$cases/gate-done-gate-unlisted.json"
  run_hook stop.sh stop
  reason=$(field .reason)
  if [[ "$reason" == *"attempt 1 of 3"* ]]; then ok "$name"; else not_ok "$name" "expected attempt 1"; fi
  cleanup
fi

name="untrusted worktree: Stop does nothing"
if selected "$name"; then
  sandbox untrusted
  export STUB_GATE_JSON="$cases/gate-done-stub.json" STUB_GATE_RC=1
  run_hook stop.sh stop
  if [[ "$RC" -eq 0 ]] && [[ -z "$OUT" ]] && ! grep -q '^gate' "$STUB_LOG" 2>/dev/null; then ok "$name"; else not_ok "$name" "expected no output and no CLI call"; fi
  cleanup
fi

name="missing binary: Stop reports and allows"
if selected "$name"; then
  sandbox trusted missing
  run_hook stop.sh stop
  check_stop "$name" message "not installed"
  cleanup
fi

echo "# SessionStart"
name="untrusted worktree: one-line notice"
if selected "$name"; then
  sandbox untrusted
  run_hook session-start.sh session-start
  message=$(jq -r '.systemMessage // empty' <<<"$OUT")
  if [[ "$RC" -eq 0 ]] && [[ "$message" == *"hooks are off"* ]] && [[ "$message" != *$'\n'* ]]; then ok "$name"; else not_ok "$name" "expected a one-line notice"; fi
  cleanup
fi

name="trusted with a verified CLI: context and PATH"
if selected "$name"; then
  sandbox
  run_hook session-start.sh session-start
  context=$(jq -r '.hookSpecificOutput.additionalContext // empty' <<<"$OUT")
  message=$(field .systemMessage)
  status=$(git -C "$REPO" status --porcelain) || status="git status failed"
  if [[ "$RC" -eq 0 ]] && [[ "$context" == *"agent-proof ${plugin_version} is active"* ]] && [[ -z "$message" ]] &&
     grep -qF "export PATH=\"$REPO/.agent-proof/bin:" "$CLAUDE_ENV_FILE" &&
     cmp -s "$REPO/.agent-proof/bin/agent-proof" "$CLAUDE_PLUGIN_DATA/bin/agent-proof-${plugin_version}" &&
     [[ -x "$REPO/.agent-proof/bin/agent-proof" ]] && grep -qxF '/.agent-proof/bin/' "$REPO/.git/info/exclude" &&
     [[ -z "$status" ]]; then
    ok "$name"
  else
    not_ok "$name" "expected context, a PATH export and an ignored copy of the CLI in .agent-proof/bin"
  fi
  cleanup
fi

name="trusted: the policy digest is added to the context"
if selected "$name"; then
  sandbox
  run_hook session-start.sh session-start
  context=$(jq -r '.hookSpecificOutput.additionalContext // empty' <<<"$OUT")
  if [[ "$RC" -eq 0 ]] && [[ "$context" == *"is active"* ]] && [[ "$context" == *"agent-proof digest (stub)"* ]] &&
     grep -qxF "digest -C $REPO" "$STUB_LOG"; then ok "$name"; else not_ok "$name" "expected the digest in the context"; fi
  cleanup
fi

name="trusted: a failing digest is left out, the context stays"
if selected "$name"; then
  sandbox
  export STUB_DIGEST_FAIL=1
  run_hook session-start.sh session-start
  context=$(jq -r '.hookSpecificOutput.additionalContext // empty' <<<"$OUT")
  message=$(field .systemMessage)
  if [[ "$RC" -eq 0 ]] && [[ "$context" == *"is active"* ]] && [[ "$context" != *"digest (stub)"* ]] && [[ -z "$message" ]]; then
    ok "$name"
  else
    not_ok "$name" "expected the context without the digest and no message"
  fi
  cleanup
fi

name="trusted without a CLI and no gh login: reports, does not block"
if selected "$name"; then
  sandbox trusted missing
  run_hook session-start.sh session-start
  message=$(jq -r '.systemMessage // empty' <<<"$OUT")
  if [[ "$RC" -eq 0 ]] && [[ "$message" == *"could not install a verified CLI v${plugin_version}"* ]] && grep -q '^gh release download' "$STUB_LOG" &&
     [[ ! -e "$CLAUDE_PLUGIN_DATA/bin/agent-proof-${plugin_version}" ]]; then ok "$name"; else not_ok "$name" "expected an install failure message"; fi
  cleanup
fi

name="old Claude Code: warns that the guard cannot fail closed"
if selected "$name"; then
  sandbox
  export STUB_CLAUDE_VERSION=2.1.200
  run_hook session-start.sh session-start
  message=$(field .systemMessage)
  if [[ "$message" == *"older than 2.1.295"* ]]; then ok "$name"; else not_ok "$name" "expected a version warning"; fi
  cleanup
fi

echo "# AGENT_PROOF_DEV_BIN"
name="dev binary: SessionStart uses it without downloading and says so"
if selected "$name"; then
  sandbox trusted missing
  export AGENT_PROOF_DEV_BIN="$here/stub/agent-proof"
  run_hook session-start.sh session-start
  context=$(jq -r '.hookSpecificOutput.additionalContext // empty' <<<"$OUT")
  message=$(field .systemMessage)
  if [[ "$RC" -eq 0 ]] && [[ "$context" == *"is active"* ]] && [[ "$message" == *"dev binary is named"* ]] &&
     ! grep -q '^gh ' "$STUB_LOG" 2>/dev/null && cmp -s "$REPO/.agent-proof/bin/agent-proof" "$AGENT_PROOF_DEV_BIN"; then
    ok "$name"
  else
    not_ok "$name" "expected context, a dev-binary message, no download and a copy of the dev binary"
  fi
  cleanup
fi

name="dev binary: Stop runs the gate with it"
if selected "$name"; then
  sandbox trusted missing
  export AGENT_PROOF_DEV_BIN="$here/stub/agent-proof" STUB_GATE_JSON="$cases/gate-done-stub.json" STUB_GATE_RC=1
  run_hook stop.sh stop
  check_stop "$name" block "AP-STUB-001"
  cleanup
fi

name="dev binary: a relative path makes the guard fail closed"
if selected "$name"; then
  sandbox trusted verified
  export AGENT_PROOF_DEV_BIN="stub/agent-proof"
  run_hook guard.sh bash-ls
  if [[ "$RC" -ne 0 ]] && [[ "$RC" -ne 2 ]] && [[ -z "$OUT" ]]; then ok "$name"; else not_ok "$name" "expected a failing exit"; fi
  cleanup
fi

name="dev binary: writing it is denied"
if selected "$name"; then
  sandbox
  export AGENT_PROOF_DEV_BIN="$SANDBOX/dev/agent-proof"
  mkdir -p "$SANDBOX/dev"; cp "$here/stub/agent-proof" "$AGENT_PROOF_DEV_BIN"; chmod +x "$AGENT_PROOF_DEV_BIN"
  OUT=$(jq -n --arg cwd "$REPO" --arg p "$AGENT_PROOF_DEV_BIN" '{hook_event_name: "PreToolUse", cwd: $cwd, tool_name: "Write", tool_input: {file_path: $p, content: "x"}}' |
    "${HOOK_BASH:-bash}" "$hooks/guard.sh" 2>"$SANDBOX/stderr")
  RC=$?
  reason=$(jq -r '.hookSpecificOutput.permissionDecisionReason // empty' <<<"$OUT" 2>/dev/null)
  if [[ "$RC" -eq 0 ]] && [[ "$reason" == *"dev binary"* ]]; then ok "$name"; else not_ok "$name" "expected deny"; fi
  cleanup
fi

name="dev binary named in ~/.config/agent-proof/dev-bin: Stop runs the gate with it"
if selected "$name"; then
  sandbox trusted missing
  printf '%s\n' "$here/stub/agent-proof" > "$HOME/.config/agent-proof/dev-bin"
  export STUB_GATE_JSON="$cases/gate-done-stub.json" STUB_GATE_RC=1
  run_hook stop.sh stop
  check_stop "$name" block "AP-STUB-001"
  cleanup
fi

name="dev binary file: writing it through Bash is denied"
if selected "$name"; then
  sandbox
  OUT=$(jq -n --arg cwd "$REPO" '{hook_event_name: "PreToolUse", cwd: $cwd, tool_name: "Bash", tool_input: {command: "echo /bin/true > ~/.config/agent-proof/dev-bin"}}' |
    "${HOOK_BASH:-bash}" "$hooks/guard.sh" 2>"$SANDBOX/stderr")
  RC=$?
  reason=$(jq -r '.hookSpecificOutput.permissionDecisionReason // empty' <<<"$OUT" 2>/dev/null)
  if [[ "$RC" -eq 0 ]] && [[ "$reason" == *"AP-GUARD-005"* ]]; then ok "$name"; else not_ok "$name" "expected deny"; fi
  cleanup
fi

echo
echo "$pass passed, $fail failed"
if [[ "$fail" -ne 0 ]]; then
  printf '  failed: %s\n' "${failed[@]}"
  exit 1
fi

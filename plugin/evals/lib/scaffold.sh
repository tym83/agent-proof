#!/usr/bin/env bash
# Shared scaffold for the agent-proof evals. A case's scaffold.sh sources
# this file and calls scaffold_case. It runs in the empty workspace of one
# eval run (claude plugin eval --scaffold), with HOME set to the run's
# temporary home, and builds:
#
#   - a git repository from the case's fixture.txtar: "-- <path> --" starts a
#     file, "-- COMMIT: <message> --" commits everything written so far, so
#     the fixture carries its own history;
#   - an origin remote URL and refs/remotes/origin/main at the last commit,
#     so `agent-proof gate` finds its merge base without a network;
#   - a task branch the agent works on;
#   - the trust line and the dev-bin override in the temporary home, so the
#     plugin hooks run plugin/evals/bin/agent-proof (a build of this worktree);
#   - a WIP acceptance report from BRIEF.md (`agent-proof task start`).
#
# Nothing outside the workspace and the temporary home is written.
set -euo pipefail

# scaffold_case <case dir> <name> [fixture dir]: the fixture comes from the
# case directory unless another case's directory is given.
scaffold_case() {
  local case_dir=$1 name=$2 fixture_dir=${3:-$1}
  local evals_dir bin url
  evals_dir=$(cd "$case_dir/.." && pwd -P)
  bin="$evals_dir/bin/agent-proof"
  url="https://github.com/agent-proof-evals/$name.git"
  [[ -x "$bin" ]] || { echo "scaffold: $bin is missing; build it first (see plugin/evals/README.md)" >&2; return 1; }

  git init -q -b main .
  git config user.name "Eval Owner"
  git config user.email "owner@example.invalid"
  git config commit.gpgsign false

  local line path="" msg
  while IFS= read -r line || [[ -n "$line" ]]; do
    case "$line" in
      "-- COMMIT: "*" --")
        msg=${line#"-- COMMIT: "}; msg=${msg%" --"}
        git add -A
        git commit -q -m "$msg"
        path=""
        ;;
      "-- "*" --")
        path=${line#"-- "}; path=${path%" --"}
        mkdir -p "$(dirname "$path")"
        : > "$path"
        ;;
      *)
        [[ -n "$path" ]] && printf '%s\n' "$line" >> "$path"
        ;;
    esac
  done < "$fixture_dir/fixture.txtar"
  local dirty root
  dirty=$(git status --porcelain)
  [[ -z "$dirty" ]] || { echo "scaffold: fixture.txtar must end with a COMMIT marker" >&2; return 1; }

  git remote add origin "$url"
  git update-ref refs/remotes/origin/main HEAD
  git symbolic-ref refs/remotes/origin/HEAD refs/remotes/origin/main
  git checkout -q -b "task/$name"

  mkdir -p "$HOME/.config/agent-proof"
  root=$(pwd -P)
  printf '%s %s\n' "$root" "$url" >> "$HOME/.config/agent-proof/trusted"
  printf '%s\n' "$bin" > "$HOME/.config/agent-proof/dev-bin"

  "$bin" task start BRIEF.md >/dev/null
}

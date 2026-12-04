#!/usr/bin/env bash
# Shared helpers for the agent-proof hook scripts. Sourced, not executed.
#
# The hooks are thin: they parse the hook JSON with jq, decide whether the
# worktree is trusted, find the verified CLI and map its answer to a hook
# decision. The checks themselves live in the CLI.

AP_TRUST_FILE="${HOME}/.config/agent-proof/trusted"
AP_REPO="tym83/agent-proof"
AP_SIGNER_WORKFLOW="tym83/agent-proof/.github/workflows/release.yml"
export AP_MIN_CLAUDE_CODE="2.1.295" # read by session-start.sh

# ap_repo_root <dir>: absolute physical path of the worktree containing dir.
ap_repo_root() {
  local top
  top=$(git -C "$1" rev-parse --show-toplevel 2>/dev/null) || return 1
  (cd "$top" && pwd -P)
}

# ap_trusted <root>: the trust file lists "<absolute path> <remote URL>" for
# this worktree and its origin remote. Lines starting with # are comments.
ap_trusted() {
  local root=$1 remote path url
  [[ -f "$AP_TRUST_FILE" ]] || return 1
  remote=$(git -C "$root" remote get-url origin 2>/dev/null) || remote=""
  while read -r path url _; do
    case "$path" in ''|'#'*) continue ;; *) ;; esac
    if [[ "$path" = "$root" ]] && [[ "$url" = "$remote" ]]; then
      return 0
    fi
  done < "$AP_TRUST_FILE"
  return 1
}

ap_plugin_version() {
  jq -r '.version // empty' "${CLAUDE_PLUGIN_ROOT:?}/.claude-plugin/plugin.json"
}

ap_sha256() {
  local line
  if command -v sha256sum >/dev/null 2>&1; then
    line=$(sha256sum "$1") || return 1
  else
    line=$(shasum -a 256 "$1") || return 1
  fi
  printf '%s\n' "${line%% *}"
}

# ap_bin_path: where the CLI of the plugin's version is installed.
ap_bin_path() {
  local version
  version=$(ap_plugin_version) || return 1
  [[ -n "$version" ]] || return 1
  printf '%s/bin/agent-proof-%s\n' "${CLAUDE_PLUGIN_DATA:?}" "$version"
}

AP_DEV_BIN_FILE="${HOME}/.config/agent-proof/dev-bin"

# ap_dev_bin: true when a CLI is named to use instead of the verified
# release, and sets AP_DEV_BIN to it. The name comes from AGENT_PROOF_DEV_BIN
# or, when that is unset, from the first line of
# ~/.config/agent-proof/dev-bin. Both are meant for evals and for testing a
# local build of the CLI, and both are set by the owner: the agent cannot
# change the environment of the hooks, and the guard denies writes under
# ~/.config/agent-proof. The file exists because `claude plugin eval` passes
# only EVAL_* variables to the session. The binary is not verified.
ap_dev_bin() {
  AP_DEV_BIN="${AGENT_PROOF_DEV_BIN:-}"
  if [[ -z "$AP_DEV_BIN" ]] && [[ -f "$AP_DEV_BIN_FILE" ]]; then
    IFS= read -r AP_DEV_BIN < "$AP_DEV_BIN_FILE" || [[ -n "$AP_DEV_BIN" ]] || AP_DEV_BIN=""
  fi
  [[ -n "$AP_DEV_BIN" ]]
}

# ap_verified_bin: print the CLI path if it exists and its hash matches the
# one recorded after `gh attestation verify` succeeded; fail otherwise. With
# a dev binary named (ap_dev_bin) it prints that path instead when it is an
# absolute path to an executable, and fails otherwise without falling back
# to the release.
ap_verified_bin() {
  local bin marker actual expected
  if ap_dev_bin; then
    [[ "$AP_DEV_BIN" = /* ]] && [[ -f "$AP_DEV_BIN" ]] && [[ -x "$AP_DEV_BIN" ]] || return 1
    printf '%s\n' "$AP_DEV_BIN"
    return 0
  fi
  bin=$(ap_bin_path) || return 1
  marker="$bin.verified"
  [[ -x "$bin" ]] && [[ -f "$marker" ]] || return 1
  actual=$(ap_sha256 "$bin") || return 1
  expected=$(cat "$marker") || return 1
  [[ "$actual" = "$expected" ]] || return 1
  printf '%s\n' "$bin"
}

ap_platform() {
  local os arch
  case "$(uname -s)" in
    Linux) os=linux ;;
    Darwin) os=darwin ;;
    *) return 1 ;;
  esac
  case "$(uname -m)" in
    x86_64|amd64) arch=amd64 ;;
    arm64|aarch64) arch=arm64 ;;
    *) return 1 ;;
  esac
  printf '%s_%s\n' "$os" "$arch"
}

# ap_install: download the release matching the plugin version, verify its
# build provenance with the same identity CI uses, and record its hash.
# Prints the reason on stderr when it fails.
ap_install() {
  local version platform bin asset tmp
  version=$(ap_plugin_version) || return 1
  platform=$(ap_platform) || { echo "no agent-proof build for this operating system and architecture" >&2; return 1; }
  command -v gh >/dev/null 2>&1 || { echo "the gh CLI is needed to download and verify agent-proof" >&2; return 1; }
  bin=$(ap_bin_path) || return 1
  asset="agent-proof_${version}_${platform}"
  tmp=$(mktemp -d) || return 1
  if ! gh release download "v$version" --repo "$AP_REPO" --pattern "$asset" --dir "$tmp" >&2; then
    rm -rf "$tmp"
    echo "download of $asset from $AP_REPO v$version failed" >&2
    return 1
  fi
  if ! gh attestation verify "$tmp/$asset" --repo "$AP_REPO" \
      --signer-workflow "$AP_SIGNER_WORKFLOW" \
      --source-ref "refs/tags/v$version" --deny-self-hosted-runners >&2; then
    rm -rf "$tmp"
    echo "provenance of $asset did not verify; the binary was discarded" >&2
    return 1
  fi
  mkdir -p "$(dirname "$bin")"
  install -m 0755 "$tmp/$asset" "$bin"
  ap_sha256 "$bin" > "$bin.verified"
  rm -rf "$tmp"
}

# AP_LOCAL_BIN is where SessionStart copies the CLI in the worktree, relative
# to its root; report.BinDir in the CLI names the same directory.
AP_LOCAL_BIN=".agent-proof/bin"

# ap_install_copy <root> <bin>: copy bin to <root>/.agent-proof/bin/agent-proof
# unless an identical copy is there, and keep the directory out of git
# through info/exclude. Prints the reason on stderr when it fails.
ap_install_copy() {
  local root=$1 bin=$2 dir target exclude want have=""
  dir="$root/$AP_LOCAL_BIN"
  target="$dir/agent-proof"
  mkdir -p "$dir" || return 1
  want=$(ap_sha256 "$bin") || return 1
  if [[ -x "$target" ]]; then
    have=$(ap_sha256 "$target") || have=""
  fi
  if [[ "$have" != "$want" ]]; then
    if ! { cp "$bin" "$target.tmp.$$" && chmod 0755 "$target.tmp.$$" && mv -f "$target.tmp.$$" "$target"; }; then
      rm -f "$target.tmp.$$"
      return 1
    fi
  fi
  exclude=$(git -C "$root" rev-parse --path-format=absolute --git-path info/exclude 2>/dev/null) || return 0
  if ! grep -qxF "/$AP_LOCAL_BIN/" "$exclude" 2>/dev/null; then
    mkdir -p "$(dirname "$exclude")" && printf '/%s/\n' "$AP_LOCAL_BIN" >> "$exclude"
  fi
}

# ap_version_lt <a> <b>: true when version a is lower than b (x.y.z).
ap_version_lt() {
  local IFS=. i
  local -a a b
  read -ra a <<<"$1"
  read -ra b <<<"$2"
  for i in 0 1 2; do
    if (( ${a[i]:-0} < ${b[i]:-0} )); then return 0; fi
    if (( ${a[i]:-0} > ${b[i]:-0} )); then return 1; fi
  done
  return 1
}

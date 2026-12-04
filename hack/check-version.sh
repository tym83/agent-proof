#!/usr/bin/env bash
# Check that one version is stamped everywhere: VERSION, the plugin manifest
# and the default `version` input of the reusable workflows that download the
# CLI. With a tag argument (release), the tag must be v<VERSION>.
#
# Usage: hack/check-version.sh [tag]
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"

fail=0
version=$(tr -d '[:space:]' < VERSION)
if ! [[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+(-[0-9A-Za-z.-]+)?$ ]]; then
  echo "VERSION: '$version' is not a semantic version" >&2
  exit 1
fi

check() { # name actual
  if [[ "$2" != "$version" ]]; then
    echo "$1: version is '$2', VERSION is '$version'" >&2
    fail=1
  fi
}

plugin_version=$(jq -r '.version // ""' plugin/.claude-plugin/plugin.json)
check plugin/.claude-plugin/plugin.json "$plugin_version"

# The marketplace entry must not carry its own version: plugin.json wins and
# a second copy only drifts.
if jq -e '.plugins[] | select(.name == "agent-proof") | has("version")' .claude-plugin/marketplace.json >/dev/null; then
  echo ".claude-plugin/marketplace.json: remove 'version' from the agent-proof entry; plugin.json sets it" >&2
  fail=1
fi

for wf in acceptance go prose security ts-site; do
  file=.github/workflows/$wf.yml
  # The `version:` input block: its default is the first `default:` line
  # after the input name, at the input's indentation plus two.
  default=$(awk '
    /^      version:$/ { inblock = 1; next }
    inblock && /^      [a-z-]+:$/ { inblock = 0 }
    inblock && /^        default:/ { v = $2; gsub(/"/, "", v); print v; exit }
  ' "$file")
  check "$file (input version default)" "$default"
done

if [[ $# -ge 1 ]]; then
  if [[ "$1" != "v$version" ]]; then
    echo "tag '$1' does not match VERSION v$version" >&2
    fail=1
  fi
fi

if [[ "$fail" -ne 0 ]]; then
  exit 1
fi
echo "version $version is consistent"

#!/usr/bin/env bash
# Check the AgentProof Vale style: every rule fires on the bad fixtures, and
# good.md produces no alerts at all. Run from the repository root, next to .vale.ini.
set -Eeuo pipefail

main() {
  local dir
  dir="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
  local alerts
  # vale exits 1 when it reports errors, which the bad fixtures are meant to produce.
  alerts="$(vale --no-wrap --output line "${dir}/bad.md" "${dir}/long-sentences.md" || true)"

  local missing=0 rule name
  for rule in "${dir}"/../*.yml; do
    name="AgentProof.$(basename -- "${rule}" .yml)"
    if ! grep -q ":${name}:" <<< "${alerts}"; then
      echo "rule ${name} did not fire on the bad fixtures" >&2
      missing=$((missing + 1))
    fi
  done

  if ! vale --no-wrap "${dir}/good.md"; then
    echo "good.md is expected to produce no alerts" >&2
    return 1
  fi
  if ((missing > 0)); then
    return 1
  fi
  echo "all rules fire on the bad fixtures; good.md is clean"
}

main "$@"

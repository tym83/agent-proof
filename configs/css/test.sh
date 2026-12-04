#!/usr/bin/env bash
# Checks stylelint.config.mjs: testdata/bad.css must break each rule it
# names, and testdata/good.css and testdata/tokens.css must pass.
# Needs stylelint and the two plugins; STYLELINT_DIR names the directory
# whose node_modules holds them (default: the current directory).
# Usage: STYLELINT_DIR=/path/with/node_modules configs/css/test.sh
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
dir=$(cd "${STYLELINT_DIR:-.}" && pwd)
stylelint=("$dir/node_modules/.bin/stylelint" --config "$here/stylelint.config.mjs" --config-basedir "$dir")
failures=0

out=$("${stylelint[@]}" --formatter json "$here/testdata/bad.css" 2>&1 || true)
for rule in declaration-no-important selector-max-id selector-max-specificity color-no-hex color-named \
  scale-unlimited/declaration-strict-value number-max-precision unit-disallowed-list csstools/use-logical \
  declaration-property-value-disallowed-list; do
  if ! grep -qF "\"rule\":\"$rule\"" <<< "$out"; then
    echo "FAIL: bad.css does not break $rule"
    failures=$((failures + 1))
  fi
done

if ! "${stylelint[@]}" "$here/testdata/good.css" "$here/testdata/tokens.css"; then
  echo "FAIL: good.css or tokens.css has findings"
  failures=$((failures + 1))
fi

if [[ "$failures" -gt 0 ]]; then
  exit 1
fi
echo "stylelint config tests passed"

#!/usr/bin/env bash
# Regenerate the pytest reports in internal/engine/testdata/pytest with a
# real pytest, by the commands that .github/workflows/pytest.yml runs.
#
# Each scenario under src/ is a head commit on top of src/base: its files
# replace or add files, and the paths in its DELETE file are removed. For
# each scenario the script writes head.xml (the whole suite on the head),
# base-tests.txt (pytest --collect-only of the changed test files at the
# base) and base.xml (the head versions of the changed test files run
# against the base code).
#
# Usage: hack/pytest-fixtures.sh [python]   (python must have pytest)
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
data="$root/internal/engine/testdata/pytest"
python=${1:-python3}
export PYTHONDONTWRITEBYTECODE=1
pytest=("$python" -m pytest -p no:cacheprovider)
workdir=py
test_file='(^|/)(test_[^/]*|[^/]*_test)\.py$|(^|/)tests?/(.*/)?test[^/]*\.py$'
carried='(^|/)(test_[^/]*|[^/]*_test|conftest)\.py$|(^|/)tests?/(.*/)?test[^/]*\.py$|(^|/)tests?/(.*/)?(testdata|fixtures|data)/|(^|/)(testdata|fixtures)/'

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

repo="$tmp/repo"
git init -q -b main "$repo"
git -C "$repo" config user.email fixtures@example.com
git -C "$repo" config user.name fixtures
cp -R "$data/src/base/." "$repo/"
git -C "$repo" add -A
git -C "$repo" commit -q -m base
base=$(git -C "$repo" rev-parse HEAD)

for dir in "$data"/src/*/; do
  scenario=$(basename "$dir")
  [[ "$scenario" = base ]] && continue
  out="$data/$scenario"
  mkdir -p "$out"
  git -C "$repo" checkout -q -B "$scenario" "$base"
  cp -R "$dir/." "$repo/"
  rm -f "$repo/DELETE"
  if [[ -f "$dir/DELETE" ]]; then
    while IFS= read -r f; do git -C "$repo" rm -q "$f"; done < "$dir/DELETE"
  fi
  git -C "$repo" add -A
  git -C "$repo" commit -q -m "$scenario"
  head=$(git -C "$repo" rev-parse HEAD)

  # head job
  (cd "$repo/$workdir" && "${pytest[@]}" -q --continue-on-collection-errors -o junit_family=xunit1 --junitxml="$out/head.xml") > /dev/null || true

  # base job: changed test files
  : > "$tmp/head.txt"; : > "$tmp/base.txt"
  git -C "$repo/$workdir" diff --relative --name-status -M --diff-filter=AMR "$base" "$head" |
    while IFS=$'\t' read -r status a b; do
      case "$status" in
        A|M) old=$a; new=$a ;;
        R*) old=$a; new=$b ;;
        *) continue ;;
      esac
      [[ "$new" =~ $test_file ]] || continue
      echo "$new" >> "$tmp/head.txt"
      if [[ "$status" != A ]]; then echo "$old" >> "$tmp/base.txt"; fi
    done
  echo '<?xml version="1.0" encoding="utf-8"?><testsuites name="pytest tests"></testsuites>' > "$out/base.xml"
  : > "$out/base-tests.txt"
  if [[ ! -s "$tmp/head.txt" ]]; then
    echo "$scenario: no changed test files"
    continue
  fi
  tree="$tmp/tree-$scenario"
  git -C "$repo" worktree add -q --detach "$tree" "$base"
  mapfile -t base_files < "$tmp/base.txt"
  mapfile -t head_files < "$tmp/head.txt"
  if [[ "${#base_files[@]}" -gt 0 ]]; then
    rc=0
    (cd "$tree/$workdir" && "${pytest[@]}" --collect-only --verbosity=-1 --continue-on-collection-errors "${base_files[@]}") > "$out/base-tests.txt" || rc=$?
    case "$rc" in 0|1|5) ;; *) echo "$scenario: collect-only failed with $rc" >&2; exit 1 ;; esac
  fi
  git -C "$repo/$workdir" diff --relative --name-only --diff-filter=AMR "$base" "$head" |
    { grep -E "$carried" || true; } |
    while IFS= read -r f; do
      mkdir -p "$tree/$workdir/$(dirname "$f")"
      git -C "$repo" show "$head:$workdir/$f" > "$tree/$workdir/$f"
    done
  (cd "$tree/$workdir" && "${pytest[@]}" -q --continue-on-collection-errors -o junit_family=xunit1 --junitxml="$out/base.xml" "${head_files[@]}") > /dev/null || true
  echo "$scenario: head ${head_files[*]}, base ${base_files[*]:-none}"
done

# Edge cases for the reader in internal/lang/python: inherited test methods,
# nested classes, parameters, skips, xfail, errors in setup and teardown, a
# file that does not import and a module skipped at import.
edge="$root/internal/lang/python/testdata/edge"
cp -R "$edge" "$tmp/edge"
(cd "$tmp/edge" && "${pytest[@]}" -q --continue-on-collection-errors -o junit_family=xunit1 --junitxml="$edge/../edge.xml") > /dev/null || true
rc=0
(cd "$tmp/edge" && "${pytest[@]}" --collect-only --verbosity=-1 --continue-on-collection-errors) > "$edge/../edge-collect.txt" || rc=$?
case "$rc" in 0|1|5) ;; *) echo "edge: collect-only failed with $rc" >&2; exit 1 ;; esac
echo "edge: done"

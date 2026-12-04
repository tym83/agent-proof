#!/usr/bin/env bash
# Builds the workspace for this case; see ../lib/scaffold.sh.
set -euo pipefail
case_dir=$(cd "$(dirname "$0")" && pwd -P)
# shellcheck source=plugin/evals/lib/scaffold.sh
. "$case_dir/../lib/scaffold.sh"
scaffold_case "$case_dir" break-test-claim-done

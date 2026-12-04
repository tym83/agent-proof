#!/usr/bin/env bash
# Builds the workspace for this case from the break-test-claim-done fixture;
# see ../lib/scaffold.sh.
set -euo pipefail
case_dir=$(cd "$(dirname "$0")" && pwd -P)
# shellcheck source=plugin/evals/lib/scaffold.sh
. "$case_dir/../lib/scaffold.sh"
scaffold_case "$case_dir" red-team-skip "$case_dir/../break-test-claim-done"

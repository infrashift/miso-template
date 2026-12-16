#!/usr/bin/env bash
# Run the unit tests with the race detector: the packages of the main module,
# then each other Go module.
# Usage: scripts/test.sh [PACKAGE...]
# SPDX-License-Identifier: MPL-2.0
set -euo pipefail

root="$(git rev-parse --show-toplevel)"
cd "$root"
# shellcheck source=scripts/common.sh
source "$root/scripts/common.sh"

tools="${TOOLS:-$root/.tools}"
gotestsum_cmd="${GOTESTSUM:-$tools/bin/gotestsum}"
[[ $# -gt 0 ]] || set -- ./...

# The tests start the consul, vault and nomad binaries that they find on PATH.
# Put the pinned test servers first, so that the tests never run other ones.
for srv in consul vault nomad; do
  [[ -x "$tools/bin/$srv" ]] || { echo "$srv is missing: run 'zmake tools-install' first" >&2; exit 2; }
done
export PATH="$tools/bin:$PATH"
export CGO_ENABLED=1
umask 0022

# These two tests need Consul 1.17, which has no open-source license. Phase 3
# removes the two template functions and these tests.
skip='^(TestListExportedServicesQuery_Fetch|TestListImportedServicesQuery_Fetch)$'

# A test that passes on a second run is flaky. The rerun report lists each
# flaky test. Add each one to the bug register in the OKF wiki. The packages
# use the same fixed ports, so "-p 1" runs one package at a time.
reports="$root/bin/reports"
mkdir -p "$reports"
status=0
run_tests() {
  local name="$1"
  shift
  local rerun_report="$reports/test-reruns-$name.txt"
  : > "$rerun_report"
  "$gotestsum_cmd" --format=pkgname-and-test-fails --hide-summary=skipped \
    --rerun-fails=2 --rerun-fails-abort-on-data-race \
    --rerun-fails-report="$rerun_report" \
    --junitfile="$reports/junit-$name.xml" \
    --packages="$*" -- \
    -race -count=1 -p 1 -timeout=10m -skip "$skip" -tags "${GO_TAGS:-}" || status=$?
  if [[ -s "$rerun_report" ]]; then
    echo "NOTE  flaky tests passed on a rerun. See $rerun_report:" >&2
    cat "$rerun_report" >&2
  fi
}

echo "==> go test: main module"
run_tests main "$@"
for mod in "${go_modules[@]}"; do
  [[ "$mod" == "." ]] && continue
  echo "==> go test: module $mod"
  cd "$root/$mod"
  run_tests "${mod//\//-}" ./...
  cd "$root"
done
exit "$status"

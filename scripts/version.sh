#!/usr/bin/env bash
# Print the version that a build puts in the binary.
# Usage: scripts/version.sh [CALVER]
# The version comes from version/version.go, for example "0.1.0".
# The optional CalVer number (YYYYMM.N) becomes the SemVer build
# metadata, for example "0.1.0+202612.1" (ADR-0005).
# SPDX-License-Identifier: MPL-2.0
set -euo pipefail

root="$(git rev-parse --show-toplevel)"
version="$(awk -F'"' '/^[[:space:]]+Version(Prerelease)?[[:space:]]*=/ { printf "%s", $2 }' "$root/version/version.go")"
metadata="${1:-}"

if [[ -n "$metadata" ]]; then
  echo "${version}+${metadata}"
else
  echo "${version}"
fi

#!/usr/bin/env bash
# SPDX-License-Identifier: MPL-2.0
#
# Changes an HCL configuration file of consul-template to CUE (ADR-0006).
#
# Run: scripts/hcl2cue.sh OLD.hcl > NEW.cue
#
# The script uses the converter of OpenMiso in ../openmiso/tools. It keeps the
# comments. It does not change the old names "consul" and "vault": see
# README.md. Examine the result with "miso-template -parse-only -config NEW.cue".
set -euo pipefail

if [[ $# -ne 1 ]]; then
  echo "usage: $0 OLD.hcl > NEW.cue" >&2
  exit 2
fi
root="$(cd "$(dirname "$0")/.." && pwd)"
source="$(realpath "$1")"
openmiso="${OPENMISO_DIR:-$root/../openmiso}"
cd "$openmiso/tools"

# CUE has no octal number such as 0600, so the mode of a file becomes a text.
# The second pass makes a list of one "template" block.
sed -E 's/^([[:space:]]*perms[[:space:]]*=[[:space:]]*)(0[0-7]+)[[:space:]]*$/\1"\2"/' "$source" |
  go run ./hcl2cue/cmd/hcl2cue -stdin |
  go run ./hcl2cue/cmd/hcl2cue -stdin -listkeys template

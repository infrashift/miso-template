#!/usr/bin/env bash
# Shared values for the gate scripts. Source this file. Do not run it.
# SPDX-License-Identifier: MPL-2.0

# fork_base is the consul-template v0.43.1 commit where the fork starts. The
# ratchet checks only the lines that changed after this commit.
# shellcheck disable=SC2034
fork_base="${FORK_BASE:-8e6aee44}"

# go_modules lists the Go modules that the gates check.
# shellcheck disable=SC2034
read -r -a go_modules <<<"${GO_MODULES:-. tools}"

# gen_re matches the paths of generated Go files. The tree has none now.
# shellcheck disable=SC2034
gen_re='(\.pb\.go|\.gen\.go|(^|/)mock_[^/]*\.go)$'

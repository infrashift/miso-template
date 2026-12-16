---
x-okfw-id: "01a27fb4-490e-7b8b-aea0-bb55a4410f9f"
title: "ADR-0005: Build system, quality gates and releases"
type: "ADR"
tags:
  - "adr"
x-okfw-created: "2026-12-16T10:34:11-06:00"
x-okfw-timestamp: "2026-12-16T10:34:11-06:00"
description: "zmake with Make parity runs the same gates as OpenMiso, and one CI workflow runs them."
---

# ADR-0005: Build system, quality gates and releases

**Status:** Accepted
**Date:** 2026-12-16

## Context

- OpenMiso and OpenRonin use zmake, semscope, lexiscope, whac, okfw and golangci-lint.
- The HashiCorp pipeline files do not apply to this project.

## Decision

- The fork copies the gates of OpenMiso. `zmake verify` runs each gate and the tests. `zmake ci` also runs govulncheck, and a reachable vulnerability makes it fail (`VULN_STRICT=1`).
- The gates apply to the lines that changed after commit `8e6aee44`, and to the paths in `.lint-clean`.
- `tools.lock` pins each tool and each test server. The test servers are OpenMiso and OpenBao.
- The tests always use the race detector. They run one package at a time, because the packages use the same fixed ports.
- Version numbers start at 0.1.0. A release has a SemVer number and a CalVer number. The release files are `tar.gz` archives for Linux on amd64 and arm64.
- Dependabot makes pull requests for new versions, at most one each week for each group. The project owner decided this on 2026-12-16. OpenMiso does not use Dependabot. The alerts and the security updates of Dependabot are also on.

## Consequences

- `README.md`, `docs/` and `examples/` are in STE. They are in `.lint-clean`, so each finding in them fails the gate.
- Phase 3 removed the `Dockerfile` and `.release/docker-entrypoint.sh`. The HashiCorp pipeline built the image, and that pipeline is gone. OpenMiso also makes no container images.

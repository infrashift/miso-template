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
- `tools.lock` pins each tool and each test server. Consul 1.16.3, Vault 1.14.0 and Nomad 1.6.1 have the MPL-2.0 license.
- The tests always use the race detector. They run one package at a time, because the packages use the same fixed ports.
- `scripts/test.sh` omits two tests until phase 3. They are `TestListExportedServicesQuery_Fetch` and `TestListImportedServicesQuery_Fetch`. They need Consul 1.17, which has no open-source license.
- Version numbers start at 0.1.0. A release has a SemVer number and a CalVer number. The release files are `tar.gz` archives for Linux on amd64 and arm64.
- The project has no Dependabot configuration. The project owner plans a different solution.

## Consequences

- The inherited `docs/` directory is not in STE. Phase 3 changes these documents.
- The `Dockerfile` and `.release/docker-entrypoint.sh` stay, but no target builds the image. Phase 3 must decide if they go.

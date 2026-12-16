---
x-okfw-id: "01a27fb4-48f9-7920-a51c-975ec00aa9d1"
title: "ADR-0001: Hard fork and license policy"
type: "ADR"
tags:
  - "adr"
x-okfw-created: "2026-12-16T10:34:11-06:00"
x-okfw-timestamp: "2026-12-16T10:34:11-06:00"
description: "The fork starts at consul-template v0.43.1. It can use a later upstream change only while the upstream license is MPL-2.0."
---

# ADR-0001: Hard fork and license policy

**Status:** Accepted
**Date:** 2026-12-16

## Context

- consul-template v0.43.1 (commit `8e6aee44`) has the MPL-2.0 license. HashiCorp changed the license of Consul, Vault and Nomad in August 2023, but not the license of consul-template.
- The Go client modules of Consul, Vault and Nomad still have the MPL-2.0 license.

## Decision

- The project is a hard fork. It does not merge the upstream branch.
- The project can use a change from a later consul-template release only if the `LICENSE` file of that release is MPL-2.0. Examine the file each time.
- Do not copy code from Consul 1.16.4 or later, from Vault 1.15 or later, from Nomad 1.7 or later, or from an Enterprise product.
- Keep each HashiCorp and IBM copyright line and each SPDX line.
- The test servers in `tools.lock` have the MPL-2.0 license.

## Consequences

- The `licenses` gate fails when a module has a Business Source, Server Side Public or Elastic license.
- This policy is less strict than ADR-0001 of OpenMiso, because the upstream license of this project did not change.

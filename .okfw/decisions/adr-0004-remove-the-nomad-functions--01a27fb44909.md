---
x-okfw-id: "01a27fb4-4909-7522-ac0e-63ef0cc10cbb"
title: "ADR-0004: Remove the Nomad functions"
type: "ADR"
tags:
  - "adr"
x-okfw-created: "2026-12-16T10:34:11-06:00"
x-okfw-timestamp: "2026-12-16T10:34:11-06:00"
description: "The six template functions that read Nomad services and variables go away, with the Nomad API client."
---

# ADR-0004: Remove the Nomad functions

**Status:** Accepted
**Date:** 2026-12-16

## Context

- The functions are `nomadService`, `nomadServices`, `nomadVar`, `nomadVarExists`, `nomadVarList` and `nomadVarListSafe`.
- OpenRonin has no Nomad variables and no native services. It blocks the six functions now.
- With deduplication, the values of Nomad variables go to the Consul KV store.

## Decision

- Phase 3 removes the six functions, the `nomad` configuration block and `github.com/hashicorp/nomad/api`.

## Consequences

- The program cannot read data from HashiCorp Nomad.
- The tests do not need a Nomad server after phase 3.

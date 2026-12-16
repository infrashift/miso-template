---
x-okfw-id: "01a27fb4-4919-74f0-8e0a-0c6dfbf67e92"
title: "ADR-0007: The OpenMiso client replaces the Consul client"
type: "ADR"
tags:
  - "adr"
x-okfw-created: "2026-12-16T10:34:11-06:00"
x-okfw-timestamp: "2026-12-16T10:34:11-06:00"
description: "The program speaks to OpenMiso only, so the functions that OpenMiso does not have go away."
---

# ADR-0007: The OpenMiso client replaces the Consul client

**Status:** Accepted
**Date:** 2026-12-16

## Context

- OpenMiso uses other names for its headers and variables, for example `X-Miso-Token` and `MISO_HTTP_TOKEN`. So the Consul client cannot speak to it.
- A trial on 2026-12-16 changed the imports to the OpenMiso client. Three parts did not compile: the exported services, the imported services and the sameness groups.

## Decision

- Phase 3 replaces the Consul modules with `github.com/infrashift/openmiso/api` and `github.com/infrashift/openmiso/sdk`.
- Phase 3 removes the functions `exportedServices` and `importedServices`, and the sameness group option.
- Phase 3 changes the `consul` configuration block to `miso`, and the `CONSUL_*` variables to `MISO_*`.

## Consequences

- The program does not work with HashiCorp Consul after phase 3.
- The OpenMiso repository is private and has no module tags. Until it has them, `go.mod` needs a `replace` line to the local tree. The CI workflow must also get the OpenMiso modules. Ask the project owner before you push a tag.
- The tests need the `miso` program of OpenMiso.

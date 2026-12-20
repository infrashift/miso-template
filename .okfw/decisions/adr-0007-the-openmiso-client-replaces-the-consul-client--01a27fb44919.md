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
- The program does not read short names for `MISO_HTTP_TOKEN` and `MISO_HTTP_TOKEN_FILE`. consul-template had the short names `CONSUL_TOKEN` and `CONSUL_TOKEN_FILE`.
- `tools.lock` has the OpenMiso commit for the test server. The script `install-tools.sh` builds it from `../consul`, or from the directory in `MISO_DIR`.
- The namespaces and the partitions stay, because OpenMiso has them. All the tests for them run. With the free version of Consul, they did not run.

## Consequences

- The program does not work with HashiCorp Consul after phase 3.
- The OpenMiso repository has no module tags. Until it has them, `go.mod` needs a `replace` line to the local tree. The CI workflow checks out the pinned OpenMiso commit. Since 2026-12-20 OpenMiso is public, so the checkout needs no key. The deploy key `OPENMISO_DEPLOY_KEY` and the script `setup-ci-access.sh` are gone. Ask the project owner before you push a tag.
- The `replace` lines use the files in `../consul`, not a pinned commit. So a change in that tree can change this program.
- The tests need the `miso` program of OpenMiso.

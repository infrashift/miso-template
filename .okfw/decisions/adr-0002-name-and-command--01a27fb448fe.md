---
x-okfw-id: "01a27fb4-48fe-7c02-a793-8b1dc9e5d884"
title: "ADR-0002: Name and command"
type: "ADR"
tags:
  - "adr"
x-okfw-created: "2026-12-16T10:34:11-06:00"
x-okfw-timestamp: "2026-12-16T10:34:11-06:00"
description: "The project is OpenMiso Template, and the command is miso-template."
---

# ADR-0002: Name and command

**Status:** Accepted
**Date:** 2026-12-16

## Context

- "Consul" is a trademark of HashiCorp. MPL-2.0 does not give rights to a trademark.
- The program goes with OpenMiso, the Consul fork of the project owner.

## Decision

- The full name is OpenMiso Template. The short name is Miso Template. The command is `miso-template`.
- The Go module path is `github.com/infrashift/miso-template`.
- Phase 3 did the change.

## Consequences

- The default log file, the syslog name and the deduplication path changed with the name.
- The variables `MISO_TEMPLATE_LOG` and `MISO_TEMPLATE_LOG_LEVEL` set the log level. `CT_LOG` and `CT_LOCAL_CONFIG` keep their names, because they have no HashiCorp name.
- OpenRonin must change its imports in phase 6.

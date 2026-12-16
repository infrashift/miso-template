---
x-okfw-id: "01a27fb4-4913-7f36-8b7b-7efbbf864e18"
title: "ADR-0006: CUE replaces HCL"
type: "ADR"
tags:
  - "adr"
x-okfw-created: "2026-12-16T10:34:11-06:00"
x-okfw-timestamp: "2026-12-16T10:34:11-06:00"
description: "The configuration files use CUE, as in OpenMiso and OpenRonin."
---

# ADR-0006: CUE replaces HCL

**Status:** Accepted
**Date:** 2026-12-16

## Context

- The configuration files use HCL1 (`github.com/hashicorp/hcl`) or JSON.
- OpenMiso and OpenRonin use CUE, and OpenMiso has the tool `hcl2cue`.

## Decision

- Phase 4 changes the configuration files to CUE, with a schema that gives an error for an unknown key.
- The template language does not change. It stays the Go template language.

## Consequences

- Each HCL file must change. Phase 4 examines if `hcl2cue` can convert them.
- OpenRonin uses the Go configuration types and not the files. So this change does not apply to it.

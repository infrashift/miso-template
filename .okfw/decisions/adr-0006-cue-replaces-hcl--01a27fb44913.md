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

- Each HCL file must change. The script `scripts/hcl2cue.sh` changes a file with the `hcl2cue` tool of OpenMiso.
- OpenRonin uses the Go configuration types and not the files. So this change does not apply to it.

## Results

- `config/schema.cue` is the schema. `config/cue.go` embeds it, compares each file with it, and gives the line of each problem. A test compares the keys of the schema with the Go types.
- The program compares each file with the schema before it merges the files. So a later file can replace a value of an earlier file, as before.
- The names of the keys did not change. `template` is always a list, and `perms` is always a text, because CUE does not have the number `0600`.
- The HCL decoder had four traps, and the schema removes them. `perms = 600` gave the mode 1130. `timeout = 30` was 30 nanoseconds. A comma in a command cut the command. The key `enabled` of `wait` had the name `bool`.
- A test reads each CUE example of the documents.
- The program does not import HCL. The OpenBao client still requires the HCL module, as in OpenMiso.

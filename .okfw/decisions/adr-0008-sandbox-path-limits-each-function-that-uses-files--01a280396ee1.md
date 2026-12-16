---
x-okfw-id: "01a28039-6ee1-723d-a896-afb8955ff436"
title: "ADR-0008: sandbox_path limits each function that uses files"
type: "ADR"
tags:
  - "adr"
x-okfw-created: "2026-12-16T12:59:37-06:00"
x-okfw-timestamp: "2026-12-16T12:59:37-06:00"
description: "sandbox_path limits file and writeToFile to one directory, and a template with it cannot start a plugin."
---

# ADR-0008: sandbox_path limits each function that uses files

**Status:** Accepted
**Date:** 2026-12-16

## Context

- `sandbox_path` applied only to the template function `file`. The function `writeToFile` could write each file, and `plugin` could start each program.
- The only other control is `function_denylist`. An operator must know each dangerous function to use it.
- The function `file` examined the path first and opened it later. A symbolic link could replace the file between the two steps.

## Decision

- `sandbox_path` is the one limit for files. `file` reads only below it, and `writeToFile` writes only below it.
- A template with a `sandbox_path` cannot start a plugin. A plugin can use each file. A limit for the path of the plugin does not help, because `writeToFile` can write a program into the sandbox.
- The program opens the files with `os.Root` of Go. It examines each part of the path at the time of the open call, so a link cannot leave the sandbox.
- A template without a `sandbox_path` has no limit. The operator trusts such a template.

## Consequences

- A configuration with `sandbox_path` and `plugin` in one template gives an error. `CHANGELOG.md` tells this.
- OpenRonin sets `sandbox_path` to the directory of the task. If an operator permits `plugin` there, phase 6 must examine the result.
- The function `env` has no limit. It can show a secret from the environment of the program.

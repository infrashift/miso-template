---
x-okfw-id: "01a282ab-826e-7e79-9d80-e0a379be5330"
title: "ADR-0010: log/slog replaces the package log"
type: "ADR"
tags:
  - "adr"
x-okfw-created: "2026-12-17T00:23:27-06:00"
x-okfw-timestamp: "2026-12-17T00:23:27-06:00"
description: "The code logs with log/slog, and a program that uses the library gives the logger to the runner."
---

# ADR-0010: log/slog replaces the package log


**Status:** Accepted
**Date:** 2026-12-17

## Context

- consul-template 0.43.1 logs with the package `log` of the standard library. At the start of Phase 7, 38 files that are not tests import it. They have about 170 calls such as `log.Printf("[INFO] (runner) ...")`. The level is a text prefix in the message.
- The package `logging` sends the output of `log` to stderr, to a log file and to syslog. `github.com/hashicorp/logutils` removes the lines below the level of the configuration. It reads the level from the prefix.
- OpenRonin uses the library: it calls `manager.NewRunner` for each task with templates. The library writes to the global logger of the package `log`. So OpenRonin cannot name the logger, add the task to each line or set a level for the templates.
- OpenMiso and OpenRonin log with `log/slog` (OpenMiso ADR-0021). The two forks use a TRACE level below DEBUG.
- The NASA Power of 10 rules do not allow package variables, so a logger cannot be a package variable.

## Decision

- `log/slog` replaces the package `log`. No file that is not a test imports `log` or `logutils`.
- The package `logging` gives one slog handler for the command. The handler writes the text format to stderr, to the log file and to syslog. It keeps the level in a `slog.LevelVar`. The levels are TRACE, DEBUG, INFO, WARN and ERR. `log_level` also accepts ERROR.
- The library does not use `slog.Default()` inside a package. Each object gets its logger from the object that makes it:
  - `manager.NewRunner` takes a `*slog.Logger`. A nil logger gives a logger that discards each record.
  - The runner gives the logger to the watcher, the views, the renderer, the child processes and the deduplication manager.
  - `dependency.ClientSet` keeps the logger, because each `Fetch` call gets the client set.
- Each logger has the attribute `component`, for example `runner`, `watcher` or `view`. It replaces the text in parentheses, for example `(runner)`.
- The command gives the logger of the handler to the runner. OpenRonin gives its own logger.

## Consequences

- The format of a log line changes. `CHANGELOG.md` must say so.
- `manager.NewRunner` has a new parameter. OpenRonin must change its call when it uses the new commit. Before v1.0.0, a minor release can break the API.
- Tests that read the text of a log line must change.
- The phase ends when these are true:
  - `go mod why -m github.com/hashicorp/logutils` finds no path.
  - No file that is not a test imports `log`.
  - A test checks the level filter and the TRACE level, and a test checks that the runner uses the logger that it gets.

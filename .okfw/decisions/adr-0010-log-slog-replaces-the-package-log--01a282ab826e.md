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

## Phase 7 result

- The package `logging` has `Setup`, which gives a `*slog.Logger`. The logger writes the slog text format to the standard error output, to the log file and to syslog. `slog.NewMultiHandler` sends each record to each output, so one output that fails does not stop the others.
- The level is in a `slog.LevelVar`. `logging.LevelTrace` is `slog.LevelDebug - 4`, and the output gives it the name `TRACE`. `logging.ParseLevel` accepts `trace`, `debug`, `info`, `warn`, `err` and `error`, with uppercase or lowercase letters. A different name is an error.
- A syslog line has no time. The level of the line selects the syslog priority.
- The package `logging` also has `Trace`, `Discard` and `OrDiscard`. It imports only the package `version`, so each other package can import it. The constants `DefaultLogFileName` and `DefaultLogRotateDuration` moved to it. The package `config` keeps the old names.
- `manager.NewRunner(conf, dry, logger)` takes the logger. A nil logger writes no record. The runner gives the logger to the client set, the watcher, the deduplication manager, the renderer and the child processes. The watcher gives it to the views.
- `dependency.NewClientSet(logger)` keeps the logger. Each `Fetch` call gets the logger of a dependency from the client set, with the attributes `component=dependency` and `dependency`.
- Each part adds its own `component`: `cli`, `config`, `logging`, `runner`, `clients`, `dependency`, `watcher`, `view`, `dedup`, `renderer` or `child`.
- The command makes a first logger at the default level for errors in the configuration. After it reads the configuration, it uses the logger of `logging.Setup` and gives it to the runner.
- `config.FromPath` takes a logger for the warning about a file that is not a `.cue` or `.json` file. `config.Must` uses `panic`, as its contract says, and not `log.Fatal`.
- The debug record about a user without a home directory is gone, because the configuration has no logger at that time.
- The methods without a context keep a context from the constructor for the TRACE records. So `contextcheck` finds no problem.
- Checks:
  - `go mod why -m github.com/hashicorp/logutils` finds no path. `go mod tidy` also removed `github.com/hashicorp/go-hclog`.
  - No file of the main module that is not a test imports `log`.
  - `TestParseLevel` and `TestSetup_level` examine the level filter, the TRACE level and the names ERR and ERROR. `TestRunner_logger` examines that the runner and its child process use the logger that the runner gets.
  - `make verify` passes. The tests of the main module: 2,571 tests, 4 skipped, 0 failures, 0 data races.

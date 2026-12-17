# Logs

Miso Template writes its log to the standard error output. It can also write to
a file or to syslog.

## Log level

Set the level with `-log-level`, with `log_level` in the configuration, or with
the variable `MISO_TEMPLATE_LOG_LEVEL`. The levels are `trace`, `debug`, `info`,
`warn` and `err`. `error` is the same as `err`. The default is `warn`.

```shell
miso-template -log-level debug -template "in.tpl:out.txt"
```

Use `debug` to find a problem. It shows each query, and it shows the templates
that the program writes.

## Log format

Each line has the text format of the Go package `log/slog`. The line has the
time, the level, the message and attributes. The attribute `component` tells
which part of the program wrote the line, for example `runner`, `watcher`,
`view`, `dependency` or `child`.

```text
time=2026-12-17T10:00:00.000-06:00 level=INFO msg=rendered component=runner template="\"in.tpl\" => \"out.txt\""
```

The levels in the lines are `TRACE`, `DEBUG`, `INFO`, `WARN` and `ERROR`. A
line to syslog has no time, because syslog adds the time. The syslog priority
contains the level.

## Log file

```cue
log_file: {
  // The file. The program adds the time to the name.
  path: "/var/log/miso-template/app.log"

  // The maximum size of a file in bytes. The default is 0, which means no limit.
  log_rotate_bytes: 1024000

  // The maximum time that the program writes to one file.
  log_rotate_duration: "24h"

  // The number of old files to keep. The default is 0, which means all of them.
  // With -1, the program keeps no old files.
  log_rotate_max_files: 10
}
```

The options `-log-file`, `-log-rotate-bytes`, `-log-rotate-duration` and
`-log-rotate-max-files` do the same.

- If the path ends with `/`, the name of the file is `miso-template-TIME.log`.
- If the name has no extension, the program adds `.log`.

## Syslog

```cue
syslog: {
  enabled:  true
  facility: "LOCAL0"
  name:     "miso-template"
}
```

The options are `-syslog`, `-syslog-facility` and `-syslog-name`. The example
shows the default facility and the default name.

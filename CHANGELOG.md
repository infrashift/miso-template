# Changelog

> [!IMPORTANT]
> **Miso Template is a hard fork of HashiCorp consul-template 0.43.1.**
>
> The fork starts from the tag `v0.43.1` (commit `8e6aee44`, 21 October 2026).
> That release has the Mozilla Public License 2.0 (MPL-2.0). Miso Template is
> also licensed under MPL-2.0.
>
> Miso Template makes changes that are not compatible with consul-template. So
> the version numbers start again at 0.1.0.
>
> Miso Template is not a HashiCorp product. HashiCorp does not support it.
> "Consul", "Vault", "Nomad" and "HashiCorp" are trademarks of HashiCorp, Inc.

This file records each change to Miso Template that a user can see. The format
obeys [Keep a Changelog 1.1.0](https://keepachangelog.com/en/1.1.0/). The file
[CHANGELOG-HASHICORP-CONSUL-TEMPLATE-0.43.1.md](CHANGELOG-HASHICORP-CONSUL-TEMPLATE-0.43.1.md)
has the changes before the fork.

Each release has a SemVer number, for example `0.1.0`, and a CalVer number in
the form `YYYYMM.N`, for example `202612.1`. `zmake calver` prints the next
CalVer number.

## [Unreleased]

## [0.1.0+202612.1] - 2026-12-19

### Added

- The configuration blocks `miso` and `openbao`, the options `-miso-*` and
  `-openbao-*`, and the environment variables `MISO_*` and `BAO_*`.
- A program that contains the Go packages can set `Config.DisableEnvironment`.
  Then the configuration and the clients ignore the `MISO_*` and `BAO_*`
  variables and the file `~/.vault-token`.
- `log_level` and `-log-level` also accept `error`. It is the same as `err`.

### Changed

- The tests use OpenMiso v0.1.0 (`0.1.0+202612.1`). Miso Template v0.1.0
  works with this release of OpenMiso.
- The configuration files use CUE, not HCL. JSON files also work. The names of
  the files must end in `.cue` or `.json`, and a `.hcl` file is an error. The
  script `scripts/hcl2cue.sh` changes an HCL file to CUE.
- A schema examines each configuration file. `template` is a list. The value of
  `perms` is a text, for example `"0640"`. A time must have a unit.
- The variable `CT_LOCAL_CONFIG` contains CUE or JSON.
- A new rendered file has the mode `0600`, not `0644`. Set `perms` if other users
  must read the file. A file that exists keeps its mode.
- `SIGTERM` stops the program, and then the exit code is 0. In the exec mode, the
  child process gets its `kill_signal`, not `SIGTERM`. To give `SIGTERM` to the
  child process, set `kill_signal` to a signal other than `SIGINT`.
- A command does not get the variables `MISO_HTTP_TOKEN` and `MISO_HTTP_AUTH`
  from the configuration. It gets them only if they are in the environment of
  the program. The template function `env` also does not show them.
- The settings `pristine`, `allowlist` and `denylist` also apply to the
  `MISO_*` and `BAO_*` variables that the program makes from its configuration.
- The name is Miso Template, and the command is `miso-template`. The version
  numbers start at 0.1.0. The Go module path is
  `github.com/infrashift/miso-template`.
- The default log file, the syslog name and the default deduplication prefix
  contain `miso-template`. The default prefix is `miso-template/dedup/`.
- The variables `MISO_TEMPLATE_LOG` and `MISO_TEMPLATE_LOG_LEVEL` replace
  `CONSUL_TEMPLATE_LOG` and `CONSUL_TEMPLATE_LOG_LEVEL`. `CT_LOG` has no
  change.
- OpenMiso replaces Consul. Change the `consul` block to `miso`, the options
  `-consul-*` to `-miso-*`, and the variables `CONSUL_*` to `MISO_*`. For
  `CONSUL_TOKEN`, use `MISO_HTTP_TOKEN`. For `CONSUL_TOKEN_FILE`, use
  `MISO_HTTP_TOKEN_FILE`. The program gives an error for a `consul` block. It
  does not work with a HashiCorp Consul server.
- OpenBao replaces Vault. Change the `vault` block to `openbao`,
  `vault_agent_token_file` to `openbao_agent_token_file`, the options
  `-vault-*` to `-openbao-*`, and the variables `VAULT_*` to `BAO_*`. The
  program gives an error for a `vault` block, and it ignores the `VAULT_*`
  variables.
- A child process gets the `MISO_*` and `BAO_*` variables, not the `CONSUL_*`
  and `VAULT_*` variables.
- The variables of the client library that have no setting in the configuration,
  for example `BAO_MAX_RETRIES` and `BAO_CLIENT_TIMEOUT`, have no effect.
- The build needs Go 1.27. The Go modules have new versions.

- `sandbox_path` also applies to `writeToFile`: the function writes only below
  that directory. A template with a `sandbox_path` cannot start a plugin.
- If the program cannot set the owner of a rendered file, it does not change the
  file. Before, it wrote the file with the wrong owner.
- The PID file has the mode `0644`, not `0666` without the umask.
- The log lines have the text format of the Go package `log/slog`, for example
  `time=... level=INFO msg=rendered component=runner`. The attribute
  `component` replaces the text in parentheses, for example `(runner)`. The
  levels in the lines are `TRACE`, `DEBUG`, `INFO`, `WARN` and `ERROR`. A
  program that reads the log must change.
- `manager.NewRunner` has a third parameter, a `*slog.Logger`. The runner and
  all its parts write to this logger. A nil logger writes no record. Before, the
  packages wrote to the standard logger of the Go package `log`.
- More changes to the Go API: `dependency.NewClientSet`,
  `manager.NewClientSet`, `manager.NewDedupManager` and `config.FromPath` take
  a `*slog.Logger`. `child.NewInput.Logger` is a `*slog.Logger`.
  `renderer.RenderInput`, `watch.NewWatcherInput` and `watch.NewViewInput` have
  the field `Logger`.

### Fixed

- A reload with an error in the configuration file keeps the old
  configuration in use, and the program logs the error. Before, the program
  and its child process stopped.
- After a reload or a stop, a `secret` function with data and the function
  `pkiCert` do not send one more request to OpenBao. That request could make a
  credential that nobody used.
- A write to a KV version 1 engine waits for `default_lease_duration` before the
  next write. Before, the program sent the same write up to 10 times each second.
- The function `partitions` works in the deduplication mode.
- The log with the level `trace` does not contain the values of the OpenMiso keys.
- The program reads the file of `openbao_agent_token_file` again after an error.
  Before, one error stopped the updates of the token, and the program gave no
  message about this. For example, the file did not exist for some seconds.
- The program also tries the renewal of its OpenBao token again after an error. If
  OpenBao cannot renew the token, the program writes a warning and continues.
- When the program cannot unwrap a new OpenBao token, it continues with the old
  token. Before, it used the wrapped token for its requests.
- The program does not stop with a panic when `log_file` and `syslog` are both
  on.
- Each line of a log file starts with the time.
- When a change of `perms` is the only change, the program sets the new mode.
  Before, the file kept the old mode until its contents changed.
- In the exec mode, a child process can stop with an error during a reload or a
  signal. The program then gives its exit code. Before, it could give 0.
- After `SIGKILL`, the program waits until the old child process ends. Then it
  starts the new one.
- A command in one text can contain a comma. Before, the program cut the command
  at the comma.
- The setting `enabled` of the `wait` block works. Before, its name was `bool`.
- The function `file` could read a file outside of the `sandbox_path` when a
  symbolic link replaced the file after the check.
- After a reload, the program continued to examine the files of the old
  configuration until it stopped.
- `writeToFile` writes a file only when the template has all its data. Before, it
  first wrote an empty file, and `append` added the same text many times. With
  `-dry` and `-parse-only`, it writes no file.
- `plugin` does not start a plugin before the data for its arguments is there,
  and starts no plugin with `-parse-only`.
- `-h` shows the options `-log-file`, `-log-rotate-*` and
  `-openbao-client-user-agent`.
- The documents are new. They correct some errors of the old documents, for
  example the result of `maximum`. Two example scripts that deleted files with
  `git clean` are gone.
- After a reload, the program uses the new `default_lease_duration` and
  `lease_renewal_threshold`.
- The renewal time of a certificate has a random part. Many clients then do not
  call OpenBao at the same time.
- With deduplication, the program ignores data that is older than `max_stale`
  and asks the leader of the servers again.
- An incorrect type in a response of the server does not stop the program.
- `once: true` in a configuration file has an effect.
- The option `-template` keeps adjacent colons in the command, for example
  `curl http://[::1]/`. The form `in.tpl::command` has no destination. A text
  that starts with a colon is an error.
- `mergeMap`, `mergeMapWithOverride`, `explodeMap` and `scratch.MapSet` do not
  change the data of a secret for the other templates.
- `loop` uses no goroutine. So `break` in a loop does not leak memory. `loop`
  also accepts two variables in `range`, and its maximum is 10,000,000 numbers.
- The program waits a maximum of 5 seconds for a child of a plugin that keeps the
  output open.
- The functions for calculations give an error if a template divides by zero or
  if a number is too large. `minimum` and `maximum` accept large unsigned
  numbers.
- `in` gives `false` for a value that does not exist.
- When an error stops the program, the program also stops its child process and
  removes its PID file. In consul-template, the child process continued.
- With deduplication, an instance that waits for a lock stops immediately. The
  next leader can start sooner.
- A configuration file can set `client_user_agent`. The merge with the command
  line removed the value.

### Security

- The debug log does not contain the OpenMiso token or the Kubernetes service
  account token.
- An error of a template does not contain a part of a secret, or a secret with a
  line end or a quote character. In consul-template, both can be in the log.
- The error for an incorrect argument of `secret` and `pkiCert` does not contain
  the argument.
- `golang.org/x/net` v0.65.0 corrects GO-2026-7051.

### Removed

- The template functions `exportedServices` and `importedServices`, and the
  query parameter `sameness-group`. OpenMiso does not have them.
- The `consul` configuration block, the `-consul-*` options and the support for
  the `CONSUL_*` variables.
- The `vault` configuration block, the `-vault-*` options and the support for
  the `VAULT_*` variables.
- The template functions `nomadService`, `nomadServices`, `nomadVar`,
  `nomadVarExists`, `nomadVarList` and `nomadVarListSafe`, and the `nomad`
  configuration block. A template or a configuration that uses them gives an
  error.
- The HashiCorp release pipeline, the HashiCorp GitHub workflows and the
  `Dockerfile`. The project does not make container images.

[Unreleased]: https://github.com/infrashift/miso-template/compare/v0.1.0...HEAD
[0.1.0+202612.1]: https://github.com/infrashift/miso-template/compare/8e6aee44...v0.1.0

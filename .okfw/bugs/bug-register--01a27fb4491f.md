---
x-okfw-id: "01a27fb4-491f-7216-a68a-14ff4c15744d"
title: "Bug register"
type: "Register"
tags:
  - "bugs"
x-okfw-created: "2026-12-16T10:34:11-06:00"
x-okfw-timestamp: "2026-12-16T10:34:11-06:00"
description: "The bugs and unsafe defaults of consul-template 0.43.1, with their state."
---

# Bug register

The rows come from a review of the code on 2026-12-16. No test proves a row until its state says so. The severity goes from 1 (highest) to 5.

| Problem | Place | Severity | State |
|---|---|---|---|
| A new rendered file has the mode 0644, so each user of the computer can read its secrets. | `renderer/renderer.go` | 2 | closed in phase 4: the mode is 0600 |
| `writeToFile` can write each file that the process can write. `sandbox_path` applies only to `file`. | `template/funcs.go` | 2 | closed in phase 4: `sandbox_path` applies to the function ([ADR-0008](/decisions/adr-0008-sandbox-path-limits-each-function-that-uses-files--01a280396ee1.md)) |
| `plugin` can start each program. A configuration must block it by name. | `template/funcs.go` | 2 | closed in phase 4: not possible with `sandbox_path` ([ADR-0008](/decisions/adr-0008-sandbox-path-limits-each-function-that-uses-files--01a280396ee1.md)) |
| With deduplication, the values of Nomad variables go to the Consul KV store. | `dependency/nomad_var_get.go`, `manager/dedup.go` | 2 | closed in phase 3: the Nomad functions are gone |
| Each command that the program starts gets the OpenMiso token in its environment. The settings `pristine` and `denylist` do not prevent this. | `manager/runner.go` | 3 | closed in phase 4: the program gives no credentials from its configuration, and the settings apply to all its variables |
| The owner of a rendered file changes after the file is in place. For a short time, the file has the wrong owner. | `renderer/renderer.go` | 4 | closed in phase 4: the owner and the mode are set before the rename |
| The file query opens its path again after the sandbox check. A symbolic link can replace the file between the two steps. | `dependency/file.go` | 4 | closed in phase 4: `os.Root` limits the read to the sandbox |
| The PID file has the mode 0666 before the umask applies. | `manager/runner.go` | 5 | closed in phase 4: the mode is 0644 |
| GO-2026-7051 in `golang.org/x/net` v0.60.0 is reachable. Version v0.64.0 corrects it. | `go.mod` | 2 | closed in phase 2: v0.65.0 |
| When two packages run their tests at the same time, the test servers can fail to start, because the packages use the same ports. | `scripts/test.sh` | 5 | closed: one package at a time |
| After a reload, the program ignores the new `default_lease_duration` and `lease_renewal_threshold`. | `dependency/openbao_common.go` | 3 | closed in phase 3: each client set has its settings |
| The renewal time of a certificate has no random part, because an integer division gives 0. All clients renew at the same time. | `dependency/openbao_pki.go` | 4 | closed in phase 3 |
| The debug log contains the Kubernetes service account token. | `config/openbao.go` | 2 | closed in phase 3 |
| `writeToFile` and `plugin` run in each render, also before the program has the data, and also with `-parse-only`. So `writeToFile` first writes an empty file, and `append` adds an empty line or the same text again. A test on 2026-12-16 showed this. | `template/funcs.go`, `manager/runner.go` | 2 | closed in phase 4: the program writes the files after it has all the data |
| The program does not stop after `SIGTERM`, and systemd sends this signal by default. Only `SIGINT` stops it. | `cli.go` | 3 | closed in phase 4 |
| After a stop, the file query continued to examine an unchanged file without end. Each reload added one such goroutine for each file. | `dependency/file.go` | 4 | closed in phase 4 |
| A command in one text with a comma became two arguments, so the program started an incorrect command. | `config/config.go` | 3 | closed in phase 4 |
| The key for `enabled` in the `wait` block was `bool`, so the documented key gave an error. | `config/wait.go` | 4 | closed in phase 4 |
| `perms = 600` gave the mode 1130, and a time without a unit was in nanoseconds. | `config/config.go` | 3 | closed in phase 4: the schema does not accept them |
| The program stopped with a panic when `log_file` and `syslog` were both on. | `logging/logging.go` | 2 | closed in phase 5 |
| The lines of a log file had no time. | `logging/logging.go` | 4 | closed in phase 5 |
| After an error in the rotation, the program did not write to a log file again. | `logging/logfile.go` | 4 | closed in phase 5 |
| A change of only `perms` had no effect. So a file with the mode 0644 stayed readable after the operator set 0600. | `renderer/renderer.go` | 2 | closed in phase 5 |
| A signal or a question about the PID could remove the exit code of the child process. Then the program gave the exit code 0. | `child/child.go` | 3 | closed in phase 5 |
| The kill signal changed the state of the child process without the write lock. | `child/child.go` | 4 | closed in phase 5 |
| After one error of the token file or the token renewal, the program did not try again. It had no reader for the channel of the server errors. | `watch/view.go`, `manager/runner.go` | 2 | closed in phase 5 |
| After an error during the unwrap, the OpenBao client used the wrapped token for all its requests. | `watch/openbao_token.go` | 3 | closed in phase 5 |
| A view did not stop if no code read the channel of the server errors. | `watch/view.go` | 4 | closed in phase 5 |
| After a stop, a write query and a certificate query waited until the end of the lease. Then they sent one more request, which could make a credential. | `dependency/openbao_write.go`, `dependency/openbao_pki.go` | 2 | closed in phase 5 |
| In the daemon mode, the program repeated a write to a KV version 1 engine up to 10 times each second. | `dependency/openbao_write.go` | 2 | closed in phase 5 |
| The renewal of a secret changed the data while a template read it. | `dependency/openbao_common.go` | 4 | closed in phase 5 |
| The check of the KV version changed the shared OpenBao client. | `dependency/openbao_common.go` | 4 | closed in phase 5 |
| Gob did not know the type of `partitions`, so the deduplication mode could not write the data. | `dependency/miso_partitions.go` | 3 | closed in phase 5 |
| The trace log contained the values of the OpenMiso keys. | `dependency/kv_get.go` | 3 | closed in phase 5 |
| The tests of `pkiCert` did not run, because the file had the build tag `ignore`. | `dependency/openbao_pki_test.go` | 3 | closed in phase 5 |
| `once: true` in a configuration file had no effect. The empty command line set it to false. | `config/config.go` | 3 | closed in phase 5 |
| The option `-template` removed characters from a command that contains two adjacent colons, for example `[::1]`. | `config/template.go` | 3 | closed in phase 5 |
| The option `-template` read `a:b` as one path with a Windows drive. | `config/template.go` | 4 | closed in phase 5 |
| `Finalize` of a template list without a value caused a panic. | `config/template.go` | 4 | closed in phase 5 |
| A merge of two template lists changed the source list later. | `config/template.go` | 4 | closed in phase 5 |
| The redaction of an error could keep the end of a long secret, if a different secret was the start of it. The result was random. | `template/template.go` | 1 | closed in phase 5 |
| The redaction of an error did not find a secret with a line end or a quote character, for example a private key. | `template/template.go` | 1 | closed in phase 5 |
| The error for an incorrect argument of `secret` and `pkiCert` contained the argument. | `template/funcs.go` | 3 | closed in phase 5 |
| `mergeMap`, `mergeMapWithOverride`, `explodeMap` and `scratch.MapSet` changed the data of a secret. All the other templates then used the changed data. | `template/funcs.go`, `template/scratch.go` | 2 | closed in phase 5 |
| Each template that stopped `loop` with `break` or an error left a goroutine. | `template/funcs.go` | 3 | closed in phase 5 |
| The program waited without a limit when a child of a plugin kept the output open. | `template/funcs.go` | 3 | closed in phase 5 |
| `minimum`, `maximum` and the calculations gave an incorrect result for an unsigned number larger than the maximum of `int64`. | `template/funcs.go` | 4 | closed in phase 5 |
| `in` caused a panic for a value that does not exist. The template package changes the panic to an error. | `template/funcs.go` | 4 | closed in phase 5 |
| A template could lock the scratch and stop the program, because the methods of the lock were public. | `template/scratch.go` | 4 | closed in phase 5 |
| When an error stopped the program, the child process continued without it. The PID file also stayed. | `cli.go` | 2 | closed in phase 5 |
| A new error of a server was lost if the caller did not read the error before it. | `manager/runner.go` | 4 | closed in phase 5 |
| After a stop, a runner with an error waited for a reader of the error without a limit. Each `wait` timer also left a goroutine. | `manager/runner.go` | 4 | closed in phase 5 |
| `NewRunner` caused a panic for a configuration without default values. | `manager/runner.go` | 4 | closed in phase 5 |
| With deduplication, an instance that waited for a lock stopped only after a maximum of 15 seconds. | `manager/dedup.go` | 3 | closed in phase 5 |
| The deduplication ignored an error at the end of the compression. Then the other instances could get incomplete data. | `manager/dedup.go` | 4 | closed in phase 5 |
| The tests of the runner and of the command read the token file of the user. | `manager/manager_test.go`, `main_test.go` | 3 | closed in phase 5 |
| A program that contains the Go packages could not turn off the environment. So its templates got the token of the user who started the program, if the program gave an empty token. | `config/openbao.go`, `dependency/client_set.go` | 1 | closed in phase 6: `DisableEnvironment` |
| A merge of two configurations removed `client_user_agent`. | `config/openbao.go` | 4 | closed in phase 6 |
| After `SIGHUP`, an error in the configuration file stops the program and its child process. The old configuration does not stay in use. | `cli.go` | 3 | closed: the program reads the file and makes the new runner before it stops the old runner. After an error, the old runner continues. `TestCLI_reloadKeepsConfigAfterError` fails without the fix. |
| The debug log contains the Consul token. | `config/consul.go` | 2 | closed in phase 3 |
| With deduplication, the program accepts data that is older than `max_stale`. It does not ask the leader of the servers again. | `manager/dedup.go` | 3 | closed in phase 3 |
| A number with an incorrect type in a response of the server stops the program. | `dependency/openbao_common.go` | 4 | closed in phase 3 |
| A test run passes when a package fails before its tests start and no test of it runs again. This is a fault of the fork. | `scripts/test.sh` | 2 | closed in phase 3: the script runs the package again in full |

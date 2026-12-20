# Miso Template

[![License: MPL 2.0](https://img.shields.io/badge/License-MPL_2.0-brightgreen.svg)](LICENSE)

Miso Template writes files from templates. The data comes from
[OpenMiso](https://github.com/infrashift/openmiso) and
[OpenBao](https://openbao.org). When the data changes, Miso Template writes the
files again. Then it can run a command, for example to reload a web server.
The command is `miso-template`. The full name is OpenMiso Template.

Miso Template is a hard fork of HashiCorp consul-template 0.43.1 (commit
`8e6aee44`, MPL-2.0). It is not a HashiCorp product. HashiCorp does not support
or endorse it.

> [!WARNING]
> **Miso Template is an experimental project.**
>
> Do not use Miso Template on an important system. Each release can change the
> API, the configuration and the data formats. A release can be incompatible
> with the release before it. There is no support and no guarantee. Use
> Miso Template only to test and to learn. You accept all the risk.

## Differences from consul-template 0.43.1

- The program uses OpenMiso, not Consul, and OpenBao, not Vault. The old
  configuration blocks and options give an error. The program ignores the
  `CONSUL_*` and `VAULT_*` variables.
- The configuration files use CUE, not HCL. See
  [Configuration files](docs/configuration.md#configuration-files).
- The Nomad functions, the `exportedServices` function and the
  `importedServices` function are gone. The sameness groups are also gone.
- The fork corrects some problems of consul-template.

[`CHANGELOG.md`](CHANGELOG.md) lists each change and tells you how to change an
old configuration.

## Install

Each release has one `tar.gz` archive for `linux/amd64` and one for
`linux/arm64`, and a `SHA256SUMS` file. Make sure that the checksum is
correct, then extract the `miso-template` binary:

```shell
sha256sum -c --ignore-missing miso-template_0.1.0+202612.1_SHA256SUMS
tar -xzf miso-template_0.1.0+202612.1_linux_amd64.tar.gz miso-template
./miso-template -version
```

Copy `miso-template` to a directory of `PATH`. You can also build the program
from the source: see [Build](#build).

## Quick example

You need the `miso` command of OpenMiso.

1. Start an OpenMiso agent in the dev mode:

   ```shell
   miso agent -dev
   ```

2. Write this template to the file `in.tpl`:

   ```text
   {{ key "foo" }}
   ```

3. In a different terminal, write a value to the KV store of OpenMiso:

   ```shell
   miso kv put foo bar
   ```

4. Render the template one time:

   ```shell
   miso-template -template "in.tpl:out.txt" -once
   ```

5. Read the file:

   ```shell
   cat out.txt
   ```

   The file contains `bar`.

Without `-once`, the program continues to run. It writes `out.txt` again after
each change of the key.

## Documents

| Document | Contents |
|---|---|
| [Configuration](docs/configuration.md) | The options, the configuration file and the environment variables |
| [Template language](docs/templating-language.md) | All the template functions |
| [Modes](docs/modes.md) | The once, deduplication and exec modes |
| [Commands](docs/commands.md) | The commands that run after a change |
| [Plugins](docs/plugins.md) | Programs that a template can call |
| [Logs](docs/observability.md) | The log level, the log files and syslog |

The [`examples`](examples) directory has templates for common programs:

| Example | Contents |
|---|---|
| [Apache httpd](examples/apache.md) | A reverse proxy from service tags |
| [HAProxy](examples/haproxy.md) | A load balancer |
| [NGINX](examples/nginx.md) | A load balancer for all services |
| [Varnish](examples/varnish.md) | A cache with more than one server |
| [Service list](examples/services.md) | The addresses of all services |
| [Join](examples/join.md) | A list with a separator |
| [OpenBao certificates](examples/openbao-pki.md) | A certificate, its key and its CA in different files |
| [OpenBao transit keys](examples/openbao-transit.md) | The rotation of an encryption key |
| [HAProxy in the mesh](examples/haproxy-connect-proxy.md) | HAProxy as an entry to the service mesh |
| [NGINX in the mesh](examples/nginx-connect-proxy.md) | NGINX as an entry to the service mesh |

## Signals

| Signal | Result |
|---|---|
| `SIGHUP` | The program reads its configuration and its templates again. |
| `SIGTERM` | The program stops. The exit code is 0. |
| `SIGINT` | The program stops. The exit code is 12. |
| Other signals | In the exec mode, the child process gets the signal. Without a child process, the signal has no effect. |

The program reads its configuration and its templates only when it starts and
after `SIGHUP`. So you can examine each change before the program uses it.

The setting `kill_signal` changes the signal that stops the program. With a value
other than `SIGINT` and `SIGTERM`, only that signal stops it.

## Security

- A rendered file can contain secrets. So only its owner can read a new file: the
  default mode is `0600`. If other users must read the file, set `perms`. A file
  that exists keeps its mode.
- A template can start programs with `plugin` and can write files with
  `writeToFile`. Use only templates that you trust, or block these functions
  with `function_denylist`.
- Set `sandbox_path` for a template to limit its files to one directory. Then the
  template cannot start a plugin.
- Do not write a token in a configuration file or on a command line. Use an
  environment variable or a token file.

## Build

The build runs on Linux. It needs `git`, a C compiler and the OpenMiso source in
the directory `../openmiso`.

1. Install the pinned tools in `.tools/`:

   ```shell
   make tools-install
   ```

2. Build `bin/miso-template`:

   ```shell
   make dev
   ```

3. Run the linters and the tests:

   ```shell
   make verify
   ```

`make help` lists all the tasks. The [wiki](.okfw/index.md) has the roadmap,
the decisions and the known problems.

## License

Miso Template has the [Mozilla Public License 2.0](LICENSE), the same license as
consul-template 0.43.1. "Consul", "Vault", "Nomad" and "HashiCorp" are trademarks
of HashiCorp, Inc.

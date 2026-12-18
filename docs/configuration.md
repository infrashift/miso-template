# Configuration

You can configure Miso Template with options on the command line and with
configuration files. Use options for a short test. Use a file for all other
work.

- [Options](#options)
- [Configuration files](#configuration-files)
- [General settings](#general-settings)
- [The `miso` block](#the-miso-block)
- [The `openbao` block](#the-openbao-block)
- [The `template` block](#the-template-block)
- [The `deduplicate` block](#the-deduplicate-block)
- [The `exec` block](#the-exec-block)
- [Environment variables](#environment-variables)

## Options

This command lists all the options:

```shell
miso-template -h
```

Render one template:

```shell
miso-template -template "/tmp/template.ctmpl:/tmp/result"
```

Render two templates. The optional third part is a command. It runs each time
the file changes:

```shell
miso-template \
  -template "/tmp/nginx.ctmpl:/etc/nginx/nginx.conf:nginx -s reload" \
  -template "/tmp/haproxy.ctmpl:/etc/haproxy/haproxy.cfg"
```

Use different servers:

```shell
miso-template \
  -miso-addr "10.4.4.6:8500" \
  -openbao-addr "https://10.5.32.5:8200" \
  -template "/tmp/template.ctmpl:/tmp/result"
```

Show the result, but write no file and run no command:

```shell
miso-template -template "/tmp/template.ctmpl:/tmp/result" -once -dry
```

Find errors in the syntax of a template. This does not ask a server for data. It
starts no plugin and writes no file:

```shell
miso-template -template "/tmp/template.ctmpl:/tmp/result" -parse-only
```

## Configuration files

The files use [CUE](https://cuelang.org) or JSON. The name of a file must end in
`.cue` or `.json`. Give the path of a file or of a directory:

```shell
miso-template -config "/etc/miso-template/config.cue"
```

- You can use `-config` more than one time. A value in a later file replaces the
  value in an earlier file.
- If the path is a directory, the program reads its `.cue` and `.json` files in
  alphabetical order. It also reads the subdirectories. It ignores other files,
  but a `.hcl` file is an error. It does not follow symbolic links to directories.
- An option on the command line replaces the value in a file.
- The program also reads the variable `CT_LOCAL_CONFIG`. It contains the text
  of a configuration. The files and the options replace its values.

This example reads the key `hello` and writes it to the file `out.txt`:

```cue
miso: address: "127.0.0.1:8500"
log_level: "info"
template: [{
  contents:    "{{ key \"hello\" }}"
  destination: "out.txt"
  exec: command: ["cat", "out.txt"]
}]
```

A time value is a text with a number and a unit, for example `"250ms"`, `"10s"`
or `"1h"`.

In this document, a block is a CUE struct. The short form `exec: timeout: "30s"`
is the same as `exec: {timeout: "30s"}`.

The program compares each file with a [schema](../config/schema.cue). An unknown
key or an incorrect value is an error, and the program tells you the line:

```text
template.0.perms: conflicting values 600 and =~"^0?[0-7]{3}$" (mismatched types int and string):
    /etc/miso-template/config.cue:4:16
```

CUE can calculate values. This example makes one template for each name:

```cue
let names = ["api", "web"]
template: [for name in names {
  source:      "/etc/miso-template/\(name).ctmpl"
  destination: "/etc/app/\(name).conf"
}]
```

### Change a file from HCL

Before version 0.1.0, the files used HCL. The script `scripts/hcl2cue.sh` changes
such a file. It needs the source code of OpenMiso in `../openmiso`:

```shell
scripts/hcl2cue.sh config.hcl > config.cue
```

It does not change the old names `consul` and `vault`.

## General settings

These settings are at the top level of the file. The example shows the default
values.

```cue
// The signal that makes the program read its configuration and its templates
// again. An empty string disables it.
reload_signal: "SIGHUP"

// The signal that stops the program. With SIGINT, SIGTERM also stops it. An empty
// string disables both.
kill_signal: "SIGINT"

// The maximum age of data from a server that is not the leader. With a larger
// value, more servers can answer, so the load on the leader decreases. But the
// data can be older. With "0s", only the leader answers.
max_stale: "2s"

// The maximum time that one query waits for a change of the data.
block_query_wait: "60s"

// The log level: trace, debug, info, warn or err.
log_level: "warn"
```

These settings have no default value, or they are off by default:

```cue
// The file for the process ID of the program.
pid_file: "/run/miso-template.pid"

// Make an error in a template stop the program. Each template can have its own
// value in error_fatal.
template_error_fatal: true

// Stop with an error when a query fails. The retry settings do not apply.
err_on_failed_lookup: true

// Wait until the data does not change for the time in "min". The program writes
// the file after the time in "max", also if the data continues to change. The
// default of "max" is four times "min".
wait: {
  min: "5s"
  max: "10s"
}

// The delimiters of all the templates. The defaults are "{{" and "}}".
default_delimiters: {
  left:  "<<"
  right: ">>"
}
```

The blocks `syslog` and `log_file` are in [Logs](observability.md).

## The `miso` block

This block configures the connection to OpenMiso.

```cue
miso: {
  // The address of the OpenMiso agent. Use the agent on the same computer, not a
  // server. The agent decreases the number of connections to the servers.
  address: "127.0.0.1:8500"

  // The namespace of the queries. A template can select a different namespace.
  namespace: "team-a"

  // The path of a file that contains the ACL token.
  token_file: "/etc/miso-template/miso-token"

  // The user name and the password for HTTP basic authentication.
  auth: {
    enabled:  true
    username: "user"
    password: "password"
  }

  // The program tries a failed query again. The time between two tries is two
  // times longer after each try: 250ms, 500ms, 1s, 2s.
  retry: {
    enabled: true

    // The maximum number of tries. With 0, there is no limit.
    attempts: 12

    // The first time between two tries.
    backoff: "250ms"

    // The maximum time between two tries. With "0s", there is no limit.
    max_backoff: "1m"
  }

  // The TLS settings. Each of them also enables TLS.
  ssl: {
    enabled: true

    // Examine the certificate of the server. Do not set this to false.
    verify: true

    // The client certificate and its key. If the certificate file also contains
    // the key, do not set "key".
    cert: "/etc/miso-template/client.pem"
    key:  "/etc/miso-template/client.key"

    // The file with the CA certificates. "ca_path" is a directory with CA
    // certificates. The program uses "ca_path" only without "ca_cert".
    ca_cert: "/etc/miso-template/ca.pem"

    // The name in the certificate of the server.
    server_name: "server.dc1.miso"
  }

  // The settings of the TCP connections.
  transport: {
    dial_keep_alive:         "30s"
    dial_timeout:            "30s"
    disable_keep_alives:     false
    idle_conn_timeout:       "5s"
    max_idle_conns_per_host: 100
    tls_handshake_timeout:   "10s"
  }
}
```

You can also write the token in `token`. But do not write a token in a
configuration file. Use `token_file` or the variable `MISO_HTTP_TOKEN`.

## The `openbao` block

This block configures the connection to OpenBao. You need it only when a template
uses `secret`, `secrets` or `pkiCert`.

```cue
openbao: {
  // The address of OpenBao, with the protocol.
  address: "https://openbao.example.com:8200"

  // The OpenBao namespace of the queries.
  namespace: "team-a"

  // The User-Agent header of each request.
  client_user_agent: "miso-template"

  // The path of a file that contains the token. The OpenBao agent writes such a
  // file. The program reads the file again when it changes. With this setting,
  // the default of "renew_token" is false.
  openbao_agent_token_file: "/run/openbao/token"

  // Renew the token of the program automatically. The default is true. The
  // program always renews the secrets of the templates.
  renew_token: true

  // The token is a wrapped token. The program unwraps it first.
  unwrap_token: false

  // The time after which the program reads a secret again, if the secret has no
  // lease.
  default_lease_duration: "5m"

  // The part of the lease after which the program reads a secret again, if it
  // cannot renew the secret. This value also applies to certificates.
  lease_renewal_threshold: 0.90

  // The same settings as in the "miso" block. The default number of tries is
  // also 12.
  retry: attempts: 12

  // The same settings as in the "miso" block.
  ssl: ca_cert: "/etc/miso-template/openbao-ca.pem"
}
```

You can also write the token in `token`. But do not write a token in a
configuration file. Use `openbao_agent_token_file` or the variable `BAO_TOKEN`.
If there is no token in these places, the program reads the file
`~/.vault-token`. The command `bao login` writes this file.

### Kubernetes authentication

In Kubernetes, the program can log in to OpenBao with its service account. Set
the name of the OpenBao role:

```cue
openbao: {
  address:            "https://openbao.example.com:8200"
  k8s_auth_role_name: "my-role"

  // The file that contains the token of the service account.
  k8s_service_account_token_path: "/run/secrets/kubernetes.io/serviceaccount/token"

  // The path of the authentication method in OpenBao.
  k8s_service_mount_path: "kubernetes"
}
```

## The `template` block

The value of `template` is a list. Each block in the list configures one
template.

```cue
template: [{
  // The template file. Use "source" or "contents", not both.
  source: "/etc/miso-template/app.ctmpl"

  // The file that the program writes.
  destination: "/etc/app/app.conf"

  // Make the directories of the destination. The default is true.
  create_dest_dirs: true

  // The mode of the file, as a text. The default is the mode of the old file. If
  // there is no old file, the default is 0600, and only the owner can read it.
  perms: "0640"

  // The owner and the group: a name or a number. The default is the owner of the
  // old file. If there is no old file, the default is the user of the program.
  user:  "app"
  group: "app"

  // Keep one copy of the old file with the suffix ".bak". The default is false.
  backup: true

  // Stop with an error when a template reads a field that does not exist. The
  // default is false, and then the file contains "<no value>". Set this to true
  // for a template with secrets.
  error_on_missing_key: true

  // Make an error in this template stop the program.
  error_fatal: true

  // The functions that the template cannot use. You can use "*" in a name.
  function_denylist: ["plugin", "writeToFile", "sprig_*"]

  // The functions "file" and "writeToFile" can use only the files below this
  // directory. The function "plugin" gives an error.
  sandbox_path: "/etc/miso-template/files"

  // The delimiters of this template.
  left_delimiter:  "{{"
  right_delimiter: "}}"

  // The same as the general "wait" block, but only for this template.
  wait: {
    min: "2s"
    max: "10s"
  }

  // The command that runs after the file changes.
  exec: {
    command: ["systemctl", "reload", "app"]
    timeout: "30s"
  }
}]
```

A short template can be in the configuration file. Use `contents`:

```cue
template: [{
  contents:    "{{ keyOrDefault \"app/limit\" \"5\" }}"
  destination: "/etc/app/limit"
}]
```

[Commands](commands.md) tells you about the two forms of a command. The old
settings `command` and `command_timeout` of a template also work.

## The `deduplicate` block

This block configures the [deduplication mode](modes.md#deduplication-mode).
Each setting also enables the mode.

```cue
deduplicate: {
  enabled: true

  // The path in the KV store of OpenMiso.
  prefix: "miso-template/dedup/"
}
```

## The `exec` block

This block configures the child process of the [exec mode](modes.md#exec-mode).

```cue
exec: {
  // The command of the child process.
  command: ["/usr/bin/app", "-config", "/etc/app/app.conf"]

  // The signal that the child process gets after a change of a template. There is
  // no default. Without this setting, the program starts the child process again.
  reload_signal: "SIGHUP"

  // The signal that stops the child process.
  kill_signal: "SIGINT"

  // The time that the child process has to stop. After that, the program sends
  // SIGKILL.
  kill_timeout: "30s"

  // A random time, up to this value, before the program sends a signal. It
  // prevents a reload of all the instances at the same time. The default is "0s".
  splay: "5s"
  env: {
    // Do not give the environment of the program to the child process. Give it
    // only the variables in "custom". The default is false.
    pristine: false

    // More variables for the child process. They replace the variables with the
    // same name.
    custom: ["APP_MODE=live"]

    // Give only these variables to the child process. You can use "*".
    allowlist: ["APP_*", "PATH"]

    // Do not give these variables to the child process. This list is stronger
    // than "allowlist".
    denylist: ["BAO_*"]
  }
}
```

The program also gives the variables of the [connection](commands.md#environment)
to the child process. The lists and `pristine` apply to these variables too.

## Environment variables

A value in the configuration replaces the value of a variable.

### General variables

| Variable | Setting |
|---|---|
| `CT_LOCAL_CONFIG` | The text of a configuration |
| `CT_LOG`, `MISO_TEMPLATE_LOG`, `MISO_TEMPLATE_LOG_LEVEL` | `log_level` |

### OpenMiso variables

| Variable | Setting in the `miso` block |
|---|---|
| `MISO_HTTP_ADDR` | `address` |
| `MISO_NAMESPACE` | `namespace` |
| `MISO_PARTITION` | None: the partition of all the queries |
| `MISO_HTTP_TOKEN` | `token` |
| `MISO_HTTP_TOKEN_FILE` | `token_file` |
| `MISO_HTTP_AUTH` | `auth`: the text `username:password` |
| `MISO_HTTP_SSL` | `ssl.enabled` |
| `MISO_HTTP_SSL_VERIFY` | `ssl.verify` |
| `MISO_CACERT` | `ssl.ca_cert` |
| `MISO_CAPATH` | `ssl.ca_path` |
| `MISO_CLIENT_CERT` | `ssl.cert` |
| `MISO_CLIENT_KEY` | `ssl.key` |
| `MISO_TLS_SERVER_NAME` | `ssl.server_name` |

When the `ssl` block enables TLS, the program ignores the variables for TLS.

### OpenBao variables

| Variable | Setting in the `openbao` block |
|---|---|
| `BAO_ADDR` | `address` |
| `BAO_NAMESPACE` | `namespace` |
| `BAO_TOKEN` | `token` |
| `BAO_RENEW_TOKEN` | `renew_token` |
| `BAO_UNWRAP_TOKEN` | `unwrap_token` |
| `BAO_CACERT` | `ssl.ca_cert` |
| `BAO_CACERT_BYTES` | `ssl.ca_cert_bytes` |
| `BAO_CAPATH` | `ssl.ca_path` |
| `BAO_CLIENT_CERT` | `ssl.cert` |
| `BAO_CLIENT_KEY` | `ssl.key` |
| `BAO_SKIP_VERIFY` | The opposite of `ssl.verify` |
| `BAO_TLS_SERVER_NAME` | `ssl.server_name` |
| `BAO_K8S_AUTH_ROLE_NAME` | `k8s_auth_role_name` |
| `BAO_K8S_SERVICE_ACCOUNT_TOKEN` | `k8s_service_account_token` |
| `BAO_K8S_SERVICE_ACCOUNT_TOKEN_PATH` | `k8s_service_account_token_path` |
| `BAO_K8S_SERVICE_MOUNT_PATH` | `k8s_service_mount_path` |

The program ignores the `CONSUL_*` and `VAULT_*` variables. Other variables of
the OpenMiso and OpenBao commands have no effect, for example `BAO_MAX_RETRIES`.

# Commands

Miso Template can run a command after it writes a file. It can also start one
child process and control it: see the [exec mode](modes.md#exec-mode).

## The two forms of a command

The first form is a list. The first item is the program. Each other item is one
argument. The program starts directly, without a shell. The path of the program
can be absolute. If it is not absolute, the program must be in a directory of
`PATH`.

```hcl
command = ["systemctl", "reload", "nginx"]
```

The second form is one string that contains spaces. The shell `sh` runs it, so
you can use `&&`, `||`, pipes and conditions. The computer must have `sh`.

```hcl
command = "nginx -t && systemctl reload nginx"
```

One word in a string is the same as a list with one item. No shell runs it.

When a command is long, write a script and run the script.

## Results of a command

- The command runs only when the contents of the file change.
- The program writes all the templates first. Then it runs the commands.
- If two templates have the same command, the command runs one time.
- A command has 30 seconds to stop. Change this time with `timeout` in the
  `exec` block of the template.
- When a command gives an exit code that is not zero, Miso Template stops with
  an error. Then systemd, for example, can start it again.

To continue after such an error, make sure that the command always gives zero:

```shell
miso-template -template "in.tpl:out.conf:systemctl reload nginx || true"
```

## Environment

A command gets the environment of Miso Template. It also gets these variables
when the configuration has a value for them:

| OpenMiso | OpenBao |
|---|---|
| `MISO_HTTP_ADDR` | `BAO_ADDR` |
| `MISO_HTTP_SSL` | `BAO_CACERT` |
| `MISO_HTTP_SSL_VERIFY` | `BAO_CACERT_BYTES` |
| `MISO_HTTP_TOKEN_FILE` | `BAO_CAPATH` |
| | `BAO_CLIENT_CERT` |
| | `BAO_CLIENT_KEY` |
| | `BAO_SKIP_VERIFY` |
| | `BAO_TLS_SERVER_NAME` |

So a command can call `miso` or `bao` with the same settings. The `env` block in
the `exec` block can remove variables from the environment: see
[Configuration](configuration.md#the-exec-block).

> [!WARNING]
> Miso Template does not give a token or a password from its configuration to a
> command. But if `MISO_HTTP_TOKEN` or `BAO_TOKEN` is in the environment of Miso
> Template, each command can read it. To prevent this, use a token file or add
> these variables to `denylist`.

## Signals and the shell

In the exec mode, Miso Template sends signals to the child process. If `sh` runs
the command, the shell also gets the signals. Most signals stop a shell.

The best solution is `exec`. It replaces the shell with the program:

```hcl
command = "exec /usr/sbin/nginx -c /etc/nginx/nginx.conf"
```

As an alternative, `trap` makes the shell ignore one signal:

```hcl
command = "trap '' HUP; /usr/sbin/nginx -c /etc/nginx/nginx.conf"
```

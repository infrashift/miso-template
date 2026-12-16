# Modes

By default, Miso Template runs until you stop it. It writes a file again each
time the data changes. Three modes change this.

- [Once mode](#once-mode)
- [Deduplication mode](#deduplication-mode)
- [Exec mode](#exec-mode)

## Once mode

In the once mode, the program writes each template one time and then stops. Use
the option `-once`, or set this value in the configuration:

```cue
once: true
```

The program waits until it has a response for each query of the templates. A
response can be empty. For example, `{{ service "web" }}` gives an empty list
when no healthy `web` service exists, and the program does not wait for one. But
`{{ key "foo" }}` waits until the key exists.

The program ignores the `wait` times in this mode.

## Deduplication mode

When many instances of Miso Template render the same template, each instance
asks OpenMiso for the same data. In the deduplication mode, they divide the
work:

1. For each template, the instances select one leader with a lock in OpenMiso.
2. The leader gets the data and writes it to the KV store of OpenMiso.
3. The other instances read that data from the KV store.

Use the option `-dedup`, or the
[`deduplicate` block](configuration.md#the-deduplicate-block).

Make sure that these conditions are true:

- Each instance must have the same template. Functions such as `env` must give
  the same result on each computer. In this example, the variable `KEY` must be
  the same on all of them:

  ```text
  {{ key (env "KEY") }}
  ```

- Each instance must use the same version of Miso Template. An instance ignores
  the data of a different version.
- The OpenMiso token must be able to write below the prefix and to make
  sessions.

The leader does not write OpenBao secrets to the KV store. Each instance gets its
secrets from OpenBao.

## Exec mode

In the exec mode, Miso Template starts one child process and controls it. This is
useful in a container or below a scheduler such as OpenRonin or Kubernetes.

```shell
miso-template \
  -template "/tmp/config.ctmpl:/tmp/server.conf" \
  -exec "/bin/my-server -config /tmp/server.conf"
```

Miso Template writes all the templates first. Then it starts the child process.
After that, a change of a template causes one of these results:

- With a `reload_signal`, the child process gets that signal.
- Without a `reload_signal`, Miso Template stops the child process and starts a
  new one.

The [`exec` block](configuration.md#the-exec-block) has all the settings. See
also [Commands](commands.md) for the two forms of a command.

Read these conditions before you use this mode:

- When the child process stops, Miso Template also stops. It does not start the
  child process again. The scheduler or systemd must do that.
- When an error stops Miso Template, it also stops the child process.
- The child process must stay in the foreground.
- The child process starts only after the program writes every template one time.
- There can be only one child process. But each template can also have a command.
- The child process gets each signal that Miso Template gets. The exceptions are
  the signals that stop or reload Miso Template: `SIGTERM`, `SIGINT` and `SIGHUP`
  by default.
- When Miso Template stops, it sends the `kill_signal` of the `exec` block. The
  default is `SIGINT`. If the child process does not stop in the `kill_timeout`,
  Miso Template sends `SIGKILL`.
- When `sh` runs the command, the shell has its own process group. Miso Template
  sends each signal to the full group: see
  [Signals and the shell](commands.md#signals-and-the-shell).

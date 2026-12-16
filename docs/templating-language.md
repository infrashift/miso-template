# Template language

Miso Template uses the [Go template format][text-template]. Read that document
first if you do not know the syntax. This document describes the functions that
Miso Template adds.

- [How the program renders a template](#how-the-program-renders-a-template)
- [The query format](#the-query-format)
- [OpenMiso functions](#openmiso-functions)
- [OpenBao functions](#openbao-functions)
- [Functions for files and programs](#functions-for-files-and-programs)
- [Functions for lists and maps](#functions-for-lists-and-maps)
- [Functions for text](#functions-for-text)
- [Functions for data formats](#functions-for-data-formats)
- [Functions for numbers](#functions-for-numbers)
- [The scratch functions](#the-scratch-functions)
- [Sprig functions](#sprig-functions)
- [Functions to find errors](#functions-to-find-errors)

In many examples, the comment `{{/* ... */}}` after a function shows the result.

## How the program renders a template

The program renders a template many times, because one query can depend on the
result of a different query:

```golang
{{ range services }}
{{ range service .Name }}
  {{ .Address }}
{{ end }}{{ end }}
```

The first time, the program does not know the services, so it has no data for the
second `range`. It asks OpenMiso for the services. Then it renders the template
again and asks for each service. It writes the file only when it has the data of
all the queries.

So each template must accept an empty result. This template gives the error
`index out of range`, because the list is empty the first time:

```golang
{{ with index (service "web") 0 }}{{ .Node }}{{ end }}
```

Make sure first that the list is not empty:

```golang
{{ with service "web" }}{{ with index . 0 }}{{ .Node }}{{ end }}{{ end }}
```

## The query format

The argument of an OpenMiso function is one text with these parts:

| Part | Meaning | Default |
|---|---|---|
| `?ns=NAME` | The namespace | The namespace of the configuration |
| `?partition=NAME` | The partition | The partition of the agent |
| `?peer=NAME` | The cluster peer | The local cluster |
| `@DATACENTER` | The datacenter | The datacenter of the agent |
| `~NODE` | Sort the result by the round-trip time to this node. `~_agent` is the node of the agent. | Sort by name |

To use more than one parameter, put `&` between them:

```golang
{{ key "app/limit?ns=team-a&partition=part-1@dc2" }}
```

The section of each function shows the parts that it accepts. The parts must be
in that order.

## OpenMiso functions

### `key`

`key "PATH?QUERY@DATACENTER"` gives the value of a key. The program does not
write the file until the key exists.

```golang
{{ key "service/redis/maxconns" }}
```

### `keyExists`

`keyExists "PATH?QUERY@DATACENTER"` gives `true` if the key exists. It does not
wait for the key.

```golang
{{ if keyExists "app/beta" }}beta = on{{ else }}beta = off{{ end }}
```

### `keyOrDefault`

`keyOrDefault "PATH?QUERY@DATACENTER" "DEFAULT"` gives the value of a key. If
the key does not exist or is empty, it gives the default.

```golang
{{ keyOrDefault "service/redis/maxconns" "5" }}
```

### `ls`

`ls "PATH?QUERY@DATACENTER"` gives the keys directly below a path. It does not
give the keys in deeper paths. Each item has a `.Key` and a `.Value`.

```golang
{{ range ls "service/redis" }}
{{ .Key }} = {{ .Value }}{{ end }}
```

### `tree`

`tree "PATH?QUERY@DATACENTER"` gives all the keys below a path, also the keys in
deeper paths.

```golang
{{ range tree "service/redis" }}
{{ .Key }} = {{ .Value }}{{ end }}
```

### `safeLs` and `safeTree`

These functions are the same as `ls` and `tree`, but they do not accept an empty
result. The program does not write the file until there is a key below the path.
Use them for an important file that must not become empty, for example
`/root/.ssh/authorized_keys`.

```golang
{{ range safeLs "ssh/keys" }}
{{ .Value }}{{ end }}
```

### `service`

`service "TAG.NAME?QUERY@DATACENTER~NEAR|FILTER"` gives the instances of a
service. Only `NAME` is necessary. Without a filter, the function gives only the
healthy instances.

```golang
{{ range service "web" }}
server {{ .Name }} {{ .Address }}:{{ .Port }}{{ end }}
```

This template gives the healthy instances of `web` in the datacenter `dc2` that
have the tag `v2`:

```golang
{{ range service "v2.web@dc2" }}
server {{ .Name }} {{ .Address }}:{{ .Port }}{{ end }}
```

The filter is a list of health states with commas: `passing`, `warning`,
`critical`, `maintenance` or `any`. The function gives an instance if its state
is in the list.

```golang
{{ range service "web|passing,warning" }}
server {{ .Name }} {{ .Address }}:{{ .Port }}{{ end }}
```

The name of a service cannot contain a dot, because the dot is the end of the
tag.

Some fields are maps, for example `.NodeMeta`, `.ServiceMeta` and
`.ServiceTaggedAddresses`:

```golang
{{ range service "web" }}{{ with .ServiceTaggedAddresses.wan }}
http://{{ .Address }}:{{ .Port }}{{ end }}{{ end }}
```

### `services`

`services "?QUERY@DATACENTER"` gives the name and the tags of each service. The
argument is optional.

```golang
{{ range services }}
{{ .Name }}: {{ .Tags | join "," }}{{ end }}
```

### `connect`

`connect "TAG.NAME?QUERY@DATACENTER~NEAR|FILTER"` is the same as `service`, but
it gives the instances that accept connections of the service mesh. The address
and the port are those of the sidecar proxy.

```golang
{{ range connect "web" }}
server {{ .Name }} {{ .Address }}:{{ .Port }}{{ end }}
```

### `caRoots`

`caRoots` gives the root certificates of the service mesh.

```golang
{{ range caRoots }}{{ .RootCertPEM }}{{ end }}
```

### `caLeaf`

`caLeaf "NAME"` gives the certificate of one service for the service mesh. The
field `.CertPEM` is the certificate, and `.PrivateKeyPEM` is its key.

```golang
{{ with caLeaf "web" }}{{ .CertPEM }}{{ .PrivateKeyPEM }}{{ end }}
```

### `node`

`node "NAME?QUERY@DATACENTER"` gives one node and its services. Without an
argument, it gives the node of the agent. The fields are `.Node` and `.Services`.

```golang
{{ with node }}{{ .Node.Address }}{{ end }}
{{ with node "node1@dc2" }}{{ .Node.Address }}{{ end }}
```

### `nodes`

`nodes "?QUERY@DATACENTER~NEAR"` gives all the nodes. The argument is optional.

```golang
{{ range nodes "@dc2~_agent" }}
{{ .Node }} {{ .Address }}{{ end }}
```

### `datacenters`

`datacenters` gives the names of the datacenters.

```golang
{{ range datacenters }}
{{ . }}{{ end }}
```

`datacenters true` gives only the datacenters that answer. It sends one more
query to each datacenter, so it is slow.

### `partitions`

`partitions` gives the partitions. Each item has a `.Name` and a `.Description`.

```golang
{{ range partitions }}
{{ .Name }}{{ end }}
```

### `peerings`

`peerings "?partition=NAME"` gives the connections to other clusters. The
argument is optional. Some of the fields are `.Name`, `.PeeringState`, `.Meta`
and `.PeerServerAddresses`.

```golang
{{ range peerings }}
{{ .Name }}: {{ .PeeringState }}{{ end }}
```

## OpenBao functions

> [!WARNING]
> These functions write secrets to a file in clear text. Each user who can read
> the file can read the secrets. Set `perms` in the
> [`template` block](configuration.md#the-template-block). Also set
> `error_on_missing_key` to `true`. Without it, the file can contain
> `<no value>` in place of a password.

### `secret`

`secret "PATH"` reads a secret. The fields of the secret are in `.Data`.

```golang
{{ with secret "secret/app" }}{{ .Data.password }}{{ end }}
```

For the KV engine version 2, the fields are in `.Data.data`. You can select a
version. Without it, the function gives the latest version.

```golang
{{ with secret "secret/app?version=1" }}{{ .Data.data.password }}{{ end }}
```

With more arguments, the function writes to OpenBao and gives the response. Each
argument is a `key=value` pair. This template makes a certificate:

```golang
{{ with secret "pki/issue/web" "common_name=web.example.com" "ttl=24h" }}
{{ .Data.certificate }}{{ end }}
```

This template makes a token:

```golang
{{ with secret "auth/token/create" "policies=app" "no_default_policy=true" }}
{{ .Auth.ClientToken }}{{ end }}
```

OpenBao does not tell the program about a change of a secret. The program reads
or renews a secret at these times:

- If OpenBao can renew the secret, the program renews it before its lease ends.
- If the secret has a lease that OpenBao cannot renew, the program reads it again
  after 90 % of the lease. `lease_renewal_threshold` changes this part.
- If the secret has no lease, the program reads it again after 5 minutes.
  `default_lease_duration` changes this time.

### `secrets`

`secrets "PATH"` gives the names of the secrets below a path. Some paths of
OpenBao do not have a list.

```golang
{{ range secrets "secret/" }}
{{ . }}{{ end }}
```

### `pkiCert`

`pkiCert "PATH" "KEY=VALUE"...` gives a certificate. The fields are:

| Field | Contents |
|---|---|
| `.Cert` | The certificate |
| `.Key` | The private key |
| `.CA` | The certificate of the CA |
| `.CAChain` | The list of the certificates of the CA chain |

```golang
{{ with pkiCert "pki/issue/web" "common_name=web.example.com" }}
{{ .Cert }}{{ .CA }}{{ .Key }}{{ end }}
```

OpenBao makes a new certificate for each query. To prevent this, `pkiCert` first
reads the destination file of the template. If that file contains a valid
certificate, the function uses it and does not ask OpenBao. It asks for a new
certificate after 90 % of the life of the old one.

So these conditions apply:

- The destination file must contain the certificate.
- After a restart, a field is empty if the destination file does not contain it.
  For example, `.Key` is empty when the key is only in a different file.

With [`writeToFile`](#writetofile), one template can write the parts to different
files. The flag `preserve_on_empty` keeps the old key when `.Key` is empty. The
mode must let the owner write, because the program opens the file again:

```golang
{{ with pkiCert "pki/issue/web" "common_name=web.example.com" }}
{{ .Cert }}{{ .CA }}
{{ .Key | writeToFile "/etc/web/web.key" "web" "web" "0600" "preserve_on_empty" }}
{{ end }}
```

## Functions for files and programs

### `file`

`file "PATH"` gives the contents of a file. When the file changes, the program
renders the template again. It does not render a template in that file.

```golang
{{ file "/etc/app/banner.txt" }}
```

With `sandbox_path` in the configuration, the function reads only below that
directory.

### `writeToFile`

`writeToFile "PATH" "USER" "GROUP" "MODE" "FLAGS"` writes the piped text to a
file. The user and the group are names or numbers. When both are empty, the owner
does not change. The flags are optional. To use more than one flag, put a comma
between them.

| Flag | Result |
|---|---|
| `append` | Add the text to the end of the file. |
| `newline` | Add a new line after the text. |
| `preserve_on_empty` | If the text is empty, keep the contents of the file. The function still sets the owner and the mode. |

```golang
{{ key "app/cert" | writeToFile "/etc/app/cert.pem" "app" "app" "0644" }}
{{ key "app/ca" | writeToFile "/etc/app/cert.pem" "app" "app" "0644" "append,newline" }}
```

The program writes the files when it has all the data of the template, before it
writes the destination. It writes a file again only when one of its texts changes
or when the file does not exist. So `append` does not add the same text again.
After a restart or a reload, the program writes each file again.

The function does not write to a symbolic link, or to a directory that is a
symbolic link. With `sandbox_path` in the configuration, the function writes only
below that directory.

### `plugin`

`plugin "NAME" "ARGUMENT"...` runs a program and gives its output. See
[Plugins](plugins.md).

```golang
{{ tree "app" | explode | toJSON | plugin "my-plugin" }}
```

The plugin runs only when the program has the data of all the functions before it
in the template. Until then, `plugin` gives an empty text.

A plugin can read and write each file. So a template with a `sandbox_path` cannot
start a plugin, and the function gives an error.

### `env`, `mustEnv` and `envOrDefault`

These functions read an environment variable. They are different when the
variable does not exist or is empty:

| Function | The variable does not exist | The variable is empty |
|---|---|---|
| `env "NAME"` | An empty text | An empty text |
| `mustEnv "NAME"` | An error | An error |
| `envOrDefault "NAME" "DEFAULT"` | The default | An empty text |

```golang
{{ env "CLUSTER_ID" }}
{{ mustEnv "CLUSTER_ID" }}
{{ envOrDefault "CLUSTER_NAME" "main" }}
```

To use a default also for an empty variable, use `or`:

```golang
{{ or (env "TIMEOUT") "5s" }}
```

### `sockaddr`

`sockaddr "TEMPLATE"` finds an address of the computer. The argument is a
[go-sockaddr template](https://pkg.go.dev/github.com/hashicorp/go-sockaddr/template).

```golang
{{ sockaddr "GetPrivateIP" }}
```

### `timestamp`

`timestamp "FORMAT"` gives the time in UTC. Without an argument, the format is
RFC 3339. The argument `unix` gives the number of seconds after 1970-01-01. For
other formats, see [Go time formats](https://pkg.go.dev/time#pkg-constants).

```golang
{{ timestamp }}
{{ timestamp "2006-01-02" }}
{{ timestamp "unix" }}
```

### `executeTemplate`

`executeTemplate "NAME" DATA` renders a template that `define` made. The data is
optional.

```golang
{{ define "line" }}server {{ . }};{{ end }}{{ executeTemplate "line" "web1" }} {{/* server web1; */}}
```

## Functions for lists and maps

### `byTag`, `byMeta` and `byPort`

These functions make groups of services. The result is a map. `byTag` and
`byPort` accept the result of `service`. `byTag` also accepts the result of
`services`.

```golang
{{ range $tag, $services := service "web" | byTag }}
# {{ $tag }}
{{ range $services }}server {{ .Address }}:{{ .Port }}
{{ end }}{{ end }}
```

`byMeta "KEYS"` makes groups from the metadata of the services. To use more than
one key, put a comma between them. The program puts the values together with
`_`. Put `|int` after a key to write its number with five digits. Then the order
of the groups is correct.

```golang
{{ range $group, $services := service "redis|any" | byMeta "env,shard|int" }}
# {{ $group }}
{{ range $services }}server {{ .Address }}:{{ .Port }}
{{ end }}{{ end }}
```

For a service with `env=live` and `shard=1`, the name of the group is
`live_00001`.

### `byKey`

`byKey` makes groups of keys from the result of `tree`. The name of a group is
the first directory of the key. The `.Key` of each item does not contain that
directory.

```golang
{{ range $group, $pairs := tree "groups" | byKey }}{{ $group }}:
{{ range $pairs }}  {{ .Key }}={{ .Value }}
{{ end }}{{ end }}
```

### `explode`

`explode` makes a map with many levels from the result of `tree` or `ls`. Use it
before `toJSON`, `toTOML` and `toYAML`.

```golang
{{ with tree "app" | explode }}{{ .database.host }}{{ end }}
```

### `explodeMap`

`explodeMap` does the same for a map. Each `/` in a key starts a new level.

```golang
{{ scratch.MapSet "m" "a/b" "1" }}{{ scratch.Get "m" | explodeMap | toJSON }} {{/* {"a":{"b":"1"}} */}}
```

### `mergeMap` and `mergeMapWithOverride`

These functions put two maps together. They are different when the two maps have
the same key:

- `mergeMap $base` keeps the value of `$base`.
- `mergeMapWithOverride $base` uses the value of the piped map.

```golang
{{ $a := parseJSON `{"x":1}` }}{{ parseJSON `{"x":2,"y":3}` | mergeMap $a | toJSON }} {{/* {"x":1,"y":3} */}}
{{ $a := parseJSON `{"x":1}` }}{{ parseJSON `{"x":2,"y":3}` | mergeMapWithOverride $a | toJSON }} {{/* {"x":2,"y":3} */}}
```

### `in` and `contains`

These functions give `true` if a list contains an item. Only the order of the
arguments is different.

```golang
{{ $l := split "," "a,b" }}{{ in $l "a" }} {{/* true */}}
{{ $l := split "," "a,b" }}{{ $l | contains "c" }} {{/* false */}}
```

### `containsAll`, `containsAny`, `containsNone` and `containsNotAll`

These functions compare two lists. The first argument is the list of the items
to find.

| Function | Gives `true` if the second list contains |
|---|---|
| `containsAll` | all the items |
| `containsAny` | a minimum of one item |
| `containsNone` | none of the items |
| `containsNotAll` | not all the items |

```golang
{{ $want := split "," "v2,live" }}{{ range service "web" }}{{ if containsAll $want .Tags }}
server {{ .Address }}:{{ .Port }}{{ end }}{{ end }}
```

### `loop`

`loop N` gives the numbers from 0 to `N`, without `N`. `loop M N` starts at `M`.
With two variables in `range`, the first one is the index. The maximum is
10,000,000 numbers.

```golang
{{ range loop 3 }}{{ . }} {{ end }} {{/* 0 1 2 */}}
{{ range $i := loop 5 8 }}{{ $i }} {{ end }} {{/* 5 6 7 */}}
```

## Functions for text

The last argument is the text, so you can pipe the text to each function. The
exceptions are in the table notes.

```golang
{{ "Hello" | toLower }} {{/* hello */}}
{{ "Hello" | toUpper }} {{/* HELLO */}}
{{ "hello world" | toTitle }} {{/* Hello World */}}
{{ " a b " | trimSpace }} {{/* a b */}}
{{ "!!hello!!" | trim "!" }} {{/* hello */}}
{{ "hello world" | trimPrefix "hello " }} {{/* world */}}
{{ "hello world" | trimSuffix " world" }} {{/* hello */}}
{{ "a.b.c" | replaceAll "." "_" }} {{/* a_b_c */}}
{{ "foo.bar" | regexMatch "^foo[.a-z]+$" }} {{/* true */}}
{{ "foo.bar" | regexReplaceAll "foo([.a-z]+)" "$1" }} {{/* .bar */}}
{{ "a,b,c" | split "," | join "-" }} {{/* a-b-c */}}
{{ "a:1,b:2" | splitToMap "," ":" | toJSON }} {{/* {"a":"1","b":"2"} */}}
{{ "x" | indent 4 }} {{/*     x */}}
```

| Function | Result |
|---|---|
| `toLower`, `toUpper`, `toTitle` | The text in small letters, in capital letters, or with a capital letter at the start of each word |
| `trimSpace` | The text without spaces, tabs and new lines at its start and its end |
| `trim "CHARACTERS"` | The text without these characters at its start and its end |
| `trimPrefix "TEXT"`, `trimSuffix "TEXT"` | The text without this start or this end |
| `replaceAll "OLD" "NEW"` | The text with `NEW` in place of each `OLD` |
| `regexMatch "EXPRESSION"` | `true` if the text matches the [regular expression](https://pkg.go.dev/regexp/syntax) |
| `regexReplaceAll "EXPRESSION" "NEW"` | The text with `NEW` in place of each match. `$1` is the first group. |
| `split "SEPARATOR"` | A list of the parts of the text |
| `join "SEPARATOR"` | One text from a list |
| `splitToMap "SEPARATOR" "KEY-SEPARATOR"` | A map from the parts of the text |
| `indent N` | The text with `N` spaces at the start of each line |

### Base64 and hash functions

```golang
{{ "hello" | base64Encode }} {{/* aGVsbG8= */}}
{{ "aGVsbG8=" | base64Decode }} {{/* hello */}}
{{ "a?b>" | base64URLEncode }} {{/* YT9iPg== */}}
{{ "YT9iPg==" | base64URLDecode }} {{/* a?b> */}}
{{ "hello" | sha256Hex }} {{/* 2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824 */}}
{{ "hello" | md5sum }} {{/* 5d41402abc4b2a76b9719d911017c592 */}}
```

`base64URLEncode` uses only characters that are safe in a URL. Do not use
`md5sum` for security.

`hmacSHA256Hex "MESSAGE" "KEY"` gives an HMAC-SHA-256 sum. The first argument is
the message, and the piped text is the key.

```golang
{{ key "app/hmac-key" | hmacSHA256Hex "message" }}
```

## Functions for data formats

### `parseJSON`, `parseYAML` and the other parse functions

These functions make data from a text.

| Function | Result |
|---|---|
| `parseJSON`, `parseYAML` | A map, a list or a value |
| `parseBool` | `true` or `false` |
| `parseInt`, `parseUint` | An integer |
| `parseFloat` | A number with a decimal point |

```golang
{{ with `{"name":"web"}` | parseJSON }}{{ .name }}{{ end }} {{/* web */}}
{{ if "true" | parseBool }}on{{ end }} {{/* on */}}
{{ "40" | parseInt | add 2 }} {{/* 42 */}}
```

An empty text gives an empty result and no error. So these functions accept the
empty value of `key` in the first render.

### `toJSON`, `toYAML` and `toTOML`

These functions make a text from data.

| Function | Result |
|---|---|
| `toJSON` | JSON on one line |
| `toJSONPretty` | JSON on many lines |
| `toUnescapedJSON`, `toUnescapedJSONPretty` | The same, but `&`, `<` and `>` do not change |
| `toYAML` | YAML |
| `toTOML` | TOML |

```golang
{{ tree "app" | explode | toJSONPretty }}
```

```golang
{{ parseJSON `{"u":"a?b&c"}` | toJSON }} {{/* {"u":"a?b\u0026c"} */}}
{{ parseJSON `{"u":"a?b&c"}` | toUnescapedJSON }} {{/* {"u":"a?b&c"} */}}
```

The KV store contains only texts. So the number `5` in a key becomes `"5"` in the
result.

## Functions for numbers

The functions accept integers and numbers with a decimal point. Examine the order
of the arguments: the piped number is the number that changes.

```golang
{{ 1 | add 2 }} {{/* 3 */}}
{{ 5 | subtract 2 }} {{/* 3 */}}
{{ 2 | multiply 3 }} {{/* 6 */}}
{{ 10 | divide 2 }} {{/* 5 */}}
{{ 5 | modulo 2 }} {{/* 1 */}}
{{ minimum 2 5 }} {{/* 2 */}}
{{ maximum 2 5 }} {{/* 5 */}}
```

Without a pipe, the changed number is the second argument. So `subtract 2 5`
gives 3, and `divide 2 10` gives 5.

## The scratch functions

`scratch` keeps data for the time of one render. Other templates cannot read it.

| Function | Result |
|---|---|
| `scratch.Set "KEY" VALUE` | Keeps a value. |
| `scratch.SetX "KEY" VALUE` | Keeps a value only if the key has no value. |
| `scratch.Get "KEY"` | Gives the value. |
| `scratch.Key "KEY"` | Gives `true` if the key exists. |
| `scratch.MapSet "MAP" "KEY" VALUE` | Keeps a value in a map. |
| `scratch.MapSetX "MAP" "KEY" VALUE` | Keeps a value in a map only if the key has no value. |
| `scratch.MapValues "MAP"` | Gives the values of a map. The order is the order of the keys. |

```golang
{{ scratch.Set "a" "1" }}{{ scratch.SetX "a" "2" }}{{ scratch.Get "a" }} {{/* 1 */}}
{{ scratch.Key "b" }} {{/* false */}}
{{ scratch.MapSet "m" "y" "2" }}{{ scratch.MapSet "m" "x" "1" }}{{ range scratch.MapValues "m" }}{{ . }} {{ end }} {{/* 1 2 */}}
```

## Sprig functions

You can use the functions of the [Sprig library][sprig]. Put `sprig_` before the
name:

```golang
{{ "hello" | sprig_repeat 2 }} {{/* hellohello */}}
```

## Functions to find errors

These functions show the type and the contents of a value. They come from the
[spew library](https://pkg.go.dev/github.com/davecgh/go-spew/spew).

| Function | Result |
|---|---|
| `spew_dump VALUE` | Writes the value to the standard output. |
| `spew_sdump VALUE` | Gives the value as text in the template. |
| `spew_printf "FORMAT" VALUE...` | Writes the values to the standard output. |
| `spew_sprintf "FORMAT" VALUE...` | Gives the values as text in the template. |

The format `%v` is short. `%+v` adds the addresses of pointers, `%#v` adds the
types, and `%#+v` adds both.

```golang
{{ parseJSON `{"a":true}` | spew_sprintf "%v" }} {{/* map[a:true] */}}
{{ parseJSON `{"a":true}` | spew_sprintf "%#v" }} {{/* (map[string]interface {})map[a:(bool)true] */}}
```

[text-template]: https://pkg.go.dev/text/template
[sprig]: https://masterminds.github.io/sprig/

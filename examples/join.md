# Join: a list with a separator

The function `join` puts a comma between the items of a list of texts. For a list
of services, use `range` with an index. This template writes the addresses of
the service `memcached` to one variable:

```text
export MEMCACHED_SERVERS="{{ range $i, $s := service "memcached" }}{{ if $i }},{{ end }}{{ $s.Address }}:{{ $s.Port }}{{ end }}"
```

Write the template to `/etc/miso-template/memcached.ctmpl`. All users must read
the result, so set its mode in the configuration file
`/etc/miso-template/memcached.cue`:

```cue
template: [{
  source:      "/etc/miso-template/memcached.ctmpl"
  destination: "/etc/profile.d/memcached.sh"
  perms:       "0644"
}]
```

Then start Miso Template:

```shell
miso-template -config /etc/miso-template/memcached.cue
```

The result:

```text
export MEMCACHED_SERVERS="10.0.0.11:11211,10.0.0.12:11211"
```

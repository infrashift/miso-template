# HAProxy: a load balancer

This template reads some settings from the KV store and the servers from the
service catalog. See the [HAProxy documentation](https://docs.haproxy.org/) for
the configuration file.

```text
global
    maxconn {{ key "service/haproxy/maxconn" }}

defaults
    mode http{{ range ls "service/haproxy/timeouts" }}
    timeout {{ .Key }} {{ .Value }}{{ end }}

listen http-in
    bind *:8000{{ range service "web" }}
    server {{ .Node }}-{{ .Port }} {{ .Address }}:{{ .Port }}{{ end }}
```

Write the template to `/etc/miso-template/haproxy.ctmpl`. Write the settings to
the KV store. Then start Miso Template:

```shell
miso kv put service/haproxy/maxconn 4000
miso kv put service/haproxy/timeouts/connect 5s
miso kv put service/haproxy/timeouts/client 50s
miso kv put service/haproxy/timeouts/server 50s

miso-template -template \
  "/etc/miso-template/haproxy.ctmpl:/etc/haproxy/haproxy.cfg:systemctl reload haproxy"
```

The result:

```text
global
    maxconn 4000

defaults
    mode http
    timeout client 50s
    timeout connect 5s
    timeout server 50s

listen http-in
    bind *:8000
    server node1-8080 10.0.0.11:8080
    server node2-8081 10.0.0.12:8081
```

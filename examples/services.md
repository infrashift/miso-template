# Service list: the addresses of all services

One query can use the result of a different query. This template gets all the
services, and then the healthy instances of each of them:

```text
{{ range services }}# {{ .Name }}{{ range service .Name }}
{{ .Address }}{{ end }}

{{ end }}
```

Write the template to `/tmp/all.ctmpl`. Then start Miso Template:

```shell
miso-template -template "/tmp/all.ctmpl:/tmp/all"
```

The result:

```text
# miso
10.0.0.1

# web
10.0.0.11
10.0.0.12
```

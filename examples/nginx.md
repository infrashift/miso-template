# NGINX: a load balancer for all services

This template makes one path for each service of OpenMiso. See the
[NGINX documentation](https://nginx.org/en/docs/) for the configuration file.

```text
{{ range services }}{{ $name := .Name }}
upstream {{ $name }} {
  zone upstream-{{ $name }} 64k;
{{- range service $name }}
  server {{ .Address }}:{{ .Port }} max_fails=3 fail_timeout=60;
{{- else }}
  server 127.0.0.1:65535; # There is no healthy instance, so NGINX gives the error 502.
{{- end }}
}
{{ end }}
server {
  listen 80 default_server;
{{ range services }}
  location /{{ .Name }}/ {
    proxy_pass http://{{ .Name }}/;
  }
{{ end }}}
```

The template also makes a path for the service `miso`, which is the OpenMiso
servers. If clients must not connect to it, put `{{ if ne .Name "miso" }}` in each
`range` of the services.

Write the template to `/etc/miso-template/nginx.ctmpl`. Then start Miso Template:

```shell
miso-template -template \
  "/etc/miso-template/nginx.ctmpl:/etc/nginx/conf.d/default.conf:nginx -s reload"
```

The result for one service with the name `web`:

```text
upstream web {
  zone upstream-web 64k;
  server 10.0.0.11:8080 max_fails=3 fail_timeout=60;
  server 10.0.0.12:8081 max_fails=3 fail_timeout=60;
}

server {
  listen 80 default_server;

  location /web/ {
    proxy_pass http://web/;
  }
}
```

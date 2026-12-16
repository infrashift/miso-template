# Varnish: a cache with more than one server

This template makes one backend for each instance of the service `web`. See the
[Varnish documentation](https://varnish-cache.org/docs/) for the configuration
file. The name of a backend cannot contain `-`, so the template uses the index
of the instance.

```text
vcl 4.1;

import directors;
{{ range $i, $s := service "web" }}
backend web_{{ $i }} {
    .host = "{{ $s.Address }}";
    .port = "{{ $s.Port }}";
}
{{ end }}
sub vcl_init {
    new web = directors.round_robin();
{{- range $i, $s := service "web" }}
    web.add_backend(web_{{ $i }});
{{- end }}
}

sub vcl_recv {
    set req.backend_hint = web.backend();
}
```

Write the template to `/etc/miso-template/varnish.ctmpl`. Then start Miso
Template:

```shell
miso-template -template \
  "/etc/miso-template/varnish.ctmpl:/etc/varnish/default.vcl:systemctl reload varnish"
```

The result:

```text
vcl 4.1;

import directors;

backend web_0 {
    .host = "10.0.0.11";
    .port = "8080";
}

backend web_1 {
    .host = "10.0.0.12";
    .port = "8081";
}

sub vcl_init {
    new web = directors.round_robin();
    web.add_backend(web_0);
    web.add_backend(web_1);
}

sub vcl_recv {
    set req.backend_hint = web.backend();
}
```

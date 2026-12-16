# Apache httpd: a reverse proxy from service tags

This template makes one group of servers for each tag of the service `web`. See
the [Apache httpd documentation](https://httpd.apache.org/docs/) for the
configuration file.

```text
{{ range $tag, $services := service "web" | byTag }}
# The servers with the tag "{{ $tag }}"
<Proxy balancer://{{ $tag }}>
{{ range $services }}  BalancerMember http://{{ .Address }}:{{ .Port }}
{{ end }}  ProxySet lbmethod=bybusyness
</Proxy>
Redirect permanent /api/{{ $tag }} /api/{{ $tag }}/
ProxyPass /api/{{ $tag }}/ balancer://{{ $tag }}/
ProxyPassReverse /api/{{ $tag }}/ balancer://{{ $tag }}/
{{ end }}
```

Write the template to `/etc/miso-template/balancer.ctmpl`. Then start Miso
Template:

```shell
miso-template -template \
  "/etc/miso-template/balancer.ctmpl:/etc/httpd/conf.d/balancer.conf:systemctl reload httpd"
```

The result for the tag `frontend`:

```text
# The servers with the tag "frontend"
<Proxy balancer://frontend>
  BalancerMember http://10.0.0.11:8080
  BalancerMember http://10.0.0.12:8081
  ProxySet lbmethod=bybusyness
</Proxy>
Redirect permanent /api/frontend /api/frontend/
ProxyPass /api/frontend/ balancer://frontend/
ProxyPassReverse /api/frontend/ balancer://frontend/
```

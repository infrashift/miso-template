# OpenBao certificates: the parts in different files

When OpenBao makes a certificate, one response contains the certificate, its
private key and the certificate of the CA. Most programs need these parts in
different files.

When templates have the same query with the same arguments, Miso Template sends
it one time and all the templates use the same response. So write one template
for each file:

```cue
template: [
  {
    contents:    "{{ with secret \"pki/issue/web\" \"common_name=web.example.com\" }}{{ .Data.certificate }}\n{{ end }}"
    destination: "/etc/web/web.crt"
  },
  {
    contents:    "{{ with secret \"pki/issue/web\" \"common_name=web.example.com\" }}{{ .Data.issuing_ca }}\n{{ end }}"
    destination: "/etc/web/ca.crt"
  },
  {
    contents:    "{{ with secret \"pki/issue/web\" \"common_name=web.example.com\" }}{{ .Data.private_key }}\n{{ end }}"
    destination: "/etc/web/web.key"
    perms:       "0600"
  },
]
```

Start Miso Template with the address and the token of OpenBao:

```shell
export BAO_ADDR="https://openbao.example.com:8200"
export BAO_TOKEN="..."
miso-template -config /etc/miso-template/web.cue
```

Miso Template asks for a new certificate before the old one expires. It also
asks for a new certificate each time it starts. To use the old certificate after
a restart, use [`pkiCert`](../docs/templating-language.md#pkicert).

To make two certificates with the same arguments, start Miso Template two times.

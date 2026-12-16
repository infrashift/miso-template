exec {
  command = ["haproxy", "-f", "haproxy.cfg"]
}

template {
  source      = "ca.crt.ctmpl"
  destination = "ca.crt"
}

template {
  source      = "ingress.pem.ctmpl"
  destination = "ingress.pem"
  perms       = 0600
}

template {
  source      = "haproxy.cfg.ctmpl"
  destination = "haproxy.cfg"
}

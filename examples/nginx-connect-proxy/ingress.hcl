exec {
  command = ["nginx", "-p", ".", "-c", "nginx.conf"]
}

template {
  source      = "ingress.crt.ctmpl"
  destination = "ingress.crt"
}

template {
  source      = "ingress.key.ctmpl"
  destination = "ingress.key"
  perms       = 0600
}

template {
  source      = "nginx.conf.ctmpl"
  destination = "nginx.conf"
}

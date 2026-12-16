exec: command: ["haproxy", "-f", "haproxy.cfg"]
template: [
	{
		source:      "ca.crt.ctmpl"
		destination: "ca.crt"
	},
	{
		source:      "ingress.pem.ctmpl"
		destination: "ingress.pem"
		perms:       "0600"
	},
	{
		source:      "haproxy.cfg.ctmpl"
		destination: "haproxy.cfg"
	},
]

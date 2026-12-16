exec: command: ["nginx", "-p", ".", "-c", "nginx.conf"]
template: [
	{
		source:      "ingress.crt.ctmpl"
		destination: "ingress.crt"
	},
	{
		source:      "ingress.key.ctmpl"
		destination: "ingress.key"
		perms:       "0600"
	},
	{
		source:      "nginx.conf.ctmpl"
		destination: "nginx.conf"
	},
]

// The services of the example. The sidecar proxy of "webserver" accepts the
// connections of the service mesh.
services: {
	ingress: port: 8080
	webserver: {
		port: 8000
		connect: sidecar_service: {}
	}
}

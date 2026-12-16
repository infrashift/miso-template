# HAProxy in the mesh: an entry to the service mesh

This example lets a client outside the service mesh of OpenMiso connect to a
service in the mesh. HAProxy does not need a sidecar proxy. Miso Template gives it
the certificate of the service `ingress`, so HAProxy can connect to the sidecar
proxy of the service `webserver`.

> [!WARNING]
> This is an example for one computer. It is not secure: the agent runs in the
> dev mode, and HAProxy accepts HTTP without encryption.

The files are in the directory [`haproxy-connect-proxy`](haproxy-connect-proxy):

| File | Contents |
|---|---|
| [`services.cue`](haproxy-connect-proxy/services.cue) | The two services `ingress` and `webserver` |
| [`ingress.cue`](haproxy-connect-proxy/ingress.cue) | The configuration of Miso Template |
| [`ca.crt.ctmpl`](haproxy-connect-proxy/ca.crt.ctmpl) | The root certificates of the mesh |
| [`ingress.pem.ctmpl`](haproxy-connect-proxy/ingress.pem.ctmpl) | The certificate and the key of `ingress` |
| [`haproxy.cfg.ctmpl`](haproxy-connect-proxy/haproxy.cfg.ctmpl) | The configuration of HAProxy |

You need `miso`, `miso-template`, HAProxy, Python 3 and `curl`.

## Start the example

Do each step in its own terminal, in the directory `examples/haproxy-connect-proxy`.

1. Start the agent with the two services:

   ```shell
   miso agent -dev -config=services.cue
   ```

2. Start a web server on the port 8000. Give it its own directory, because the
   directory of the example gets a private key:

   ```shell
   mkdir -p www
   echo "Hello from the mesh" > www/index.html
   python3 -m http.server 8000 --bind 127.0.0.1 --directory www
   ```

3. Start the sidecar proxy of the web server:

   ```shell
   miso connect proxy -sidecar-for webserver
   ```

4. Start Miso Template. It writes the files and then starts HAProxy:

   ```shell
   miso-template -config ingress.cue
   ```

5. Send a request to HAProxy:

   ```shell
   curl http://localhost:8080
   ```

   The result is `Hello from the mesh`.

When a certificate or an address changes, Miso Template writes the files and
starts HAProxy again.


## Block the connection

The intentions of OpenMiso also apply to `ingress`. This command blocks the
connection:

```shell
miso intention create -deny ingress webserver
```

Now `curl` shows an error from HAProxy. This command permits the connection again:

```shell
miso intention delete ingress webserver
```

At the end, stop each program with Ctrl+C. Then delete the files that the
templates made. One of them contains a private key.

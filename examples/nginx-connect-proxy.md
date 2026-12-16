# NGINX in the mesh: an entry to the service mesh

This example lets a client outside the service mesh of OpenMiso connect to a
service in the mesh. NGINX does not need a sidecar proxy. Miso Template gives it
the certificate of the service `ingress`, so NGINX can connect to the sidecar
proxy of the service `webserver`.

> [!WARNING]
> This is an example for one computer. It is not secure: the agent runs in the
> dev mode, and NGINX accepts HTTP without encryption.

The files are in the directory [`nginx-connect-proxy`](nginx-connect-proxy):

| File | Contents |
|---|---|
| [`services.cue`](nginx-connect-proxy/services.cue) | The two services `ingress` and `webserver` |
| [`ingress.cue`](nginx-connect-proxy/ingress.cue) | The configuration of Miso Template |
| [`ingress.crt.ctmpl`](nginx-connect-proxy/ingress.crt.ctmpl) | The certificate of `ingress` |
| [`ingress.key.ctmpl`](nginx-connect-proxy/ingress.key.ctmpl) | The key of `ingress` |
| [`nginx.conf.ctmpl`](nginx-connect-proxy/nginx.conf.ctmpl) | The configuration of NGINX |

You need `miso`, `miso-template`, NGINX, Python 3 and `curl`.

## Start the example

Do each step in its own terminal, in the directory `examples/nginx-connect-proxy`.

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

4. Start Miso Template. It writes the files and then starts NGINX:

   ```shell
   miso-template -config ingress.cue
   ```

5. Send a request to NGINX:

   ```shell
   curl http://localhost:8080
   ```

   The result is `Hello from the mesh`.

When a certificate or an address changes, Miso Template writes the files and
starts NGINX again.

> [!WARNING]
> In this example, NGINX does not examine the certificate of the sidecar proxy.
> That certificate contains the name of the service as a URI, and NGINX compares
> only DNS names. Use [HAProxy](haproxy-connect-proxy.md) if the proxy must
> examine the certificate.


## Block the connection

The intentions of OpenMiso also apply to `ingress`. This command blocks the
connection:

```shell
miso intention create -deny ingress webserver
```

Now `curl` shows an error from NGINX. This command permits the connection again:

```shell
miso intention delete ingress webserver
```

At the end, stop each program with Ctrl+C. Then delete the files that the
templates made. One of them contains a private key.

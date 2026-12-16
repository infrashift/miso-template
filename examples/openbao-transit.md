# OpenBao transit keys: the rotation of an encryption key

The [transit engine](https://openbao.org/docs/secrets/transit/) of OpenBao can
export an encryption key. A program can then encrypt large data on its own
computer. In this example, a key in the KV store of OpenMiso contains the
version of the encryption key. When you change that version, each computer gets
the new encryption key.

## Make the key

You need the `miso`, `bao` and `miso-template` commands.

1. Start the two servers in the dev mode, each in its own terminal:

   ```shell
   miso agent -dev
   ```

   ```shell
   bao server -dev -dev-root-token-id=root
   ```

2. Make an encryption key that OpenBao can export:

   ```shell
   export BAO_ADDR="http://127.0.0.1:8200"
   export BAO_TOKEN="root"
   bao secrets enable transit
   bao write -f transit/keys/example exportable=true
   ```

3. Make a token that can only read the key:

   ```shell
   bao policy write example-key - <<EOF
   path "transit/export/encryption-key/example/*" {
     capabilities = ["read"]
   }
   EOF
   bao token create -policy=example-key -field=token > example.token
   chmod 600 example.token
   ```

4. Write the version to OpenMiso:

   ```shell
   miso kv put app/key-version 1
   ```

## Export the key

1. Write this template to the file `example.ctmpl`:

   ```text
   {{ with key "app/key-version" }}{{ $version := . -}}
   {{ with secret (printf "transit/export/encryption-key/example/%s" $version) -}}
   {{ index .Data.keys $version }}
   {{ end }}{{ end }}
   ```

2. Write this configuration to the file `example.cue`:

   ```cue
   openbao: {
     address:                  "http://127.0.0.1:8200"
     openbao_agent_token_file: "example.token"
   }
   template: [{
     source:      "example.ctmpl"
     destination: "example.key"
     perms:       "0600"
   }]
   ```

3. Start Miso Template:

   ```shell
   miso-template -config example.cue
   ```

   The file `example.key` contains the version 1 of the key.

## Change the key

1. Make a new version of the key in OpenBao:

   ```shell
   bao write -f transit/keys/example/rotate
   ```

2. Write the new version to OpenMiso:

   ```shell
   miso kv put app/key-version 2
   ```

Miso Template writes the new key to `example.key`.

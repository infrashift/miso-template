---
x-okfw-id: "01a27fb4-4903-7f35-a9fa-72fb52a2286e"
title: "ADR-0003: OpenBao replaces Vault"
type: "ADR"
tags:
  - "adr"
x-okfw-created: "2026-12-16T10:34:11-06:00"
x-okfw-timestamp: "2026-12-16T10:34:11-06:00"
description: "The program uses the OpenBao client, and its settings, variables, messages and documents say OpenBao, not Vault."
---

# ADR-0003: OpenBao replaces Vault

**Status:** Accepted
**Date:** 2026-12-16

## Context

- OpenBao is the open-source fork of Vault (MPL-2.0). OpenMiso and OpenRonin use its client already.
- 46 files of consul-template have the word Vault, in about 1,560 lines.
- The project owner decided on 2026-12-16 to change each Vault reference to OpenBao.
- The OpenBao client reads each `BAO_*` variable first. When it is not set, the client reads the `VAULT_*` variable.

## Decision

- Phase 3 replaces `github.com/hashicorp/vault/api` with `github.com/openbao/openbao/api/v2`.
- Phase 3 changes the `vault` configuration block to `openbao`, and the `VAULT_*` variables to `BAO_*`.
- Phase 3 changes the Go identifiers, the messages, the documents and the examples.
- The program ignores the `VAULT_*` variables. The project owner decided this on 2026-12-16, so that an old `VAULT_TOKEN` has no effect.
- The tests run the OpenBao `bao` server, pinned in `tools.lock`.
- The copyright lines and the HashiCorp changelog do not change.
- Only the `config` package reads the environment. The OpenBao client reads no variable, so each setting has one source.

Some names stay, because OpenBao itself still uses them:

- The file `~/.vault-token`. The command `bao login` writes it.
- The HTTP headers `X-Vault-*` and the prefix `vault:v1:` of encrypted data.
- The `vault` block in the configuration of the OpenBao agent.
- The Go constants `api.EnvVault*`. Their values are the names of the `BAO_*` variables.

## Consequences

- Each configuration file with a `vault` block must change. The program gives an error for this block.
- Each `-vault-*` option becomes an `-openbao-*` option.
- The child process gets `BAO_*` variables, not `VAULT_*` variables.
- The variables of the client library, for example `BAO_MAX_RETRIES` and `BAO_CLIENT_TIMEOUT`, have no effect. The `retry` block has the settings for the retries.
- The settings of the agent in OpenMiso and OpenRonin still use the name `vault`. This project goes further than these two.
- The Kubernetes login needs `github.com/openbao/openbao/api/auth/kubernetes/v2`, because the Vault module does not fit the OpenBao client.

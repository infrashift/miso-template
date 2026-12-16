# Changelog

> [!IMPORTANT]
> **Miso Template is a hard fork of HashiCorp consul-template 0.43.1.**
>
> The fork starts from the tag `v0.43.1` (commit `8e6aee44`, 21 October 2026).
> That release has the Mozilla Public License 2.0 (MPL-2.0). Miso Template is
> also licensed under MPL-2.0.
>
> Miso Template makes changes that are not compatible with consul-template. So
> the version numbers start again at 0.1.0.
>
> Miso Template is not a HashiCorp product. HashiCorp does not support it.
> "Consul", "Vault", "Nomad" and "HashiCorp" are trademarks of HashiCorp, Inc.

This file records each change to Miso Template that a user can see. The format
obeys [Keep a Changelog 1.1.0](https://keepachangelog.com/en/1.1.0/). The file
[CHANGELOG-HASHICORP-CONSUL-TEMPLATE-0.43.1.md](CHANGELOG-HASHICORP-CONSUL-TEMPLATE-0.43.1.md)
has the changes before the fork.

Each release has a SemVer number, for example `0.1.0`, and a CalVer number in
the form `YYYYMM.N`, for example `202612.1`. `zmake calver` prints the next
CalVer number.

## [Unreleased]

### Added

- The configuration block `openbao`, the options `-openbao-*` and the
  environment variables `BAO_*`.

### Changed

- OpenBao replaces Vault. Change the `vault` block to `openbao`,
  `vault_agent_token_file` to `openbao_agent_token_file`, the options
  `-vault-*` to `-openbao-*`, and the variables `VAULT_*` to `BAO_*`. The
  program gives an error for a `vault` block, and it ignores the `VAULT_*`
  variables.
- A child process gets the `BAO_*` variables, not the `VAULT_*` variables.
- The variables of the client library that have no setting in the configuration,
  for example `BAO_MAX_RETRIES` and `BAO_CLIENT_TIMEOUT`, have no effect.
- The build needs Go 1.27. The Go modules have new versions.

### Fixed

- After a reload, the program uses the new `default_lease_duration` and
  `lease_renewal_threshold`.
- The renewal time of a certificate has a random part. Many clients then do not
  call OpenBao at the same time.
- An incorrect type in a response of the server does not stop the program.

### Security

- The debug log does not contain the Kubernetes service account token.
- `golang.org/x/net` v0.65.0 corrects GO-2026-7051.

### Removed

- The `vault` configuration block, the `-vault-*` options and the support for
  the `VAULT_*` variables.
- The template functions `nomadService`, `nomadServices`, `nomadVar`,
  `nomadVarExists`, `nomadVarList` and `nomadVarListSafe`, and the `nomad`
  configuration block. A template or a configuration that uses them gives an
  error.
- The HashiCorp release pipeline, the HashiCorp GitHub workflows and the
  Dependabot configuration.

[Unreleased]: https://github.com/infrashift/miso-template/commits/miso-template

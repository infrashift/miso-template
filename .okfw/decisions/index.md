# decisions

<!-- okfw:generated — maintained by okfw; edits here are overwritten -->

## Concepts

* [ADR-0001: Hard fork and license policy](adr-0001-hard-fork-and-license-policy--01a27fb448f9.md) - The fork starts at consul-template v0.43.1. It can use a later upstream change only while the upstream license is MPL-2.0.
* [ADR-0002: Name and command](adr-0002-name-and-command--01a27fb448fe.md) - The project is OpenMiso Template, and the command is miso-template.
* [ADR-0003: OpenBao replaces Vault](adr-0003-openbao-replaces-vault--01a27fb44903.md) - The program uses the OpenBao client, and its settings, variables, messages and documents say OpenBao, not Vault.
* [ADR-0004: Remove the Nomad functions](adr-0004-remove-the-nomad-functions--01a27fb44909.md) - The six template functions that read Nomad services and variables go away, with the Nomad API client.
* [ADR-0005: Build system, quality gates and releases](adr-0005-build-system-quality-gates-and-releases--01a27fb4490e.md) - zmake with Make parity runs the same gates as OpenMiso, and one CI workflow runs them.
* [ADR-0006: CUE replaces HCL](adr-0006-cue-replaces-hcl--01a27fb44913.md) - The configuration files use CUE, as in OpenMiso and OpenRonin.
* [ADR-0007: The OpenMiso client replaces the Consul client](adr-0007-the-openmiso-client-replaces-the-consul-client--01a27fb44919.md) - The program speaks to OpenMiso only, so the functions that OpenMiso does not have go away.
* [ADR-0008: sandbox_path limits each function that uses files](adr-0008-sandbox-path-limits-each-function-that-uses-files--01a280396ee1.md) - sandbox_path limits file and writeToFile to one directory, and a template with it cannot start a plugin.
* [ADR-0009: Linux only](adr-0009-linux-only--01a28065e171.md) - The project supports only Linux, as OpenMiso and OpenRonin do.
* [ADR-0010: log/slog replaces the package log](adr-0010-log-slog-replaces-the-package-log--01a282ab826e.md) - The code logs with log/slog, and a program that uses the library gives the logger to the runner.


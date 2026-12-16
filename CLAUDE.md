# Miso Template

Miso Template is a hard fork of consul-template 0.43.1 (commit `8e6aee44`,
MPL-2.0). The command becomes `miso-template` in phase 3. The OKF wiki in
`.okfw/` holds the decisions, the roadmap, the bug register and the metrics.
Read `.okfw/index.md` first. The sibling forks OpenMiso (`../consul`) and
OpenRonin (`../nomad`) use the same gates and the same wiki layout.

## Rules

- Do not copy code from Consul 1.16.4 or later, from Vault 1.15 or later, from
  Nomad 1.7 or later, or from an Enterprise product. That code uses the BUSL
  license or is not public (ADR-0001).
- A later consul-template release can give a change only if the `LICENSE` file
  of that release is still MPL-2.0. Examine it each time (ADR-0001).
- Keep each HashiCorp and IBM copyright line and each SPDX line.
- Use the name OpenBao, not Vault, in new code, settings and documents
  (ADR-0003).
- Write documents and code comments in ASD-STE100.
- Follow the NASA Power of 10 rules.
- Do not push to the `origin` remote. It is the HashiCorp repository.

## Build and gates

- Use `zmake <task>`. `make <task>` also works. `zmake help` lists the tasks.
- Run `zmake tools-install` once. It installs the pinned tools in `.tools/`.
- When you change the `Makefile`, make the same change in the `ZMakefile`.
  `zmake parity` checks this.
- Work in phases on the `miso-template` branch. Work in a loop: change, lint,
  verify. Repeat until `zmake verify` passes. Start the next phase only when
  the current phase passes.
- Update the OKF wiki in the same change: the roadmap, the bug register, the
  decisions and the LOC and findings metrics (`zmake loc`).
- Add a line to `CHANGELOG.md` under `## [Unreleased]` for each change that a
  user can see. Do not change
  `CHANGELOG-HASHICORP-CONSUL-TEMPLATE-0.43.1.md`.
- Do not change `index.md` or `log.md` in the wiki. okfw generates them. Use
  `okfw move` and `okfw delete`, not `mv` and `rm`.

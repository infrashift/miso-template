---
x-okfw-id: "01a27fb4-492b-785a-9336-49621f7a72ad"
title: "Roadmap"
type: "Roadmap"
tags:
  - "roadmap"
x-okfw-created: "2026-12-16T10:34:11-06:00"
x-okfw-timestamp: "2026-12-16T10:34:11-06:00"
description: "The phases of Miso Template, with the state and the contents of each phase."
---

# Roadmap

The project owner accepted this plan on 2026-12-16. The private repository is `infrashift/miso-template` on GitHub (2026-12-16). The git remote is `miso-template`. Ask the project owner before you push.

| Phase | State | Contents |
|---|---|---|
| 1 | Done (2026-12-16) | Build, gates, wiki and CI workflow ([ADR-0005](/decisions/adr-0005-build-system-quality-gates-and-releases--01a27fb4490e.md)). Remove the HashiCorp pipeline and its Dependabot configuration. Phase 3 adds a new Dependabot configuration. |
| 2 | Done (2026-12-16) | Correct the reachable vulnerability. Update the modules. Make `zmake ci` fail on a reachable vulnerability. |
| 3 | Done (2026-12-16) | Change the name ([ADR-0002](/decisions/adr-0002-name-and-command--01a27fb448fe.md)). Use OpenBao ([ADR-0003](/decisions/adr-0003-openbao-replaces-vault--01a27fb44903.md)) and OpenMiso ([ADR-0007](/decisions/adr-0007-the-openmiso-client-replaces-the-consul-client--01a27fb44919.md)). Remove the Nomad functions ([ADR-0004](/decisions/adr-0004-remove-the-nomad-functions--01a27fb44909.md)). Write the documents in STE. |
| 4 | Done (2026-12-16) | Make the defaults safe: see the [Bug register](/bugs/bug-register--01a27fb4491f.md). CUE replaces HCL ([ADR-0006](/decisions/adr-0006-cue-replaces-hcl--01a27fb44913.md)). |
| 5 | Done (2026-12-16) | Correct the lint findings: see the [baseline](/metrics/loc-and-findings-baseline--01a27fb44925.md). |
| 6 | Done (2026-12-17) | Use the fork in OpenRonin. OpenRonin Phase 10 uses commit `318b420d`, and its gates and root checks pass. |
| 7 | Done (2026-12-17) | `log/slog` replaces the package `log` ([ADR-0010](/decisions/adr-0010-log-slog-replaces-the-package-log--01a282ab826e.md)). OpenRonin gives its logger to the runner. |
| Release | Done (2026-12-19) | The first release, v0.1.0 (`0.1.0+202612.1`): the tags `v0.1.0` and `202612.1`, the `tar.gz` archives for `linux/amd64` and `linux/arm64` and the GitHub release. The tests use the OpenMiso release v0.1.0. See [Release procedure](/guides/release-procedure--01a28d4392bf.md). |

[ADR-0001](/decisions/adr-0001-hard-fork-and-license-policy--01a27fb448f9.md) has the license policy.

## Steps of phase 3

1. Done: remove the Nomad functions, the `nomad` block and the Nomad client.
2. Done: use OpenBao. The program ignores the `VAULT_*` variables.
3. Done: use OpenMiso. The tests also use its namespaces and partitions.
4. Done: change the module path, the command and the version number.
5. Done: write the documents in STE. The examples of the documents ran against OpenMiso and OpenBao servers. NGINX, HAProxy, Apache httpd and Varnish did not run, only their templates.

## Steps of phase 4

1. Done: `writeToFile` and `plugin` wait for the data. A command gets no credentials from the configuration. `SIGTERM` stops the program. A new file has the mode 0600.
2. Done: correct the other open problems of the [Bug register](/bugs/bug-register--01a27fb4491f.md).
3. Done: CUE replaces HCL ([ADR-0006](/decisions/adr-0006-cue-replaces-hcl--01a27fb44913.md)).

## Steps of phase 5

When the code of a package is clean, its path goes in `.lint-clean-code`. Then the code gates examine all its lines. The STE gate examines only the comments that changed.

1. Done: `version`, `signals`, `child`, `logging` and `renderer`. Support only Linux ([ADR-0009](/decisions/adr-0009-linux-only--01a28065e171.md)).
2. Done: `watch` and `test`.
3. Done: `dependency`.
4. Done: `config`.
5. Done: `template`.
6. Done: `manager` and the main package. The strict linters find no issue in the main module.

## Steps of phase 6

The work is in the OpenRonin repository, on the branch `phase-10-openmiso`. ADR-0040 of OpenRonin has the plan.

1. Done: `DisableEnvironment`. OpenRonin takes its settings only from its files, so its templates must not get a token from the environment.
2. Done: OpenRonin uses the packages `config`, `manager`, `renderer`, `signals` and `template`. OpenRonin Phase 10 merged this work, and its gates and root checks pass.

## Steps of phase 7

1. Done: `log/slog` replaces the package `log` and `logutils` in Miso Template. `manager.NewRunner` takes a `*slog.Logger`. [ADR-0010](/decisions/adr-0010-log-slog-replaces-the-package-log--01a282ab826e.md) has the result.
2. Done: the template hook of OpenRonin gives the logger of the task to the runner. A test of OpenRonin, `TestTaskTemplateManager_Logger`, checks it.

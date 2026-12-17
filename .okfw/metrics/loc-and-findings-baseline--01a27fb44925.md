---
x-okfw-id: "01a27fb4-4925-7421-bd98-931e65fafcde"
title: "LOC and findings baseline"
type: "Metric"
tags:
  - "metrics"
x-okfw-created: "2026-12-16T10:34:11-06:00"
x-okfw-timestamp: "2026-12-16T10:34:11-06:00"
description: "The lines of code and the findings of each tool at the fork commit and after each phase."
---

# LOC and findings baseline

Each number is for the main module, without `tools/`.

| Measure | Fork commit `8e6aee44` | End of phase 2 | End of phase 4 | End of phase 5 | End of phase 7 |
|---|---|---|---|---|---|
| Handwritten Go lines | 18,664 | 18,664 | 17,699 | 16,139 | 16,328 |
| Go test lines | 28,889 | 28,889 | 27,175 | 26,343 | 26,604 |
| golangci-lint issues (strict configuration) | 1,144 | 1,144 | 808 | 0 | 0 |
| semscope errors (NASA Power of 10) | 220 | 220 | 154 | 0 | 0 |
| semscope warnings | 169 | 169 | 152 | 145 | 133 |
| Reachable vulnerabilities | 1 (GO-2026-7051) | 0 | 0 | 0 | 0 |
| Data races in the tests | 0 | 0 | 0 | 0 | 0 |

At the end of phase 4, the largest golangci-lint groups were errcheck, gocritic, revive and gosec.

The numbers of phase 7 come from `zmake loc` and the gates after the change to `log/slog` ([ADR-0010](/decisions/adr-0010-log-slog-replaces-the-package-log--01a282ab826e.md)). Like the numbers of the earlier phases, the lines include `tools/`. The semscope warnings are for the main module only.

All the semscope warnings are from rule 03, which warns about memory that a function allocates after the start. The measure of the semscope errors does not include rule 05, the number of assertions, for the inherited packages.

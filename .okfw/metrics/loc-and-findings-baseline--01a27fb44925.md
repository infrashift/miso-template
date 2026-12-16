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

| Measure | Fork commit `8e6aee44` | End of phase 2 | End of phase 4 |
|---|---|---|---|
| Handwritten Go lines | 18,664 | 18,664 | 17,699 |
| Go test lines | 28,889 | 28,889 | 27,175 |
| golangci-lint issues (strict configuration) | 1,144 | 1,144 | 808 |
| semscope errors (NASA Power of 10) | 220 | 220 | 154 |
| semscope warnings | 169 | 169 | 152 |
| Reachable vulnerabilities | 1 (GO-2026-7051) | 0 | 0 |
| Data races in the tests | 0 | 0 | 0 |

The largest golangci-lint groups are errcheck (330), gocritic (243), revive (188) and gosec (73). The largest semscope groups are rule 06 (93 errors) and rule 09 (52 errors).

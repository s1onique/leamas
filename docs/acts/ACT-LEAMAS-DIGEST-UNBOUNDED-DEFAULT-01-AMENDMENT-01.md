# ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-AMENDMENT-01

## ACT_ID

`ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-AMENDMENT-01`

## Entry head

```text
94d5e055edc0067a550d68d767031ac24d771d32
```

## Predecessor

`ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01`
(`PARTIAL_DIGEST_UNBOUNDED_QUALIFICATION`).

The predecessor ARCHITECTURE is accepted and is NOT reopened:

* unlimited aggregate publication by default;
* unlimited per-file publication by default;
* independent, explicitly requested finite budgets;
* mandatory metadata outside the payload budget;
* whole-or-nothing evidence publication;
* content-aware recursive artifact exclusion;
* the existing historical Git comparison authority;
* the existing redaction policy.

## Confirmed defects (reproduced against the unchanged entry tree)

| ID | Defect | Confirmed |
|---|---|---|
| W1 | The space-separated budget flag consumed the argument AFTER the budget value. | YES |
| W2 | An untracked-file acquisition failure was published as `EvidenceCompleteness: COMPLETE`. | YES |
| W3 | The dirty/staged modes published NO omission record, and per-file rejections were counted nowhere. | YES |
| W4 | The writer reported an aggregate EXHAUSTION when it had merely REFUSED an oversized payload. | YES |
| W5 | The evidence overlay silently truncated every file at an undisclosed 16 KiB preview cap. | YES |

Investigation findings that are NOT defects:

* the 16 MiB Git capture bound and the 4 MiB classifier inspection bound are
  RESOURCE boundaries, not publication budgets. They remain, they are
  documented, and a capture overflow is reported as an explicit failure;
* the overlay collector's per-file and aggregate caps are DISCLOSED resource
  boundaries: a refused file appears in the omissions section with a stable
  reason code.

## Obligations

| Work | Obligation |
|---|---|
| W1 | The parser consumes EXACTLY the arguments of each flag. |
| W2 | Acquisition is error-aware and never publishes a failure as `COMPLETE`. |
| W3 | Omission accounting is derived from the actual dispositions, in every mode. |
| W4 | One authoritative aggregate admission semantics, against the remaining capacity. |
| W5 | Every finite bound is audited and documented. |
| W6 | The mandatory witnesses are strengthened, not replaced. |
| W7 | The qualification uses GENUINE production mutations. |
| W8 | The close report is truthful about what was run and what failed. |
| W9 | The final binary is built with the canonical path and its digest recorded. |

## Terminal disposition

Exactly one of:

```text
GO_DIGEST_UNBOUNDED_DEFAULT
DIGEST_SOURCE_READY_BASELINE_GATE_BLOCKED
NO_GO_DIGEST_UNBOUNDED_DEFAULT
```

No push. No merge. No release. No installation.

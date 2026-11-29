# ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01

## Objective

Remove the implicit evidence caps from the targeted digest and make finite
evidence budgets **opt-in**.

The predecessor ACT
(`ACT-LEAMAS-TARGETED-DIGEST-RECURSIVE-EVIDENCE-GUARD01`) installed a
hardcoded aggregate ceiling (256 KiB), a hardcoded per-file ceiling
(64 KiB), a hardcoded per-line ceiling (4 KiB) and a hardcoded blob-size
gate (1 MiB). Those ceilings suppressed legitimate ordinary source-code
evidence and made Leamas unsuitable for reviewing substantial implementation
changes.

## Authority

The operator explicitly supersedes the mandatory aggregate digest evidence
budget.

Recursive artifact protection, historical evidence authority, secret
redaction and truthful completeness reporting remain mandatory.

## Invariants

```text
DEFAULT_AGGREGATE_BUDGET = UNLIMITED
DEFAULT_PER_FILE_BUDGET = UNLIMITED
DEFAULT_TEXT_PATCH_TRUNCATION = DISABLED

EVIDENCE_SIZE_POLICY != ARTIFACT_IDENTITY_POLICY

ORDINARY_TEXT_SIZE_ALONE_MUST_NOT_SUPPRESS_EVIDENCE

EXPLICIT_BUDGET_EXHAUSTION_MUST_BE_DISCLOSED

CHANGED_FILE_INVENTORY_MUST_NEVER_BE_LOST

COMPLETE_EVIDENCE_MUST_NOT_BE_FABRICATED
```

An increase in ordinary source-code changes MAY produce a proportional
increase in digest size. An increase in the size of an excluded generated
digest artifact MUST NOT cause proportional recursive amplification of the
next digest. These are independent invariants.

## Scope

| Area | Change |
|---|---|
| Policy | New typed `EvidenceBudget` authority (`internal/factory/digest/evidence_budget_policy.go`). Zero means unlimited; negative is invalid. |
| CLI | `--max-total-bytes` and `--max-file-bytes`, both defaulting to `0` (unlimited). |
| Renderer | Metadata and payload are separated. Metadata (inventory, identity, completeness, omission) is never suppressible; payload is budgeted. |
| Classification | The size gate and the line-length gate are removed. Only content-aware artifact identity remains. |
| Documentation | CLI docs, digest contract, contract examples and the factory workflow docs. |

## Non-goals

No rewrite of Leamas, no second evidence subsystem, no change to the Git
comparison authority, no removal of secret redaction, no removal of
generated-artifact exclusion, no automatic LLM token budgeting, no automatic
digest splitting, no new configuration format.

## Witnesses

The mandatory production-path witnesses are B01-B25 in
`internal/factory/digest/evidence_budget_unbounded_test.go`, the CLI
witnesses in `cmd/leamas/factory_digest_budget_test.go`, and the non-vacuity
witnesses in `internal/factory/digest/evidence_budget_nonvacuity_test.go`.

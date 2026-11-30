# FWL Dependency and Ready-Work Reconciliation

ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-01, W3.

## 1. The actual meaning of the native `blocks` edge

The native `blocks` edge is stored ON THE DEPENDENT SIDE and points AT the
prerequisite:

```text
item X  --blocks-->  item Y
```

means **X waits for Y**. The dependent item carries the edge. The
prerequisite is the TARGET.

This is established by EXECUTION, not by reading the code: the witness
`TestBlocksEdgeMeansTheDependentWaits` links a dependent item to a
prerequisite and shows that the dependent is not ready while the
prerequisite is unresolved, that the prerequisite stays ready on its own,
and that an unrelated open obligation is not blocked by the edge.

The parent ACT's reconciliation diagram rendered the edge as "Y blocks X",
which is the opposite reading. The native inventory had been reconciled
against that reading, which placed several edges on the wrong side.

## 2. The reconciled graph

The edges below are the LIVE canonical edges after the correction. Each
line reads "the item on the left WAITS FOR the item on the right".

```text
FWL-03  waits for  FWL-06A   (adoption correctness precedes portability qualification)
FWL-06A waits for  FWL-02    (the self-hosted qualification is bound to the adoption)
FWL-06B waits for  FWL-06A   (adoption correctness precedes independent consumer qualification)
FWL-06C waits for  FWL-06B   (independent consumer qualification precedes portable-contract acceptance)
FWL-07  waits for  FWL-06A   (closure integration follows the adoption)
FWL-08  waits for  FWL-06A   (observed friction follows the adoption)
FWL-09  waits for  FWL-06A   (context efficiency follows the adoption)
FWL-13  waits for  FWL-06A   (schema compatibility qualification follows the adoption)
FWL-05  waits for  FWL-09    (overhead measurement follows the context baseline)
FWL-14  waits for  FWL-05    (productivity qualification follows the overhead measurement)
FWL-10  waits for  FWL-04    (distributed safety qualification precedes parallel writers)
```

## 3. The four relationships the contract must conserve

| Required relationship | Edge | Conserved |
|-----------------------|------|-----------|
| Adoption correctness precedes independent consumer qualification | `FWL-06B → FWL-06A` | YES |
| Independent consumer qualification precedes portable-contract acceptance | `FWL-06C → FWL-06B` | YES |
| Schema compatibility qualification precedes any schema-changing implementation | `FWL-13 → FWL-06A` | YES |
| Distributed safety qualification precedes parallel writers | `FWL-10 → FWL-04` | YES (created by this ACT) |

## 4. What was corrected

| Item | Before | After | Reason |
|------|--------|-------|--------|
| `FWL-03` | no dependency | waits for `FWL-06A` | The native `FWL-03` was reported READY while its stated prerequisite was unexecuted. It had NO dependency edge at all, so the readiness gate could not block it. |
| `FWL-10` | did not exist | waits for `FWL-04` | The recovered multi-worktree and merge-safety obligation has no parallel-writer authorization without the distributed-safety qualification. |

No other edge was changed. In particular, NO scheduling preference was
promoted to a hard engineering dependency: an unrelated open obligation is
still selected as ready work, and the witness proves it.

## 5. The ready-work authority

`leamas ledger next` selects the ready work. A work item is ready when:

- it is not archived and its lifecycle is not blocked or closed;
- its acceptance is not already terminal;
- it is not explicitly deferred;
- it is not superseded;
- it declares no explicit source blocker;
- every blocking dependency resolves AND is CURRENTLY AUTHORIZED.

"CURRENTLY AUTHORIZED" means the prerequisite is accepted AND its
supporting evidence artifacts are CURRENTLY available. A prerequisite whose
artifact was removed, modified or replaced does not authorize its
dependents. This is the correction of the authority gap that the parent
ACT left open.

## 6. The next eligible engineering action

After the correction, the next eligible work in the
`EPIC-LEAMAS-FACTORY-EVOLUTION` scope is:

```text
EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-02   task   P0
```

`FWL-02` is the reopened adoption obligation. Its acceptance is PENDING
because the third acceptance criterion — "The adoption contract is reusable
by an independent consumer repository" — is genuinely uncovered. The
independent-consumer qualification is `FWL-06.B`, which is Kurchatov's
work and is explicitly out of scope for this ACT.

`FWL-03` is no longer reported ready. It waits for `FWL-06A`.

## 7. The two gate-summary reconciliation rows

The parent report carried two reconciliation rows whose target obligations
were not visible in the native inventory:

| Source obligation | Parent claim | Actual state |
|-------------------|--------------|--------------|
| `...-EXACT-GEOMETRY-TESTS01-R9` | reconciled to `R9-CORRECTION01` and `NORMALIZATION01-CORRECTION01` | The targets are NOT native ledger records. They are documented in the gate-summary corpus, not in the FWL epic. |
| `...-EXACT-GEOMETRY-TESTS01-R10` | reconciled to `NORMALIZATION01-CORRECTION01` | The target is NOT a native ledger record. |

Both rows are EXPLICITLY EXTERNAL to the FWL epic. They belong to the
`EPIC-LEAMAS-GATE-SUMMARY-SCHEMA-V2-ADOPTION01` epic and its own scope. They
are recorded here as durable reconciliation statements so that the claim is
verifiable, and they are NOT counted as FWL obligations. The parent report's
"0 dropped" claim is corrected: three FWL supervisory objectives
(`FWL-10`, `FWL-11`, `FWL-12`) had no native record and are now recovered.

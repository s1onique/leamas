# FWL Dependency and Ready-Work Reconciliation

ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-01, W3.
ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-02, W1 and W3.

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

The edges below are the LIVE canonical edges after the amendment-02
correction. Each line reads "the item on the left WAITS FOR the item on the
right".

```text
FWL-02  waits for  (nothing)     (local adoption correctness is the root prerequisite)
FWL-06A waits for  FWL-02    (the self-hosted qualification is bound to the local adoption)
FWL-06B waits for  FWL-02    (local adoption correctness precedes the controlled consumer pilot)
FWL-06C waits for  FWL-06B   (the controlled consumer qualification precedes portable-contract acceptance)
FWL-03  waits for  FWL-06B   (the controlled consumer qualification precedes the portability qualification)
FWL-16  waits for  FWL-06C   (the bounded portability qualification precedes the wider multi-consumer obligation)
FWL-07  waits for  FWL-06A   (closure integration follows the adoption)
FWL-08  waits for  FWL-06A   (observed friction follows the adoption)
FWL-09  waits for  FWL-06A   (context efficiency follows the adoption)
FWL-13  waits for  FWL-06A   (schema compatibility qualification follows the adoption)
FWL-05  waits for  FWL-09    (overhead measurement follows the context baseline)
FWL-14  waits for  FWL-05    (productivity qualification follows the overhead measurement)
FWL-10  waits for  FWL-04    (distributed safety qualification precedes parallel writers)
```

## 3. The semantic adoption deadlock and its correction

The graph carried a SEMANTIC deadlock. No literal cycle existed: the edges
formed a DAG. The deadlock was in the CRITERIA.

```text
FWL-02 required "The adoption contract is reusable by an independent
                consumer repository"           (the PORTABILITY obligation K)
FWL-06A waited for FWL-02
FWL-06B waited for FWL-06A                     (and produced the evidence FWL-02 required)
```

`FWL-06B` waited for `FWL-06A`, which waited for `FWL-02`, which required
the very evidence `FWL-06B` produces. Every element of the chain was
individually reasonable and the whole was unexecutable.

The correction decomposes the engineering obligations and establishes the
mandatory eligibility relationship:

| Symbol | Obligation | Native record |
|--------|------------|---------------|
| `L` | local adoption correctness | `FWL-02` |
| `I` | independent-agent continuation | `FWL-06A` |
| `K` | controlled independent-consumer qualification | `FWL-06B` |
| `P` | portable adoption-contract acceptance | `FWL-03`, `FWL-06C` |

```text
L precedes K
K precedes P
I remains independently outstanding and is mandatory for OVERALL adoption qualification
I is NOT a mandatory prerequisite for STARTING a controlled K pilot
```

The correction was executed with the native correction operations only:

| Item | Before | After | Native operation |
|------|--------|-------|------------------|
| `FWL-02` | carried the portability criterion "The adoption contract is reusable by an independent consumer repository" | carries only the LOCAL criteria | `update --criterion --actor --note` |
| `FWL-06B` | waited for `FWL-06A` | waits for `FWL-02` | `unlink` (edge conserved) + `link` |
| `FWL-03` | waited for `FWL-06A` | waits for `FWL-06B` | `unlink` (edge conserved) + `link` |
| `FWL-06C` | required "at least two independent consumer repositories" | requires one genuinely independent consumer repository | `update --criterion --actor --note` |
| `FWL-11`, `FWL-12` | DEFERRED only in the title | carry the actual native `deferred` acceptance state | `defer` |
| `FWL-16` | did not exist | retains the WIDER multi-consumer portability ambition as an explicit follow-up obligation | `create` + `link` |

No criterion was removed to obtain a green verdict. The portability
criterion was TRANSFERRED to the records that already carry the portability
obligations, and the wider two-consumer ambition was retained as an explicit
follow-up obligation instead of being deleted.

## 4. The four relationships the contract must conserve

| Required relationship | Edge | Conserved |
|-----------------------|------|-----------|
| Local adoption correctness precedes the controlled consumer pilot | `FWL-06B → FWL-02` | YES |
| The controlled consumer qualification precedes portable-contract acceptance | `FWL-06C → FWL-06B`, `FWL-03 → FWL-06B` | YES |
| Independent-agent continuation is NOT a prerequisite of the pilot | no `FWL-06B → FWL-06A` edge | YES (edge withdrawn and conserved) |
| Schema compatibility qualification precedes any schema-changing implementation | `FWL-13 → FWL-06A` | YES |
| Distributed safety qualification precedes parallel writers | `FWL-10 → FWL-04` | YES (created by amendment-01) |

## 5. The ready-work authority

`leamas ledger next` selects the ready work. A work item is ready when:

- it is not archived and its lifecycle is not blocked or closed;
- its acceptance is not already terminal;
- it is not explicitly deferred;
- it is not superseded;
- it declares no explicit source blocker;
- every blocking dependency resolves AND is CURRENTLY AUTHORIZED.

"CURRENTLY AUTHORIZED" means the prerequisite is accepted AND its supporting
evidence artifacts are CURRENTLY available. A prerequisite whose artifact was
removed, modified or replaced does not authorize its dependents. The
authority is TRANSITIVE: an item whose own artifact is valid but whose own
prerequisite lost its current authority does not authorize its dependents
either.

### The two authority projections

The authority is presented through two EXPLICIT projections, selected by the
contract of the caller and never by the incidental presence of a repository
root:

| Projection | Entry points | Filesystem | Contract |
|------------|--------------|-----------|----------|
| HISTORICAL_PROJECTION | `CurrentlyAuthorized`, `IsReady`, `SelectReady`, `BlockersFor` | never touches the filesystem | reports the CONSERVED historical acceptance |
| CURRENT_EXECUTION_AUTHORITY | `CurrentlyAuthorizedWithArtifacts`, `IsReadyWithArtifacts`, `SelectReadyWithArtifacts`, `BlockersForWithArtifacts` | qualifies the CURRENT artifact identity | authorizes execution NOW |
| CURRENT_AUTHORITY_PROJECTION | `leamas ledger next`, `prime`, `show`, `render`, `stats` | qualifies the CURRENT artifact identity | agrees with the CURRENT execution authority |

The CURRENT execution authority NEVER falls back to the historical predicate.
An unavailable artifact-resolution root does not authorize execution.

`leamas ledger show --historical` requests the historical projection
EXPLICITLY. The default `show` output is the CURRENT authority projection
and distinguishes an unavailable artifact from a merely pending prerequisite.

## 6. The next eligible engineering action

After the correction, the next eligible work in the
`EPIC-LEAMAS-FACTORY-EVOLUTION` scope is:

```text
EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-02   task   P0
```

`FWL-02` is the reopened adoption obligation. Its acceptance is PENDING
because the engineering acceptance decision is a separate, explicit act that
requires admissible evidence against the CURRENTLY reconciled criteria.

Once `FWL-02` is legitimately accepted, `FWL-06B` — the controlled
independent-consumer qualification — becomes ELIGIBLE, even while `FWL-06A`
(independent-agent continuation) remains NOT_EXECUTED and `FWL-06C`
(portable-contract acceptance) remains pending.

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

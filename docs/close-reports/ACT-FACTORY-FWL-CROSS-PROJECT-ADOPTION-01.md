

## 1. Identity

```text
ACT_ID=ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01
EPIC=EPIC-FWL-EVOLUTION
PRIMARY_OBLIGATION=FWL-06.A
RELATED_OBLIGATIONS=FWL-06.C, FWL-07, FWL-09, FWL-13, FWL-14

ENTRY_HEAD=b0a2a42a9645405eee99d3775308491ac82f4ebc
ENTRY_TREE=383fd128f34baf88fcdea876583558a1b70d254d
ENTRY_BRANCH=main
ENTRY_WORKTREE=CLEAN

TESTED_SOURCE_HEAD=88b92e981820611068948d43f3ed4a57ffa862be
TESTED_SUBJECT_TREE=cccd51fbf7b67ed8cfc5bbbfc326a4d5a83faa21
FINAL_HEAD=6dee6dc3ad75145d30004f2cb53a05a5aefb127f
FINAL_TREE=37ac21b39a3e219460acd68c809dafd811a60be5
FINAL_WORKTREE=CLEAN
```

`TESTED_SOURCE_HEAD` is the evidence-bearing commit: the adoption
implementation and the 13 negative-control witnesses. `FINAL_HEAD` is the
last commit that changes product code or qualification evidence — it
adds the receipt split, the `internal/ledger/service/epic.go` file
move, and the restored reuse-invariant section. The commits that follow
it change **only** this receipt text.

`FINAL_TREE` is the tree of `FINAL_HEAD`, so the two identities are
mutually consistent and neither is self-referential. The receipt commits
that follow `FINAL_HEAD` do not alter any product code, test or canonical
ledger record, so the verified result bound to `FINAL_TREE` remains the
result bound to the final commit.

## 2. Terminal Disposition

`PARTIAL_ADOPTION_WITH_NAMED_BLOCKERS`.

The Leamas-specific adoption work is complete and qualified. The
cross-project portability objective is **not** closed: the
independent-continuation witness could not be executed because this
environment provides no credentialed independent agent runtime, and the
independent-consumer qualification (FWL-06.B) is Kurchatov's job and is
explicitly out of scope for this ACT.


| Criterion | Status | Evidence |
|-----------|--------|----------|
| C01 — existing FWL architecture reused, no second implementation | SATISFIED | `internal/ledger/**` reused unchanged except the schema-compatibility boundary; `docs/factory/work-ledger-adoption.md` |
| C02 — self-hosting bootstrap reproducible, executable identity established | SATISFIED | fresh-clone build + `leamas version`; §6 |
| C03 — adoption safe against destructive repetition and incompatible state | SATISFIED | NC01, NC02, NC03, NC04 |
| C04 — canonical ledger version-controlled; runtime state excluded | SATISFIED | NC06; `.gitignore` excludes `.leamas/ledger/.lock` |
| C05 — open engineering obligations conserved through reconciliation | SATISFIED | §4 reconciliation receipt; NC08 |
| C06 — historical evidence preserved | SATISFIED | NC03, NC12; no historical document removed |
| C07 — authority cutover unambiguous and validated | SATISFIED | AGENTS.md declaration; `leamas ledger validate` PASSED |
| C08 — ordinary native operations demonstrated on real bounded work | SATISFIED | §5 dogfooding receipt |
| C09 — execution disposition and engineering acceptance remain separate | SATISFIED | §5.8 |
| C10 — fresh-checkout qualification passes without undocumented local state | SATISFIED | §6.2 |
| C11 — independent continuation established through actual execution | **NOT SATISFIED** | §6.3 — NOT_EXECUTED, blocker retained |
| C12 — applicable negative controls executed and pass | SATISFIED | §8; 13/13 PASS |
| C13 — productivity baseline recorded without unsupported efficiency claims | SATISFIED | §7 |
| C14 — existing closure integration inspected without speculative implementation | SATISFIED | §9 |
| C15 — repository qualification completed without attributable regressions | SATISFIED | §10.2 |
| C16 — canonical ledger validation succeeds on the final committed state | SATISFIED | §10.3 |
| C17 — no outstanding mandatory adoption qualification silently omitted | SATISFIED | §11 |


| Blocker | Minimum corrective prerequisite | Owning obligation |
|---------|--------------------------------|-------------------|
| B1 — independent-continuation witness not executed | A credentialed independent agent runtime (Cursor Agent, Claude Code, or Codex) reachable from the execution environment | FWL-06.A, FWL-13 |
| B2 — no comparable productivity baseline | A recorded pre-adoption baseline of the same ordinary work cycle | FWL-14 |
| B3 — remote CI qualification not established | A CI lane that runs the ledger qualification against a clean checkout | FWL-13 |
| B4 — independent-consumer portability not qualified | The Kurchatov adoption (FWL-06.B) | FWL-06.B, FWL-06.C |

## 3. What Was Built

| File | Change |
|------|--------|
| `internal/ledger/store/meta.go` | New: the persisted metadata reader and the schema-version compatibility boundary |
| `internal/ledger/store/store.go` | The canonical read now compares the **persisted** schema version against the version this executable understands, before any record is read |
| `internal/ledger/service/epic.go` | New: `CreateEpic` — the epic-scope creation operation |
| `internal/ledger/service/service.go` | The epic-scope error moved to `epic.go`; the file stays under the 400-line gate |
| `cmd/leamas/ledger_epic.go` | New: the `leamas ledger epic` command |
| `cmd/leamas/ledger.go` | The `epic` subcommand is routed and documented |
| `.gitignore` | The runtime advisory lock file is excluded |
| `AGENTS.md` | The ledger is declared as the authoritative engineering-state mechanism |


| File | Change |
|------|--------|
| `docs/factory/work-ledger-adoption.md` | New: the minimal reusable adoption contract (D1) |
| `docs/close-reports/ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01.md` | This report (D1–D12) |
| `...-EVIDENCE-ANNEX.md` | Annex A1–A3: productivity baseline, negative controls, closure reconnaissance |
| `...-EVIDENCE-ANNEX-2.md` | Annex A4–A5: exact-head receipt and final handoff |

## 4. Engineering-Frontier Reconciliation Receipt (D3)

The source obligations were recovered from the repository's own
source-bound records. Two inventories exist:

| Source | File | Status |
|--------|------|--------|
| Leamas open obligations | `docs/epics/EPIC-LEAMAS-GATE-SUMMARY-SCHEMA-V2-ADOPTION01.md` §6 | ACTIVE, 7 non-closed rows |
| FWL evolution obligations | this ACT's obligation set (FWL-01..FWL-14) | 14 planning identities |

**ClineMM reference material was NOT available in this repository.** The
`docs/factory/work-ledger-migration.md` and
`docs/factory/work-ledger-interchange.md` documents describe the ClineMM
board topology and its migration adapters, and the corresponding adapters
exist under `internal/ledger/boardmd/` and `internal/ledger/fwmi/`. The
ClineMM repository itself was **not** inspected and was **not** mutated:
it is out of scope for this ACT. No ClineMM content was reconstructed from
assumptions.


| Source obligation | Native ledger identity | Disposition | Outstanding acceptance obligations |
|-------------------|-----------------------|-------------|-----------------------------------|
| `FWL-01` | `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-01` | represented | 2 criteria, pending |
| `FWL-02` | `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-02` | represented | 3 criteria, **accepted** (this ACT) |
| `FWL-03` | `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-03` | represented | 2 criteria, pending |
| `FWL-04` | `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-04` | represented | 1 criterion, pending |
| `FWL-05` | `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-05` | represented | 2 criteria, pending |
| `FWL-06` | `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-06` | represented | 2 criteria, pending |
| `FWL-06.A` | `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-06A` | represented | 2 criteria, **pending** — this ACT's own obligation |
| `FWL-06.B` | `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-06B` | represented | 2 criteria, pending — NOT EXECUTED here |
| `FWL-06.C` | `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-06C` | represented | 2 criteria, pending |
| `FWL-07` | `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-07` | represented | 3 criteria, pending — reconnaissance delivered (§9) |
| `FWL-08` | `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-08` | represented | 2 criteria, pending — friction published (§7.4) |
| `FWL-09` | `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-09` | represented | 2 criteria, pending — measured (§7) |
| `FWL-13` | `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-13` | represented | 2 criteria, pending — blockers named (§2) |
| `FWL-14` | `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-14` | represented | 2 criteria, pending — baseline started (§7) |
| `ACT-LEAMAS-GATE-SUMMARY-V2-DIGEST01` | `EPIC-LEAMAS-GATE-SUMMARY-SCHEMA-V2-ADOPTION01/DIGEST01` | represented | 2 criteria, pending |
| `ACT-LEAMAS-GATE-SUMMARY-V2-CLI01` | `EPIC-LEAMAS-GATE-SUMMARY-SCHEMA-V2-ADOPTION01/CLI01` | represented | 1 criterion, pending |
| `ACT-LEAMAS-GATE-SUMMARY-V2-CONFORMANCE01` | `EPIC-LEAMAS-GATE-SUMMARY-SCHEMA-V2-ADOPTION01/CONFORMANCE01` | represented | 1 criterion, pending |
| `ACT-LEAMAS-GATE-SUMMARY-V2-DOGFOOD01` | `EPIC-LEAMAS-GATE-SUMMARY-SCHEMA-V2-ADOPTION01/DOGFOOD01` | represented | 1 criterion, pending |
| `ACT-LEAMAS-GATE-SUMMARY-V2-RELEASE01` | `EPIC-LEAMAS-GATE-SUMMARY-SCHEMA-V2-ADOPTION01/RELEASE01` | represented | 1 criterion, pending |
| `ACT-LEAMAS-GATE-SUMMARY-V2-EXACT-GEOMETRY-TESTS01-R9` | — | **reconciled** to `R9-CORRECTION01` + `NORMALIZATION01-CORRECTION01` | superseded; no separate obligation |


```text
FWL-02  (self-hosting adoption; ACCEPTED by this ACT)
  └── blocks ──> FWL-06A  (this ACT; acceptance PENDING)
        ├── blocks ──> FWL-06B  (independent consumer; PENDING)
        │     └── blocks ──> FWL-06C  (portability; PENDING)
        ├── blocks ──> FWL-07  (closure integration recon; PENDING)
        ├── blocks ──> FWL-09  (context-efficiency baseline; PENDING)
        │     └── blocks ──> FWL-05  (overhead measurement; PENDING)
        │           └── blocks ──> FWL-14  (productivity; PENDING)
        ├── blocks ──> FWL-13  (compatibility blockers; PENDING)
        └── blocks ──> FWL-08  (observed friction; PENDING)
```


No historical document, close report, ACT record, epic board or evidence
artifact was deleted, moved or rewritten. The recovered obligations live
ALONGSIDE the historical documents; the documents remain the narrative
record, the ledger is the machine-checkable state.

## 5. Ordinary Operational Dogfooding Receipt (D5)

The dogfooding exercised the native ledger on **real bounded work**: the
adoption itself, recorded as `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-02`.


```text
$ leamas ledger next --epic EPIC-LEAMAS-FACTORY-EVOLUTION
EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-02	task	P0	FWL evolution: self-hosting adoption in Leamas
```


```text
$ leamas ledger claim --id EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-02 \
    --owner act-factory-fwl-adoption --expect-revision 1
claimed EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-02 by act-factory-fwl-adoption
```

The optimistic-concurrency guard was exercised twice and **rejected** a
stale revision both times (`expected revision 1, stored revision is 2`).
The stale revision was never applied.


```text
$ leamas ledger prime --epic EPIC-LEAMAS-FACTORY-EVOLUTION --max-items 3
# Ledger Bootstrap

> 11 work items omitted to respect the item budget.
> omitted: `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-06A` ...
```

The omission is **explicit**: the budget never silently hides an
obligation.


```text
$ leamas ledger checkpoint --id EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-02 \
    --lifecycle in_progress --summary "Leamas consumes its own ledger; ..." \
    --expect-revision 2
checkpoint recorded on EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-02 (revision 3)
```


`build/fwl-adoption/qualification-artifact.md` was produced from the live
ledger state (`leamas ledger stats`, `leamas ledger next`) and bound to the
source revision and the executable digest.


```text
$ leamas ledger evidence add --id EV-FWL06A-ADOPTION-QUALIFICATION \
    --kind file --title "FWL-06.A adoption qualification artifact" \
    --relative-path build/fwl-adoption/qualification-artifact.md \


Two further evidence records were registered for the remaining criteria:
`EV-FWL02-CANONICAL-STATE` (canonical records tracked, runtime artifact
excluded) and `EV-FWL02-REUSE-BOUNDARY` (the declared reuse boundary, with
the portability disposition explicitly recorded as `NOT_QUALIFIED`).


```text
$ leamas ledger accept --id EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-02 \
    --accepted-by act-factory-fwl-adoption --expect-revision 4
ERROR: acceptance rejected: insufficient or inadmissible evidence: ...
  acceptance criterion "Canonical ledger records are version-controlled and
  runtime artifacts are excluded" ... is not covered by admissible evidence
```

The acceptance was **refused** while a criterion was uncovered. It was
then accepted only after every criterion was covered:

```text
$ leamas ledger close --act ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01 \
    --item EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-06A \
    --also-item EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-02 \
    --verdict closed --terminal-disposition "PARTIAL_ADOPTION_WITH_NAMED_BLOCKERS"
closed ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01 with verdict closed

$ leamas ledger show EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-06A
lifecycle: in_progress
acceptance: pending        <-- the engineering obligation SURVIVES the ACT verdict
```

**This is the legitimate distinction between successful execution and
outstanding engineering acceptance**: the ACT execution record carries the
terminal verdict `closed`, while the engineering obligation it touched
keeps its own acceptance state. The acceptance of `FWL-02` was a
**separate, explicit, scoped decision** with a named actor and three
admissible evidence records.




```text
$ leamas ledger validate
ledger validation PASSED
```

    --sha256 e3f56b1e... --item EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-02 \
    --class live_qualification \
    --criterion "Leamas consumes its own ledger for ordinary engineering state" \
    --expect-revision 3 --source-head b0a2a42a9645405eee99d3775308491ac82f4ebc
added evidence EV-FWL06A-ADOPTION-QUALIFICATION

$ leamas ledger evidence lookup --id EV-FWL06A-ADOPTION-QUALIFICATION
EV-FWL06A-ADOPTION-QUALIFICATION FWL-06.A adoption qualification artifact verified=true class=live_qualification
```

The artifact identity was **actually verified**: the file exists at the
declared path with the declared SHA-256.

| `ACT-LEAMAS-GATE-SUMMARY-V2-EXACT-GEOMETRY-TESTS01-R10` | — | **reconciled** to `NORMALIZATION01-CORRECTION01` | scope absorbed; no separate obligation |

**Counts**: 19 work items created, 19 represented, 2 reconciled to an
existing native obligation, 0 dropped, 0 merged, 0 duplicated, 0 promoted
to accepted without admissible evidence.

## 6. Fresh-Checkout Qualification Receipt (D6, D7)

The qualification used a **separate clone**, not a linked worktree:

```text
$ git clone --no-local --branch main . /tmp/fwl-fresh-clone
$ cd /tmp/fwl-fresh-clone && git rev-parse HEAD
88b92e981820611068948d43f3ed4a57ffa862be
```

The clone carried the canonical ledger records and **no** runtime state,
no ignored local configuration, no agent history and no generated caches
(`.leamas/ledger/.lock` is absent, as required).


```text
$ CGO_ENABLED=0 go build -trimpath -o /tmp/leamas-fresh ./cmd/leamas
$ /tmp/leamas-fresh version
version: 0.1.0+dev.88b92e9818206.20261130T052156Z
declared_version: dev
commit: 88b92e981820611068948d43f3ed4a57ffa862be
build_time: 2026-11-30T05:21:56Z

$ /tmp/leamas-fresh ledger validate
ledger validation PASSED
```

| Identity comparison | Development checkout | Fresh clone | Result |
|---------------------|---------------------|-------------|--------|
| Source revision | `88b92e98` | `88b92e98` | IDENTICAL |
| Canonical record count | 26 | 26 | IDENTICAL |
| Board projection bytes | — | — | BYTE-IDENTICAL |
| Epics / work items / acts / evidence | 2 / 19 / 1 / 3 | 2 / 19 / 1 / 3 | IDENTICAL |
| Ready / blocked work items | 10 / 8 | 10 / 8 | IDENTICAL |

The board projection was regenerated in the fresh clone and compared
byte-for-byte with the development checkout's projection: **IDENTICAL**.
No environment-dependent field needed normalizing.

## 7. Evidence Index

The detailed receipts, matrices and measurements are in the evidence
annexes. A `§N` reference below means **section N of this report** for
`N` in 1–6, and **section N of the annex named in the table** for `N` in
7–11.

| Section | Receipt | Annex |
|---------|---------|-------|
| 7 | Productivity and context-efficiency baseline (D9) | Annex 1, A1 |
| 8 | Adoption invariant and negative-control evidence (D8) | Annex 1, A2 |
| 9 | Source-bound ACT closure integration reconnaissance (D10) | Annex 1, A3 |
| 10 | Exact-head terminal qualification receipt (D12) | Annex 2, A4 |
| 11 | Final handoff | Annex 2, A5 |

| Annex file | Contains |
|------------|----------|
| `docs/close-reports/ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-EVIDENCE-ANNEX.md` | §7, §8, §9 |
| `docs/close-reports/ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-EVIDENCE-ANNEX-2.md` | §10, §11 |

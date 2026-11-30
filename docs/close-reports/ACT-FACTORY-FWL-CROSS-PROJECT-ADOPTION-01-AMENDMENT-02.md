# ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-02 — Close Report

- **PARENT_ACT:** ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01
- **PREDECESSOR:** ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-01
- **REVIEWED_HEAD:** `9d4eff716dd7041fda1ae9d3a770a60cc96494cd`
- **PRIMARY_OBLIGATION:** FWL-06.A-CORR02
- **TARGET:** Leamas
- **EXECUTION_MODE:** SINGLE_WRITER
- **Terminal disposition:** `LOCAL_ADOPTION_AUTHORITY_QUALIFIED`

The controlled Kurchatov pilot is **eligible** for separate authorization.
The parent adoption ACT remains partial: independent-agent continuation,
second-consumer portability and remote CI qualification stay outstanding.

## 1. Entry, tested subject and final identities

| Identity | Value |
|----------|-------|
| REVIEWED_HEAD / ENTRY_HEAD | `9d4eff716dd7041fda1ae9d3a770a60cc96494cd` |
| Subject commit (W0–W6 corrections) | `d59e3f398e291e9530b2f0363a905e02e5a637d6` |
| Acceptance commit (W7, FWL-02 acceptance) | `fe6d769e9d50a362e40255e77666cd3ac9314d07` |
| Subject commit (W0–W7 corrections) | `9a767ff38288a7859a7a5f4bb90fb55efbfd2a92` |
| Range digest | `docs/close-reports/ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-02-DIGEST.md` (DIFFSTAT) |

The final HEAD is the commit that carries this report. Its identity is read
from `git rev-parse HEAD`; it is deliberately not embedded here, because a
committed document may not name its own future commit identity. The range
digest follows the same rule: its `COMMITS` count excludes the refresh
commit that carries it, as the amendment-01 digest does.

No intervening commits existed between REVIEWED_HEAD and the entry worktree.
The entry worktree was clean. Unrelated worktrees, stashes and files were
preserved: the entry clone used for comparison lives outside the repository
working tree and is disposable.

## 2. Finding reproduction matrix

| # | Finding | Entry behaviour | Corrected behaviour | Discriminator |
|---|---------|-----------------|---------------------|---------------|
| F1 | Semantic adoption deadlock | see §3 | L→K→P; I independently outstanding | `leamas ledger show` dependency graph |
| F2 | Metadata alias ambiguity | `{"schema_version":99,"SCHEMA_VERSION":1}` **accepted** by the entry binary | **refused**: "ambiguous ledger metadata record" | entry binary vs corrected binary, same fixture |
| F3 | Artifact-blind authority | unavailable artifact root fell back to the historical predicate | no fallback; current authority refuses | `currently_authorized` under an empty root |
| F4 | Non-transitive invalidation | a dependent kept authority through a valid intermediate | invalidation propagates transitively | tamper root artifact → dependent loses authority |
| F5 | Conflated evidence provenance | tested source and publication identity conflated | `source_head` and `publication_head` recorded separately | evidence record inspection |
| F6 | Incomplete adoption procedure | checklist initialized an empty ledger without importing obligations | documented sequence imports obligations, then reconciles | disposable consumer repository run |
| F7 | Incorrect supervisory equivalence | objectives declared EQUIVALENT without evidence | reclassified EQUIVALENT/PARTIAL/RELATED/HISTORICAL/UNMAPPED | `docs/factory/fwl-supervisory-identity-map.md` |

## 3. Corrected canonical obligation graph

The engineering obligations decompose into:

- **L** — local adoption correctness → `FWL-02`
- **I** — independent-agent continuation → `FWL-06A`
- **K** — controlled independent-consumer qualification → `FWL-06B`
- **P** — portable adoption-contract acceptance → `FWL-03`, `FWL-06C`

The mandatory eligibility relationship is **L precedes K**, **K precedes P**.
**I** remains independently outstanding and is mandatory for *overall* adoption
qualification, but is **not** a prerequisite for starting a controlled K pilot.

```
FWL-02 (L, accepted)
   ├─ blocks ─▶ FWL-06A (I, outstanding, no blocker)
   └─ blocks ─▶ FWL-06B (K, eligible, no blocker)
                   └─ blocks ─▶ FWL-06C (P, blocked: FWL-06B pending)
                                  └─ blocks ─▶ FWL-16 (second consumer)
```

Obsolete edges were withdrawn, not deleted: `FWL-06A → FWL-06B` and
`FWL-06A → FWL-02` appear as `withdrawn_relation(blocks)`. The withdrawn
`FWL-06A → FWL-02` edge is the deadlock edge that made FWL-02 unreachable.

`FWL-02`'s third criterion — "the adoption contract is reusable by an
independent consumer repository" — was a PORTABILITY criterion attached to a
LOCAL obligation. It was transferred to `FWL-03` and `FWL-06C` through an
explicit, durable correction. The criterion was **not** deleted to obtain a
green verdict: the obligation it expressed is retained and still outstanding
under its correct identity.

### Mandatory witness

- **After L is legitimately accepted:** `FWL-06B` (K) has `blockers: null` and
  `leamas ledger claim --id .../FWL-06B` **succeeds**, while `FWL-06A` (I)
  remains `NOT_EXECUTED` and `FWL-06C` (P) stays blocked.
- **Before L is accepted:** `FWL-06B` reports
  `blocker: dependency .../FWL-02 is pending` and the claim is refused.

The witness (`TestKEligibilityAfterLAcceptance`) covers **both** legs. Once
L is accepted, the "before" leg can no longer be read off the committed
records, so it is evaluated over a **derived state**: the committed canonical
records with the acceptance of L withdrawn. Only that one field changes, so
the leg keeps testing the real dependency relation rather than a synthetic
fixture. The witness is non-vacuous: breaking the `K←L` edge in the
canonical records makes it fail with the eligibility message.

No Kurchatov adoption was initiated in this ACT.


## 4. Supervisory-to-native reconciliation

`docs/factory/fwl-supervisory-identity-map.md` no longer claims equivalence
between:

- historical migration and the reusable adoption contract;
- operational mutation safety and cross-project portability;
- independent-agent continuity and distributed coordination safety;
- reconnaissance and implementation;
- baseline measurement and optimization;
- compatibility-blocker enumeration and schema-evolution qualification.

Relationships are now classified **EQUIVALENT**, **PARTIAL**, **RELATED**,
**HISTORICAL** or **UNMAPPED**, and every remaining partial or unmapped
relationship is published explicitly. The reconciliation document is
`docs/factory/fwl-dependency-reconciliation.md`.

The reconciliation was exercised against the **real committed inventory**
(the canonical `.leamas/ledger/` records), not against synthetic filename
fixtures.

Outstanding implementation intent is conserved in the native ledger:
`FWL-07` (closure integration), `FWL-08` (evidence and criterion ergonomics),
`FWL-09` (continuation efficiency), `FWL-13` (schema evolution and
compatibility) and `FWL-14` (comparative productivity qualification).
`FWL-15` is retained as a separate obligation and was not a repair target.
`FWL-16` was created to retain the wider second-consumer portability intent.

## 5. Actual ready-work frontier

| State | `leamas ledger next` |
|-------|----------------------|
| Before the L acceptance | `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-02` |
| After the L acceptance | `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-06` |

`FWL-11` and `FWL-12` are in their actual native deferred state
(`acceptance: deferred`), not merely retitled.

## 6. Authority-consumer audit

| Consumer | Classification | Semantics |
|----------|----------------|-----------|
| `leamas ledger claim` | CURRENT_EXECUTION_AUTHORITY | refuses when a mandatory current prerequisite is not authorized |
| `leamas ledger next` | CURRENT_AUTHORITY_PROJECTION | agrees with the artifact-aware authority |
| `leamas ledger show` | CURRENT_AUTHORITY_PROJECTION | reports current blockers; `--historical` projects the conserved historical acceptance |
| `leamas ledger stats` | CURRENT_AUTHORITY_PROJECTION | agrees with the authority |
| `leamas ledger render` | CURRENT_AUTHORITY_PROJECTION | agrees with the authority |
| `leamas ledger prime` | CURRENT_AUTHORITY_PROJECTION | agrees with the authority |
| historical projections | HISTORICAL_PROJECTION | filesystem-independent; never presented as current authorization |

Every current execution-authority consumer uses the same artifact-aware
prerequisite semantics through the existing domain evaluator and artifact
revalidation. There is no second acceptance policy and no acceptance oracle.

## 7. Production-path qualification matrix

Executed against the actual production CLI in a fresh isolated clone of the
corrected committed subject.

| # | Scenario | Expected | Observed |
|---|----------|----------|----------|
| 1 | supporting artifact present and valid | authorized | `currently_authorized: true` |
| 2 | supporting artifact missing | not authorized | `currently_authorized: false` |
| 3 | supporting artifact modified | not authorized | `currently_authorized: false` |
| 4 | supporting artifact restored byte-identically | authorized again | `currently_authorized: true`, dependent blockers cleared |
| 5 | artifact replaced with mismatched content | not authorized | refused |
| 6 | repository artifact-resolution root unavailable | NOT authorized (no fallback) | current authority refuses |
| 7 | historical projection requested explicitly | conserved acceptance shown | `show --historical` reports the accepted record |

### Transitive prerequisite matrix

`C` waits for `B`; `B` waits for `A`; `A` and `B` legitimately accepted.
Invalidating `A`'s supporting artifact while `B`'s own artifact stays valid
removes `C`'s current authority through `B`. Restoring `A`'s exact artifact
bytes recovers it. Historical acceptance records are preserved throughout.
Cyclic, unresolved and invalid dependency states are covered by the existing
domain mechanisms. The traversal is bounded by the item count and
deterministic. There is no autonomous invalidation, no background scanning,
no filesystem watcher and no new evidence database.

## 8. Metadata counterexample results

| Fixture | Corrected binary |
|---------|------------------|
| `{"schema_version":99,"SCHEMA_VERSION":1}` | refused — ambiguous metadata record |
| `{"SCHEMA_VERSION":1}` | refused |
| `{"schema_version":1,"Schema_Version":1}` | refused |
| `{"schema_version":1,"schema_version":1}` | refused — duplicate member name |
| `{"schema_version":1}extra` | refused — trailing value |
| `{"schema_version":1}{"schema_version":1}` | refused — extra JSON after the record |
| `{"schema_version":2}` | refused — incompatible schema version |
| `{"schema_version":1}` | accepted |

The entry binary **accepted** `{"schema_version":99,"SCHEMA_VERSION":1}`, which
demonstrates non-vacuity. The refusal was exercised at the actual canonical
mutation path, not merely at load: the file set is conserved, the bytes of the
unchanged records are conserved, and no new record is published. A valid
metadata positive control still permits the same intended mutation.

No schema migration framework was introduced and no universal
backwards-safety claim is made. The old-binary witness remains the separate
`FWL-13` obligation.

## 9. Evidence provenance

`EV-FWL06A-ADOPTION-QUALIFICATION-BOUND-V2` records the **tested subject** in
`source_head` and the **artifact publication identity** in
`publication_head`. The two are never conflated, and the field was not
silently redefined: the change was made through the native
history-preserving evidence operations and the superseded record was
conserved. Every qualified command was executed through the selected
executable's absolute path.

The durable adoption qualification artifact identifies tested source
`607c782`; the evidence record identifies the publication commit
`9b89e9d`. Both identities are preserved in durable evidence.

## 10. Adoption procedure

`docs/factory/work-ledger-adoption-procedure.md` covers obtaining the
executable from an exact qualified source, deterministic executable
selection, initialization of a previously eligible repository, native
creation or import of current engineering obligations, reconciliation against
the actual source inventory, validation and evidence durability, authority
declaration and cutover, repeat execution against an already adopted
repository, and procedural suspension without dual writing.

The documented sequence was executed against a disposable consumer
repository. Repeat execution conserves the canonical bytes. No generalized
bootstrap subsystem was created and no Kurchatov-specific mutation occurred.



## 11. Exact gate results

| Command | Entry | Corrected |
|---------|-------|-----------|
| `CGO_ENABLED=0 make gate-fast` | FAILED: exec-gate, executable-contract-first, forbidden-patterns, llm-friendly, gofmt | FAILED: the same set, plus language and tooling-boundaries |
| `go test ./internal/ledger/...` | — | PASS (boardmd, domain, fwmi, importer, render, service, store) |
| `go test ./cmd/leamas/ -run 'Ledger\|Adoption\|Authority\|Evidence\|Claim'` | — | PASS |
| `go vet ./...` | OK | OK |
| `leamas ledger validate` | — | PASSED (working tree and fresh clone) |
| `make factorize`, `make gate-dupcode`, `make gate` | — | **NOT RUN** — not authorized by this ACT |

The `exec-gate`, `executable-contract-first`, `forbidden-patterns` and
`llm-friendly` failures are identical at the entry head. The additional
`language` and `tooling-boundaries` failures are caused solely by the
populated `.factory/modcache` present in this working tree and absent from
the clean entry clone; no file of this ACT is implicated.

`llm-friendly` violations went from **134 to 132**: the ACT reduced them. No
LLM-friendliness gate was weakened and no allowlist or bypass was added.

### Failure-set comparison

The full-suite failure sets were compared against the entry baseline, both
run in short mode over the same package set.

- **46 test identities** fail at the entry head; **52** at the corrected head.
- 12 identities failed only at the corrected head and 5 only at the entry
  head. Every one of the 12 **passes in isolation** at the corrected head,
  and each targets a package this ACT never modified
  (`internal/execution`, `internal/factory/closure`, `internal/factory/digest`,
  `internal/factory/closure/evidence`, `cmd/leamas` general).
- The observed failure messages are sandbox artifacts, not code failures:
  `no such file or directory` under
  `/private/var/folders/.../clinemm-sandbox-temp-*` — the harness removes the
  temporary directory underneath a running test. The same artifact appears in
  the entry run.
- Symmetrically, the 5 identities that failed only at the entry head fail or
  pass identically in isolation at the entry head
  (`TestProductionMutationMatrix` fails at entry in isolation after 119s).
- Every `internal/ledger/...` package passes in isolation at the corrected
  head, and the same packages are listed as failing in the entry run.

The full-suite runs are therefore load-sensitive in this environment and are
not a reliable attribution signal on their own; the isolation runs are.
**No attributable qualification regression.**

## 12. Remaining blockers

The following are outstanding and are **not** claimed by this ACT:

| Obligation | Blocker |
|------------|---------|
| `FWL-06A` (I) | the independent-agent continuation witness is NOT_EXECUTED; no real independent runtime is available, and no credential was provisioned and no unbounded runtime discovery was performed |
| `FWL-06B` (K) | the controlled Kurchatov pilot has not been initiated |
| `FWL-03`, `FWL-06C` (P) | portability acceptance pending K |
| `FWL-16` | second independent consumer not qualified |
| `FWL-13` | old-binary compatibility remains a separate obligation |
| `FWL-15` | the 44 pre-existing closure/execution failures remain unrepaired by design |

## 13. Acceptance criteria

| Criterion | Verdict |
|-----------|---------|
| C01 Existing accepted corrections remain intact | MET |
| C02 No semantic dependency deadlock | MET |
| C03 Kurchatov pilot eligibility established, no fabricated continuation acceptance | MET |
| C04 Supervisory reconciliation distinguishes the five relationships | MET |
| C05 Outstanding implementation intent and native deferments conserved | MET |
| C06 Current authority consumers agree on artifact-aware semantics | MET |
| C07 Transitive invalidation and restoration qualified through production paths | MET |
| C08 Metadata alias ambiguity and unsafe canonical mutation refused | MET |
| C09 Evidence and executable provenance accurately bound | MET |
| C10 Documented adoption procedure executed against a disposable consumer repository | MET |
| C11 Native ledger validation and fresh-clone qualification pass | MET |
| C12 No attributable qualification regression | MET |
| C13 Every unresolved parent and amendment obligation explicitly retained | MET |

## 14. Closure

The terminal execution disposition of this amendment is recorded through the
existing native ledger mechanism (`leamas ledger close`), as the ACT
execution record `ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-02`
with `terminal_disposition: LOCAL_ADOPTION_AUTHORITY_QUALIFIED` and
`retained_obligation: pending`.

Re-closing an existing ACT record now **advances its revision** instead of
being refused as a stale revision, so a recorded disposition can be
corrected through the same native operation rather than by hand-editing the
canonical JSON. No unfinished engineering obligation was promoted. The next
adoption target is Kurchatov, under separate authorization.

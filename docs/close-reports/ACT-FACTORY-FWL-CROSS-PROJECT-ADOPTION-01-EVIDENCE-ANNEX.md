## A1. Productivity and Context-Efficiency Baseline (D9)

### 7.1 Scoped bootstrap

| Measurement | Value |
|-------------|-------|
| Scoped bootstrap bytes (`leamas ledger prime --epic EPIC-LEAMAS-FACTORY-EVOLUTION`) | 4,596 |
| Scoped bootstrap estimated tokens | **1,149** |
| Ordinary scoped bootstrap target (≤ 2,000 tokens) | **MET** |

The scoped bootstrap alone is under the 2,000-token target.

### 7.2 Complete ordinary startup payload

The complete startup payload relevant to a ledger continuation includes the
mandatory workflow instructions, not only the smallest command response:

| Component | Bytes |
|-----------|-------|
| `leamas ledger prime --epic <EPIC>` (the scoped context) | 4,596 |
| `docs/factory/skills/work-ledger.md` (the mandatory workflow instructions) | 14,297 |
| `docs/factory/work-ledger-adoption.md` (the adoption contract) | 11,798 |
| `AGENTS.md` (the authority declaration) | 7,553 |
| **Complete startup payload** | **38,244** |
| **Complete startup payload, estimated tokens** | **9,561** |

The complete payload exceeds 2,000 tokens because it necessarily includes
the mandatory workflow instructions. **No obligation was silently omitted
to reduce the figure.** The binding constraint is the mandatory
instruction set, not the ledger's own context rendering.

### 7.3 CLI invocation counts and elapsed times

| Operation | Elapsed (5-run mean) |
|-----------|---------------------|
| `leamas ledger validate` | 20.5 ms |
| `leamas ledger prime --epic <EPIC>` | 15.6 ms |
| `leamas ledger render --view board` | 14.0 ms |
| `leamas ledger stats` | 13.7 ms |
| `leamas ledger next --epic <EPIC>` | 14.2 ms |
| Full ordinary item cycle (8 invocations) | 121.1 ms |

| Count | Value |
|-------|-------|
| One-time adoption CLI invocations (this ACT) | 12 |
| One-time adoption MUTATING invocations | 8 |
| One-time adoption READ invocations | 4 |
| Routine invocations per work item (ordinary cycle) | 8 (5 mutating, 3 read) |
| Corrective invocations: stale-revision rejections observed | 4 |
| Corrective invocations: duplicate-evidence attempts | 1 |
| Ledger-maintenance elapsed time per item cycle | 121.1 ms |
| Native validation elapsed time | 20.5 ms |
| Projection generation elapsed time | 14.0 ms |
| Repeated evidence-binding work | 1 artifact registered 3× against 3 criteria (one binding per criterion — not repeated work) |
| Context recovered without historical conversation | 1,149 tokens of scoped context; the full frontier was recovered from the canonical records alone, with no prior conversation |

### 7.4 Observed friction (FWL-07, FWL-08, FWL-09, FWL-14)

**F1 — the optimistic-concurrency guard requires the caller to know the
CURRENT item revision.**

- Observed evidence: 4 stale-revision rejections during the ordinary cycle.
- Consequence: a caller must re-read the item before every mutation. The
  guard is CORRECT; the cost is the caller's extra read.

**F2 — an epic scope had no CLI creation path.**

- Observed evidence: it could only be created by the migration importer.
  Reproduced before the change: `leamas ledger create --epic X` produced
  zero epic records.
- Consequence: **FIXED in this ACT**. `leamas ledger epic` now exists.

**F3 — the persisted `schema_version` was never compared against the
executable's supported version.**

- Observed evidence: reproduced before the change, `schema_version=99`
  validated PASSED and the ledger mutated without complaint.
- Consequence: **FIXED in this ACT**. The canonical read now refuses an
  incompatible ledger.

**F4 — no documented runtime-file exclusion for the advisory lock file.**

- Observed evidence: the `.lock` file appeared as untracked and would have
  entered version control.
- Consequence: **FIXED in this ACT**. The exclusion is documented and the
  canonical records are tracked.

**F5 — the complete startup payload is dominated by the mandatory
instruction set (26,097 of 38,244 bytes).**

- Observed evidence: measured.
- Consequence: the ledger's own scoped context is small (1,149 tokens); the
  instruction set dominates. A future ACT MAY explore a shorter mandatory
  instruction set, but this ACT does not implement speculative
  optimizations.

**F6 — the `prime` budget omits items and lists them explicitly.**

- Observed evidence: 11 items omitted under `--max-items 3`.
- Consequence: correct behaviour; the omission is visible, not silent.

**No net productivity improvement is claimed.** There is no comparable
pre-adoption baseline of the same ordinary work cycle, so the measured
121.1 ms cycle and 8 invocations are a **starting baseline**, not a
demonstrated improvement. This is blocker B2.

## A2. Adoption Invariant and Negative-Control Evidence (D8)

### 8.1 Non-vacuity

Every newly implemented safety control demonstrates non-vacuity through a
bounded reversal on the production path:

- **NC01** — the FIRST initialization succeeds and the SECOND is refused:
  the control would not detect a loss if the first one had not succeeded.
- **NC02** — the work item record `items/EPIC-A__ITEM-1.json` is asserted
  to survive the refused re-initialization.
- **NC03** — the malformed record FAILS validation and the restored record
  PASSES it: the refusal is caused by the malformation.
- **NC04** — the persisted schema version is rewritten to `99`; the read
  AND the mutation are refused, and `items/EPIC-A__ITEM-2.json` is
  asserted absent. This control was RED before the fix
  (`schema_version=99` validated PASSED).
- **NC08** — the reconciliation is asserted COMPLETE before the loss and
  INCOMPLETE after it: the removal of `ITEM-3` is what produces the
  difference.
- **NC09** — the acceptance is refused with 0 and 1 of 2 criteria covered
  and SUCCEEDS with 2 of 2: the refusal is caused by the coverage.
- **NC11** — the projection is asserted to change after a canonical change
  and to be byte-stable on regeneration.
- **NC12** — the evidence is asserted to survive the suspension with
  `verified=true`, and every canonical record except the deliberately
  mutated work item is asserted byte-identical across the suspension.
- **NC13** — SIX read commands are asserted to fail with the explicit
  `not initialized` diagnostic.

### 8.2 Reuse of existing qualified invariants

The following invariants were already qualified by existing tests on the
actual production path. They were **reused, not duplicated**: this ACT
added a witness only where no existing test exercised the applicable
production path.

| Invariant | Existing qualified test | Reused for |
|-----------|-------------------------|------------|
| Repeated initialization conserves canonical records | `TestLedgerCLIInitSucceedsOnEmptyDestination`, `TestConcurrentInitializationCannotReplacePublishedRecords` | NC01 |
| Existing nonempty state is not destructively reinitialised | `TestLedgerCLIInitRefusesPopulatedDestination` | NC02 |
| A malformed or foreign record layout is refused | `TestLedgerCLIInitRefusesForeignRecordLayout`, `TestLedgerCLIInitRefusesMissingMetaWithRecords`, `TestLedgerCLIInitRefusesPopulatedForeignLayoutReproducesClineMMLoss` | NC03 |
| A pending transaction blocks the canonical read | `TestLedgerCLIInitRefusesPendingTransaction`, `TestWitnessPendingJournalBlocksCanonicalRead` | NC03, NC07 |
| An incompatible persisted state cannot mutate the canonical record | `internal/ledger/store/schema_compat_test.go` (added by this ACT) | NC04 |
| Import conservation is enforced | `TestWitnessEverySourceIdentityIsAccountedFor`, `TestWitnessMissingSourceIdentityIsReported` | NC08 |
| Unsupported acceptance promotion is refused | `TestWitnessSingleAcceptanceAuthorityMatrix`, `TestWitnessAcceptedItemWithoutEvidenceIsReported` | NC09, NC10 |
| An unknown status stays non-executable | `TestWitnessUnknownStatusStaysNonExecutable` | NC09 |
| An unresolved dependency stays non-executable | `TestWitnessUnresolvedDependencyStaysNonExecutable` | NC09 |
| A generated projection is not canonical authority | `internal/ledger/boardmd/boardmd.go` + `TestWitnessCanonicalValidatorUsesTheSameAuthority` | NC11 |
| Evidence is bound to the canonical record, not to its existence | `internal/ledger/domain/artifact_test.go` | NC10 |
| Transaction exclusion and crash recovery conserve state | `internal/ledger/store/txn_test.go`, `txn_crash_test.go`, `txn_exclusion_test.go` | NC12 |
| Concurrent writers are mutually exclusive | `TestWitnessConcurrentGoroutineWritersAreMutuallyExclusive`, `TestWitnessConcurrentSubprocessWritersAreMutuallyExclusive` | NC12 |
| Source provenance is preserved | `TestWitnessSourceProvenanceIsPreserved` | §4 |

**No invariant was duplicated solely to increase the test count.** The
only new production-path control this ACT introduced is the persisted
schema-version compatibility boundary in `internal/ledger/store/meta.go`,
and it is covered by the new
`internal/ledger/store/schema_compat_test.go`.

Additional witnesses behind the rows above:

- **Import conservation** — `TestWitnessConflictingSourceIdentitiesAreQuarantined`,
  `TestWitnessChangedSourceProducesExplicitReconciliation`.
- **Transaction recovery** — `TestWitnessProcessTerminationAfterPartialPublication`,
  `TestWitnessReaderDoesNotEnterDuringPublication`,
  `TestWitnessRecoveryDoesNotOverlapActivePublication`,
  `TestWitnessRecoveryIsDeterministicAndRepeatable`.

## A3. Source-Bound ACT Closure Integration Reconnaissance (D10)

### 9.1 Existing execution identity and terminal disposition

The closure path is implemented under `internal/factory/closure/` and
exposed through `leamas factory close …`. Its canonical identity carrier
is `TransactionResult` (`internal/factory/closure/run_v2_types.go`):

```text
ActID            string             `json:"act_id"`
FreezeCommit     string             `json:"F"`
SubjectCommit    string             `json:"S"`
ClosureCommit    string             `json:"C"`
ClosureTree      string             `json:"C_tree"`
TagName          string             `json:"tag_name"`
TagObject        string             `json:"tag_object,omitempty"`
TagTarget        string             `json:"tag_target"`
EvidencePath     string             `json:"evidence_path"`
EvidenceHash     string             `json:"evidence_hash"`
Runner           RunnerIdentity     `json:"runner"`
Verdict          string             `json:"verdict"`
TransactionState v2TransactionState `json:"transaction_state,omitempty"`
```

The terminal disposition is `Verdict` combined with `TransactionState`.
The simplified entrypoint (`internal/factory/closure/simple_entrypoint.go`)
maps these onto `state=fixed_point` / `state=rerun_required` and a
`ReasonCode`.

### 9.2 Existing source and artifact identity binding

The committed closure manifest (`internal/factory/closure/model.go`) binds:

```text
PlanFreeze.PlanBlobOID / PlanSHA256     the exact plan blob
Subject.CommitOID / Subject.TreeOID     the tested subject
Runner.LeamasVersion / BinarySHA256      the executable identity
Runner.VCSRevision / VCSModified        the source provenance
Repository.Root / RemoteURL / Branch    the repository identity
Artifacts[]                              the artifact results
```

The ledger's `EvidenceRefRecord` binds an artifact by
`RelativePath` + `SHA256` + `ByteSize`, verified against the repository.
The two mechanisms are **structurally compatible**: a closure artifact
result and a ledger evidence record can carry the same artifact identity.

### 9.3 Existing affected-obligation representation

**There is none.** The closure manifest has no field that names an
affected engineering obligation. The closest existing representation is
the closure plan's `checks[]`/`artifacts[]`, which name *verifications*,
not *obligations*. The ledger is the only existing mechanism that names
an engineering obligation.

### 9.4 Existing acceptance authority

The closure path owns a **verification** verdict, not an **engineering
acceptance**. `domain.EvaluateAcceptance` is the single acceptance
authority in the ledger, and the closure path never consults it. The two
are already correctly separated, and this ACT did not merge them.

### 9.5 Existing checkpoint integration

The closure path owns the freeze/commit/tag lifecycle. The ledger owns the
work-item checkpoint (`leamas ledger checkpoint`). They are disjoint
today; nothing in `internal/factory/closure/` references
`internal/ledger/`.

The consequence for FWL-07 is that a post-commit composition has **two
existing, separately owned checkpoint mechanisms** and must not invent a
third. The candidate boundary (§9.9) keeps the closure receipt as the
authority for the closure disposition and lets the ledger record the
engineering-state consequence, rather than merging the two checkpoint
records.


### 9.6 Existing transaction and recovery primitives

| Primitive | Location | Reusable for the ledger? |
|-----------|----------|--------------------------|
| Journal-backed multi-record transaction | `internal/ledger/store/txn.go` | Already the ledger's own |
| Advisory reader/writer exclusion | `internal/ledger/store/lock.go` | Already the ledger's own |
| Deterministic rollback / recovery | `internal/ledger/store/publish.go`, `recover` | Already the ledger's own |
| Closure verification transaction | `internal/factory/closure/run_v2_verify_transaction.go` | **No**: it is bound to the closure plan contract |
| Closure commit | `internal/factory/closure/closure_commit.go` | **No**: it is bound to the freeze/subject topology |

### 9.7 Existing duplicate-closure protections

| Protection | Location | Behaviour |
|------------|----------|-----------|
| Tag existence | `internal/factory/closure/tag.go` | `closureTagExists` refuses to create a second tag |
| Fixed-point detection | `internal/factory/closure/simple_entrypoint.go` | `v2StateVerified` → `state=fixed_point`, no second closure commit |
| Freeze authority mismatch | `internal/factory/closure/simple_entrypoint.go` | `freeze_authority_mismatch` fails closed when history and the sideband cache disagree |
| Ambiguous freeze | `internal/factory/closure/freeze_history_discovery.go` | `freeze_authority_ambiguous` fails closed |
| Idempotent Begin | `internal/factory/closure/simple_entrypoint.go` | `act_already_frozen` returns the existing F without manufacturing F2 |

The ledger has an equivalent, independent set: `ErrDuplicateRecord`,
`ErrAlreadyExists`, `ErrStaleRevision`, the identity-uniqueness rule and
the archive/restore identity-reuse refusal.

### 9.8 Failure windows between closure receipt persistence and a ledger mutation

**Window 1 — the closure receipt exists, the ledger update is absent.**

- Current state: no composition exists; the two paths are disjoint.
- Consequence: the ledger silently keeps the stale obligation. A later
  `leamas ledger next` reports work that was already closed.

**Window 2 — the ledger mutation succeeds, its acknowledgement is lost.**

- Current state: no composition exists.
- Consequence: the ledger mutation is atomic and journal-backed, so the
  state is CONSISTENT; only the operator's knowledge is stale. The
  optimistic-concurrency guard makes a blind retry fail closed with
  `stale revision`.

**Window 3 — the closure is retried.**

- Current state: the closure path is idempotent (`fixed_point`).
- Consequence: safe.

**Window 4 — the same ACT identity is associated with a different tested
tree.**

- Current state: the closure path binds `Subject.CommitOID`/`TreeOID` and
  the freeze commit; the manifest records the binding.
- Consequence: the closure side is safe. The ledger side has NO
  ACT-identity-to-tree binding: `leamas ledger close --act <ID>` accepts a
  second invocation for the same ACT ID with no tree comparison. **This is
  a real gap for FWL-07.**

**Window 5 — the same receipt is presented with a conflicting acceptance
request.**

- Current state: the ledger requires a positive `--expect-revision` and a
  named `--accepted-by`.
- Consequence: the conflicting acceptance is refused by the revision guard.
  Safe.

### 9.9 Minimal candidate integration boundary for FWL-07

**Reconnaissance conclusion.** The minimal candidate boundary is a
**single composition point**, not a protocol:

```text
leamas factory close … (existing closure transaction)
        │
        │  after the closure transaction commits, and ONLY then:
        ▼
leamas ledger close --act <ACT-ID> --item <ITEM-ID> \
    --verdict <closure verdict> --terminal-disposition <disposition> \
    --source-head <S>            (a NEW optional binding field)
```

Three properties make this the minimal boundary:

1. It **reuses** the existing `leamas ledger close` operation, which
   already records the terminal verdict on the ACT execution record and
   explicitly retains the engineering obligation. No new mutation API.
2. It is **one-directional**: the ledger observes the closure outcome; the
   closure never depends on the ledger. No circular authority.
3. It requires **no** outbox, no daemon, no transaction protocol: the
   composition is a bounded post-commit step whose failure is a
   **recoverable, idempotent** ledger operation.

**The one gap that must be closed before this boundary is safe** is the
ACT-identity-to-tested-tree binding: `leamas ledger close` must record the
tested subject tree so that "the same ACT identity associated with a
different tested tree" is refused rather than accepted. This is a
**bounded** extension of the existing `ActExecution` record, not a new
mechanism.

**This boundary is NOT implemented by this ACT.** It is the recommended
first step of FWL-07, whose implementation is explicitly out of scope.

Plan.SHA256 / Plan.Path / Plan.Bytes    the frozen plan identity
PlanFreeze.FreezeCommit / FreezeTree    the freeze commit and tree

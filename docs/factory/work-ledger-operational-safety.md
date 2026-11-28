# Factory Work Ledger — Operational Safety Corrections

**Scope**: bounded repair of the operational defects exposed by the ClineMM
operational integration. The FWMI historical migration is CLOSED and is not
reopened: import conservation, ledger architecture and storage design are out
of scope.

## Baseline

| Fact | Value |
|------|-------|
| Exact HEAD | `07a872ffd2125e1ab0b7f59bb8a5171c176a9bff` |
| Qualified predecessor consumer | `07a872ffd2125e1ab0b7f59bb8a5171c176a9bff` |
| Module | `github.com/s1onique/leamas` |
| Build | `CGO_ENABLED=0 go build -trimpath -o bin/leamas ./cmd/leamas` |

The pre-correction binary is reproducible as:

```bash
git worktree add /tmp/baseline 07a872f
cd /tmp/baseline && CGO_ENABLED=0 go build -trimpath -o /tmp/leamas-fwl ./cmd/leamas
```

## W1 — Initialization safety

### Classification: REPRODUCED (destructive), FIXED

The ClineMM observation — "`leamas ledger init` reduced a populated ledger
from 405 records to one and subsequently validated successfully" — reproduces
against the exact baseline CLI.

The mechanism is NOT that the initialization deletes records. The
initialization deleted nothing; it **orphaned** them:

1. `Store.Init` refused only a destination that held a `meta.json`. A
   destination that held records in ANY other layout was accepted.
2. The initialization published a fresh `meta.json` and the canonical record
   directories.
3. The canonical reader then saw only the records published AFTER the
   initialization. The 405 pre-existing records stayed on disk, invisible to
   the reader.
4. The reduced canonical state validated successfully, because a ledger with
   one record is a valid ledger.

Baseline reproduction (405 records, one file):

```
$ /tmp/leamas-fwl ledger init --root .leamas/ledger
initialized ledger: .leamas/ledger          # exit 0 — ACCEPTED
$ /tmp/leamas-fwl ledger list --root .leamas/ledger
E/I    task    open    pending    t         # count: 1
$ /tmp/leamas-fwl ledger validate --root .leamas/ledger
ledger validation PASSED                    # exit 0 — ACCEPTED
$ grep -o '"id"' .leamas/ledger/ledger.json | wc -l
405                                          # records still on disk, orphaned
```

### Correction

`Store.Init` is now a guarded operation:

- it refuses a destination that already holds a ledger;
- it refuses a destination that holds records WITHOUT a `meta.json` (an
  incomplete ledger is not an empty ledger);
- it refuses a destination with pending transaction or recovery state;
- it refuses ANY non-empty destination, whatever the record layout is;
- it runs under the EXCLUSIVE lock, so a concurrent initialization cannot
  replace the records a concurrent writer published;
- it NEVER removes or rewrites an existing canonical record.

Post-correction behaviour on the same reproduction:

```
$ /tmp/leamas-fwl2 ledger init --root .leamas/ledger
ERROR: ledger already initialized: .leamas/ledger is not an empty destination; it holds existing ledger state
# exit 1, and every canonical byte is unchanged
```

### Witnesses

| Witness | Location |
|---------|----------|
| Empty destination initializes | `cmd/leamas/ledger_init_safety_test.go` |
| Populated destination refuses, bytes unchanged | `cmd/leamas/ledger_init_safety_test.go` |
| Missing `meta.json` with records refuses | `cmd/leamas/ledger_init_safety_test.go` |
| Pending transaction state refuses | `cmd/leamas/ledger_init_safety_test.go` |
| Foreign record layout refuses (ClineMM reproduction) | `cmd/leamas/ledger_init_safety_test.go` |
| Concurrent initialization cannot replace published records | `internal/ledger/store/init_safety_test.go` |

## W2 — Multiple acceptance criteria

### Classification: REPRODUCED (silent data loss), FIXED

The historical source used `flag.String` for a flag documented as
"repeatable". The standard library string flag keeps only the LAST
occurrence, so every earlier value was silently discarded.

Baseline reproduction:

```
$ /tmp/leamas-fwl ledger create --root .leamas/ledger --epic E --item I --title t \
    --criterion a --criterion b --criterion c
$ /tmp/leamas-fwl ledger show --root .leamas/ledger --json E/I
"acceptance_criteria": [ "c" ]        # only the last value survived
```

### Correction

The repeatable flags are now backed by an accumulator
(`cmd/leamas/ledger_flags.go`) that keeps EVERY occurrence. The
newline-separated form stays supported: every occurrence may itself carry
newline-separated values, and every non-empty line becomes one element.

**Exact supported syntax** — both forms are supported and may be mixed:

```bash
# repeated form (every occurrence is kept)
leamas ledger create --epic E --item I --title "t" \
  --criterion "first" --criterion "second" --criterion "third"

# newline-separated form (every non-empty line is one criterion)
leamas ledger create --epic E --item I --title "t" \
  --criterion "first
second
third"
```

The same applies to `--exit-criterion`, `--also-item` and
`--reopen-condition`.

The update path is the supported revision-guarded mutation:

```bash
leamas ledger update --id E/I --expect-revision <revision> \
  --criterion "first" --criterion "second"
```

A stale `--expect-revision` is rejected.

The acceptance predicate is NOT weakened: EVERY declared criterion must be
covered by admissible evidence. Missing criterion evidence PREVENTS the
acceptance.

### Witnesses

| Witness | Location |
|---------|----------|
| Three distinct criteria are all recorded | `cmd/leamas/ledger_criteria_test.go` |
| Criteria updated under the revision guard | `cmd/leamas/ledger_criteria_test.go` |
| Stale revision rejected | `cmd/leamas/ledger_criteria_test.go` |
| Missing criterion evidence prevents acceptance | `cmd/leamas/ledger_criteria_test.go` |
| Repeated `--also-item` keeps every value | `cmd/leamas/ledger_criteria_test.go` |

## W3 — Bounded correction authority

### Recon of the existing mutation operations

| Required correction | Existing operation | Verdict |
|---------------------|--------------------|---------|
| Correct an erroneous relationship direction | `link` (adds), `update` (fields only) | **MISSING** — no operation removes an edge |
| Withdraw an incorrect evidence-to-criterion association | `evidence add`, `evidence revalidate` (demotes) | **MISSING** — no operation withdraws an association |
| Explicitly defer work without granting acceptance | `update --acceptance` is rejected; `checkpoint` sets lifecycle only | **MISSING** — `deferred` was unreachable |
| Supersede an erroneous duplicate obligation | `link --successor` creates a SECOND lifecycle-bearing obligation | **MISSING** — the workaround ClineMM used was itself the defect |

Every one of the four required corrections had a concrete counterexample, so
four bounded operations were implemented. None of them is a general JSON
editing facility, and none of them schedules anything autonomously.

### The corrections

| Command | Effect | Conservation |
|---------|--------|--------------|
| `ledger unlink --from --to --kind --actor --expect-revision` | Removes an erroneous edge | The removed edge is conserved in `withdrawn_relations`; no compensating obligation is created |
| `ledger evidence withdraw --id --item --actor --expect-revision` | Withdraws an incorrect criterion association | The evidence record survives with its artifact identity; the withdrawn criterion stays visible in `withdrawn_criterion`; the artifact bytes are untouched |
| `ledger defer --id --actor --expect-revision` | Acceptance state becomes `deferred` | `deferred` is NOT a terminal acceptance: the obligation stays outstanding and never satisfies a downstream prerequisite |
| `ledger supersede --id --by --actor --expect-revision` | The duplicate obligation is withdrawn and points at the superseding item | The superseded record keeps its identity, its history and its evidence references; no successor edge and no replacement item is created |

Every correction requires an EXPLICIT acting authority (`--actor`) and a
positive `--expect-revision`. The ledger never corrects an engineering record
on its own authority.

### Witnesses

| Witness | Location |
|---------|----------|
| Erroneous direction corrected, edge conserved, no duplicate obligation | `cmd/leamas/ledger_corrections_test.go` |
| Correction requires an explicit authority | `cmd/leamas/ledger_corrections_test.go` |
| Evidence association withdrawn, historical evidence conserved | `cmd/leamas/ledger_corrections_test.go` |
| Deferral does not grant acceptance | `cmd/leamas/ledger_corrections_test.go` |
| Supersession conserves the historical identity | `cmd/leamas/ledger_corrections_test.go` |

## W4 — Qualification

The exact commands run and their honest results are recorded in the close
report of this ACT. The baseline failures of the four
`TestClosureCLIV2*MacHandoff*` and `TestClosureCLIV2R2CRExactTipDogfood`
tests are UNRELATED to this work: those tests require a CLEAN CALLER
WORKTREE and fail whenever any source file is modified. They pass at the
baseline commit and fail identically with this patch applied, for the same
reason.

`make factorize`, `make gate-dupcode` and `make gate` are NOT RUN: the ACT
does not authorize those exact commands.

## AMENDMENT-01 — obligation-conservation corrections

The predecessor's W1 initialization safety and W2 repeatable flags are
ACCEPTED and preserved. This amendment corrects the obligation-conservation
defects they did not cover.

### A1 — P0: supersession conservation

**Classification: REPRODUCED, FIXED.**

The predecessor's `Service.Supersede` checked only the existence of the
carrier and the direct self-reference. It established NO surviving carrier.

Reproduction through the real CLI against the predecessor implementation:

```
$ leamas ledger supersede --id E/A --by E/B --actor op1 --expect-revision 1
superseded E/A by E/B                       # exit 0
$ leamas ledger supersede --id E/B --by E/A --actor op1 --expect-revision 1
superseded E/B by E/A                       # exit 0 — CYCLE ACCEPTED
$ leamas ledger show --json E/A | grep acceptance
"acceptance": "withdrawn"                   # both withdrawn
$ leamas ledger show --json E/B | grep acceptance
"acceptance": "withdrawn"                   # no surviving carrier
$ leamas ledger validate
ledger validation PASSED                    # the invalid state validated
$ leamas ledger next --json | grep count
"count": 0                                  # the obligation exists nowhere
```

The unacceptable outcome — both obligations withdrawn with no surviving
carrier — reproduced exactly.

**Correction — the bounded supersession contract.** A supersession is
permitted only when it leaves EXACTLY ONE outstanding representative:

| Rule | Rejected state |
|------|----------------|
| No self-supersession | `A` superseded by `A` |
| No supersession cycle | `A` by `B` and `B` by `A`, directly or through a chain |
| The carrier may not already be superseded | `C` by `A` where `A` is already superseded |
| No conflicting re-supersession | `A` by `B` then `A` by `C` |
| The carrier may not be withdrawn or rejected | `C` by a withdrawn `A` |
| The carrier must CONSERVE the criteria | `A` (two criteria) by `B` (one criterion) |

Restrictive rejection is preferred over generic chain resolution or
automatic dependency rewrites. A rejected supersession changes NO canonical
byte; the operator reconciles the incompatible criteria or the incoming
prerequisite references explicitly.

**Additional guards.** The historical acceptance decision is preserved (the
superseded record keeps `accepted_by`, `acceptance_basis` and
`acceptance_source_head`). Acceptance is never automatically granted and
evidence authority is never transferred. The original record and artifact
identity are preserved.

**The related operations may not resurrect a superseded duplicate:**
`reopen`, `accept` and the generic `update` reject a superseded record, and
`archive` refuses to reopen one. A superseded record therefore never becomes
a second authoritative obligation and never satisfies a prerequisite twice.

**Canonical validation** enforces the corresponding invariants
(`internal/ledger/domain/validate.go`): the superseding record must exist and
must not be the record itself, the supersession graph must be ACYCLIC, and a
superseded record may not carry an outstanding acceptance state. New
diagnostic codes: `supersession_cycle` and `supersession_not_conserved`.

### A2 — P1: the original withdrawn edge is preserved

**Classification: REPRODUCED, FIXED.**

The predecessor's `Unlink` copied the withdrawn `Dependency` and REPLACED its
`Note` with the correction justification, losing the original note, the
required outcome and the source references.

**Correction.** The COMPLETE original edge is conserved verbatim: its note,
its required outcome and its byte-exact source references. The correction
justification is recorded SEPARATELY in the existing `correction_actor` and
`correction_note` fields. No new audit subsystem.

### A3 — P1: the semantic no-op

**Classification: REPRODUCED, FIXED.**

The predecessor's `Defer` always incremented the revision: an identical
deferral rewrote the canonical bytes.

**Correction.** The deferral reuses the existing semantic equality and
no-op mutation pattern (`domain.SameWorkItemContent`). An identical
deferral changes no canonical byte and does not increment the revision; a
stale revision is still rejected; the deferred work remains OUTSTANDING but
non-executable. An exact supersession replay is likewise a semantic no-op.

### A4 — P1: evidence withdrawal qualification

**Classification: QUALIFIED — the existing acceptance authority already
satisfies the witnesses.**

The complete sequence is witnessed through the real CLI: register
criterion-associated evidence, withdraw the incorrect association, the
acceptance is REJECTED because the criterion is uncovered, valid replacement
evidence is registered, and the acceptance SUCCEEDS. The withdrawn evidence
record and its artifact remain historically discoverable.

The load-bearing case is witnessed too: withdrawing the evidence of an
ACCEPTED item keeps the historical acceptance decision (`acceptance` stays
`accepted`, `accepted_by` survives), but the invalidated current acceptance
authority no longer satisfies a downstream prerequisite. The acceptance
evaluator was NOT rewritten: the existing `EvaluateAcceptance` /
`CurrentlyAuthorized` behaviour already satisfies these witnesses.

### A5 — P1: the operational projection

**Classification: REPRODUCED, FIXED.**

The predecessor's board did not distinguish a superseded duplicate from an
active engineering obligation.

**Correction.** The existing projections carry the distinction; no additional
read-model subsystem was added:

- `show` prints `superseded_by:` and the superseded identity is preserved;
- `board` prints `superseded by <carrier>` under the conserved record;
- `ready` contains exactly the outstanding representative;
- `stats` reports `superseded work items:` separately from
  `unfinished obligations:`.

### A6 — Qualification and handoff

| Check | Result |
|-------|--------|
| `go test ./internal/ledger/...` | PASS (7 packages) |
| `go test ./cmd/leamas/ -run TestLedgerCLI` | PASS |
| `go vet ./...` | PASS |
| `gofmt` | clean for every touched file |
| `git diff --check` | clean |
| `CGO_ENABLED=0 go build -trimpath -o bin/leamas ./cmd/leamas` | PASS |

The predecessor's CANCELLED full-repository sweeps are **NOT_EXECUTED** and
are not presented as passing. The unrelated baseline failures of
`TestClosureCLIV2*MacHandoff*`, `TestClosureCLIV2R2CRExactTipDogfood` (a
clean-caller-worktree requirement) and `TestValidateRetainedPipeTopology`
(a Linux-pipe assumption on darwin) are preserved as baseline classifications.

### A7 — Operator handoff

The amendment is complete and left in the authorized dirty worktree. The ACT
delegates no commit authority, so the changes are NOT committed.

**Current state of the worktree** (uncommitted, on top of
`07a872ffd2125e1ab0b7f59bb8a5171c176a9bff`):

| Fact | Value |
|------|-------|
| Source HEAD | `07a872ffd2125e1ab0b7f59bb8a5171c176a9bff` |
| Modified tracked files | 15 |
| New untracked files | 13 |
| Working-tree state | dirty (intentional: commit authority unavailable) |

The binary built from this dirty worktree is **NOT** the qualified successor
binary: it reports `dirty: true`.

**The operator commits first, then the successor binary is produced.** The
successor binary must be built from the COMMITTED, CLEAN source and bound to:

```bash
# 1. The operator commits the change set.
git add -A && git commit -m "factory: correct the ledger obligation conservation"

# 2. The clean-source qualification.
git status --porcelain=v2 --untracked-files=all   # MUST be empty
go test ./internal/ledger/... -count=1
go test ./cmd/leamas/ -run TestLedger -count=1
go vet ./...
gofmt -l cmd/leamas internal/ledger
git diff --check

# 3. The successor binary.
CGO_ENABLED=0 go build -trimpath -o bin/leamas ./cmd/leamas
./bin/leamas version
ls -l bin/leamas
shasum -a 256 bin/leamas
```

The binding to record is: **source HEAD**, **binary version**, **binary
path**, **byte size**, **SHA-256** and the **clean-source qualification
receipts** above.

The clean-source qualification is expected to turn GREEN for the four
`TestClosureCLIV2*` worktree gates, because they require a clean caller
worktree. That expectation is a prediction, not a receipt: the receipts above
are the authority.

## AMENDMENT-02 — the terminal conservation discriminator

The AMENDMENT-01 corrections remain ACCEPTED and are not reopened. This
amendment corrects the ONE remaining conservation defect that AMENDMENT-01
did not cover: the conservation invariant was enforced only while the
supersession was ESTABLISHED, and not on every LATER mutation of the
surviving carrier.

### A8 — P0: conservation across subsequent mutations

**Classification: REPRODUCED, FIXED.**

The conservation predicate lived in `Service.Supersede` only. The canonical
validator (`domain.ValidateLedger`), which every `store.Mutation.Commit`
consults, never checked it. A later revision-guarded mutation of the carrier
could therefore drop a conserved criterion and the invalid state was accepted
and published.

Reproduction through the real CLI against the predecessor implementation:

```
$ leamas ledger create --epic E --item A --title A --criterion "criterion X"
$ leamas ledger create --epic E --item B --title B \
      --criterion "criterion X" --criterion "criterion Y"
$ leamas ledger supersede --id E/A --by E/B --actor op1 --expect-revision 1
superseded E/A by E/B
$ leamas ledger update --id E/B --expect-revision 1 --criterion "criterion Y"
updated E/B (revision 2)                       # exit 0 — CRITERION X LOST
$ leamas ledger validate
ledger validation PASSED                       # the invalid state validated
```

The unacceptable outcome — the conserved criterion silently dropped and the
lossy state accepted — reproduced exactly.

**Correction — the conservation invariant moves to the canonical mutation
boundary.** The predicate is now the SINGLE authority in
`internal/ledger/domain/supersession.go`:

| Rule | Rejected state |
|------|----------------|
| The surviving carrier declares the conserved criteria | carrier drops `criterion X` after the supersession |
| The conservation holds across a CARRIER CHAIN | `A` by `B` by `C`, and `C` drops a criterion of `A` |
| The live qualification requirement survives | carrier does not require the live gate of the superseded record |
| The surviving carrier can carry the obligation | the surviving carrier is withdrawn or rejected |
| The criteria of a superseded record are HISTORY | the superseded record's criteria are rewritten |

The canonical validator (`domain.ValidateLedger`) enforces the invariant, so
the rejection happens at the canonical mutation boundary: the candidate state
is refused BEFORE any destination is touched, and NO canonical byte changes.
`Service.Supersede` consults the SAME predicate
(`domain.MissingCriteria`, `domain.MissingQualification`); there is no second
evaluator, no graph-management subsystem, no automatic dependency rewrite and
no new acceptance evaluator.

Restrictive rejection is used wherever the obligation cannot be safely
conserved. The operator reconciles the criteria, the qualification or the
incoming prerequisite references explicitly.

**Positive controls** (all GREEN): the ordinary duplicate supersession
succeeds; the exact replay of a supersession is a semantic no-op; criteria may
be ADDED to the carrier; benign updates remain possible; the carrier may
still be accepted; a rejected mutation leaves the canonical bytes unchanged.

### A9 — P1: the evidence-withdrawal witness is strengthened

`TestLedgerCLIWithdrawLoadBearingEvidenceInvalidatesPrerequisite` no longer
ignores the exit code of `next` and no longer asserts only the ABSENCE of
readiness. It asserts the exit code of `next` before and after the withdrawal
and the actual READINESS TRANSITION: the downstream item IS ready before the
withdrawal and is NOT ready after it. No production evaluator changed: the
witness revealed no defect.

### A10 — Qualification of AMENDMENT-02

| Check | Result |
|-------|--------|
| `go test ./internal/ledger/... -count=1` | PASS (7 packages) |
| `go test ./cmd/leamas/ -run TestLedger -count=1` | PASS |
| `go vet ./internal/ledger/... ./cmd/leamas/` | PASS |
| `gofmt -l internal/ledger cmd/leamas` | clean (except the pre-existing `cmd/leamas/factory_close_execute.go`) |
| `git diff --check` | clean |
| `CGO_ENABLED=0 go build -trimpath -o bin/leamas ./cmd/leamas` | PASS |
| `CGO_ENABLED=0 make gate-fast` | FAIL — baseline failures only (see below) |

`make gate-fast` runs `go test -short ./...` and therefore fails on
pre-existing baseline failures that are unrelated to this amendment. Every
failure below was reproduced on the PRISTINE tree (`git stash push -u` →
clean worktree → same failures → `git stash pop`), so none of them is caused
by this amendment:

| Package | Baseline failures | Cause |
|---------|-------------------|-------|
| `internal/factory/closure` | 38 | The plan-contract / R7 / closure-binary subsystem at HEAD: `TestInvalidPlanMatrix_*`, `TestValidatePlanSemanticMatrix*`, `TestValidateToolBlock_*`, `TestValidateRunnerAuthority_*`, `TestSourceStructureNoLongLines`, `TestContractAllMissingPolicyFieldsNamed`, `TestEnvironment*`, `TestDifferentialWorkingDirectoryMatrix`, `TestClosureExactSubjectBinary*`, `TestClosureBinaryGateIsolatedFixtureCanary`, `TestV2BinaryIdentityAuthorityMatrix`, `TestRunnerAuthorityToolReleaseExactWithoutToolRejected`, `TestRunClosureV2RejectsAuthoritativeContractViolationAtStep7`, `TestPlanPolicyRequiredErrorPlanDiagnosticsMixedFields`, `TestSemanticTaxonomyValidatePlanIntegration`, `TestClosurePlanExecutionModeSchemaRuntimeParity`, `TestValidatePlanReportsMissingExecutionModeDistinctly` |
| `cmd/leamas` | 5 | `TestClosureCLIV2R2CRExactTipDogfood`, `TestClosureCLIV2VerifierMacHandoffCorrection01`, `TestClosureCLIV2VerifierMacHandoffCorrection02A`, `TestClosureCLIV2VerifierMacHandoff` (a clean-caller-worktree requirement that the AUTHORIZED DIRTY worktree cannot satisfy), plus `TestBoundedSubprocessV2_TimeoutWithPartialBoundedOutput` (timing-sensitive; PASSES in isolation) |
| `internal/execution` | 1 | `TestValidateRetainedPipeTopology` (a Linux-pipe assumption on darwin) |

A clean sequential `go test -short ./...` therefore reports 44 baseline
failures (38 + 5 + 1). A run that overlaps a concurrent worktree mutation
additionally trips the timing-sensitive closure-binary tests
(`TestR6BGateObservationFailureSurfaced`,
`TestR6BSubjectCleanupFailureAfterGate`,
`TestClosureBinaryGateIntegrationRunScoped` and
`TestClosureBinaryGateRealHappyPathWithStubBuilder`), for 47 in total. This
is why the baseline was classified from a CLEAN, SEQUENTIAL run.

The ledger packages and the ledger CLI suites are GREEN
(`internal/ledger/...` and `go test ./cmd/leamas/ -run TestLedger`).

`make factorize`, `make gate-dupcode` and `make gate` are **NOT_RUN**: the
active ACT does not authorize those exact commands.

### A11 — Complete patch inventory

The change set is left in the AUTHORIZED DIRTY worktree. The inventory below
covers the TRACKED modifications AND every UNTRACKED file, so it is a
complete patch inventory and not a tracked-files-only diff.

**Modified tracked files (15)**

| File | + | − |
|------|---|---|
| `cmd/leamas/ledger.go` | 10 | 0 |
| `cmd/leamas/ledger_read.go` | 9 | 0 |
| `cmd/leamas/ledger_write.go` | 10 | 25 |
| `cmd/leamas/ledger_write2.go` | 57 | 9 |
| `docs/factory/skills/work-ledger.md` | 101 | 0 |
| `internal/ledger/domain/compare.go` | 13 | 1 |
| `internal/ledger/domain/readmodel.go` | 8 | 0 |
| `internal/ledger/domain/ready.go` | 16 | 1 |
| `internal/ledger/domain/records.go` | 33 | 0 |
| `internal/ledger/domain/validate.go` | 85 | 2 |
| `internal/ledger/render/render.go` | 7 | 0 |
| `internal/ledger/service/archive.go` | 7 | 0 |
| `internal/ledger/service/lifecycle.go` | 8 | 0 |
| `internal/ledger/service/service.go` | 23 | 0 |
| `internal/ledger/store/store.go` | 60 | 0 |

**Untracked files (19)** — 13 inherited from AMENDMENT-01, 3 added by
AMENDMENT-02 and 3 added by AMENDMENT-03 (marked **NEW**)

| File | Lines | Origin |
|------|-------|--------|
| `cmd/leamas/ledger_correction_qualification_test.go` | 193 | AMENDMENT-01 (P1 witness strengthened) |
| `cmd/leamas/ledger_corrections.go` | 156 | AMENDMENT-01 |
| `cmd/leamas/ledger_corrections_test.go` | 329 | AMENDMENT-01 |
| `cmd/leamas/ledger_criteria_test.go` | 180 | AMENDMENT-01 |
| `cmd/leamas/ledger_flags.go` | 73 | AMENDMENT-01 |
| `cmd/leamas/ledger_init_safety_test.go` | 252 | AMENDMENT-01 |
| `cmd/leamas/ledger_projection_test.go` | 67 | AMENDMENT-01 |
| `cmd/leamas/ledger_supersession_conservation_test.go` | 289 | **NEW** (AMENDMENT-02 A8 CLI witnesses) |
| `cmd/leamas/ledger_supersession_prerequisites_test.go` | 265 | **NEW** (AMENDMENT-03 D1/D2 CLI witnesses) |
| `docs/factory/work-ledger-operational-safety.md` | — | AMENDMENT-01 + **NEW** AMENDMENT-02/03 (this document) |
| `internal/ledger/domain/supersession.go` | 178 | **NEW** (AMENDMENT-02 canonical conservation predicate) |
| `internal/ledger/domain/supersession_prerequisites_test.go` | 90 | **NEW** (AMENDMENT-03 D1 predicate matrix) |
| `internal/ledger/domain/supersession_test.go` | 338 | AMENDMENT-01 + **NEW** AMENDMENT-02 A8 domain witnesses |
| `internal/ledger/service/corrections.go` | 393 | AMENDMENT-01 (+ **NEW** AMENDMENT-02/03 refusals) |
| `internal/ledger/service/corrections_semantics_test.go` | 228 | AMENDMENT-01 |
| `internal/ledger/service/corrections_test.go` | 326 | AMENDMENT-01 |
| `internal/ledger/service/supersession_history.go` | 57 | **NEW** (AMENDMENT-02 superseded-record history guard) |
| `internal/ledger/service/supersession_prerequisites_test.go` | 97 | **NEW** (AMENDMENT-03 D1 service witness) |
| `internal/ledger/store/init_safety_test.go` | 62 | AMENDMENT-01 |

**Patch generation.** The complete patch (tracked modifications plus every
untracked file as a new-file diff) is produced with:

```bash
cd <repository root>
{ git diff; \
  for f in $(git ls-files --others --exclude-standard); do \
    git diff --no-index --binary /dev/null "$f" || true; \
  done; } > /tmp/fwl_full.patch
```

The generated patch covers every tracked modification and every untracked
file. Its line count and SHA-256 depend on the exact worktree state at the
moment of generation, so the OPERATOR records the digest at commit time
rather than this document embedding a self-referential digest.

**Operator commit.** The ACT delegates no commit authority: the change set
is NOT committed and the operator performs the commit.

## AMENDMENT-03 — the prerequisite conservation discriminator

AMENDMENT-02 is ACCEPTED and is not reopened; the carrier-chain conservation
is accepted. This amendment records the final operational qualification of
the supersession operation against a disposable ledger and the real CLI.

### A12 — D1: prerequisite conservation — REPRODUCED, FIXED

**Classification: REPRODUCED, FIXED.**

The conservation predicate covered the acceptance criteria, the live
qualification and the carrier eligibility. It did NOT cover the LOAD-BEARING
PREREQUISITE REQUIREMENTS of the superseded record: its blocking dependencies
and its explicit source blockers. A carrier that did not declare them became
executable independently of the constraint that had held the superseded
record.

Reproduction through the real CLI against the predecessor implementation:

```
$ leamas ledger create --epic E --item P --title P --criterion "criterion P"
$ leamas ledger create --epic E --item A --title A --criterion "criterion X"
$ leamas ledger create --epic E --item B --title B --criterion "criterion X"
$ leamas ledger link --from E/A --to E/P --kind blocks --expect-revision 1
$ leamas ledger next --json                 # A is blocked, B is ready
$ leamas ledger supersede --id E/A --by E/B --actor op1 --expect-revision 2
superseded E/A by E/B                        # exit 0 — CONSTRAINT SILENTLY LOST
$ leamas ledger next --json                 # B is ready, independently of P
```

The unacceptable outcome — the prerequisite constraint of the superseded
record silently eliminated while the carrier became executable
independently of it — reproduced exactly.

**Correction — restrictive rejection, no rewrite.** The predicate
`domain.MissingPrerequisites` reports the load-bearing prerequisites of the
superseded record that the carrier does not conserve: the BLOCKING dependency
references and the EXPLICIT source blockers. `Service.Supersede` refuses the
supersession when the list is not empty. The comparison is conservative in
one direction only: the carrier may declare MORE prerequisites than the
source, never fewer.

```
$ leamas ledger supersede --id E/A --by E/B --actor op1 --expect-revision 2
ERROR: supersession rejected: E/B does not conserve the load-bearing
prerequisites ["dependency E/P"] of E/A; reconcile the dependencies or the
blockers explicitly before superseding
```

There is NO automatic dependency rewrite, NO dependency inheritance and NO
additional graph subsystem: the predicate only reports, and the operator
reconciles the relationships explicitly through the existing `link` and
`unlink` operations.

The refusal is enforced at the supersession authority and NOT as a permanent
canonical invariant, deliberately: a canonical rule would also refuse the
operator's EXPLICIT reconciliation of a conserved edge. No silent path exists
afterwards — a dependency edge can only be removed by `unlink`, which
requires an explicit actor and is therefore an explicit reconciliation.

**Incoming prerequisite references.** The dependent item keeps its reference
to the superseded record, so it stays BLOCKED: the supersession grants it no
downstream authority. `CurrentlyAuthorized` requires an accepted state, and a
superseded record is withdrawn, so the reference can never be satisfied
implicitly by the carrier. The operator reconciles it explicitly
(`link` C→B, `unlink` C→A); the dependent item then waits for the carrier,
which is still pending.

### A13 — D2: legitimate carrier acceptance — GREEN

An ordinary duplicate supersession, admissible evidence registered against
every required criterion of the surviving carrier, and the explicit acceptance
of the carrier all succeed: the acceptance succeeds, the canonical state
validates, the historical duplicate is preserved (withdrawn, still carrying
`superseded_by`, identity intact), and NO obligation remains outstanding
(`stats` reports `unfinished: 0`, `next` reports no ready work). The D1
repair does not block the legitimate use of the operation.

### A14 — Qualification of AMENDMENT-03

| Check | Result |
|-------|--------|
| `go test ./internal/ledger/... -count=1` | PASS (7 packages) |
| `go test ./cmd/leamas/ -run TestLedger -count=1` | PASS |
| `go vet ./internal/ledger/... ./cmd/leamas/` | PASS |
| `gofmt -l internal/ledger cmd/leamas` | clean (except the pre-existing `cmd/leamas/factory_close_execute.go`) |
| `git diff --check` | clean |
| `CGO_ENABLED=0 go build -trimpath -o bin/leamas ./cmd/leamas` | PASS |

The historical migration was NOT rerun, no infrastructure was added, the CLI
surface was NOT expanded and no generalized review was performed. The
baseline failures classified in §A10 remain the only `make gate-fast`
failures and are unrelated to this amendment.

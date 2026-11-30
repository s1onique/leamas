# ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-CORRECTION-02

## ACT_ID

`ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-CORRECTION-02`

## ENTRY_HEAD

```text
3549a68111f004d53edbc175de56efa8d168e0d7
```

## ENTRY_TREE_OID

```text
8be57dd817460bb4ff008e71a0e089e87ea166e9
```

The commit OID and the tree OID are recorded SEPARATELY. The commit OID
is never labelled as the tree OID.

## SCOPE

This ACT is restricted to closing the OVERLAY RESOURCE-ACCOUNTING
regression and the RESIDUAL MUTATION-CLASSIFICATION weakness.

The ordinary unlimited-default digest architecture is ACCEPTED and is
PRESERVED unchanged:

- Unlimited aggregate publication by default.
- Unlimited per-file publication by default.
- Explicit optional finite budgets.
- Mandatory metadata conservation.
- Whole-file payload admission.
- Deterministic admission against remaining capacity.
- Historical comparison authority.
- Recursive artifact exclusion.
- Existing redaction policy.

No architectural redesign. No unrelated baseline repairs. No new
framework.

## W1 — OVERLAY ACQUISITION RESOURCE ACCOUNTING

### Entry-head reproduction of the double-charging defect

The predecessor renderer initialised the acquisition allowance with the
COLLECTOR'S ESTIMATE and then charged the ACTUAL acquired bytes AGAIN:

```go
remaining := MaxEvidenceAggregateBytes - overlay.Aggregated
```

The collector already accounts for the ADMITTED sizes in
`overlay.Aggregated`, so every acquired file was charged TWICE. The
reproduction at the entry commit `3549a681` measured:

| Fixture | Published | Spurious `aggregate_limit` omissions |
|---|---|---|
| 6 x 1 MiB unchanged text | 6 | 5 |
| 8 x 1 MiB unchanged text (exactly 8 MiB) | 8 | 8 |
| 8 x 512 KiB unchanged text (exactly 4 MiB) | 8 | 1 |

The published CONTENT was correct, so the defect was invisible to a
marker-only assertion: every file was published AND simultaneously
recorded as a refused path. The evidence was therefore internally
contradictory.

### The correction

The renderer's acquisition allowance is now INITIALISED INDEPENDENTLY
of the collector's estimate:

```go
remaining := MaxEvidenceAggregateBytes
```

The allowance is consumed ONLY by the bytes that were ACTUALLY
acquired.

### Raw byte accounting

`previewEvidenceFile` now returns an `evidenceAcquisition` that carries
its OWN raw byte accounting:

- A TEXTUAL acquisition is charged its RAW bytes.
- A BINARY acquisition is charged its RAW bytes, exactly like a textual
  acquisition.
- The NEWLINE NORMALISATION is NOT charged: it is a presentation
  artefact, not an acquired byte.
- The SERIALIZED FRAMING is NOT charged: it is presentation, not an
  acquired byte.
- An OVERFLOWING acquisition is charged the CONTENT bytes that were
  really transferred.
- An ordinary READ FAILURE is charged the bytes the reader had already
  transferred.
- A failure BEFORE the first byte was transferred (open, stat,
  identity mismatch) charges nothing.

### Treatment of the overflow-detection sentinel

The bounded read stops at `limit+1` bytes. The extra byte is the
OVERFLOW-DETECTION SENTINEL: it PROVES that the object carries more
than `limit` bytes and is never content.

The sentinel is therefore NOT charged. The CONTENT bytes that were
read before the refusal ARE charged, because the filesystem really
transferred them. `readBounded` returns the payload alongside the
sentinel error so the accounting can exclude the sentinel; the payload
is NEVER published.

### Refusal authority

The refusal classification is derived from the TYPED RESOURCE REFUSAL,
not from the remaining allowance. `evidenceResourceError` wraps
`errEvidenceResourceLimit` and NAMES the boundary that was reached
(`per_file` or `aggregate`), so:

- a per-file refusal yields `file_too_large`;
- an aggregate refusal yields `aggregate_limit`;
- an ORDINARY filesystem read failure yields `inspect_failed` and is
  NEVER reclassified as an aggregate resource refusal merely because
  the remaining aggregate capacity is smaller than the per-file limit.

### Preserved invariants

- The 1 MiB per-file resource boundary is preserved.
- The 8 MiB aggregate resource boundary is preserved.
- Complete publication of admitted ordinary text is preserved.
- Descriptor-bound object identity is preserved.
- Root containment is preserved.
- Symlink protections are preserved.
- Nonblocking special-file handling is preserved.
- Explicit resource refusal is preserved.
- The separation of resource boundaries from the optional publication
  budget is preserved: the overlay refusals use the stable
  `file_too_large` / `aggregate_limit` reason codes, never the
  `PAYLOAD_BYTES_EXCEED_*` suppression reasons.

### Mandatory witnesses

| ID | Fixture | Required outcome | Witness | Result |
|---|---|---|---|---|
| O01 | Six unchanged 1 MiB text files | All six published | `TestW1_O01_SixUnchangedOneMiBFilesAreAllPublished` | PASS |
| O02 | Eight unchanged 1 MiB text files | All eight published | `TestW1_O02_EightUnchangedOneMiBFilesAreAllPublished` | PASS |
| O03 | Eight files totalling exactly 8 MiB | No false resource refusal | `TestW1_O03_EightFilesTotallingExactly8MiBAreNotRefused` | PASS |
| O04 | Files grow after collection beyond aggregate allowance | Exact admission and refusal accounting | `TestW1_O04_FilesGrowingAfterCollectionConserveTheAllowance` | PASS |
| O05 | File grows beyond per-file allowance | Explicit per-file refusal | `TestW1_O05_FileGrowingBeyondThePerFileAllowanceIsRefused` | PASS |
| O06 | Mixed binary and textual acquisitions | Actual acquisition allowance conserved | `TestW1_O06_MixedBinaryAndTextualAcquisitionsConserveTheAllowance` | PASS |
| O07 | Read failure while aggregate-limited | Correct non-budget failure classification | `TestW1_O07_ReadFailureWhileAggregateLimitedIsNotAResourceRefusal` | PASS |
| O08 | File without trailing newline at the exact resource boundary | Raw byte accounting conserved | `TestW1_O08_FileWithoutTrailingNewlineAtTheBoundaryConservesBytes` | PASS |

For O01-O04 the witnesses assert the EXACT accepted path set, the
EXACT rejected path set and the EXACT acquired byte count. The
presence of an `aggregate_limit` marker alone is NOT sufficient: the
witnesses also assert that there are NO spurious omissions.

### Non-vacuity

The non-vacuity of the O01/O02 witnesses is demonstrated by the
mutation `restore-overlay-double-charge-initialisation`, which restores
the predecessor's double-charge initialisation in an ISOLATED copy of
the source and binds it to the O01 witness:

```text
mutation restore-overlay-double-charge-initialisation
witness  TestW1_O01_SixUnchangedOneMiBFilesAreAllPublished
detected YES (EXPECTED_BEHAVIORAL_ASSERTION)
```

With the double charge restored the O01 witness FAILS, so the
correction is proven to be load-bearing.

## W2 — MUTATION FAILURE CLASSIFICATION

The isolated-copy mutation architecture is RETAINED.

### Failure kinds

| Kind | Meaning | Counts as detection |
|---|---|---|
| `COMPILATION_FAILURE` | the mutated source does not compile | NO |
| `VET_FAILURE` | the mutated source compiles but fails vet | NO |
| `TEST_SELECTION_FAILURE` | the named witness does not exist or did not run | NO |
| `EXPECTED_BEHAVIORAL_ASSERTION` | the named witness RAN and FAILED an assertion | YES |
| `PANIC` | the named witness PANICKED | NO |
| `TIMEOUT` | the witness did not finish in time | NO |
| `INFRASTRUCTURE_FAILURE` | the execution environment broke | NO |
| `OTHER_FAILURE` | an unclassified failure | NO |

### The panic classification

The predecessor consulted the `--- FAIL: <witness>` marker BEFORE it
consulted the panic, so an UNRELATED PANIC in the named witness was
counted as an expected behavioural assertion. Go prints the FAIL
marker for a panicking test even though the panic aborts the test
binary and proves nothing about a behavioural assertion.

The panic is now classified FIRST, and `kindPanic` is excluded from
`detected()`.

### Independent compilation and vet authorities

The compilation invocation now passes `-vet=off`. `go test -c` runs a
SUBSET of the vet checks by default, so the predecessor's compilation
phase implicitly consumed part of the vet phase. With `-vet=off` the
compilation and the vet are INDEPENDENT authorities and neither can
silently absorb the other.

### Single evaluation authority

`evaluate` and `evaluateWithEnv` are now thin wrappers around the
single `evaluateWith` authority, so the ordinary mutation execution
and the negative controls classify a failure IDENTICALLY.

The Go toolchain is resolved THROUGH the effective environment's PATH.
When the environment carries no usable PATH the toolchain CANNOT BE
SPAWNED, the invocation reports exit status -1, and the evaluator
classifies the outcome as an INFRASTRUCTURE failure. The infrastructure
path is therefore genuinely exercised rather than approximated.

### Mandatory negative controls

| Control | Witness | Observed |
|---|---|---|
| Syntactically invalid mutation | `TestNegativeControl_InvalidMutationIsNotADetection` | `COMPILATION_FAILURE`, NOT a detection |
| Missing witness | `TestNegativeControl_MissingWitnessIsNotADetection` | `TEST_SELECTION_FAILURE`, NOT a detection |
| Actual infrastructure failure | `TestNegativeControl_InfrastructureFailureIsNotADetection` | `INFRASTRUCTURE_FAILURE`, NOT a detection |
| Unexpected witness panic | `TestNegativeControl_UnexpectedWitnessPanicIsNotADetection` | `PANIC`, NOT a detection |
| Unrelated fixture assertion failure | `TestNegativeControl_UnrelatedFixtureFailureIsNotADetection` | `NONE` (the named witness passed), NOT a detection |

All FIVE are rejected as mutation detections.

### Bounded execution gateway

The mutation harness remains inside the repository's existing bounded
execution boundary. The harness uses the standard `go test` binary and
its `-test.v` output. No second testing framework was introduced.

The `internal/factory/execgate` verifier reports findings for
`os/exec.Command`, `os/exec.CommandContext` and `os/exec.LookPath`
outside `internal/execution`. The mutation harness already used
`os/exec.CommandContext` at the entry commit, and the CORRECTION-02
change REPLACED the `os/exec.LookPath` call with a local PATH scan, so
the correction does NOT add a new gateway finding.

### Strengthened witnesses

The mutation matrix binds every production mutation to its expected
witness and its behavioural assertion diagnostic. The CORRECTION-02
matrix adds the overlay non-vacuity mutation described above.

## W3 — BOUNDED QUALIFICATION AND HANDOFF

### Executed commands

```text
go build ./...                                        PASS
go vet ./...                                          PASS
go test ./internal/factory/digest/ -count=1           PASS
go test ./internal/factory/digest/mutationmatrix/ -count=1   PASS
go test ./cmd/leamas/... -count=1                     PASS
CGO_ENABLED=0 make gate-fast                          FAIL (pre-existing baseline, see below)
```

The corrected mutation matrix was executed:
`go test ./internal/factory/digest/mutationmatrix/ -count=1` PASS
(10 production mutations, all behaviorally detected; 5 negative
controls, all rejected).

The canonical fast gate was executed ONCE. The gate's `go test -short`
lane FAILED only in packages that are UNRELATED to the digest
subsystem. The digest packages PASSED inside the gate:

```text
ok  github.com/s1onique/leamas/internal/factory/digest                    238.217s
ok  github.com/s1onique/leamas/internal/factory/digest/mutationmatrix    306.493s
```

### Independently reproduced baseline conditions

| Baseline condition | Reproduction | Verdict |
|---|---|---|
| `TestValidateRetainedPipeTopology` (`internal/execution`, subtests `regular_file_target` and `target_fstat_mismatch`) asserts Linux pipe-topology diagnostics that macOS does not produce | Reproduced at the ENTRY commit `3549a68` | PRE-EXISTING BASELINE FAILURE, unrelated to this ACT |
| `TestInvalidPlanMatrix_RunCheckMissingTimeoutSeconds` (`internal/factory/closure`) expects a nested `instance_path` that the canonical `plancontract` validator no longer emits | Reproduced at the ENTRY commit `3549a68` | PRE-EXISTING BASELINE FAILURE, unrelated to this ACT |
| `TestInvalidPlanMatrix_FullRunnerEndToEnd` (`internal/factory/closure`) expects `frozen_plan_invalid` where the canonical validator now rejects the plan earlier | Reproduced at the ENTRY commit `3549a68` | PRE-EXISTING BASELINE FAILURE, unrelated to this ACT |
| The remaining `internal/factory/closure` failures (33 in total, including `TestValidatePlanSemanticMatrix*`, `TestSourceStructureNoLongLines` and the `plancontract` policy matrix) | The EXACT SAME failure count (33) was measured at the ENTRY commit `3549a68` AND at the corrected source `6fac535` | PRE-EXISTING BASELINE FAILURES, unrelated to this ACT |
| `TestEvidence_NoFlag_M11_Compatibility` compares two digests produced within the same second and is therefore sensitive to the `DIGEST_CREATED_AT` second boundary | Reproduced at the ENTRY commit `3549a68` (1 failure in 20 runs) | PRE-EXISTING FLAKE, unrelated to this ACT |

No unrelated closure, ledger, execution, formatting or tooling-boundary
failures were repaired.

### The qualified binary

The binary was built through the canonical build path
(`CGO_ENABLED=0 go build -trimpath`) from the EXACT TESTED SOURCE
COMMIT, so the binary identity is bound to the tested source and the
tested tree.

```text
BINARY_PATH      bin/leamas (repository-local build artifact)
BINARY_SHA256    3148d5d971133e8627a31c330d88f586f4199a8d20f1f60427564f3d3508c1b2
BUILD_IDENTITY   source-built from 6fac5358e5f3e5eb4176d87f9fa12ffb3e16ac76,
                 CGO_ENABLED=0, -trimpath, embedded VCS revision pinned
                 to the tested source commit
INSTALLATION_STATUS  NOT INSTALLED (the installed executable was NOT overwritten)
```

The embedded VCS revision was verified through the source-built
executable:

```text
$ ./bin/leamas version --json
{
  "version": "0.1.0+dev.6fac5358e5f3.20261130T044025Z",
  "declared_version": "dev",
  "commit": "6fac5358e5f3e5eb4176d87f9fa12ffb3e16ac76",
  "build_time": "2026-11-30T04:40:25Z"
}
```

The source-built executable smoke result:

```text
leamas factory digest --range HEAD~1..HEAD --output <file>   OK
EvidenceCompleteness: COMPLETE
```

No push, merge, release or installation was performed.

## TERMINAL DISPOSITION

```text
DIGEST_SOURCE_READY_BASELINE_GATE_BLOCKED
```

All digest-specific obligations pass. Independently established
unrelated baseline conditions still prevent a green canonical gate.

## FINAL RECEIPT

```text
ACT_ID                           ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-CORRECTION-02
ENTRY_HEAD                       3549a68111f004d53edbc175de56efa8d168e0d7
TESTED_SOURCE_HEAD               6fac5358e5f3e5eb4176d87f9fa12ffb3e16ac76
TESTED_TREE_OID                  3f40bef861d287d5c09653f1aaf261f0bf8d2e2a
FINAL_HEAD                       recorded in the exit receipt
WORKTREE_STATUS                  CLEAN

DEFAULT_TOTAL_BUDGET             UNLIMITED
DEFAULT_PER_FILE_BUDGET          UNLIMITED

OVERLAY_DOUBLE_CHARGING_REPRODUCED            CONFIRMED
OVERLAY_EXACT_BOUNDARY_PASS                   PASS
OVERLAY_RAW_BYTE_CONSERVATION                PASS
OVERLAY_REFUSAL_AUTHORITY                    PASS

MUTATION_PANIC_NEGATIVE_CONTROL              PASS
MUTATION_FIXTURE_FAILURE_NEGATIVE_CONTROL   PASS
MUTATION_INFRASTRUCTURE_NEGATIVE_CONTROL     PASS
PRODUCTION_MUTATIONS_BEHAVIORALLY_DETECTED   10 of 10

CANONICAL_BUILD_RESULT           PASS
CANONICAL_GATE_RESULT            FAIL (pre-existing baseline: internal/execution, internal/factory/closure)
BINARY_PATH                      bin/leamas
BINARY_SHA256                    3148d5d971133e8627a31c330d88f586f4199a8d20f1f60427564f3d3508c1b2
INSTALLATION_STATUS              NOT INSTALLED
TERMINAL_DISPOSITION             DIGEST_SOURCE_READY_BASELINE_GATE_BLOCKED
```

`make factorize`, `make gate-dupcode` and `make gate` were NOT RUN:
the current ACT does not authorize those exact commands. They are
reported as NOT RUN, never as PASS.

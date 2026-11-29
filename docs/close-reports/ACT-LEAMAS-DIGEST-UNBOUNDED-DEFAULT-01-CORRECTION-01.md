# ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-CORRECTION-01

## ACT_ID

`ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-CORRECTION-01`

## ENTRY_HEAD

```text
8abb96fc55a20b8355db21717c4d8963eba27fa1
```

## ENTRY_TREE_OID

```text
8be57dd817460bb4ff008e71a0e089e87ea166e9
```

The commit OID and the tree OID are recorded SEPARATELY. The commit OID
is never labelled as the tree OID.

## ENTRY_BASELINE_REPRODUCTION

The following defects were reproduced against the EXACT entry commit
`8abb96fc55a20b8355db21717c4d8963eba27fa1`:

| # | Defect | Reproduction | Status |
|---|---|---|---|
| 1 | Ordinary build failure of the `mutationmatrix` package | `go build ./...` reports `internal/factory/digest/mutationmatrix/mutations.go:12:20: undefined: mutation` because the test-only `mutation` type lived in a NON-test file | CONFIRMED |
| 2 | Invalid Go syntax produced by the artifact-recognition mutation | The mutation replaced only the function HEADER of `isLeamasDigestArtifactContent`, leaving the original body dangling. The mutated source does not compile | CONFIRMED |
| 3 | False comparison-level COMPLETE claims when acquired evidence is not published | The dirty/staged renderer emitted `StagedEvidence: COMPLETE` from the ACQUISITION status BEFORE the admission decision, so an acquired-but-suppressed comparison was described as completely published | CONFIRMED |
| 4 | Missing unavailable-evidence ledger entry when comparison endpoints cannot be resolved | The range renderer's `!spec.HasComparison()` terminal branch called `renderRangeEndpointUnavailableDisposition` and `continue`ed WITHOUT `ledger.recordUnavailable(f.Path)` | CONFIRMED |
| 5 | Overlay resource-bound bypass caused by growth of an already admitted file | The overlay renderer read the whole file with an unbounded `io.ReadAll`, so a file that grew after the collector admitted it bypassed the per-file and aggregate resource boundaries | CONFIRMED |
| 6 | Classification/acquisition object substitution through repeated pathname resolution | `AcquireFileEvidenceWith` closed the classification descriptor and re-opened the PATHNAME (`ops.ReadAll(path)`) to acquire the content, so a path replacement between the two steps could publish a DIFFERENT object's bytes under the original classification | CONFIRMED |

### Reconciliation with the predecessor's recorded build

The predecessor recorded a successful build of the `mutationmatrix`
package. That record is NOT reproducible against the entry commit: the
package's `mutations.go` referenced a type declared only in
`mutation_matrix_test.go`, so the ordinary (non-test) build of the
package FAILED. The predecessor's successful build must therefore have
observed a different source state than the entry commit. This
discrepancy is recorded here and the entry state is the one reproduced.

## DEFAULT_TOTAL_BUDGET

UNLIMITED (`MaxTotalBytes: 0`, rendered as `MaxTotalBytes: UNLIMITED`).

## DEFAULT_PER_FILE_BUDGET

UNLIMITED (`MaxFileBytes: 0`, rendered as `MaxFileBytes: UNLIMITED`).

The unlimited-default digest architecture is PRESERVED:

- Unlimited aggregate publication by default.
- Unlimited per-file publication by default.
- Explicit optional finite budgets.
- Mandatory metadata conservation.
- Whole-file payload admission.
- Deterministic admission against remaining capacity.
- Historical comparison authority.
- Recursive artifact exclusion.
- Existing redaction policy.

## W1 — MUTATION INFRASTRUCTURE CORRECTNESS

`internal/factory/digest/mutationmatrix/mutations.go` was moved to
`mutations_test.go`. The `mutation` type now also lives in the test
build. The mutation infrastructure is therefore EXCLUSIVELY test-only
and is never part of the production surface.

```text
go build ./...                       PASS
go vet ./...                         PASS
go test ./internal/factory/digest/mutationmatrix/   PASS
```

The `disable-artifact-recognition` mutation was corrected. The
replacement is now SYNTACTICALLY VALID, COMPILABLE Go code that
disables the recognition without destroying the function structure:

```go
func isLeamasDigestArtifactContent(prefix string) bool {
	_ = prefix
	return false
}
```

## W2 — MUTATION DETECTION AUTHORITY

The predecessor harness interpreted an ARBITRARY subprocess failure as a
successful mutation detection. The harness was rebuilt.

### Failure kinds

The harness classifies every outcome explicitly:

| Kind | Meaning | Counts as detection |
|---|---|---|
| `COMPILATION_FAILURE` | the mutated source does not compile | NO |
| `VET_FAILURE` | the mutated source compiles but fails `go vet` | NO |
| `TEST_SELECTION_FAILURE` | the named witness does not exist or did not run | NO |
| `EXPECTED_BEHAVIORAL_ASSERTION` | the named witness RAN and FAILED | YES |
| `TIMEOUT` | the witness did not finish in time | NO |
| `INFRASTRUCTURE_FAILURE` | the execution environment broke | NO |
| `OTHER_FAILURE` | an unclassified failure | NO |

### Mechanism

- The package and its test binary are COMPILED (`go test -c`).
- The package is VETTED (`go vet`).
- The named witness is selected ANCHORED (`-test.run ^<witness>$`) and
  run from the compiled test binary.
- The failure MUST be bound to the NAMED witness: the output must
  contain `--- FAIL: <witness>`.
- The unmodified, mutated and restored states are evaluated against the
  SAME isolated source copy.
- The ORIGINAL source bytes are restored between the mutated and the
  restored state.
- The original, mutated and restored file hashes are RECORDED.
- The live worktree is NEVER modified.

Witness: `internal/factory/digest/mutationmatrix/mutation_matrix_test.go`
(`TestProductionMutationMatrix`).

### Negative controls

| Control | Witness | Observed |
|---|---|---|
| A syntactically invalid mutation | `TestNegativeControl_InvalidMutationIsNotADetection` | `COMPILATION_FAILURE`, NOT a detection |
| A mutation whose named witness does not exist | `TestNegativeControl_MissingWitnessIsNotADetection` | `TEST_SELECTION_FAILURE`, NOT a detection |
| An execution infrastructure failure | `TestNegativeControl_InfrastructureFailureIsNotADetection` | `INFRASTRUCTURE_FAILURE`, NOT a detection |

The mechanism stays inside the repository's existing bounded execution
boundary. No second testing framework was introduced: the harness uses
the standard `go test` binary and its `-test.v` output.

### Production mutation results

| Mutation | Witness | Detected |
|---|---|---|
| restore-finite-aggregate-default | `TestWitness_B01_AggregateExceeds256KiB_AllPatchesIncluded` | YES |
| restore-finite-per-file-default | `TestWitness_B03_SinglePatchExceeds64KiB_FullPatchIncluded` | YES |
| restore-implicit-line-truncation | `TestWitness_B06_LongPhysicalLine_Preserved` | YES |
| route-mandatory-metadata-through-payload-admission | `TestWitness_B16_ThousandsOfFiles_CompleteInventoryRetained` | YES |
| disable-artifact-recognition | `TestWitness_B18_GeneratedDigestLargerThan4MiB_BodyExcluded` | YES |
| ignore-explicit-finite-budget | `TestWitness_B07_Explicit256KiBAggregate_TruthfulSuppression` | YES |
| restore-erroneous-argument-cursor-advancement | `TestDigestCLICursor_SpaceSeparatedBudgetFlagsDoNotSkipArguments` | YES |
| treat-acquisition-failure-as-successful-evidence | `TestW2_UntrackedFileDisappearsBetweenEnumerationAndAcquisition` | YES |
| omit-per-file-rejection-from-summary | `TestW3_TwelveFilesRejectedByPerFileBudgetAreReported` | YES |

`PRODUCTION_MUTATIONS_TOTAL=9`, `PRODUCTION_MUTATIONS_VALID=9`,
`PRODUCTION_MUTATIONS_BEHAVIORALLY_DETECTED=9`.

## W3 — ACQUISITION VERSUS PUBLICATION AUTHORITY

Acquisition success and publication completeness are now SEPARATE
authorities.

The dirty/staged renderer takes the admission decision FIRST and then
publishes the per-comparison status:

| Comparison status | Meaning |
|---|---|
| `COMPLETE` | acquired AND published |
| `ACQUIRED_NOT_PUBLISHED` | acquired, but the payload was suppressed by an explicit budget |
| `UNAVAILABLE` | the comparison could not be acquired |
| `BINARY_IDENTIFIED` | the content is binary |

The file-level disposition remains the authority for the file as a
whole.

| Staged acquisition | Unstaged acquisition | Publication outcome |
|---|---|---|
| Success | Success | Both comparisons `COMPLETE`; the file is `COMPLETE` |
| Success | Failure | File `UNAVAILABLE`; the staged comparison is NOT claimed published |
| Failure | Success | File `UNAVAILABLE`; the unstaged comparison is NOT claimed published |
| Failure | Failure | File `UNAVAILABLE` |
| Success | Success + explicit budget rejection | Neither comparison is claimed published; the file is `INCOMPLETE` with the truthful `SuppressionReason` |

Witnesses:

- `TestW3_AcquiredButUnpublishedComparisonIsNotClaimedComplete`
- `TestW3_StagedAcquisitionFailureMakesTheFileUnavailable`
- `TestW3_UnstagedAcquisitionFailureMakesTheFileUnavailable`

The staged and unstaged acquisition faults are injected through a
PRODUCTION seam (`comparisonGitRunner`), so the witnesses exercise the
production acquisition path with deterministic faults rather than
permission bits.

## W4 — TERMINAL DISPOSITION CONSERVATION

Every terminal branch of the range, dirty and staged renderers now
records its disposition in the omission ledger. The
`!spec.HasComparison()` branch, which previously bypassed the ledger,
now records the unavailable disposition.

The ledger records the DISCOVERED identities as well as the terminal
dispositions, and the summary publishes the exact accounting:

```text
discovered_evidence_files=<N>
terminal_disposition_files=<N>
binary_accounting=SUBSET_OF_COMPLETE
```

The accounting relationship is EXACT:

```text
discovered == complete + aggregate + per_file + excluded + unavailable
```

The binary classification is ORTHOGONAL to completeness: a binary file
is published completely but carries no textual body. Its accounting is
therefore explicitly NON-ADDITIVE and is disclosed as
`binary_accounting=SUBSET_OF_COMPLETE`. The binary paths are a SUBSET
of the complete paths and are NOT counted again.

The invariants are enforced:

- A budget-rejected path is NEVER counted as complete.
- An unavailable path is NEVER counted as a budget rejection.
- An artifact exclusion is NEVER counted as unavailable.
- The binary classification is never double counted.

The existing omission fields keep their contractual meanings:
`omitted_files` and `total_budget_omitted_files` remain the TOTAL
budget-omission summary (aggregate + per-file),
`aggregate_omitted_files` remains the aggregate-only summary, and
`excluded_artifact_files`, `unavailable_evidence_files`,
`binary_evidence_files` and `complete_evidence_files` keep their
respective meanings. No contractual field was silently redefined; the
new accounting fields are ADDITIVE.

Witness: `TestW4_MixedOutcomeTerminalDispositionsAreConserved`. The
witness asserts the EXACT path sets and the EXACT counts for a
mixed-outcome fixture containing a complete file, a budget-rejected
file, an artifact exclusion, a binary file and an unavailable file.

## W5 — DESCRIPTOR-BOUND ACQUISITION

`AcquireFileEvidenceWith` now operates on the SAME opened filesystem
object for both the classification and the acquisition:

1. the path is stat'ed; a missing path or a directory is refused;
2. the path is opened ONCE — the descriptor is the acquisition
   authority — with NONBLOCKING semantics, so a FIFO cannot hang the
   acquisition;
3. the descriptor is stat'ed: an unsupported non-regular object is
   refused EXPLICITLY, and a descriptor that is no longer the object
   the path described is refused as a substitution (`os.SameFile`);
4. the content is read FROM THE DESCRIPTOR;
5. the SAME bytes decide the binary classification and are the
   published content.

The read seam was changed from `ReadAll(path string)` to
`ReadAll(f *os.File)`, so no implementation can silently re-open the
pathname. The existing symlink and repository-containment policy is
UNCHANGED, and filesystem access was not broadened.

The historical 16 KiB preview truncation is NOT restored under another
name, and no implicit ordinary-text publication limit was reintroduced.

Witnesses (`internal/factory/digest/evidence_correction01_acquisition_test.go`):

| Scenario | Witness |
|---|---|
| Successful empty file | `TestW5_DescriptorBoundAcquisitionWitnesses` |
| Ordinary text | `TestW5_DescriptorBoundAcquisitionWitnesses` |
| Binary content | `TestW5_DescriptorBoundAcquisitionWitnesses` |
| File disappearance | `TestW5_DisappearingFileIsUnavailable` |
| Descriptor read failure | `TestW5_DescriptorReadFailureIsReadFailed` |
| Path replacement between classification and acquisition | `TestW5_PathReplacementIsNotSilentlyAcquired` |
| Unsupported special-file object | `TestW5_DescriptorBoundAcquisitionWitnesses` |

The path-replacement witness establishes that the replacement object's
content is NOT silently acquired and published under the original
classification: the substitution is refused and the published content
never carries the replacement bytes.

## W6 — OVERLAY RESOURCE CONSERVATION

The disclosed overlay collector limits remain a SEPARATE
resource-protection boundary from the optional evidence-publication
budget. They are now enforced during the ACTUAL ACQUISITION as well as
during collection.

- The acquisition is BOUNDED and OVERFLOW-DETECTING: the read stops at
  `limit+1` bytes and an overflow produces an EXPLICIT resource-limit
  refusal. A truncated body is NEVER published.
- The aggregate acquisition allowance is conserved ACROSS the files
  actually acquired, not merely across the sizes observed at collect
  time.
- A file that GREW after the collector admitted it therefore CANNOT
  bypass the resource boundary merely because it retained the same
  inode.
- Descriptor-bound object identity, root containment, nonblocking
  special-file handling and the existing race protections are
  PRESERVED.
- A resource refusal is distinguishable from an optional
  evidence-publication budget rejection: the overlay refusals use the
  stable `file_too_large` / `aggregate_limit` reason codes, never the
  `PAYLOAD_BYTES_EXCEED_*` suppression reasons.

Witnesses (`internal/factory/digest/evidence_correction01_overlay_test.go`):

| Scenario | Witness |
|---|---|
| Actual file growth after collector admission and before rendering | `TestW6_OverlayGrowthAfterCollectionIsRefused` |
| Conservation of the aggregate acquisition allowance across multiple files | `TestW6_OverlayAggregateAllowanceIsConservedAcrossFiles` |
| Ordinary text is published completely (no restored preview truncation) | `TestW6_OverlayOrdinaryTextIsPublishedCompletely` |

## W7 — REMAINING MANDATORY WITNESS GAPS

The existing tests were STRENGTHENED; no overlapping duplicate suites
were introduced.

| Obligation | Detecting test | Result |
|---|---|---|
| B01: canonical Git bytes compared for EVERY eligible file; actual aggregate patch bytes measured | `TestW6_B01_StrengthenedAggregateExceeds256KiB` | PASS |
| B02: actual aggregate eligible patch bytes exceed 4 MiB; canonical bytes for EVERY file | `TestW6_B02_StrengthenedAggregateExceeds4MiB` | PASS |
| B10/B11: independent finite/unlimited budget combinations through production rendering | `TestWitness_B10_UnlimitedAggregateFinitePerFile_Independent`, `TestWitness_B11_FiniteAggregateUnlimitedPerFile_Independent` | PASS |
| B21: the specific unavailable-comparison outcome, not an arbitrary error | `TestW6_B21_StrengthenedUnavailableComparison` | PASS |
| B23: deterministic synthetic secret in a genuinely large non-source fixture; redaction proved; surrounding ordinary evidence preserved | `TestW6_B23_LargeFixturePreservesRedactionPolicy` | PASS |
| B24: the source-built executable's actual published evidence | `TestCLIEndToEnd_PublishedFileCarriesEvidence` | PASS |

The CLI end-to-end fixtures now contain REAL evidence in every case,
and each case asserts the ACTUAL evidence body and its disposition:

| Fixture | Real evidence asserted |
|---|---|
| Explicit range | `=== second.txt ===`, `second committed line`, `EvidenceCompleteness: COMPLETE` |
| Explicit staged mode with a staged modification | `=== staged.txt ===`, `staged evidence line`, `StagedEvidence: COMPLETE`, `EvidenceCompleteness: COMPLETE` |
| Dirty mode with tracked and untracked modifications | `=== untracked.txt ===`, `untracked evidence line`, `=== dirty.txt ===`, `dirty evidence line`, `EvidenceCompleteness: COMPLETE` |
| Automatic dirty mode | `=== untracked.txt ===`, `untracked evidence line`, `EvidenceCompleteness: COMPLETE` |
| Automatic clean/range mode | `=== second.txt ===`, `second committed line`, `EvidenceCompleteness: COMPLETE` (resolved through a closure manifest) |
| Explicit ignored-file overlay selection | `## EVIDENCE_OVERLAY`, `ignored-a/overlay.txt`, `ignored overlay evidence line` |

A heading, a filename, a file length or a policy label alone is NOT
sufficient for any assertion.

The predecessor regression witnesses were RETAINED and RERUN:
`TestW2_*`, `TestW3_*`, `TestW5_*`, `TestW6_*` and the `TestWitness_B*`
series.

## W8 — EXACT QUALIFICATION AND RECEIPT INTEGRITY

The commit OID and the tree OID are recorded separately, and the
tested source, the tested tree and the final qualified binary are bound
to ONE exact receipt.

```text
go build ./...                       PASS
go vet ./...                         PASS
go test -short ./internal/factory/digest/... ./cmd/leamas/...   PASS
go test ./internal/factory/digest/... -count=1                  PASS
go test ./cmd/leamas/... -count=1                              PASS
```

The corrected mutation matrix was executed:
`go test ./internal/factory/digest/mutationmatrix/ -count=1` PASS
(9 production mutations, all behaviorally detected; 3 negative
controls, all rejected).

The applicable canonical fast gate was executed:
`CGO_ENABLED=0 make gate-fast`. The gate's `go test -short` lane FAILED
on a package that is UNRELATED to the digest subsystem (see the
baseline table below).

### Independently reproduced baseline conditions

| Baseline condition | Reproduction | Verdict |
|---|---|---|
| `TestValidateRetainedPipeTopology` (`internal/execution`, subtests `regular_file_target` and `target_fstat_mismatch`) asserts Linux pipe-topology diagnostics that macOS does not produce | Reproduced at the ENTRY commit `8abb96f` (2 of 6 subtests FAIL) | PRE-EXISTING BASELINE FAILURE, unrelated to this ACT. It is the sole cause of the `make gate-fast` failure |
| `TestEvidence_NoFlag_M11_Compatibility` compares two digests produced within the same second and is therefore sensitive to the `DIGEST_CREATED_AT` second boundary | Reproduced at the ENTRY commit `8abb96f` (1 failure in 8 runs) | PRE-EXISTING FLAKE, unrelated to this ACT |
| `TestRangeScope_FixtureD_ExtremeFileSurface` builds a 1001-file commit and is sensitive to resource contention when the digest and mutation-matrix packages run concurrently | Passes in isolation at the entry commit and on the corrected tree | PRE-EXISTING FLAKE, unrelated to this ACT |

The entry-commit baseline gate result was REPRODUCED: the same
`internal/execution` failure blocks the fast lane at the entry commit
too. No unrelated closure, ledger, execution, formatting or
tooling-boundary failures were repaired.

### Mandatory obligation accounting

| Identifier | Detecting test | Observed result |
|---|---|---|
| W1 | `go build ./...`, `go vet ./...`, `go test ./internal/factory/digest/mutationmatrix/` | PASS |
| W2 | `TestProductionMutationMatrix`, `TestNegativeControl_InvalidMutationIsNotADetection`, `TestNegativeControl_MissingWitnessIsNotADetection`, `TestNegativeControl_InfrastructureFailureIsNotADetection` | PASS |
| W3 | `TestW3_AcquiredButUnpublishedComparisonIsNotClaimedComplete`, `TestW3_StagedAcquisitionFailureMakesTheFileUnavailable`, `TestW3_UnstagedAcquisitionFailureMakesTheFileUnavailable` | PASS |
| W4 | `TestW4_MixedOutcomeTerminalDispositionsAreConserved` | PASS |
| W5 | `TestW5_DescriptorBoundAcquisitionWitnesses`, `TestW5_DisappearingFileIsUnavailable`, `TestW5_DescriptorReadFailureIsReadFailed`, `TestW5_PathReplacementIsNotSilentlyAcquired` | PASS |
| W6 | `TestW6_OverlayGrowthAfterCollectionIsRefused`, `TestW6_OverlayAggregateAllowanceIsConservedAcrossFiles`, `TestW6_OverlayOrdinaryTextIsPublishedCompletely` | PASS |
| W7 | `TestW6_B01_StrengthenedAggregateExceeds256KiB`, `TestW6_B02_StrengthenedAggregateExceeds4MiB`, `TestWitness_B10_UnlimitedAggregateFinitePerFile_Independent`, `TestWitness_B11_FiniteAggregateUnlimitedPerFile_Independent`, `TestW6_B21_StrengthenedUnavailableComparison`, `TestW6_B23_LargeFixturePreservesRedactionPolicy`, `TestCLIEndToEnd_PublishedFileCarriesEvidence` | PASS |

`MANDATORY_OBLIGATIONS_TOTAL=7`, `MANDATORY_OBLIGATIONS_PASS=7`,
`MANDATORY_OBLIGATIONS_FAIL=0`, `MANDATORY_OBLIGATIONS_NOT_RUN=0`.

The seven declared obligations are covered by the following executed
test functions and their subtests: 9 production mutations plus 3
negative controls (W1/W2), 3 acquisition-versus-publication witnesses
(W3), 1 mixed-outcome conservation witness (W4), 4 descriptor-bound
acquisition witnesses (W5), 3 overlay resource witnesses (W6), and 7
strengthened mandatory witnesses (W7). No declared obligation lacks a
detecting test.

### Measured bytes

The measured bytes are recorded SEPARATELY:

| Quantity | Value |
|---|---|
| Canonical eligible patch bytes (deterministic repository, `HEAD~1..HEAD`, 10 files) | 4321260 |
| Published patch bytes (unlimited default) | 4321260 |
| Framing overhead (unlimited default) | 8541 |
| Published digest bytes (unlimited default) | 4329801 |

The framing overhead is the difference between the published digest
bytes and the published patch bytes: it is the mandatory metadata and
the section framing. The measurements were taken with the binary built
from the TESTED SOURCE commit, so the receipt binds the tested source,
the tested tree and the qualified binary to one exact identity.

## W9 — OPERATIONAL HANDOFF

The final source binary was built through the canonical build path
(`CGO_ENABLED=0 go build -trimpath`), from a DETACHED WORKTREE at the
exact TESTED SOURCE commit, so the binary identity is bound to the
tested source and the tested tree.

```text
BINARY_PATH      bin/leamas (repository-local build artifact)
BINARY_SHA256    95e369b21c3406bbf51fe691a08c1387dec9eca77bf4815d8c16c3ff717f8791
BUILD_IDENTITY   source-built from 243b0ffcf108626f04ad7a619749d914c3d0f695,
                 CGO_ENABLED=0, -trimpath, embedded VCS revision pinned
                 to the tested source commit
INSTALLATION_STATUS  NOT INSTALLED (the installed executable was NOT overwritten)
```

The binary remains available at the repository-local build path for
separately authorized installation.

The source-built executable smoke results:

```text
leamas factory digest --range HEAD~1..HEAD --output <file>   OK
```

### Unlimited-default digest

A deterministic repository containing 4321260 bytes of ordinary eligible
patch evidence (10 files) was digested with the qualified binary:

```text
EvidenceCompleteness: COMPLETE      10
EvidenceCompleteness: INCOMPLETE     0
EvidenceCompleteness: UNAVAILABLE    0
```

Every eligible patch was published in full.

### Explicit finite budget

The same repository was digested with `--max-total-bytes 1048576`:

```text
discovered_evidence_files=10
terminal_disposition_files=10
complete_evidence_files=2
aggregate_omitted_files=8
per_file_omitted_files=0
omitted_files=8
reason=TOTAL_RENDER_BUDGET
excluded_artifact_files=0
unavailable_evidence_files=0
binary_evidence_files=0
```

The payload and omission conservation is EXACT: 10 discovered == 2
complete + 8 aggregate rejections, and no rejected path was counted as
complete.

## TERMINAL DISPOSITION

```text
DIGEST_SOURCE_READY_BASELINE_GATE_BLOCKED
```

All digest-specific behavioural, build, integration and genuine
mutation witnesses pass. The independently reproduced unrelated baseline
conditions above prevent a green canonical gate.

## FINAL RECEIPT

```text
ACT_ID                           ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-CORRECTION-01
ENTRY_HEAD                       8abb96fc55a20b8355db21717c4d8963eba27fa1
ENTRY_TREE_OID                   8be57dd817460bb4ff008e71a0e089e87ea166e9
TESTED_SOURCE_HEAD               243b0ffcf108626f04ad7a619749d914c3d0f695
TESTED_TREE_OID                  7c604a885462ee7f54806ab036e863d3d33f3135
FINAL_HEAD                       recorded in the exit receipt
WORKTREE_STATUS                  CLEAN

DEFAULT_TOTAL_BUDGET             UNLIMITED
DEFAULT_PER_FILE_BUDGET          UNLIMITED

PRODUCTION_BUILD_RESULT          PASS
MUTATION_HARNESS_AUTHORITY       PASS
INVALID_MUTATION_NEGATIVE_CONTROL          PASS
MISSING_WITNESS_NEGATIVE_CONTROL           PASS
INFRASTRUCTURE_FAILURE_NEGATIVE_CONTROL    PASS

COMPARISON_PUBLICATION_AUTHORITY PASS
TERMINAL_DISPOSITION_CONSERVATION PASS
DESCRIPTOR_BOUND_ACQUISITION     PASS
OVERLAY_RESOURCE_CONSERVATION    PASS

MANDATORY_OBLIGATIONS_TOTAL       7
MANDATORY_OBLIGATIONS_PASS        7
MANDATORY_OBLIGATIONS_FAIL        0
MANDATORY_OBLIGATIONS_NOT_RUN     0

PRODUCTION_MUTATIONS_TOTAL        9
PRODUCTION_MUTATIONS_VALID        9
PRODUCTION_MUTATIONS_BEHAVIORALLY_DETECTED  9

CANONICAL_BUILD_RESULT           PASS
CANONICAL_GATE_RESULT            FAIL (pre-existing baseline: internal/execution)
ENTRY_BASELINE_GATE_RESULT       FAIL (same pre-existing baseline)

BINARY_PATH                      bin/leamas
BINARY_SHA256                    95e369b21c3406bbf51fe691a08c1387dec9eca77bf4815d8c16c3ff717f8791
INSTALLATION_STATUS              NOT INSTALLED
TERMINAL_DISPOSITION             DIGEST_SOURCE_READY_BASELINE_GATE_BLOCKED
```

`make factorize`, `make gate-dupcode` and `make gate` were NOT RUN:
the current ACT does not authorize those exact commands. They are
reported as NOT RUN, never as PASS.


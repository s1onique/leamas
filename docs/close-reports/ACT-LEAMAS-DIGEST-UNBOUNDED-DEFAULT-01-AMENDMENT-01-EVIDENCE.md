# ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-AMENDMENT-01 — Qualification evidence

This appendix holds the detailed qualification evidence of
`ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-AMENDMENT-01`. The close report is
`docs/close-reports/ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-AMENDMENT-01.md`.

## PRODUCTION_MUTATIONS_TOTAL

9

## PRODUCTION_MUTATIONS_DETECTED

9

| mutation_id | production_file | witness_id |
|---|---|---|
| restore-finite-aggregate-default | `internal/factory/digest/evidence_budget_policy.go` | `TestWitness_B01_AggregateExceeds256KiB_AllPatchesIncluded` |
| restore-finite-per-file-default | `internal/factory/digest/evidence_budget_policy.go` | `TestWitness_B03_SinglePatchExceeds64KiB_FullPatchIncluded` |
| restore-implicit-line-truncation | `internal/factory/digest/evidence_budget_render.go` | `TestWitness_B06_LongPhysicalLine_Preserved` |
| route-mandatory-metadata-through-payload-admission | `internal/factory/digest/evidence_budget_render.go` | `TestWitness_B16_ThousandsOfFiles_CompleteInventoryRetained` |
| disable-artifact-recognition | `internal/factory/digest/evidence_budget.go` | `TestWitness_B18_GeneratedDigestLargerThan4MiB_BodyExcluded` |
| ignore-explicit-finite-budget | `internal/factory/digest/evidence_budget_render.go` | `TestWitness_B07_Explicit256KiBAggregate_TruthfulSuppression` |
| restore-erroneous-argument-cursor-advancement | `cmd/leamas/factory_digest.go` | `TestDigestCLICursor_SpaceSeparatedBudgetFlagsDoNotSkipArguments` |
| treat-acquisition-failure-as-successful-evidence | `internal/factory/digest/evidence_acquisition.go` | `TestW2_UntrackedFileDisappearsBetweenEnumerationAndAcquisition` |
| omit-per-file-rejection-from-summary | `internal/factory/digest/evidence_omission.go` | `TestW3_TwelveFilesRejectedByPerFileBudgetAreReported` |

The mutation descriptions are:

* `restore-finite-aggregate-default`: the aggregate limit falls back to the
  historical 256 KiB ceiling;
* `restore-finite-per-file-default`: the per-file limit falls back to the
  historical 64 KiB ceiling;
* `restore-implicit-line-truncation`: every payload line longer than 4 KiB is
  truncated again;
* `route-mandatory-metadata-through-payload-admission`: the metadata channel
  is written through the payload admission;
* `disable-artifact-recognition`: the digest-artifact signature is no longer
  recognised;
* `ignore-explicit-finite-budget`: the aggregate budget is never enforced;
* `restore-erroneous-argument-cursor-advancement`: the separated budget flag
  advances the cursor by two slots again;
* `treat-acquisition-failure-as-successful-evidence`: a failed acquisition is
  reported as acquired text;
* `omit-per-file-rejection-from-summary`: the per-file rejection is not
  recorded in the ledger.

Every row records `UNMODIFIED = PASS`, `MUTATED = FAIL` and
`RESTORED = PASS`.

The matrix is executed by
`internal/factory/digest/mutationmatrix/mutation_matrix_test.go`. Each
mutation is a textual edit of a REAL production file. The mutation is applied
inside an ISOLATED COPY of the repository, so the live tree is never mutated
and a parallel `go test ./...` run can never observe a mutated file; the
copy is discarded afterwards. No mutated production code is retained. The
expected failure is therefore established against the PRODUCTION PATH, not
against an already generated output string.

## MEASURED PAYLOAD BYTES

Measured on the qualification fixture (12 ordinary source files of 1 200
lines each, real Git repository, source-built binary `bin/leamas`):

| Metric | default (UNLIMITED) | `--max-total-bytes 262144` |
|---|---|---|
| eligible_file_count | 12 | 12 |
| complete_evidence_count | 12 | 4 |
| incomplete_evidence_count | 0 | 8 |
| unavailable_evidence_count | 0 | 0 |
| excluded_artifact_count | 0 | 0 |
| canonical eligible patch bytes | 707 136 | 707 136 |
| published payload bytes | 708 768 | 236 256 |
| serialized digest bytes | 716 465 | 246 264 |
| omitted_files | none | 8 |
| reason | n/a | `TOTAL_RENDER_BUDGET` |
| aggregate_omitted_files | 0 | 8 |
| remaining aggregate capacity | UNLIMITED | 25 888 |

The published payload bytes exceed the canonical eligible patch bytes by the
1 632 bytes of the per-file `--- staged diff ---`-style markers the range
renderer adds; the canonical patch bytes themselves are byte-identical to the
`git diff --unified=3` output (asserted by the strengthened witnesses).

With the EXPLICIT aggregate budget the payloads that fit are published and
EVERY rejected path is named in the omission summary.


## Files changed

Production:

```text
cmd/leamas/factory_digest.go                              (argument cursor)
internal/factory/digest/evidence_acquisition.go           (new: acquisition authority)
internal/factory/digest/evidence_omission.go              (new: omission ledger and summary)
internal/factory/digest/evidence_budget_render.go         (admission authority, exhaustion)
internal/factory/digest/evidence_budget_render_render.go  (dirty/staged acquisition, omissions)
internal/factory/digest/evidence_budget_render_range.go   (range ledger, one admission authority)
internal/factory/digest/evidence_overlay_render.go        (undisclosed preview truncation removed)
```

Tests:

```text
cmd/leamas/factory_digest_cli_cursor_test.go
cmd/leamas/factory_digest_cli_e2e_test.go
internal/factory/digest/evidence_acquisition_amendment_test.go
internal/factory/digest/evidence_aggregate_admission_amendment_test.go
internal/factory/digest/evidence_budget_strengthened_amendment_test.go
internal/factory/digest/evidence_capture_bound_amendment_test.go
internal/factory/digest/evidence_mutation_helper_test.go
internal/factory/digest/evidence_omission_amendment_test.go
internal/factory/digest/mutationmatrix/mutation_matrix_test.go
internal/factory/digest/mutationmatrix/mutations.go
internal/factory/digest/evidence_budget_c2_test.go          (exhaustion semantics corrected)
```

Documentation:

```text
docs/acts/ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-AMENDMENT-01.md
docs/close-reports/ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-AMENDMENT-01.md
```

The predecessor's close report for
`ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01` claimed that the historical
line-length and blob-size gates are reproducible through the new OPTIONAL
flags. They are NOT: those gates were REMOVED, and no flag restores them.
This report therefore does not repeat that claim.


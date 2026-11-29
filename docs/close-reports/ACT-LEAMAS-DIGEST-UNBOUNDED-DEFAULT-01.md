# ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01

## ACT_ID

ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01

## ENTRY_HEAD

`6af59a597d35a8142103fd4d7da6542c7e8e2875`
(`fix(ledger): enforce operational safety and obligation conservation`)

## FINAL_HEAD

`9a8e594b1b78b5d8c12fb46db8d388af046b8277`
(`fix(digest): route CLI budget witnesses through the bounded execution gateway`)

(The report commits advance HEAD, so an embedded head value would be
stale by construction. The head above is the head of the IMPLEMENTATION
under report; the close-report commits follow it.)


## WORKTREE_STATUS

CLEAN (`git status --short` reports no entries at the qualification head).

## DEFAULT_TOTAL_BUDGET

UNLIMITED

## DEFAULT_PER_FILE_BUDGET

UNLIMITED

## DEFAULT_TEXT_TRUNCATION

DISABLED

## HISTORICAL_CAP_REPRODUCED

YES.

The predecessor ceilings were reproduced against real Git repositories
before the correction:

| Historical cap | Reproduction | Observed effect |
|---|---|---|
| 256 KiB aggregate | 12 ordinary files, ~480 KiB of eligible patches | only the first patches were published; the rest were omitted |
| 64 KiB per-file | one ordinary patch of ~120 KiB | the patch was replaced by an identity-only disposition |
| 4 KiB per-line | one physical line of 8 KiB | the line was truncated and tagged `[truncated: line=...]` |
| 1 MiB blob-size gate | one ordinary text file of 1.2 MiB | the file was classified `BOUNDED_BODY` and its body was dropped |

After the correction all four reproductions are gone under the DEFAULT
policy, and all four are reproducible again under an EXPLICIT finite
budget.

## FOUR_MIB_DEFAULT_WITNESS

PASS.

The default policy publishes evidence beyond BOTH historical ceilings and
beyond the proposed 4 MiB optional ceiling. The qualification fixture
(12 ordinary source files, ~7 MiB of eligible patches, real Git
repository, source-built binary) produced a serialized digest of
**8 373 749 bytes**, i.e. 7.99 MiB, with 12 of 12 files complete and 12
of 12 patches published.

## INVENTORY_CONSERVATION

PASS.

The renderer separates MANDATORY METADATA from evidence PAYLOAD. The
changed-file inventory, the per-file identity blocks, the completeness
dispositions and the omission record are metadata: they are never counted
against the payload budget and never suppressed by it. The fixed 8 KiB
omission-tail reservation is gone; the omission record names every
omitted file. Witnesses B16 (1 500 files under an 8 KiB budget) and B17
(long and Unicode paths under exhaustion) pass, and the predecessor T10
witness asserts the identity of every one of 60 changed files under an
explicit exhausted budget.

## EXPLICIT_BUDGET_QUALIFICATION

PASS.

The effective policy is published in every digest and enforced:

```text
EvidenceBudgetPolicy:
  MaxTotalBytes: <n|UNLIMITED>
  MaxFileBytes: <n|UNLIMITED>
```

Qualification fixture (same repository, same source-built binary):

| Metric | default | `--max-total-bytes=4194304` | `--max-total-bytes=262144 --max-file-bytes=65536` |
|---|---|---|---|
| changed_file_count | 12 | 12 | 12 |
| eligible_file_count | 12 | 12 | 12 |
| complete_evidence_count | 12 | 6 | 0 |
| incomplete_evidence_count | 0 | 6 | 12 |
| unavailable_evidence_count | 0 | 0 | 0 |
| excluded_artifact_count | 0 | 0 | 0 |
| published_patch_count | 12 | 6 | 0 |
| serialized_digest_bytes | 8 373 749 | 4 192 056 | 11 326 |
| effective_total_budget | UNLIMITED | 4194304 | 262144 |
| effective_per_file_budget | UNLIMITED | UNLIMITED | 65536 |
| evidence_truncated | 0 | 1 | 0 |
| omitted_files | none | 6 | none |

## RECURSION_GUARD_CONSERVATION

PASS.

The artifact-exclusion policy is content-aware and independent of the
budget: `BOUNDED_SELF_OUTPUT`, `BOUNDED_DERIVED_DIGEST` and
`BOUNDED_RECURSIVE` remain in force regardless of the effective budget.
Witnesses B18 (a generated digest larger than 4 MiB is excluded), B19
(repeated regeneration does not amplify) and B20 (a historical artifact
replaced by ordinary text keeps the exclusion) pass. The classifier's
bounded inspection allocation (`classifierScanCap`) is retained; it is an
inspection bound, not a publication budget.

## HISTORICAL_AUTHORITY_CONSERVATION

PASS.

The Git comparison authority is unchanged: the canonical `PatchSpec`,
the immutable comparison endpoints, the canonical retrieval path, the
base/head blob identities and the batch object framing are conserved.
The historical endpoint identities are now published for EVERY range
file as mandatory metadata, so they survive any budget policy. The
predecessor witnesses for historical classification conservation, batch
framing, immutable endpoints, canonical retrieval and completeness
disposition all pass (they now request the historical finite budget
explicitly).

## SECRET_REDACTION_CONSERVATION

PASS.

The redaction policy is untouched: source files are preserved with
warnings, non-source files are redacted. Witness B23 proves that a secret
in large evidence is not published verbatim, and the redaction-policy
metadata is present in the digest.

## HIDDEN_CAP_AUDIT

PASS.

| Layer | Result |
|---|---|
| CLI option parsing | no implicit default; both flags default to `0` (unlimited) |
| Git enumeration | unchanged; no size filter |
| Git subprocess capture | bounded by `MaxGitCaptureBytes` (16 MiB); an overflow is reported as an explicit error, never as a truncated success |
| historical classification | bounded by `classifierScanCap` (inspection only) |
| patch generation | no size gate; the patch bytes are the budgeted unit |
| evidence rendering | payload budgeted, metadata never suppressed |
| secret redaction | unchanged |
| serialization | plain concatenation; no truncation |
| output publication | plain file write; no truncation |

The only remaining finite limits are the Git capture bound and the
classifier inspection bound. Both are documented, and neither suppresses
ordinary text silently: a capture overflow surfaces as an explicit
`UNAVAILABLE` disposition.

## MANDATORY_WITNESSES_TOTAL

37

| Group | Count | Location |
|---|---|---|
| B01-B25 (production-path witnesses) | 25 | `internal/factory/digest/evidence_budget_unbounded{,_b,_c}_test.go` |
| CLI witnesses | 6 | `cmd/leamas/factory_digest_budget_test.go` |
| non-vacuity witnesses | 6 | `internal/factory/digest/evidence_budget_nonvacuity_test.go` |

## MANDATORY_WITNESSES_PASS

37

## MANDATORY_WITNESSES_FAIL

0

## MANDATORY_WITNESSES_NOT_RUN

0

## CANONICAL_BUILD_RESULT

PASS.

```text
CGO_ENABLED=0 go build -trimpath -o bin/leamas ./cmd/leamas
```

## CANONICAL_GATE_RESULT

FAIL (PRE-EXISTING BASELINE — NOT ATTRIBUTABLE TO THIS ACT).

`CGO_ENABLED=0 make gate-fast` was run on the CLEAN qualification tree
(the qualification head, the tree clean) and FAILED. The failing lanes are
the same lanes that fail at the ENTRY HEAD, which was verified by running
the identical gate in a detached worktree at `6af59a5`
(`ENTRY_GATE_EXIT=2`, `*** GATE FAILED ***`).

| Failing lane | Pre-existing at entry HEAD | Relation to this ACT |
|---|---|---|
| `gofmt` | YES: 14 files outside this ACT's scope are not gofmt-clean (`cmd/leamas/factory_close_execute.go`, 8 files under `internal/factory/closure/`, `internal/factory/execgate/verifier.go`, 3 files under `internal/gatesummary/`); verified with `git show 6af59a5:<file> | gofmt -l` | none of these files is touched by this ACT; every file this ACT touches IS gofmt-clean (0 findings) |
| `go test -short` (`internal/factory/closure`) | YES: the closure plan-contract semantics witnesses fail (`TestInvalidPlanMatrix_*`, `TestValidatePlanReportsMissingExecutionModeDistinctly`, `TestEnvironmentSemanticDeterminism`, `TestDifferentialWorkingDirectoryMatrix`, `TestContractAllMissingPolicyFieldsNamed`, `TestSourceStructureNoLongLines`, ...) | unrelated to the digest; reproduced at the entry HEAD with this ACT's changes stashed |
| `go test -short` (`internal/execution`) | YES: `TestAdversarialCallerCancellation`, `TestValidateRetainedPipeTopology` | macOS-specific; reproduced at the entry HEAD with this ACT's changes stashed |
| `go test -short` (`cmd/leamas`) | YES: `TestBoundedSubprocessV2_TimeoutWithPartialBoundedOutput` and the four `TestClosureCLIV2*` binary-identity tests (`read binary identity: exit status 1`; the sandbox denies the module-cache stat write) | also fail at the entry HEAD; `go test ./cmd/leamas/...` PASSES in isolation on this tree |
| `go test -short` (`internal/factory/closure/evidence`) | load-related flake under the fully parallel gate (`TestGateCollectorRealTimeoutReachesClassifier`) | passes in isolation: `go test ./internal/factory/closure/evidence/ -count=1` -> ok (5.209s) |
| `language`, `tooling-boundaries` verifiers | YES: the local `.factory/modcache` module cache contains a shell script from a downloaded module, which the verifiers reject | environment artifact, not a tracked file |

ACT-SCOPED verification, all PASS on the clean qualification tree:

```text
go build ./...                                                    OK
go vet ./...                                                      OK
go test ./internal/factory/digest/... -count=1                   ok (99.159s)
go test ./cmd/leamas/... -count=1                                 ok (54.787s)
go test ./internal/factory/closure/evidence/ -count=1             ok (5.209s)
leamas factory verify forbidden-patterns                         PASSED
leamas factory verify long-test-policy                           PASSED
leamas factory verify static-binary                              PASSED
leamas factory verify domain-boundaries                           PASSED
leamas factory verify llm-friendly                               0 findings in the files of this ACT
                                                             (109 pre-existing findings elsewhere)
```

`make factorize`, `make gate-dupcode` and `make gate` were **NOT RUN**:
they are the expensive canonical lanes and this ACT does not authorize
them. They are reported as NOT RUN, never as PASS.

## BINARY_SHA256

```text
098f55ad82d20b1ced8521d7184f27e4abae92b05adad95bd12d793f6c49e193  bin/leamas
```

## INSTALLATION_STATUS

NOT INSTALLED.

The installed executable was NOT overwritten: this ACT carries no
installation authority, and installation is an explicit non-goal. The
qualification used the SOURCE-BUILT binary at `bin/leamas`, not an
unidentified previously installed executable.

## TERMINAL_DISPOSITION

PARTIAL_DIGEST_UNBOUNDED_QUALIFICATION

### Reason

Every mandatory source, CLI and evidence-conservation witness passes
(37 of 37, 0 failures, 0 not run), and every behavioural invariant of
this ACT holds. The implementation and the qualification evidence are
complete.

The mandatory QUALIFICATION is nevertheless incomplete, because the
canonical fast gate `make gate-fast` is RED. The redness is a
PRE-EXISTING BASELINE condition: the same lanes fail at the entry HEAD
`6af59a5` in a detached worktree. The ACT therefore does not claim a
green canonical gate.

### Exact missing obligations

1. `gofmt` lane: 14 files outside this ACT's scope are not gofmt-clean
   at the entry HEAD. They must be reformatted by the owning ACT (this
   ACT does not touch them; touching them would be an out-of-scope
   change that cannot make the gate green anyway, because the
   `internal/factory/closure` failures below are behavioural).
2. `internal/factory/closure` lane: the closure plan-contract semantic
   witnesses fail at the entry HEAD (execution-mode enum closure,
   environment-key validation messages, RFC 6901 instance paths, semantic
   taxonomy messages, the long-line source-structure witness). This is a
   separate behavioural area with its own ACT.
3. `internal/execution` lane: `TestAdversarialCallerCancellation` and
   `TestValidateRetainedPipeTopology` fail at the entry HEAD on this
   macOS host (process-tree cleanup, Linux-pipe topology assertions).
4. `language` and `tooling-boundaries` verifiers: the local
   `.factory/modcache` module cache contains a shell script from a
   downloaded module. The cache is an environment artifact; the
   verifiers must either ignore the cache directory or the cache must be
   removed from the verification tree.

None of these four items is caused by, or fixable within, this ACT.

## Behaviour changed

| Before | After |
|---|---|
| Aggregate evidence silently stopped at 256 KiB | unlimited by default; a finite aggregate budget is opt-in (`--max-total-bytes`) |
| A patch larger than 64 KiB was replaced by an identity stub | unlimited by default; a finite per-file budget is opt-in (`--max-file-bytes`) |
| A physical line longer than 4 KiB was truncated | never truncated; a line is never mangled |
| An ordinary file larger than 1 MiB became a `BOUNDED_BODY` stub | ordinary text is never suppressed by its size |
| The changed-file inventory could be truncated by the payload budget | the inventory is mandatory metadata and is never suppressed |
| The effective budget was not published | the effective budget is published in every digest |
| The fixed 8 KiB omission tail could lose file identities | every omitted file is named |

## Files changed

Production:

```text
cmd/leamas/factory_digest.go                                  (new flags, help, validation)
internal/factory/digest/evidence_budget_policy.go             (new: the EvidenceBudget authority)
internal/factory/digest/evidence_budget_options.go            (new: budget-aware render entry points)
internal/factory/digest/evidence_budget_render.go             (metadata/payload writer)
internal/factory/digest/evidence_budget_render_render.go      (dirty/staged renderer)
internal/factory/digest/evidence_budget_render_range.go       (range renderer)
internal/factory/digest/evidence_budget_render_range_disposition.go
internal/factory/digest/evidence_budget_render_helpers.go     (per-line truncation removed)
internal/factory/digest/evidence_budget.go                    (identity policy only)
internal/factory/digest/evidence_budget_render_completeness.go (deleted: superseded by the metadata channel)
internal/factory/digest/digest.go, range.go, file_evidence.go (budget threading)
```

Tests:

```text
internal/factory/digest/evidence_budget_unbounded_test.go      (new: B01-B09 + fixtures)
internal/factory/digest/evidence_budget_unbounded_b_test.go    (new: B10-B17)
internal/factory/digest/evidence_budget_unbounded_c_test.go    (new: B18-B25)
internal/factory/digest/evidence_budget_nonvacuity_test.go     (new: non-vacuity witnesses)
cmd/leamas/factory_digest_budget_test.go                       (new: CLI witnesses)
```

Migrated predecessor tests (behaviour preserved, trigger made explicit):
`evidence_budget_c2_test.go`, `evidence_budget_corpus_test.go`,
`evidence_budget_matrix_test.go`, `evidence_budget_pathology_test.go`,
`evidence_budget_patch_authority_*_test.go`, `full_content_test.go`.

Documentation:

```text
docs/acts/ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01.md           (new: the ACT)
docs/factory/digest.md                                         (CLI + budget policy)
docs/factory/digest-contract.md                                (budget contract)
docs/factory/digest-contract-examples.md                       (published policy block)
docs/factory/tooling-boundaries.md                             (workflow usage)
```

## Exact commands run

```text
go build ./...
go vet ./...
gofmt -l cmd internal pkg            (the files of this ACT are absent from the list)
go test ./internal/factory/digest/... -count=1                PASS
go test ./cmd/leamas/... -count=1                              PASS
go test ./... -count=1                                         see CANONICAL_GATE_RESULT
CGO_ENABLED=0 make gate-fast                                   FAIL (pre-existing baseline; see above)
CGO_ENABLED=0 go build -trimpath -o bin/leamas ./cmd/leamas   PASS
go run ./cmd/leamas factory verify forbidden-patterns          PASSED
go run ./cmd/leamas factory verify long-test-policy            PASSED
go run ./cmd/leamas factory verify static-binary               PASSED
go run ./cmd/leamas factory verify domain-boundaries            PASSED
go run ./cmd/leamas factory verify llm-friendly                0 findings in the files of this ACT
```

## Skipped or deferred checks

```text
make factorize    NOT RUN (expensive canonical lane; not authorized by this ACT)
make gate-dupcode NOT RUN (expensive canonical lane; not authorized by this ACT)
make gate         NOT RUN (expensive canonical lane; not authorized by this ACT)
```

A refusal or an absence of authorization is NOT RUN, never PASS.

## Follow-up ACTs

1. A cleanup ACT for the 14 pre-existing gofmt violations outside this
   ACT's scope.
2. A closure plan-contract ACT for the pre-existing
   `internal/factory/closure` semantic-witness failures.
3. A platform ACT for the macOS-specific `internal/execution` failures
   (`TestAdversarialCallerCancellation`, `TestValidateRetainedPipeTopology`).
4. A tooling ACT to make the `language` and `tooling-boundaries`
   verifiers ignore the local `.factory/modcache` directory.

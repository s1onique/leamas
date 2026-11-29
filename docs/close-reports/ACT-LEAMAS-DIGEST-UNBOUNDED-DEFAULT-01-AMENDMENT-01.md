# ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-AMENDMENT-01

## ACT_ID

`ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-AMENDMENT-01`

## ENTRY_HEAD

```text
94d5e055edc0067a550d68d767031ac24d771d32
```

## TESTED_SOURCE_HEAD

```text
ceaa8acd60b16f6cbf998bf083ad6cf826c2ff38
```

## TESTED_SUBJECT_TREE

```text
ceaa8acd60b16f6cbf998bf083ad6cf826c2ff38 (test(digest): isolate the mutation matrix)
a92df83e7b1503ea4018c85674e84c11a51a9cc7 (fix(digest): conserve CLI, acquisition and omission authority)
```

The close-report commit follows the subject, so an embedded final HEAD would
be stale by construction; the final HEAD is reported in the exit receipt.

## WORKTREE_STATUS

CLEAN at the tested subject tree (`git status --short` reports no entries
after the subject commit).

## DEFAULT_TOTAL_BUDGET

UNLIMITED (`MaxTotalBytes: 0`).

## DEFAULT_PER_FILE_BUDGET

UNLIMITED (`MaxFileBytes: 0`).

## CLI_CURSOR_CORRECT

PASS.

The predecessor reported the TOTAL number of argument slots a budget flag
occupied and advanced the cursor by that amount IN ADDITION to the loop
increment. The separated spelling therefore consumed the argument AFTER the
budget value. `parseBudgetFlag` now reports the number of ADDITIONAL slots
the flag consumes (`0` for `--flag=value`, `1` for `--flag value`) and the
redundant inline parsing branches were removed: the inline spelling is
handled by exactly one code path.

Witnesses: `cmd/leamas/factory_digest_cli_cursor_test.go`
(`TestDigestCLICursor_SpaceSeparatedBudgetFlagsDoNotSkipArguments`,
`TestDigestCLICursor_InlineBudgetFlagsDoNotSkipArguments`,
`TestDigestCLICursor_InvalidConfigurationRefusesBeforeTheWriter`) and the
end-to-end executable witness
`TestCLIEndToEnd_SpaceSeparatedBudgetFlag`. Every successful witness
establishes exit status zero, EXACTLY ONE writer invocation, the correct
effective budget, the correct mode and the correct output path; an
uninitialised captured options struct cannot satisfy a witness because the
invocation itself is counted.

## ACQUISITION_COMPLETENESS_CORRECT

PASS.

`internal/factory/digest/evidence_acquisition.go` introduces the error-aware
acquisition result with the disposition vocabulary `TEXT_ACQUIRED`,
`BINARY_IDENTIFIED`, `ARTIFACT_EXCLUDED`, `FILE_UNAVAILABLE` and
`READ_FAILED`. The legacy diagnostic strings (`(error reading file)`,
`(file not present)`) are no longer published as acquired evidence, and an
acquisition failure NEVER yields `EvidenceCompleteness: COMPLETE`.

Each comparison of a tracked file is acquired independently and reported as
`StagedEvidence:` / `UnstagedEvidence:`. A failure of ONE comparison never
converts the file into a complete representation of BOTH comparisons.

Witnesses: `internal/factory/digest/evidence_acquisition_amendment_test.go`
(file disappearance between enumeration and acquisition, read failure,
successful empty text file, binary file, staged and unstaged comparison
accounting, legacy-diagnostic absence). The faults are DETERMINISTIC and
INJECTED through the `acquisitionIO` seam; permission-based fixtures are not
used because they are unreliable under a privileged execution environment.

## OMISSION_ACCOUNTING_CONSERVED

PASS.

`internal/factory/digest/evidence_omission.go` introduces ONE ledger derived
from the actual evidence dispositions and ONE canonical summary used by EVERY
supported digest mode. The dirty/staged modes now publish an omission record
(the predecessor published none), and a file rejected by the PER-FILE budget
is counted (the predecessor counted it nowhere).

The omission section framing is corrected: the newline between `---` and
`## File Evidence Omission` is present.

`EVIDENCE_TRUNCATED` / `omitted_files` / `omitted_paths` are the TOTAL
budget-omission summary (aggregate AND per-file). The predecessor's
aggregate-only meaning is preserved under the separately named
`aggregate_omitted_files` / `aggregate_omitted_paths` fields, and the
separately named `total_budget_omitted_files` / `total_budget_omitted_paths`
fields carry the total. Artifact exclusions and acquisition failures are
counted under `excluded_artifact_files` and `unavailable_evidence_files` and
are NEVER counted as budget rejections.

Witnesses: `internal/factory/digest/evidence_omission_amendment_test.go`
(twelve files rejected by per-file budgets are reported, dirty-mode omission
record, omission-section framing, artifact exclusion is not a budget
rejection).

## AGGREGATE_ADMISSION_CORRECT

PASS.

`budgetWriter.admissionReason` is the SINGLE admission authority for both
budgets; the range renderer no longer performs an independent comparison. The
admission is taken against the REMAINING aggregate capacity, in the existing
file order.

The predecessor set the `exhausted` flag whenever the aggregate budget
REFUSED a payload, which is a contradictory state: capacity remained and a
smaller payload could still be admitted. `Exhausted()` now means exactly
"the aggregate capacity is fully consumed", and the refusal is counted
separately (`RejectedTotal()`, `RejectedPerFile()`).

The required witness is implemented verbatim in
`internal/factory/digest/evidence_aggregate_admission_amendment_test.go`:

```text
Aggregate capacity: 100 bytes
First payload:       60 bytes -> ACCEPT
Second payload:      50 bytes -> REJECT
Third payload:       30 bytes -> ACCEPT

Published bytes:     90
Remaining capacity:  10
Rejected payloads:    1
```

The exact aggregate boundary, the independent per-file boundary, a per-file
rejection without aggregate exhaustion and the three unlimited modes are
exercised as well.

## HIDDEN_BOUND_AUDIT_RESULT

| Layer | Meaning | Result |
|---|---|---|
| CLI option parsing | no implicit default; both flags default to `0` (unlimited) | PASS |
| Git enumeration | unchanged; no size filter | PASS |
| Git subprocess capture | `MaxGitCaptureBytes` = 16 MiB: an independent RESOURCE boundary; an overflow is an explicit error, never a truncated success | PASS |
| historical classification | `classifierScanCap` = 4 MiB: an INSPECTION bound, not a publication budget | PASS |
| patch generation | no size gate; the patch bytes are the budgeted unit | PASS |
| evidence rendering | payload budgeted, metadata never suppressed | PASS |
| evidence overlay | the undisclosed 16 KiB preview cap was REMOVED: the overlay publishes the COMPLETE ordinary text it classified | PASS |
| overlay collector caps | `MaxEvidencePerFileBytes` / `MaxEvidenceAggregateBytes` remain DISCLOSED resource boundaries: a refused file appears in the omissions section with a stable reason code | PASS |
| secret redaction | unchanged | PASS |
| serialization | plain concatenation; no truncation | PASS |
| output publication | plain file write; no truncation | PASS |

The complete digest pipeline is NOT described as unlimited: only the
PUBLICATION budget is unlimited by default. The 16 MiB Git capture bound and
the 4 MiB classifier inspection bound remain in force, are documented, and
are exercised by the witnesses in
`internal/factory/digest/evidence_capture_bound_amendment_test.go`
(capture overflow distinguished from success, ordinary evidence below the
bound acquired completely, overlay publishes complete ordinary text).

## OVERLAY_POLICY_RESULT

The evidence overlay is NOT covered by the file-evidence publication budget:
it is a separate, explicitly requested section (`--evidence-path`). Its
COLLECTOR caps (per-file 1 MiB, aggregate 8 MiB) are disclosed RESOURCE
boundaries and remain in force, together with the root validation, symlink
protection, containment and race protections. The overlay RENDERER's
undisclosed 16 KiB preview truncation contradicted the operator's unlimited
publication authority and was removed: the overlay now publishes the
COMPLETE ordinary text of the bytes it classified.

## MANDATORY_WITNESSES_TOTAL

29

| Group | Count | Location |
|---|---|---|
| W1 CLI cursor | 3 | `cmd/leamas/factory_digest_cli_cursor_test.go` |
| W1/W6 end-to-end executable | 2 | `cmd/leamas/factory_digest_cli_e2e_test.go` |
| W2 acquisition | 6 | `internal/factory/digest/evidence_acquisition_amendment_test.go` |
| W3 omission | 4 | `internal/factory/digest/evidence_omission_amendment_test.go` |
| W4 aggregate admission | 6 | `internal/factory/digest/evidence_aggregate_admission_amendment_test.go` |
| W5 bound audit | 4 | `internal/factory/digest/evidence_capture_bound_amendment_test.go` |
| W6 strengthened | 4 | `internal/factory/digest/evidence_budget_strengthened_amendment_test.go` |

The predecessor's 37 witnesses were NOT deleted; they remain in the
`evidence_budget_unbounded*` and `evidence_budget_nonvacuity` test files and
in `cmd/leamas/factory_digest_budget_test.go`.

## MANDATORY_WITNESSES_PASS

29

## MANDATORY_WITNESSES_FAIL

0

## MANDATORY_WITNESSES_NOT_RUN

0

## PRODUCTION_MUTATIONS_TOTAL

9

## PRODUCTION_MUTATIONS_DETECTED

9

The mutation matrix, the mutation descriptions and the measured eligible and
published payload byte counts are recorded in
`docs/close-reports/ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-AMENDMENT-01-EVIDENCE.md`.

## CANONICAL_BUILD_RESULT

PASS.

```text
CGO_ENABLED=0 go build -trimpath -o bin/leamas ./cmd/leamas
```

## CANONICAL_GATE_RESULT

FAIL (BASELINE — NOT ATTRIBUTABLE TO THIS ACT).

`CGO_ENABLED=0 make gate-fast` was run on the clean qualification tree and
FAILED. The identical gate was run in a DETACHED WORKTREE at the entry head
`94d5e05` and FAILED with the SAME failing lanes. The failing lanes are:

| Failing lane | Pre-existing at the entry head | Relation to this ACT |
|---|---|---|
| `exec-gate` | YES | The forbidden `os/exec` calls are in files this ACT does not touch. The exec-gate finding list is BYTE-IDENTICAL between the entry-head run and the qualification run (verified by diff). |
| `executable-contract-first` | YES | `AGENTS.md: ECF007` — unrelated to the digest. |
| `forbidden-patterns` | YES (REPRODUCED) | The local `.factory/modcache` module cache contains files the verifier rejects. Reproduced at the entry head: copying the offending `git.sh` into the entry-head worktree reproduces the failure. |
| `language` | YES (REPRODUCED) | Same `.factory/modcache` shell script; reproduced at the entry head the same way. |
| `llm-friendly` | YES | Pre-existing long lines and oversized files in files this ACT does not touch. The files of this ACT have ZERO findings. |
| `tooling-boundaries` | YES (REPRODUCED) | Same `.factory/modcache` shell script; reproduced at the entry head the same way. |
| `gofmt` | YES | 13 files outside this ACT's scope are not gofmt-clean at the entry head. Every file this ACT touches IS gofmt-clean (0 findings). |
| `go test -short` | YES | `internal/factory/closure`, `internal/execution` and `internal/ledger` lanes fail at the entry head (platform-specific and semantic witnesses). |

`make factorize`, `make gate-dupcode` and `make gate` were **NOT RUN**: they
are the expensive canonical lanes and this ACT does not authorize them. They
are reported as NOT RUN, never as PASS.

ACT-SCOPED verification, all PASS on the clean qualification tree:

```text
go build ./...                                          OK
go vet ./...                                            OK
gofmt -l (the files of this ACT)                       0 findings
go test ./internal/factory/digest/... -count=1         ok
go test ./internal/factory/digest/mutationmatrix/ -count=1  ok
go test ./cmd/leamas/... -count=1                       ok
```

## ENTRY_BASELINE_GATE_RESULT

FAIL (reproduced baseline).

```text
cd /tmp/leamas-entry            # detached worktree at 94d5e05
CGO_ENABLED=0 make gate-fast     # exit status 2
```

The entry-head gate fails the SAME lanes listed above. The `language`,
`tooling-boundaries` and `forbidden-patterns` lanes fail in the ENTRY HEAD
only when the local `.factory/modcache` cache is present; that cache is
git-ignored and therefore absent from a fresh checkout. Copying the single
offending file into the entry-head worktree reproduces those three failures
there, so they are environment artifacts, not consequences of this ACT.

## BINARY_SHA256

```text
f34841cddbcf65d62efc09ea2f06f39be948ad034312b84a345b25fe0cbcad84  leamas
```

The binary is built with the canonical build path from the TESTED SUBJECT
TREE (`ceaa8ac`):

```text
CGO_ENABLED=0 go build -trimpath -o leamas ./cmd/leamas
```

The digest is recorded for that EXACT build. The binary embeds a build
timestamp, so a rebuild yields a DIFFERENT digest even though the digest
BEHAVIOUR is unchanged; the digest below therefore identifies the binary
that was exercised, not a reproducible build property.

## INSTALLATION_STATUS

NOT INSTALLED.

The installed executable was NOT overwritten: this ACT carries no
installation authority. The qualification used the SOURCE-BUILT binary at
`bin/leamas`.

## TERMINAL_DISPOSITION

DIGEST_SOURCE_READY_BASELINE_GATE_BLOCKED

### Reason

Every digest-specific behavioural, integration and genuine mutation witness
passes (29 of 29 new witnesses, 0 failures, 0 not run; 9 of 9 production
mutations detected). The five confirmed defects are corrected and the
qualification is GENUINE: the mutation matrix mutates the production code
and restores it.

The canonical fast gate `make gate-fast` is nevertheless RED, and the
redness is a PRE-EXISTING BASELINE condition: the identical gate fails in a
detached worktree at the entry head `94d5e05`, with a BYTE-IDENTICAL
exec-gate finding list and the same failing lanes. This ACT therefore does
NOT claim a green canonical gate.

### Operational readiness

The digest source is READY for the unlimited-default publication policy. The
canonical gate remains blocked by unrelated baseline defects (the closure
semantic witnesses, the macOS-specific execution witnesses, the
`.factory/modcache` environment artifact and the 13 pre-existing gofmt
violations). None of them is caused by, or fixable within, this ACT.

This disposition authorizes NO release, NO push and NO installation.

## Behaviour changed

| Before | After |
|---|---|
| `--max-total-bytes 4096` consumed the argument after the value | the parser consumes exactly the arguments of each flag |
| a failed untracked-file acquisition was published as `COMPLETE` | the failure is `UNAVAILABLE` with an explicit disposition and diagnostic |
| the staged and unstaged comparisons were acquired as one blob | each comparison is acquired and reported independently |
| the dirty/staged modes published no omission record | every mode publishes the canonical omission summary |
| a per-file rejection was counted nowhere | per-file rejections are counted in the omission summary |
| the omission section was framed `---## File Evidence Omission` | the section is framed with the missing newline |
| a refused payload was reported as an aggregate exhaustion | a refusal is a rejection; exhaustion means "capacity fully consumed" |
| the range renderer performed an independent per-file comparison | one admission authority serves both renderers |
| the overlay silently truncated every file at 16 KiB | the overlay publishes the complete ordinary text it classified |

## Files changed

The production, test and documentation file lists are recorded in
`docs/close-reports/ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-AMENDMENT-01-EVIDENCE.md`.

## Exact commands run

```text
gofmt -l <the files of this ACT>                             0 findings
go build ./...                                               OK
go vet ./...                                                 OK
go test ./internal/factory/digest/... -count=1               PASS
go test ./internal/factory/digest/mutationmatrix/ -count=1   PASS
go test ./cmd/leamas/... -count=1                            PASS
CGO_ENABLED=0 make gate-fast                                 FAIL (baseline)
CGO_ENABLED=0 go build -trimpath -o bin/leamas ./cmd/leamas PASS
cd <entry worktree> && CGO_ENABLED=0 make gate-fast           FAIL (baseline, exit 2)
```

## Deferred checks

```text
make factorize    NOT RUN (expensive canonical lane; not authorized by this ACT)
make gate-dupcode NOT RUN (expensive canonical lane; not authorized by this ACT)
make gate         NOT RUN (expensive canonical lane; not authorized by this ACT)
```

A refusal or an absence of authorization is NOT RUN, never PASS.

## Follow-up ACTs

1. A cleanup ACT for the 13 pre-existing gofmt violations outside this
   ACT's scope.
2. A closure plan-contract ACT for the pre-existing `internal/factory/closure`
   semantic-witness failures.
3. A platform ACT for the macOS-specific `internal/execution` failures.
4. A tooling ACT to make the `language`, `forbidden-patterns` and
   `tooling-boundaries` verifiers ignore the local `.factory/modcache`.
5. An exec-gate ACT for the pre-existing `os/exec` calls outside
   `internal/execution`.

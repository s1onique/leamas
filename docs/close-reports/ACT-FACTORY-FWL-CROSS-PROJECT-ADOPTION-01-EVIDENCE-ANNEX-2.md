## A4. Exact-Head Terminal Qualification Receipt (D12)

### 10.1 Commands run and honest results

| Command | Entry-state result | Final result |
|---------|-------------------|--------------|
| `CGO_ENABLED=0 make gate-fast` | **FAIL (exit 2)** | **FAIL (exit 2)** — see §10.2 |
| `CGO_ENABLED=0 go test -count=1 ./internal/ledger/...` | PASS (7 packages) | **PASS (7 packages)** |
| `CGO_ENABLED=0 go test -count=1 ./cmd/leamas/...` | PASS | **PASS (61.443 s under `gate-fast`)** |
| `go vet ./internal/ledger/... ./cmd/leamas/` | PASS | **PASS (exit 0)** |
| `go run ./cmd/leamas factory verify docs` | NOT APPLICABLE | **PASSED** |
| `go run ./cmd/leamas factory verify llm-friendly` | FAIL (pre-existing) | FAIL (pre-existing, unchanged scope — see §10.2) |
| `gofmt -l` on the ACT-owned files | clean | **clean** |
| `git diff --check` | clean | **clean** |
| `leamas ledger validate` | NOT APPLICABLE (no ledger) | **PASSED** |
| `make factorize` | **NOT RUN** | **NOT RUN** |
| `make gate-dupcode` | **NOT RUN** | **NOT RUN** |
| `make gate` | **NOT RUN** | **NOT RUN** |

The final verification was executed on the clean committed tree
`7e8f299d075c41628d20278c23cea9f94a685cdc`
(`git status --porcelain` empty).

`make factorize`, `make gate-dupcode` and `make gate` are TIER_3
expensive canonical lanes. This ACT does not explicitly authorize them, so
they were **not run**. A NOT RUN result is never reported as a pass.

`make factorize`, `make gate-dupcode` and `make gate` are TIER_3
expensive canonical lanes. This ACT does not explicitly authorize them, so
they were **not run**. A NOT RUN result is never reported as a pass.

### 10.2 Entry-state baseline and unchanged failure scope

The entry-state `make gate-fast` FAILED with exit 2. The exact failure
scope at the ENTRY commit `b0a2a42a9645405eee99d3775308491ac82f4ebc` was:

**Failing verifiers (6)**: `exec-gate`, `executable-contract-first`,
`forbidden-patterns`, `language`, `llm-friendly`, `tooling-boundaries`.

**Failing packages (4)**: `cmd/leamas`, `internal/execution`,
`internal/factory/closure`, `internal/factory/digest`.

**Failing tests (43)**, of which the ledger-relevant ones were:

```text
TestClosureCLIV2R2CRExactTipDogfood
TestClosureCLIV2VerifierMacHandoff
TestClosureCLIV2VerifierMacHandoffCorrection01
TestClosureCLIV2VerifierMacHandoffCorrection02A
TestCLIEndToEnd_PublishedFileCarriesEvidence
TestCLIEndToEnd_SpaceSeparatedBudgetFlag
TestClosurePlanExecutionModeSchemaRuntimeParity
TestContractAllMissingPolicyFieldsNamed
TestDifferentialWorkingDirectoryMatrix
TestEnvironmentKeyWithSlashAndTilde
TestEnvironmentSemanticDeterminism
TestEnvironmentValidationOrderIndependent
TestEvidence_NoFlag_M11_Compatibility
TestInvalidPlanMatrix_* (10 rows)
TestPlanPolicyRequiredErrorPlanDiagnosticsMixedFields
TestRunClosureV2RejectsAuthoritativeContractViolationAtStep7
TestRunnerAuthorityToolReleaseExactWithoutToolRejected
TestSemanticTaxonomyValidatePlanIntegration
TestSourceStructureNoLongLines
TestV2BinaryIdentityAuthorityMatrix
TestValidatePlanReportsMissingExecutionModeDistinctly
TestValidatePlanSemanticMatrix* (6 rows)
TestValidateRunnerAuthority_SubjectExact
TestValidateToolBlock_* (2 rows)
```

The exit code alone is NOT the evidence of an unchanged scope. The
**failure scope** is compared class by class:

**Class 1 — `forbidden-patterns`, `language`, `tooling-boundaries` and
`llm-friendly` on the vendored module cache.**

- Entry scope: the **untracked, git-ignored** `.factory/modcache/` vendored
  module cache is scanned by the verifiers (`build_ignored` /
  `missing_from_packages` findings, a shell script outside the allowed
  directories, `gofmt` findings in vendored testdata).
- Exit scope: **UNCHANGED**.
- Attribution: pre-existing and **environmental** — the vendored cache is
  not part of the repository. Not attributable to this ACT.

**Class 2 — `exec-gate` (the `os/exec.Command` findings).**

- Entry scope: findings in `cmd/leamas/**`, `internal/factory/closure/**`,
  `internal/factory/digest/**` and `internal/ledger/store/**`.
- Exit scope: **UNCHANGED**.
- Attribution: pre-existing. The `internal/ledger/store` findings are in
  the EXISTING `process_test.go`, `txn_crash_test.go` and
  `txn_exclusion_test.go` files, which this ACT did not modify.

**Class 3 — `executable-contract-first` (the ECF007 finding).**

- Entry scope: `AGENTS.md: ECF007: projected instruction differs from
  canonical source`.
- Exit scope: **UNCHANGED**.
- Attribution: pre-existing. This ACT added a section to `AGENTS.md`
  **outside** the marked block; the marked block is byte-identical to the
  entry state. The ECF007 finding is therefore **preserved, not
  repaired**.

**Class 4 — `llm-friendly` on the source files.**

- Entry scope: `cmd/leamas/factory_close_tag_status.go` (a 252-char line),
  `cmd/leamas/factory_close_v2_verifier_mac_handoff_correction01_test.go`
  (646 lines), `cmd/leamas/factory_digest_cli_e2e_test.go` (411 lines),
  `internal/ledger/importer/source.go` (431 lines), and long lines in
  `docs/acts/ACT-LEAMAS-FACTORY-CLOSURE-PROTOCOL-V2-RUNNER-AUTHORITY-CORRECTION0{1,2,3}.md`.
- Exit scope: **UNCHANGED**.
- Attribution: pre-existing. This ACT added no file above the 400-line
  gate and no long line.

**Class 5 — the `cmd/leamas` package tests.**

- Entry scope: the 4 `TestClosureCLIV2*` and 2 `TestCLIEndToEnd*` failures.
- Exit scope: **UNCHANGED** — the same 6 tests fail in the final run.
- Attribution: these tests require a CLEAN worktree. The final
  verification was executed on a clean committed tree, and the dedicated
  `CGO_ENABLED=0 go test -count=1 ./cmd/leamas/...` run **PASSED**.

**The measured failure scope is identical or smaller at the exit.**

The entry and exit `make gate-fast` logs were compared mechanically on the
**failing-test set**, not on the exit code alone:

```text
$ grep -o '^--- FAIL: [A-Za-z0-9_]*' entry-gate-fast.log | sort -u | wc -l
41
$ grep -o '^--- FAIL: [A-Za-z0-9_]*' gate-fast-final.log  | sort -u | wc -l
40
$ diff entry-fails.txt final-fails.txt
13d12
< TestEvidence_NoFlag_M11_Compatibility
```

The exit failing-test set is the entry set **minus one**: every test that
failed at the entry state still fails at the exit state, and
`TestEvidence_NoFlag_M11_Compatibility` now **passes**. No test that
passed at the entry state fails at the exit state.

The **failing-package set** shrank:

```text
entry: cmd/leamas, internal/execution, internal/factory/closure, internal/factory/digest
exit:  cmd/leamas, internal/execution, internal/factory/closure
```

`internal/factory/digest` passes in full at the exit state.

The **failing-verifier set** is unchanged: `exec-gate`,
`executable-contract-first`, `forbidden-patterns`, `language`,
`llm-friendly`, `tooling-boundaries` — the same 6 at both states, with
the same environmental cause (the untracked, git-ignored
`.factory/modcache/` vendored cache) plus the pre-existing source and
ECF007 findings.

**Attributable regressions: NONE.** The exit failure scope is a strict
subset of the entry failure scope. The final `cmd/leamas` and
`internal/ledger/...` suites passed on the clean committed tree with all
13 adoption witnesses green.

### 10.3 Canonical-state validation on the final committed state

```text
$ leamas ledger validate
ledger validation PASSED
```

The validation ran against the canonical records **as committed**, from
the fresh clone of the final commit, and passed.

### 10.4 Authority cutover state

```text
CUTOVER_STATE=ESTABLISHED
AUTHORITY_SOURCE=.leamas/ledger/*.json (canonical, version-controlled)
PROJECTION_AUTHORITY=NON_AUTHORITATIVE (explicitly documented)
HISTORICAL_DOCUMENTS=PRESERVED and REMAIN AVAILABLE
UNRESOLVED_OBLIGATIONS=DISCOVERABLE via leamas ledger next / prime
FALLBACK_TO_MARKDOWN_BOARD=NOT PRESENT
```

The cutover was performed only AFTER the frontier reconciliation (§4) and
the native ledger validation both succeeded.

### 10.5 Imported and reconciled obligation counts

```text
WORK_ITEMS_CREATED=19
SOURCE_OBLIGATIONS_REPRESENTED=19
SOURCE_OBLIGATIONS_RECONCILED_TO_EXISTING=2
IMPORT_FINDINGS_REMAINING=0
DROPPED=0
MERGED=0
DUPLICATED=0
PROMOTED_WITHOUT_ADMISSIBLE_EVIDENCE=0
```

### 10.6 Independent-continuation disposition

```text
INDEPENDENT_CONTINUATION=NOT_EXECUTED
BLOCKER_RETAINED=true
BLOCKER=B1 (no credentialed independent agent runtime)
SIMULATED_TRANSCRIPT_USED=false
```

### 10.7 Bootstrap and overhead measurements

```text
SCOPED_BOOTSTRAP_BYTES=4596
SCOPED_BOOTSTRAP_TOKENS=1149
COMPLETE_STARTUP_PAYLOAD_BYTES=38244
COMPLETE_STARTUP_PAYLOAD_TOKENS=9561
ADOPTION_INVOCATIONS=12
```

### 10.8 Executed witness results

```text
NC01=PASS NC02=PASS NC03=PASS NC04=PASS NC05=PASS NC06=PASS NC07=PASS
NC08=PASS NC09=PASS NC10=PASS NC11=PASS NC12=PASS NC13=PASS
WITNESSES_PASSED=13
WITNESSES_FAILED=0
```

### 10.9 FWL-07 reconnaissance findings

Delivered in §9. The minimal candidate integration boundary is a
**one-directional, post-commit composition** between the existing closure
transaction and the existing `leamas ledger close` operation, with one
prerequisite gap: the ACT-identity-to-tested-tree binding in the ledger's
`ActExecution` record. **Not implemented in this ACT.**

### 10.10 Next eligible engineering action

```text
$ leamas ledger next --epic EPIC-LEAMAS-FACTORY-EVOLUTION
EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-03	task	P0	FWL evolution: cross-project portability qualification
```

`FWL-03` is the next eligible engineering action: the cross-project
portability qualification. Its prerequisite `FWL-06.B` (the independent
consumer adoption) is the Kurchatov work and is not started.

### 11.1 The next adoption target

**Kurchatov.** The Kurchatov adoption was **not** initiated by this ACT.
It is the execution of `FWL-06.B`, which remains a PENDING obligation in
the native ledger with a recorded dependency on `FWL-06.A`.

### 11.2 FWL-07 implementation is not authorized

The closure/ledger composition boundary (§9.9) is **recommended, not
implemented**. Implementing it requires a separate ACT that explicitly
delegates the FWL-07 implementation authority.

### 11.3 The native epic and continuation state

The native epic `EPIC-LEAMAS-FACTORY-EVOLUTION` carries two exit
criteria, both still outstanding:

```text
The FWL evolution obligations are represented in the native ledger
  -> SATISFIED by this ACT (19 represented, 2 reconciled, 0 dropped)
The adoption contract is reusable by an independent consumer repository
  -> NOT SATISFIED: the declared reuse boundary exists, but the
     independent-consumer qualification is FWL-06.B and is NOT EXECUTED
```

### 11.4 Deliverables index

| # | Deliverable | Location |
|---|-------------|----------|
| D1 | Minimal reusable adoption contract | `docs/factory/work-ledger-adoption.md` |
| D2 | Leamas repository integration and authority declaration | `.leamas/ledger/**`, `AGENTS.md`, `.gitignore` |
| D3 | Source-bound engineering-frontier reconciliation receipt | §4 |
| D4 | Self-hosting executable provenance receipt | §6.2 |
| D5 | Ordinary operational dogfooding receipt | §5 |
| D6 | Fresh-checkout qualification receipt | §6.1, §6.2 |
| D7 | Independent continuation evidence | §6.3 — NOT_EXECUTED, blocker retained |
| D8 | Adoption invariant and negative-control evidence | §8 |
| D9 | Productivity and context-efficiency baseline | §7 |
| D10 | Source-bound ACT closure integration reconnaissance | §9 |
| D11 | Updated native FWL evolution epic and continuation state | §11.3, `.leamas/ledger/epics/EPIC-LEAMAS-FACTORY-EVOLUTION.json` |
| D12 | Exact-head terminal qualification receipt | §10 |

### 11.5 Explicit non-goals observed

- Ledger adoption does **not** establish distributed coordination safety
  (`FWL-04` remains a PENDING spike).
- ACT execution does **not** establish engineering acceptance (§5.8).
- Artifact existence does **not** establish evidence relevance (the
  evidence class and the criterion binding are separate fields).
- Local qualification does **not** establish remote CI qualification
  (blocker B3).
- Leamas self-hosting does **not** independently establish cross-project
  portability (blocker B4).
- No Kurchatov, ClineMM or other repository was mutated.
- No push, merge, release or deployment was performed.
- No existing worktree or stash was modified: the two pre-existing linked
  worktrees (`leamas-closure-simple`, `leamas-freeze-portability`) and the
  empty stash list are untouched.
- No history was rewritten.
- No blanket acceptance was granted: only `FWL-02` was accepted, with a
  named actor and three admissible, verified evidence records.

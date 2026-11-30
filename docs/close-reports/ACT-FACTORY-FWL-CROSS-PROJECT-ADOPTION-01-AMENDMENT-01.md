# ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-01 — Close Report

## 1. Identity

```text
ACT_ID=ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-01
PARENT_ACT=ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01
REVIEWED_HEAD=f65dbb08665ffb44b18ba30dcf9d4222b4751fcf
ENTRY_HEAD=f65dbb08665ffb44b18ba30dcf9d4222b4751fcf
FINAL_HEAD=bc3cd43bde725c2b7907ede1fc1a68f053c626d4
FINAL_TREE=ffc3f4c8c62bd73d387bb975bcc1b9451ab67198
FINAL_WORKTREE=CLEAN
```

No intervening commits existed: `ENTRY_HEAD` equals `REVIEWED_HEAD`.

## 2. Terminal disposition

`PARTIAL_ADOPTION_CORRECTION_WITH_NAMED_BLOCKERS`.

Useful corrective work is complete and the amendment acceptance criteria
A01–A13 are met. The disposition is nevertheless PARTIAL, because:

- B1 (the independent-continuation witness) remains NOT_EXECUTED;
- B4 (the independent-consumer portability qualification) remains
  NOT_EXECUTED, and is Kurchatov's work;
- the corrected `FWL-02` acceptance is now honestly PENDING, because the
  independent-consumer criterion is genuinely uncovered.

The parent ACT remains `PARTIAL_ADOPTION_WITH_NAMED_BLOCKERS`. It is NOT
promoted to full acceptance.

## 3. Findings and reproduction matrix

| ID | Finding | Classification | Evidence |
|----|---------|---------------|----------|
| W1 | The accepted criterion asserted independent consumer reuse while the evidence recorded `NOT_QUALIFIED`. | REPRODUCED | `EV-FWL02-REUSE-BOUNDARY.json` carried `PORTABLE_UNTIL_QUALIFIED=NOT_QUALIFIED`; `FWL-02` was `accepted`. |
| W2 | Three supervisory objectives had no native record; the report claimed "0 dropped". | REPRODUCED | `FWL-10`, `FWL-11`, `FWL-12` were ABSENT from `.leamas/ledger/items/`. |
| W3 | `FWL-03` was reported ready while its prerequisite was unexecuted; it had NO dependency edge. | REPRODUCED | `leamas ledger next` returned `FWL-03`; its record had no `dependencies`. |
| W3b | The report's edge direction ("Y blocks X") is the opposite of the native direction ("X waits for Y"). | REPRODUCED | `TestBlocksEdgeMeansTheDependentWaits`. |
| W4 | All three evidence artifacts lived under the ignored `build/` path; a fresh clone had metadata but no bytes. | REPRODUCED | Fresh-clone `evidence revalidate` reported all three `INVALID`. |
| W4b | An accepted item with a missing artifact still satisfied every downstream prerequisite. | REPRODUCED | `TestMissingArtifactDoesNotAuthorizeDownstreamPrerequisite` was RED before the correction. |
| W5 | The qualification artifact named the pre-adoption entry revision `b0a2a42…` together with an executable built from a different tree. | REPRODUCED | `qualification-artifact.md` carried `SOURCE_HEAD=b0a2a42…`. |
| W6 | The metadata reader accepted a second JSON value, trailing garbage and duplicated `schema_version` members. | REPRODUCED | The probes `trailing-garbage`, `trailing-scalar`, `dup-key` all returned `ledger validation PASSED`. |
| W7 NC06 | The control asserted exclusion but not the full proposition. | NARROWED | `TestAdoptionNC06CorrectedRuntimeFileExclusion`. |
| W7 NC08 | The reconciliation compared LOCAL identities. | REPRODUCED | `TestReconciliationUsesFullyQualifiedIdentities`. |
| W7 NC12 | The "suspension" was a procedure, not an enforced runtime mechanism. | NARROWED | `TestAdoptionNC12CorrectedSuspensionIsProcedural`. |
| W7 NC13 | The control conflated a missing executable prerequisite with an uninitialized ledger. | REPRODUCED | `TestAdoptionNC13CorrectedMissingExecutablePrerequisite`. |
| W8 | The contract had a truncated sentence, stranded bullets, command blocks without mandatory parameters, and a checklist that cut over before reconciling. | REPRODUCED | The document as committed at the entry head. |
| W9 | The reconnaissance blurred revision fencing with idempotency, ACT closure with engineering acceptance, receipt persistence with reconciliation, and source commit with tested tree. | REPRODUCED | The parent annex §9. |

## 4. Corrected acceptance records

`FWL-02` was corrected through native, history-preserving operations only:

| Operation | Effect |
|-----------|--------|
| `evidence withdraw EV-FWL02-REUSE-BOUNDARY` | The unsupported criterion association is withdrawn. The evidence record, its artifact identity, its digest and its historical `verified` flag are conserved; `withdrawn_criterion` records the association. |
| `reopen EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-02` | The acceptance returns to `pending` and the lifecycle to `open`. `accepted_by`, `acceptance_basis` and `acceptance_source_head` are conserved verbatim. |
| `evidence withdraw EV-FWL02-CANONICAL-STATE` | The ephemeral artifact association is withdrawn; the record is conserved. |
| `evidence withdraw EV-FWL06A-ADOPTION-QUALIFICATION` | The ephemeral artifact association is withdrawn; the record is conserved. |
| `evidence add …-DURABLE` (×2) | Durable tracked replacements carry the same criteria. |
| `accept` | REFUSED: the independent-consumer criterion is genuinely uncovered. |

The acceptance criterion text was NOT changed. The obligation stays
outstanding. The `ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01` execution record
is unchanged: `verdict=closed`,
`terminal_disposition=PARTIAL_ADOPTION_WITH_NAMED_BLOCKERS`,
`retained_obligation=pending`.

## 5. Supervisory-to-native identity mapping

Published in `docs/factory/fwl-supervisory-identity-map.md`. Three
supervisory objectives (`FWL-10`, `FWL-11`, `FWL-12`) had NO native record
and are now LIVE native records, created through the native `create`
operation. The mapping is stated by engineering intent; the numeric suffix
does not decide, and four suffix coincidences are explicitly shown to be
different obligations.

## 6. Dependency reconciliation

Published in `docs/factory/fwl-dependency-reconciliation.md`.

The native `blocks` edge is stored on the DEPENDENT side and points at the
prerequisite. The direction was established by execution. Two edges were
corrected or created; no scheduling preference was promoted to a hard
engineering dependency, and an unrelated open obligation is still selected
as ready work.

The four required relationships are conserved:

- adoption correctness → independent consumer qualification;
- independent consumer qualification → portable-contract acceptance;
- schema compatibility qualification → schema-changing implementation;
- distributed safety qualification → parallel writers.

## 7. Fresh-clone evidence verification

A genuinely isolated clone of the corrected committed subject was used.

| Check | Result |
|-------|--------|
| Clone HEAD | `bc3cd43bde725c2b7907ede1fc1a68f053c626d4` |
| Canonical record validation | PASSED |
| `EV-FWL02-CANONICAL-STATE-DURABLE` | valid |
| `EV-FWL06A-ADOPTION-QUALIFICATION-DURABLE` | valid |
| The three withdrawn historical records | `INVALID: evidence artifact is missing` — and they support no criterion, so their absence has no effect on admissibility |
| Ready-work selection | identical to the development checkout |
| Board projection | BYTE-IDENTICAL to the development checkout |
| `accept FWL-02` | REFUSED on the uncovered criterion |

## 8. Executable provenance

| Identity | Value |
|----------|-------|
| Executable absolute path | `/tmp/leamas-v` (fresh clone build) |
| Executable SHA-256 | `84c09f2ed96f9301c293249ef18311824ed49d312b88d8027aceb33a79917ed5` |
| Reported version | `0.1.0+dev.bc3cd43bde72…` |
| Reported VCS revision | `bc3cd43bde725c2b7907ede1fc1a68f053c626d4` |
| Supported ledger schema | `1` |
| Build command | `CGO_ENABLED=0 go build -trimpath -o <path> ./cmd/leamas` |
| Prerequisite environment | `CGO_ENABLED=0`; a Go toolchain; a writable repository root |

A separate, reproducible build was also observed: two independent fresh
clones of `607c782f89804346b31a5de67041da392058cbe4` produced the byte
identical binary `cecd2301f7f4e2278b998edf8c5f25c30ea3b25213b36d0e6365d1804afe8889`.

The qualification artifact is NOT self-referential: it carries the digest
of the QUALIFIER EXECUTABLE, not of itself.

## 9. Executed control results

| Control | Proposition | Positive witness | Negative witness | Result |
|---------|-------------|------------------|------------------|--------|
| NC06 | The runtime lock file exists, is ignored, is absent from the index and from the committed tree; the canonical records are tracked. | `TestAdoptionNC06CorrectedRuntimeFileExclusion` | — | PASS |
| NC08 | The reconciliation compares fully qualified identities. | `TestReconciliationUsesFullyQualifiedIdentities` | `TestReconciliationDetectsUnsupportedIdentitySubstitution` | PASS |
| NC12 | The suspension is PROCEDURAL and conserves the state. | `TestAdoptionNC12CorrectedSuspensionIsProcedural` | the same test writes during the suspension and shows it is mechanically accepted | PASS |
| NC13 | A missing executable prerequisite is refused explicitly and distinctly from an uninitialized ledger. | `TestAdoptionNC13CorrectedMissingExecutablePrerequisite` | the contrast case asserts the distinct diagnostic | PASS |
| Dependency direction | `blocks` on X → Y means X waits for Y. | `TestBlocksEdgeMeansTheDependentWaits` | the unrelated obligation stays ready | PASS |
| Prerequisite propagation | An unresolved prerequisite prevents readiness. | `TestUnresolvedPrerequisiteBlocksItsDependent` | — | PASS |
| Evidence availability | A missing artifact does not authorize a dependent obligation. | `TestMissingArtifactDoesNotAuthorizeDownstreamPrerequisite` | the restored artifact regains verification | PASS |
| Metadata strictness | Exactly one unambiguous supported metadata record. | `TestReadMetaStrictDecodingBoundary` (10 rows) | `TestAmbiguousMetadataRefusesCanonicalMutation` | PASS |

## 10. Remaining parent and amendment blockers

| Blocker | Minimum corrective prerequisite | Owning obligation |
|---------|--------------------------------|-------------------|
| B1 — independent-continuation witness NOT_EXECUTED | A credentialed independent agent runtime reachable from the execution environment | FWL-06.A, FWL-13 |
| B2 — no comparable productivity baseline | A recorded pre-adoption baseline of the same ordinary work cycle | FWL-14 |
| B3 — remote CI qualification not established | A CI lane that runs the ledger qualification against a clean checkout | FWL-13 |
| B4 — independent-consumer portability NOT_QUALIFIED | The Kurchatov adoption (FWL-06.B) | FWL-06.B, FWL-06.C |
| B5 — 34 pre-existing verification failures | Repair of `internal/execution` and `internal/factory/closure` | FWL-15 (created by this ACT) |
| B6 — no universal backwards-safety witness | An old-binary witness against a ledger written by an executable that ignored the persisted metadata | FWL-13 |

B5 was verified as PRE-EXISTING: the failure set at the entry head and at
the final head is identical (34 failures in each, differing only in timing
digits). It is NOT attributable to this ACT.

## 11. Next eligible engineering action

```text
EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-02   task   P0
```

`FWL-02` is the reopened adoption obligation. Its acceptance is PENDING
because the third criterion is genuinely uncovered. `FWL-03` is no longer
reported ready: it waits for `FWL-06A`.

The next executable discriminator for the independent-consumer question is
the Kurchatov adoption, which is explicitly out of scope here.

## 12. Range digest

```text
f65dbb08665ffb44b18ba30dcf9d4222b4751fcf..bc3cd43bde725c2b7907ede1fc1a68f053c626d4
28 files changed, 2232 insertions(+), 59 deletions(-)
```

The full unbounded digest is in
`docs/close-reports/ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-01-DIGEST.md`.

## 13. Verification commands actually run

| Command | Result |
|---------|--------|
| `CGO_ENABLED=0 make gate-fast` | FAILED — the pre-existing failure set of §10/B5. Not attributable to this ACT. |
| `go test ./internal/ledger/...` | PASSED |
| `go test ./cmd/leamas/ -run '<adoption and dependency controls>'` | PASSED |
| `go vet ./cmd/leamas/... ./internal/ledger/...` | PASSED |
| `gofmt -l` on every changed Go file | CLEAN |
| `git diff --check` | CLEAN |
| `./scripts/verify_factory_docs.sh` | PASSED |
| `leamas ledger validate` (development checkout and fresh clone) | PASSED |
| `leamas ledger evidence revalidate` (fresh clone) | Durable records valid; withdrawn historical records reported missing |
| `make factorize`, `make gate-dupcode`, `make gate` | **NOT RUN** — not authorized by this ACT |

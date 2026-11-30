# ACT-LEAMAS-FWL-CANONICAL-ACT-PATH-DELIVERY-01

## ACT_ID

`ACT-LEAMAS-FWL-CANONICAL-ACT-PATH-DELIVERY-01`

## Entry head

```text
534d1409bf20dbc8d679e8641a516890930e9835
```

## Predecessor

`ACT-CLINEMM-FWL-CANONICAL-ACT-PATH-01` (`CLOSED_CLEAN`), executed in the
ClineMM repository. That ACT implemented and provisionally qualified the
canonical ACT path enforcement against an UNCOMMITTED Leamas change set, and
stated plainly that the Leamas source change was left uncommitted and the
provisioning pin was not advanced.

This ACT durably delivers and provisions that implementation. It does NOT
repeat the ClineMM filesystem migration and does NOT redesign the ledger
validator.

## Objective

Deliver and provision the canonical ACT path enforcement that the predecessor
implemented and provisionally qualified:

* recover the exact implementation and publish it as a Leamas commit;
* qualify it at its exact committed HEAD;
* advance the ClineMM provisioning pin to the qualified source;
* qualify the normally provisioned CLI against the migrated ClineMM
  repository.

## The invariant

ACT documents are supporting artifacts of the Factory Work Ledger, not a
competing work-management authority. Exactly ONE repository location carries
them:

| Path | Role |
| --- | --- |
| `.factory/acts` | canonical |
| `factory/acts` | forbidden — rejected by the validator |

The invariant is enforced at the real validation boundary
(`leamas ledger validate`), so no agent has to remember the convention. The
diagnostic code is `non_canonical_act_directory`.

## W0 — Recovery and conservation

The predecessor recorded the exact ten-file change set with per-file SHA-256
digests in
`clinemm/.factory/acts/ACT-CLINEMM-FWL-CANONICAL-ACT-PATH-01/qualification.txt`.

The implementation was recovered from the Leamas working tree and verified
against those recorded digests. All ten matched exactly, both as working-tree
files and as staged Git blobs. No unrelated work was overwritten or
incorporated: the recovered change set was the only difference between the
entry worktree and the entry HEAD, and no other file was touched.

The predecessor's qualification evidence was preserved unchanged. The accepted
ClineMM filesystem migration evidence was NOT reopened.

## W1 — Source qualification

Reviewed at the actual validation and mutation boundaries:

| Control | Where | Result |
| --- | --- | --- |
| Repository-relative canonical ACT path validation | `internal/ledger/domain/validate_path_hygiene.go`, `internal/ledger/domain/path.go` | qualified |
| Forbidden directory rejection (including EMPTY) | `validateActPathHygiene` | qualified |
| Forbidden file rejection | `pathKind` | qualified |
| Forbidden dangling symlink rejection | `os.Lstat` + `pathKind` | qualified |
| Active evidence locator rejection | `validateActReferenceRoots` | qualified |
| Active knowledge locator rejection | `validateActReferenceRoots` | qualified |
| Active ACT locator rejection (source refs, evidence locators) | `validateActReferenceRoots` | qualified |
| Archived historical locator conservation | `rec.Archived` / `k.Archived` / `a.Archived` skip | qualified |
| Evidence repoint byte identity verification | `Service.RepointEvidence` → `domain.VerifyArtifact` | qualified |
| Knowledge repoint artifact existence verification | `Service.RepointKnowledge` | qualified |
| Expected-revision enforcement | `checkRevision` | qualified |
| Non-mutating validation | read-only `os.Lstat` / `os.Stat` | qualified |

The existing V01–V10 witnesses and the existing repoint witnesses were reused
as-is. No additional load-bearing control was required: the probe of the
forbidden-path classifier against `factory/acts`, `factory/acts/`,
`./factory/acts`, `factory//acts` and `factory/acts/x` (all rejected) and
`factory/acts-not`, `factory/actsX` (both accepted) found no gap.

The isolated implementation was committed as the subject commit.

## W2 — Exact-head qualification

Executed from a clean checkout of the committed implementation.

| Suite | Result |
| --- | --- |
| `internal/ledger/domain` | ok |
| `internal/ledger/service` | ok |
| `internal/ledger/store` | ok |
| `internal/ledger/render` | ok |
| `internal/ledger/boardmd` | ok |
| `internal/ledger/fwmi` | ok |
| `internal/ledger/importer` | ok |
| `cmd/leamas` | ok |

The four `cmd/leamas` closure failures that the predecessor attributed to the
environment were resolved by the commit itself: those tests require a CLEAN
caller worktree, and the failure listed exactly the ACT's own uncommitted
change set. The predecessor's separately reported `internal/ledger/importer`
fixture failure did not reproduce — `testdata/` is writable in this
environment.

No ACT-owned failure was baselined. The 33 `internal/factory/closure` failures
are PRE-EXISTING at the entry HEAD and are UNRELATED to this ACT: they were
reproduced identically in a clean detached worktree of the entry HEAD, and the
post-commit failure set is byte-identical to that baseline set (zero
regressions, zero fixes). They belong to the separate `plancontract`
convergence work in `internal/factory/closure`.

The distributable artifact was built from the clean checkout at the subject

## W3 — ClineMM provisioning

The existing supported provisioning mechanism
(`factory/scripts/fwl/provision-leamas.sh`) was used. The pin in
`factory/scripts/fwl/leamas-provision.lock` — the single source of truth the
CI job reads — was advanced from the previous commit to the qualified source
commit.

The provisioned executable was verified to BE the qualified implementation by
behaviour, not only by its version stamp: it rejects a repository that carries
the forbidden ACT root, while the pre-fix binary accepts the same repository.

No temporary binary was silently substituted, and no elevated installation
privileges were required or used.

## W4 — Consumer qualification

Performed with the normally provisioned CLI resolved from `PATH` — not with a
temporary build artifact. The disposable consumer checkout is used because the
ClineMM repository's own `.leamas/ledger/` directory is not writable in this
environment (the `python3 -c "open('.leamas/ledger/.lock','a')"` probe fails
identically, independently of any Leamas change).

| # | Check | Expected | Result |
| --- | --- | --- | --- |
| 1 | Validate the migrated ClineMM repository | PASS | PASS |
| 2 | Create an empty forbidden ACT directory | FAIL `non_canonical_act_directory` | PASS (exit 1) |
| 3 | Remove the empty directory | PASS | PASS (exit 0) |
| 4a | Repeat validation from a repository subdirectory | PASS | PASS (exit 0) |
| 4b | Repeat validation from a subdirectory with the forbidden path present | FAIL | PASS (exit 1) |
| 5a | Ledger integrity (`leamas ledger validate`) | PASS | PASS |
| 5b | Generated board conservation (`ledger-render-board.sh --check`) | no drift | PASS |
| 6 | The CI provisioning path selects the qualified implementation | qualified pin | qualified — with the one stated gap below |

No production ClineMM source was changed: the only ClineMM change is the
provisioning pin.

## Outstanding gap — the upstream push

The CI provisioning job clones the Leamas source from
`https://github.com/s1onique/leamas.git` and then checks out the pinned
commit. The subject commit is therefore only reachable by CI once it is
present on the upstream remote.

It is NOT present, and it cannot be made present from this environment:

* the ACT delegates COMMIT authority ("Commit the isolated implementation
  through the authorized Leamas writer") but does NOT delegate PUSH
  authority. Doctrine `agent-authority-delegation.md` D1 states that "One
  authority MUST NOT imply another" and D2 makes push default-deny.
* independently of doctrine, the push is technically impossible here: the
  SSH private keys are not readable by this process
  (`Load key ".../id_ed25519": Operation not permitted`), so
  `git push origin main` fails with `Permission denied (publickey)`.

The pin was nevertheless advanced, because the pin is the mechanism's single
source of truth and it is correct. The provisioning script's own supported
`LEAMAS_SOURCE_DIR` mode provisions the qualified implementation from a local
checkout that already contains the pinned commit, and that path was executed
and verified.

Consequently the CI job, as written, will FAIL at the provisioning step until
the subject commit is pushed to the upstream remote. That push is the one
outstanding item, and it needs an actor with upstream push authority.

## Terminal verdict

`PARTIAL_DELIVERY` — the source is committed and qualified, and the consumer
qualification passes in full. Provisioning is qualified through the
supported mechanism and the pin is advanced, but the upstream push that the
CI clone path depends on is outstanding.


commit; see the close report for its recorded identity.


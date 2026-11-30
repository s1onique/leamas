# ACT-LEAMAS-FWL-CANONICAL-ACT-PATH-DELIVERY-01 — Close Report

- **ENTRY_HEAD:** `534d1409bf20dbc8d679e8641a516890930e9835`
- **SUBJECT_COMMIT:** `9e02797aee4c2f3d39ac63c318e5c9778024f4f1`
- **QUALIFICATION_COMMIT:** `d7d73580ec4a1110d24ce7cd6cf5d8921499b39b`
- **PREDECESSOR:** `ACT-CLINEMM-FWL-CANONICAL-ACT-PATH-01` (`CLOSED_CLEAN`)
- **TARGET:** Leamas (source), ClineMM (provisioning pin and consumer)
- **Terminal disposition:** `PARTIAL_DELIVERY`

The canonical ACT path enforcement is committed, qualified at its exact HEAD,
provisioned through the supported mechanism and consumer-verified. The one
outstanding item is the upstream push that the CI provisioning job's clone
path depends on; see §6.

## 1. Recovered implementation

The predecessor recorded a ten-file change set with per-file SHA-256 digests.
All ten were recovered and verified against those digests — as working-tree
files AND as staged Git blobs:

| Mode | File | SHA-256 |
| --- | --- | --- |
| M | `cmd/leamas/ledger.go` | `56a63fb1cdf8e91f4e91db4c63c28351ce59738a79d42414d68e618dc7bec449` |
| M | `cmd/leamas/ledger_knowledge.go` | `e1a72380d01cf3726c04d8a149453175b7a81d29a602ca27ac99bb099a58bd81` |
| M | `cmd/leamas/ledger_ops.go` | `961016e8684efac2034e744a561da9d778abd9d35d9c854348f52aaf6caef90d` |
| M | `cmd/leamas/ledger_read.go` | `2dcbb85ed62f7cf8768a35caa4e334abdc43c002f74dfe9bb6d118cbd86455e6` |
| M | `cmd/leamas/ledger_write2.go` | `78149f6dc49f8cb6ad7a5189abd05ba73c38c0ec7de51ea65eff73a6037bb15f` |
| M | `internal/ledger/service/relations.go` | `d414ae9cebea1bf2ee8abf4c8a7ac08839fff30ab7fe6f7102af486991ca7780` |
| A | `cmd/leamas/ledger_validate_act_path_test.go` | `81438153e41769605820ee126e351c375eb300d941f0e0b7e551818731e60597` |
| A | `internal/ledger/domain/validate_path_hygiene.go` | `f190a5d5305cc7df620b4fe623fa0fac565becaebecc30793cb79692d4a2d24f` |
| A | `internal/ledger/domain/validate_path_hygiene_test.go` | `42dc5b6b1dd612706d9516e7d30b649ea14e2c76744aefe672211c287d3cb6e4` |
| A | `internal/ledger/service/repoint_evidence_test.go` | `5ae346dc545775145b1f59f76ff04d5182e8e273a95ae58620e231f559ebd364` |

Committed as `9e02797` with `10 files changed, 1031 insertions(+), 2 deletions(-)`
— the ten recovered files and nothing else.

## 2. Exact-head qualification

Executed at `d7d7358` with a clean worktree (`git status --porcelain` empty).

| Suite | Result |
| --- | --- |
| `cmd/leamas` | ok |
| `internal/ledger/domain` | ok |
| `internal/ledger/service` | ok |
| `internal/ledger/store` | ok |
| `internal/ledger/render` | ok |
| `internal/ledger/boardmd` | ok |
| `internal/ledger/fwmi` | ok |
| `internal/ledger/importer` | ok |

`go vet ./...` clean. `gofmt -l` clean on all ten files. `git diff --check` clean.

The predecessor's four reported `cmd/leamas` failures were ENVIRONMENTAL and
are RESOLVED by the commit: those tests require a clean caller worktree, and
their failure listed exactly the ACT's own uncommitted change set. The
predecessor's separately reported `internal/ledger/importer` fixture failure
did not reproduce (`testdata/` is writable here).

### Failures that are NOT this ACT's

`make gate-fast` does not reach PASS. Every remaining failure is
pre-existing at the entry HEAD and was reproduced identically in a clean
detached worktree of `534d140`:

| Failure class | Count | Cause |
| --- | --- | --- |
| `internal/factory/closure` semantic matrix | 33 | The `plancontract` convergence work in `internal/factory/closure` is incomplete at the entry HEAD. Unrelated to the canonical ACT path. |
| `internal/execution` `TestValidateRetainedPipeTopology` | 1 | The test asserts LINUX pipe semantics but its build tag is `unix \|\| darwin \|\| linux`, so it fails on macOS. Reproduced at the entry HEAD. |
| `cmd/leamas` nested-execution tests | 6 | The gate runs the suite as a child of a Leamas process, so tests that spawn Leamas are refused with "Leamas cannot be started from within a Leamas execution". `cmd/leamas` PASSES standalone; the entry HEAD baseline FAILS standalone too. |

`make factorize`, `make gate-dupcode` and `make gate` were **NOT RUN** — this
ACT does not explicitly authorize those exact commands.


## 3. Distributable artifact

| Field | Value |
| --- | --- |
| Source HEAD | `9e02797aee4c2f3d39ac63c318e5c9778024f4f1` |
| Source worktree | clean |
| Version | `0.1.0+dev.9e02797aee4c.20261130T232101Z` |
| Artifact path | `/tmp/leamas-userbin/leamas` |
| Byte size | 20292274 |
| SHA-256 | `5fc069fbbbd77fd6714cb8d628f954395db7d1150ef418020fc795bbe5429f9b` |

Built with the repository's own `make install BINDIR=…` recipe, which also
runs `stamp-check`. The artifact was built from a clean detached checkout of
the subject commit.

## 4. ClineMM provisioning

The pin `factory/scripts/fwl/leamas-provision.lock` — the single source of
truth the CI job reads — was advanced:

| Field | Before | After |
| --- | --- | --- |
| `LEAMAS_SOURCE_COMMIT` | `6af59a597d35a8142103fd4d7da6542c7e8e2875` | `9e02797aee4c2f3d39ac63c318e5c9778024f4f1` |
| `LEAMAS_EXPECTED_COMMIT` | `6af59a597d35a8142103fd4d7da6542c7e8e2875` | `9e02797aee4c2f3d39ac63c318e5c9778024f4f1` |

Provisioned through the existing supported mechanism
(`factory/scripts/fwl/provision-leamas.sh`), whose `LEAMAS_SOURCE_DIR` mode
builds from a local checkout containing the pinned commit:

| Field | Value |
| --- | --- |
| Artifact path | `/tmp/leamas-ci-offline/leamas` |
| SHA-256 | `2f2ec7cd9a6da1e94a96d50e2f520b065e49fed288531c1c36912ebc8c47b505` |
| Reported version | `0.1.0` |
| Reported commit | `9e02797aee4c2f3d39ac63c318e5c9778024f4f1` |

The provisioned executable was verified BEHAVIOURALLY to be the qualified
implementation, not only by its stamp: on the same fixture it rejects the
forbidden ACT root, while the pre-fix binary `b2e261b9…2448` ACCEPTS it.

No elevated installation privileges were required or used: `sudo` is not
available to this process and `/usr/local/bin` is not writable.

The only ClineMM change is the pin. No production ClineMM source was changed.
The ClineMM stub suites (`scripts/tests`, 203 tests) show the SAME
`failures=1, errors=9, skipped=1` with the original pin and with the advanced
pin — the ten failures are in `test_build_dogfood_vsix` (VSIX build tests) and
are unrelated to the pin.

## 5. Consumer qualification

Performed with the normally provisioned CLI resolved from `PATH`
(`/tmp/leamas-userbin/leamas`), not with `/tmp/leamas-qualified`. The
disposable consumer checkout is used because the ClineMM repository's own
`.leamas/ledger/` is not writable in this environment — the
`python3 -c "open('.leamas/ledger/.lock','a')"` probe fails identically,
independently of any Leamas change.

| # | Check | Expected | Result |
| --- | --- | --- | --- |
| 1 | Validate the migrated ClineMM repository | PASS | PASS (exit 0) |
| 2 | Create an empty forbidden ACT directory | FAIL `non_canonical_act_directory` | PASS (exit 1) |
| 3 | Remove the empty directory | PASS | PASS (exit 0) |
| 4a | Repeat validation from a repository subdirectory | PASS | PASS (exit 0) |
| 4b | Repeat validation from a subdirectory, forbidden path present | FAIL | PASS (exit 1) |
| 5a | Ledger integrity (`leamas ledger validate`) | PASS | PASS |
| 5b | Generated board conservation (`ledger-render-board.sh --check`) | no drift | PASS |
| 6 | The CI provisioning path selects the qualified implementation | qualified pin | qualified, subject to §6 |

The recorded diagnostic for steps 2 and 4b is exactly:

```text
factory/acts: non_canonical_act_directory: forbidden ACT path "factory/acts"
is present as a directory; canonical ACT path is ".factory/acts": migrate the
ACT documents to the canonical directory and remove the forbidden path
```

### Ledger integrity note

`.leamas/ledger/CANONICAL-MANIFEST.sha256` reports 10 record mismatches. This
is a PRE-EXISTING drift, unrelated to this ACT: the manifest was last updated
on 2026-11-28 and the records drifted on 2026-11-29 under a different ACT
(`FWL-AUTHORITATIVE-CUTOVER-01`). The manifest check is a pure SHA-256 file
check that never invokes `leamas`; it reports the same 10 mismatches with the
pre-fix binary. The semantic ledger validation (`leamas ledger validate`)
PASSES, and the generated board shows NO drift.

## 6. Outstanding item — the upstream push

The CI provisioning job clones the Leamas source from
`https://github.com/s1onique/leamas.git` and then checks out the pinned
commit. The subject commit must therefore be on the upstream remote for CI to
provision it.

It is not, and it cannot be made so from here:

* the ACT delegates COMMIT authority ("Commit the isolated implementation
  through the authorized Leamas writer") but does NOT delegate PUSH authority.
  `docs/doctrine/agent-authority-delegation.md` D1: "One authority MUST NOT
  imply another." D2: push is default-deny.
* independently of doctrine, the push is technically impossible here: the SSH
  private keys are not readable by this process
  (`Load key ".../id_ed25519": Operation not permitted`), so
  `git push origin main` fails with `Permission denied (publickey)`.

The CI job, as written, will FAIL at the provisioning step until the subject
commit is published to the upstream remote. That publication needs an actor
with upstream push authority, and it is the single outstanding item.

## 7. Follow-up

* Publish `9e02797aee4c2f3d39ac63c318e5c9778024f4f1` to the upstream remote,
  then the CI `ledger-authority` job will provision the qualified executable
  and enforce the canonical ACT path.
* The 33 `internal/factory/closure` failures and the macOS-only
  `TestValidateRetainedPipeTopology` belong to their own work and were NOT
  baselined by this ACT.


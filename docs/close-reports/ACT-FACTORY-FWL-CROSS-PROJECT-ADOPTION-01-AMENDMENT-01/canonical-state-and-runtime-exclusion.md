# FWL-02 Criterion 2 Evidence: canonical ledger state and runtime exclusion

Durable replacement for the ephemeral artifact
`build/fwl-adoption/criterion-canonical-state.md`.

ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-01, W4.

The original artifact lived under `build/`, which the repository ignores.
It therefore existed only in the development checkout: a fresh clone carried
the canonical EVIDENCE METADATA but not the ARTIFACT BYTES. The evidence was
therefore registered against an artifact that no consumer could obtain.

This artifact is the DURABLE REPLACEMENT. It is tracked by Git and is
therefore present in every fresh clone.

## CANONICAL LEDGER RECORDS (tracked)

The canonical records are version-controlled engineering state. The
runtime advisory lock file is the only runtime artifact under the ledger
root, and it is excluded.

```text
.leamas/ledger/meta.json
.leamas/ledger/acts/ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01.json
.leamas/ledger/epics/EPIC-LEAMAS-FACTORY-EVOLUTION.json
.leamas/ledger/epics/EPIC-LEAMAS-GATE-SUMMARY-SCHEMA-V2-ADOPTION01.json
.leamas/ledger/evidence/EV-FWL02-CANONICAL-STATE.json
.leamas/ledger/evidence/EV-FWL02-REUSE-BOUNDARY.json
.leamas/ledger/evidence/EV-FWL06A-ADOPTION-QUALIFICATION.json
.leamas/ledger/items/EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-01.json
.leamas/ledger/items/EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-02.json
.leamas/ledger/items/EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-03.json
.leamas/ledger/items/EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-04.json
.leamas/ledger/items/EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-05.json
.leamas/ledger/items/EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-06.json
.leamas/ledger/items/EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-06A.json
.leamas/ledger/items/EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-06B.json
.leamas/ledger/items/EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-06C.json
.leamas/ledger/items/EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-07.json
.leamas/ledger/items/EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-08.json
.leamas/ledger/items/EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-09.json
.leamas/ledger/items/EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-10.json
.leamas/ledger/items/EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-11.json
.leamas/ledger/items/EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-12.json
.leamas/ledger/items/EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-13.json
.leamas/ledger/items/EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-14.json
.leamas/ledger/items/EPIC-LEAMAS-GATE-SUMMARY-SCHEMA-V2-ADOPTION01__CLI01.json
.leamas/ledger/items/EPIC-LEAMAS-GATE-SUMMARY-SCHEMA-V2-ADOPTION01__CONFORMANCE01.json
.leamas/ledger/items/EPIC-LEAMAS-GATE-SUMMARY-SCHEMA-V2-ADOPTION01__DIGEST01.json
.leamas/ledger/items/EPIC-LEAMAS-GATE-SUMMARY-SCHEMA-V2-ADOPTION01__DOGFOOD01.json
.leamas/ledger/items/EPIC-LEAMAS-GATE-SUMMARY-SCHEMA-V2-ADOPTION01__RELEASE01.json
```

## RUNTIME ARTIFACT (excluded)

```text
.gitignore:/.leamas/ledger/.lock    .leamas/ledger/.lock
```

The advisory lock file is a RUNTIME artifact. It exists whenever the ledger
is used, it is ignored by Git, and it is absent from the Git index and from
the committed tree. The canonical records are tracked.

## REPRODUCIBILITY

The artifact list is reproduced by:

```bash
git ls-files .leamas/ledger
git check-ignore -v .leamas/ledger/.lock
git ls-files --error-unmatch .leamas/ledger/meta.json
```

The first command lists the tracked canonical records, the second proves
the runtime artifact is ignored, and the third proves a canonical record is
tracked. A fresh clone reproduces the same list from the same commit.

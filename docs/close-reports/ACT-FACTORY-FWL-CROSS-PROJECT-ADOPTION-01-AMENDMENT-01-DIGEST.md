# Range Digest — ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-01

This document is a **DIFFSTAT** of the committed range: the commit list, the
file list and the per-file line-change stat. It is NOT a full patch digest:
it carries no patch bodies and no file contents.

```text
RANGE=f65dbb08665ffb44b18ba30dcf9d4222b4751fcf..HEAD
ENTRY_HEAD=f65dbb08665ffb44b18ba30dcf9d4222b4751fcf
COMMITS=4
```

## Commits

```text
bc3cd43bde725c2b7907ede1fc1a68f053c626d4 docs(ledger): repair the adoption contract, the identity map and the reconnaissance claims
ee963cff53091d2e70064b8aabdcbcc55496fa87 fix(ledger): register the durable adoption evidence and correct the acceptance
9b89e9d024985d3345c4e8affe07f54d32d487a2 docs(ledger): add the durable adoption evidence artifacts
607c782f89804346b31a5de67041da392058cbe4 fix(ledger): qualify the adoption authority, evidence availability and metadata boundary
```

## Files

```text
A	.leamas/ledger/evidence/EV-FWL02-CANONICAL-STATE-DURABLE.json
M	.leamas/ledger/evidence/EV-FWL02-CANONICAL-STATE.json
M	.leamas/ledger/evidence/EV-FWL02-REUSE-BOUNDARY.json
A	.leamas/ledger/evidence/EV-FWL06A-ADOPTION-QUALIFICATION-DURABLE.json
M	.leamas/ledger/evidence/EV-FWL06A-ADOPTION-QUALIFICATION.json
M	.leamas/ledger/items/EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-02.json
M	.leamas/ledger/items/EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-03.json
A	.leamas/ledger/items/EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-10.json
A	.leamas/ledger/items/EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-11.json
A	.leamas/ledger/items/EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-12.json
A	cmd/leamas/ledger_adoption_controls_correction_test.go
A	cmd/leamas/ledger_adoption_reconciliation_test.go
A	cmd/leamas/ledger_dependency_authority_test.go
M	cmd/leamas/ledger_read.go
A	docs/close-reports/ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-01/adoption-qualification.md
A	docs/close-reports/ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-01/canonical-state-and-runtime-exclusion.md
A	docs/close-reports/ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-01/reuse-boundary-declaration.md
A	docs/factory/fwl-closure-reconnaissance-corrections.md
A	docs/factory/fwl-dependency-reconciliation.md
A	docs/factory/fwl-supervisory-identity-map.md
M	docs/factory/work-ledger-adoption.md
A	docs/factory/work-ledger-evidence-durability.md
M	internal/ledger/domain/readmodel.go
M	internal/ledger/domain/ready.go
M	internal/ledger/render/bootstrap.go
A	internal/ledger/service/evidence_availability_authority_test.go
M	internal/ledger/store/meta.go
A	internal/ledger/store/meta_strict_test.go
```

## Stat

```text
 .../evidence/EV-FWL02-CANONICAL-STATE-DURABLE.json |  16 ++
 .../ledger/evidence/EV-FWL02-CANONICAL-STATE.json  |   6 +-
 .../ledger/evidence/EV-FWL02-REUSE-BOUNDARY.json   |   6 +-
 .../EV-FWL06A-ADOPTION-QUALIFICATION-DURABLE.json  |  16 ++
 .../evidence/EV-FWL06A-ADOPTION-QUALIFICATION.json |   6 +-
 .../EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-02.json     |  24 +-
 .../EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-03.json     |   9 +-
 .../EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-10.json     |  24 ++
 .../EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-11.json     |  17 ++
 .../EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-12.json     |  17 ++
 .../ledger_adoption_controls_correction_test.go    | 245 +++++++++++++++++++
 cmd/leamas/ledger_adoption_reconciliation_test.go  | 180 ++++++++++++++
 cmd/leamas/ledger_dependency_authority_test.go     | 189 +++++++++++++++
 cmd/leamas/ledger_read.go                          |  12 +-
 .../adoption-qualification.md                      |  71 ++++++
 .../canonical-state-and-runtime-exclusion.md       |  76 ++++++
 .../reuse-boundary-declaration.md                  |  55 +++++
 .../fwl-closure-reconnaissance-corrections.md      | 114 +++++++++
 docs/factory/fwl-dependency-reconciliation.md      | 115 +++++++++
 docs/factory/fwl-supervisory-identity-map.md       | 166 +++++++++++++
 docs/factory/work-ledger-adoption.md               | 145 ++++++++---
 docs/factory/work-ledger-evidence-durability.md    |  75 ++++++
 internal/ledger/domain/readmodel.go                |  20 +-
 internal/ledger/domain/ready.go                    | 118 ++++++++-
 internal/ledger/render/bootstrap.go                |  10 +-
 .../evidence_availability_authority_test.go        | 270 +++++++++++++++++++++
 internal/ledger/store/meta.go                      | 135 +++++++++++
 internal/ledger/store/meta_strict_test.go          | 154 ++++++++++++
 28 files changed, 2232 insertions(+), 59 deletions(-)
```

# Range Digest — ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-02

This document is a **DIFFSTAT** of the committed range: the commit list, the
file list and the per-file line-change stat. It is NOT a full patch digest:
it carries no patch bodies and no file contents.

```text
RANGE=9d4eff716dd7041fda1ae9d3a770a60cc96494cd..HEAD
ENTRY_HEAD=9d4eff716dd7041fda1ae9d3a770a60cc96494cd
COMMITS=6
```

## Commits

```text
9a767ff38288a7859a7a5f4bb90fb55efbfd2a92 docs(ledger): describe the two-leg K-eligibility witness and refresh the range digest
b6c341ef2bfa03359ebaa44fbe4c11844743d13a fix(ledger): keep the K-eligibility witness meaningful after L is accepted
d37b8ec2c61ed48403e95051e136adf0a5da8b6f docs(ledger): refresh the amendment-02 range digest for the final committed range
167a579eaa6f63483a48a1b485a5105f0f26bc99 fix(ledger): let a recorded ACT disposition be corrected natively
fe6d769e9d50a362e40255e77666cd3ac9314d07 fix(ledger): accept the local adoption authority and record the amendment-02 disposition
d59e3f398e291e9530b2f0363a905e02e5a637d6 fix(ledger): converge the local adoption authority and qualify the controlled pilot
```

## Files

```text
A	.leamas/ledger/acts/ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-02.json
A	.leamas/ledger/evidence/EV-FWL06A-ADOPTION-QUALIFICATION-BOUND-V2.json
A	.leamas/ledger/evidence/EV-FWL06A-ADOPTION-QUALIFICATION-BOUND.json
M	.leamas/ledger/evidence/EV-FWL06A-ADOPTION-QUALIFICATION-DURABLE.json
M	.leamas/ledger/items/EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-02.json
M	.leamas/ledger/items/EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-03.json
M	.leamas/ledger/items/EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-06B.json
M	.leamas/ledger/items/EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-06C.json
M	.leamas/ledger/items/EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-11.json
M	.leamas/ledger/items/EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-12.json
A	.leamas/ledger/items/EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-16.json
A	cmd/leamas/ledger_adoption_authority_test.go
A	cmd/leamas/ledger_adoption_procedure_test.go
M	cmd/leamas/ledger_read.go
M	cmd/leamas/ledger_write.go
M	cmd/leamas/ledger_write2.go
M	docs/close-reports/ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-01-DIGEST.md
M	docs/close-reports/ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-01/adoption-qualification.md
A	docs/close-reports/ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-02-DIGEST.md
A	docs/close-reports/ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-02.md
M	docs/close-reports/ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01.md
M	docs/factory/fwl-dependency-reconciliation.md
M	docs/factory/fwl-supervisory-identity-map.md
A	docs/factory/work-ledger-adoption-procedure.md
M	docs/factory/work-ledger-adoption.md
A	internal/ledger/domain/act_record.go
A	internal/ledger/domain/authority.go
M	internal/ledger/domain/compare.go
A	internal/ledger/domain/evidence_record.go
M	internal/ledger/domain/readmodel.go
M	internal/ledger/domain/ready.go
M	internal/ledger/domain/records.go
M	internal/ledger/render/render.go
M	internal/ledger/service/archive.go
A	internal/ledger/service/authority_consistency_test.go
A	internal/ledger/service/authority_fixture_test.go
M	internal/ledger/service/lifecycle.go
A	internal/ledger/service/reconciliation.go
A	internal/ledger/service/reconciliation_attribution_test.go
M	internal/ledger/service/relations.go
M	internal/ledger/service/service.go
M	internal/ledger/store/meta.go
A	internal/ledger/store/meta_alias_test.go
```

## Stat

```text
 ...FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-02.json |  19 ++
 .../EV-FWL06A-ADOPTION-QUALIFICATION-BOUND-V2.json |  17 +
 .../EV-FWL06A-ADOPTION-QUALIFICATION-BOUND.json    |  16 +
 .../EV-FWL06A-ADOPTION-QUALIFICATION-DURABLE.json  |   7 +-
 .../EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-02.json     |  23 +-
 .../EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-03.json     |  13 +-
 .../EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-06B.json    |  13 +-
 .../EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-06C.json    |   8 +-
 .../EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-11.json     |   8 +-
 .../EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-12.json     |   8 +-
 .../EPIC-LEAMAS-FACTORY-EVOLUTION__FWL-16.json     |  25 ++
 cmd/leamas/ledger_adoption_authority_test.go       | 283 ++++++++++++++++
 cmd/leamas/ledger_adoption_procedure_test.go       | 233 +++++++++++++
 cmd/leamas/ledger_read.go                          |  50 ++-
 cmd/leamas/ledger_write.go                         |   8 +-
 cmd/leamas/ledger_write2.go                        |  28 +-
 ...ROSS-PROJECT-ADOPTION-01-AMENDMENT-01-DIGEST.md |   4 +
 .../adoption-qualification.md                      |  38 ++-
 ...ROSS-PROJECT-ADOPTION-01-AMENDMENT-02-DIGEST.md | 118 +++++++
 ...Y-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-02.md | 303 +++++++++++++++++
 .../ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01.md   | 362 ++-------------------
 docs/factory/fwl-dependency-reconciliation.md      | 126 +++++--
 docs/factory/fwl-supervisory-identity-map.md       | 163 +++++-----
 docs/factory/work-ledger-adoption-procedure.md     | 158 +++++++++
 docs/factory/work-ledger-adoption.md               |  54 +--
 internal/ledger/domain/act_record.go               |  72 ++++
 internal/ledger/domain/authority.go                | 136 ++++++++
 internal/ledger/domain/compare.go                  |   1 +
 internal/ledger/domain/evidence_record.go          |  77 +++++
 internal/ledger/domain/readmodel.go                |  37 ++-
 internal/ledger/domain/ready.go                    | 145 +++++----
 internal/ledger/domain/records.go                  | 116 -------
 internal/ledger/render/render.go                   |  41 ++-
 internal/ledger/service/archive.go                 |   8 +
 .../ledger/service/authority_consistency_test.go   | 272 ++++++++++++++++
 internal/ledger/service/authority_fixture_test.go  | 187 +++++++++++
 internal/ledger/service/lifecycle.go               |  16 +
 internal/ledger/service/reconciliation.go          | 207 ++++++++++++
 .../service/reconciliation_attribution_test.go     | 113 +++++++
 internal/ledger/service/relations.go               |  35 +-
 internal/ledger/service/service.go                 | 119 +------
 internal/ledger/store/meta.go                      |  72 ++++
 internal/ledger/store/meta_alias_test.go           | 171 ++++++++++
 43 files changed, 3050 insertions(+), 860 deletions(-)
```

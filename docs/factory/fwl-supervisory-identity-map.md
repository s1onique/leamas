# FWL Supervisory-to-Native Identity Map

ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-01, W2.

The supervisory inventory of the Factory Work Ledger evolution carried 14
top-level objectives and three adoption sub-obligations. The native ledger
holds a DIFFERENT set of identities, adopted through the importer before the
adoption contract was published.

This document is the EXPLICIT mapping from a supervisory identity to its
fully qualified native identity. It exists because the parent ACT reported
"0 dropped" obligations while three supervisory objectives had no native
representation at all.

Numeric suffix equality is NOT a reconciliation criterion. The mapping below
is by ENGINEERING INTENT.

## 1. The supervisory inventory

| Supervisory | Intent |
|-------------|--------|
| FWL-01 | deterministic ledger foundation |
| FWL-02 | historical migration and interchange |
| FWL-03 | operational mutation safety |
| FWL-04 | independent agent continuity |
| FWL-05 | authoritative cutover |
| FWL-06 | standard cross-project adoption |
| FWL-06.A | Leamas self-hosted adoption |
| FWL-06.B | independent Kurchatov adoption |
| FWL-06.C | portable adoption-contract acceptance |
| FWL-07 | native ACT closure integration |
| FWL-08 | evidence and criterion ergonomics |
| FWL-09 | continuation context efficiency |
| FWL-10 | multi-worktree and merge safety |
| FWL-11 | cross-repository references, deferred |
| FWL-12 | MCP and human-facing interfaces, deferred |
| FWL-13 | schema evolution and compatibility |
| FWL-14 | productivity qualification |

## 2. The native inventory

| Native identity | Title |
|-----------------|-------|
| `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-01` | Factory Work Ledger: deterministic ledger implementation |
| `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-02` | FWL evolution: self-hosting adoption in Leamas |
| `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-03` | FWL evolution: cross-project portability qualification |
| `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-04` | FWL evolution: distributed coordination safety |
| `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-05` | FWL evolution: operational overhead measurement |
| `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-06` | FWL evolution: minimal reusable adoption contract |
| `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-06A` | FWL-06.A: qualify minimal reusable adoption through self-hosting |
| `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-06B` | FWL-06.B: qualify adoption in an independent consumer repository |
| `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-06C` | FWL-06.C: qualify cross-project portability |
| `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-07` | FWL evolution: closure path integration reconnaissance |
| `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-08` | FWL evolution: observed operational friction |
| `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-09` | FWL evolution: context-efficiency baseline |
| `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-13` | FWL evolution: compatibility blockers |
| `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-14` | FWL evolution: productivity measurement without a telemetry platform |

## 3. The mapping

A supervisory identity that has NO native counterpart is MAPPED to the
native identity that carries the same engineering intent, or it is recorded
as UNMAPPED with an explicit reconciliation record. It is never silently
dropped and never silently renumbered.

| Supervisory | Native identity | Reconciliation |
|-------------|-----------------|---------------|
| FWL-01 | `.../FWL-01` | DIRECT |
| FWL-02 | `.../FWL-06` | RECONCILED |
| FWL-03 | `.../FWL-03` | RECONCILED |
| FWL-04 | `.../FWL-04` | DIRECT |
| FWL-05 | `.../FWL-02` | RECONCILED |
| FWL-06 | `.../FWL-06` | DIRECT |
| FWL-06.A | `.../FWL-06A` | DIRECT |
| FWL-06.B | `.../FWL-06B` | DIRECT |
| FWL-06.C | `.../FWL-06C` | DIRECT |
| FWL-07 | `.../FWL-07` | DIRECT |
| FWL-08 | `.../FWL-08` | RECONCILED |
| FWL-09 | `.../FWL-09` | DIRECT |
| FWL-10 | `.../FWL-10` | CREATED |
| FWL-11 | `.../FWL-11` | CREATED |
| FWL-12 | `.../FWL-12` | CREATED |
| FWL-13 | `.../FWL-13` | DIRECT |
| FWL-14 | `.../FWL-14` | DIRECT |

### Rationale per reconciled and created mapping

- **FWL-01 → FWL-01** — deterministic ledger foundation.
- **FWL-02 → FWL-06** — historical migration and interchange are the
  ADOPTION CONTRACT's own history surface. The machinery is conserved by
  `internal/ledger/importer` and `internal/ledger/fwmi`, and by the
  migration and interchange documents.
- **FWL-03 → FWL-03** — operational mutation safety is answered by the
  qualified transaction semantics in `internal/ledger/store/txn*.go` and
  by `docs/factory/work-ledger-operational-safety.md`. The native record's
  title names the portability question it now carries.
- **FWL-04 → FWL-04** — independent agent continuity is the native
  distributed coordination safety spike.
- **FWL-05 → FWL-02** — the authoritative cutover is the ADOPTION ITSELF.
  The cutover from the ad-hoc board to the native ledger is `FWL-02`, and
  the parent ACT performed it.
- **FWL-06 → FWL-06** — standard cross-project adoption is the minimal
  reusable adoption contract.
- **FWL-06.A → FWL-06A** — Leamas self-hosted adoption.
- **FWL-06.B → FWL-06B** — independent Kurchatov adoption.
- **FWL-06.C → FWL-06C** — portable adoption-contract acceptance.
- **FWL-07 → FWL-07** — native ACT closure integration.
- **FWL-08 → FWL-08** — evidence and criterion ergonomics live in the
  OBSERVED OPERATIONAL FRICTION record.
- **FWL-09 → FWL-09** — continuation context efficiency.
- **FWL-10 → FWL-10** — multi-worktree and merge safety had NO native
  record. It is recovered as a new native obligation.
- **FWL-11 → FWL-11** — cross-repository references had NO native record.
  It is recovered as a new native obligation, scope-qualified as deferred.
- **FWL-12 → FWL-12** — MCP and human-facing interfaces had NO native
  record. It is recovered as a new native obligation, scope-qualified as
  deferred.
- **FWL-13 → FWL-13** — schema evolution and compatibility is the native
  compatibility blockers record: the blockers ARE the schema-compatibility
  surface.
- **FWL-14 → FWL-14** — productivity qualification.

## 4. Why the suffix does not decide

The native inventory was adopted from a different source board. Its local
identities were assigned by that board, not by the supervisory inventory.
The following pairs share a suffix and DO NOT share an intent:

| Pair | Why it is not the same obligation |
|------|-------------------------------------|
| supervisory FWL-02 / native FWL-02 | Supervisory FWL-02 is migration and interchange; native FWL-02 is the self-hosting adoption. The native FWL-02 is the supervisory FWL-05 cutover. |
| supervisory FWL-03 / native FWL-03 | Supervisory FWL-03 is operational mutation safety; native FWL-03 is the cross-project portability qualification. |
| supervisory FWL-05 / native FWL-05 | Supervisory FWL-05 is the authoritative cutover; native FWL-05 is the operational overhead measurement. |
| supervisory FWL-13 / native FWL-13 | Supervisory FWL-13 is schema evolution and compatibility; native FWL-13 is the compatibility blockers record, which is the schema-compatibility surface. |

Only a suffix coincidence would have hidden these. The mapping is therefore
stated by INTENT and is auditable against the native titles in §2.

## 5. Conservations

For every mapping above, the following are conserved:

- **Engineering intent**: the mapping is stated by intent, not by suffix.
- **Scope**: the native record's own scope is unchanged by this document.
- **Acceptance criteria**: no native criterion was edited to make an
  inadequate evidence record appear sufficient.
- **Priority**: no native priority was changed by this document.
- **Historical disposition**: no native record was renamed, repurposed or
  deleted. The `FWL-02` acceptance history and the parent ACT execution
  record are conserved.
- **Dependencies**: the dependency reconciliation is recorded in
  `docs/factory/fwl-dependency-reconciliation.md`.
- **Outstanding work**: the three recovered obligations (`FWL-10`,
  `FWL-11`, `FWL-12`) are LIVE native records, not documentation.
- **Source provenance**: the recovered records carry an explicit
  `provenance` block naming this ACT as the source of the recovery.

## 6. Historical qualification scope

The ClineMM board carried historical qualifications. Those qualifications
remain SCOPE-QUALIFIED: they were qualified for the historical board, not
for the native ledger's obligations. No native acceptance evidence was
fabricated for them.

The recovered obligations `FWL-10`, `FWL-11` and `FWL-12` are OPEN with
PENDING acceptance. They carry no evidence and no acceptance decision.

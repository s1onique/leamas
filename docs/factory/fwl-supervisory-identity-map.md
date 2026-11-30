# FWL Supervisory-to-Native Identity Map

ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-01, W2.
ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-02, W2.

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

## 1. Relationship classifications

Every supervisory objective is classified against its native counterpart with
exactly one of these relationships. A classification is a claim about the
ENGINEERING INTENT, never about the suffix.

| Classification | Meaning |
|----------------|---------|
| `EQUIVALENT` | The native record carries the same obligation, unqualified. |
| `PARTIAL` | The native record carries PART of the obligation. The remainder is stated explicitly below and is either retained elsewhere or named as a gap. |
| `RELATED` | The native record is adjacent engineering, not the same obligation. Neither satisfies the other. |
| `HISTORICAL` | The objective was qualified against the historical board for the historical repository scope. It is not re-created as a new executable task. |
| `UNMAPPED` | No native record carries the obligation. It is either recovered as a native obligation or explicitly recorded as a gap. |

## 2. The supervisory inventory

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

## 3. The native inventory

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
| `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-10` | FWL evolution: multi-worktree and merge safety |
| `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-11` | FWL evolution: cross-repository references (deferred) |
| `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-12` | FWL evolution: MCP and human-facing interfaces (deferred) |
| `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-13` | FWL evolution: compatibility blockers |
| `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-14` | FWL evolution: productivity measurement without a telemetry platform |
| `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-15` | FWL evolution: pre-existing closure and execution verification failures |
| `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-16` | FWL evolution: widen the portable adoption contract to a second independent consumer repository |

## 4. The mapping

| Supervisory | Native identity | Relationship | Note |
|-------------|-----------------|--------------|------|
| FWL-01 | `.../FWL-01` | `EQUIVALENT` | Deterministic ledger foundation. |
| FWL-02 | `.../FWL-06` | `PARTIAL` | The reusable adoption contract carries the REUSABLE surface of migration and interchange. The historical migration ITSELF is `HISTORICAL` — see section 5. |
| FWL-03 | `.../FWL-05`, `.../FWL-03` | `PARTIAL` | Mutation safety is qualified by the transaction semantics; native `FWL-05` carries its measurement. Native `FWL-03` carries portability, NOT mutation safety. |
| FWL-04 | `.../FWL-04` | `RELATED` | Independent agent continuity and distributed coordination safety are ADJACENT, not identical. Neither satisfies the other. |
| FWL-05 | `.../FWL-02` | `HISTORICAL` | The authoritative cutover was executed against the historical board. It is not re-created as a new executable task. |
| FWL-06 | `.../FWL-06` | `EQUIVALENT` | Standard cross-project adoption is the minimal reusable adoption contract. |
| FWL-06.A | `.../FWL-06A` | `EQUIVALENT` | Leamas self-hosted adoption. |
| FWL-06.B | `.../FWL-06B` | `EQUIVALENT` | The controlled independent-consumer qualification. Initially Kurchatov. |
| FWL-06.C | `.../FWL-06C` | `EQUIVALENT` | Portable adoption-contract acceptance. |
| FWL-07 | `.../FWL-07` | `PARTIAL` | The native record carries the RECONNAISSANCE of the closure integration boundary. The closure integration itself is NOT implemented and remains the outstanding engineering intent of this record. |
| FWL-08 | `.../FWL-08` | `PARTIAL` | The native record carries the OBSERVED operational friction. The full ergonomics surface of evidence and criterion handling remains its outstanding intent. |
| FWL-09 | `.../FWL-09` | `PARTIAL` | The native record carries the BASELINE measurement. The continuation-efficiency optimization remains its outstanding intent. |
| FWL-10 | `.../FWL-10` | `EQUIVALENT` | Multi-worktree and merge safety. Recovered as a native obligation. |
| FWL-11 | `.../FWL-11` | `EQUIVALENT` | Cross-repository references. Recovered as a native obligation, in the actual native deferred state. |
| FWL-12 | `.../FWL-12` | `EQUIVALENT` | MCP and human-facing interfaces. Recovered as a native obligation, in the actual native deferred state. |
| FWL-13 | `.../FWL-13` | `PARTIAL` | The native record carries the COMPATIBILITY-BLOCKER ENUMERATION. Schema evolution and compatibility QUALIFICATION is not the same obligation and remains the outstanding intent of this record. |
| FWL-14 | `.../FWL-14` | `PARTIAL` | The native record carries the MEASUREMENT WITHOUT A TELEMETRY PLATFORM. The comparative productivity QUALIFICATION remains its outstanding intent. |
| FWL-15 | `.../FWL-15` | `UNMAPPED` | The supervisory inventory carried no such objective. It is a separate native obligation retained on its own merits, NOT a repair target of this reconciliation. |

## 5. Relationships that are NOT equivalence

The following pairs share a suffix or a title fragment and DO NOT share an
obligation. Claiming equivalence between them would assert that one
qualified result discharges a different obligation.

| Pair | Why they are not the same obligation |
|------|-------------------------------------|
| Historical migration and the reusable adoption contract | A migration is a ONE-TIME conversion of a specific source board. The adoption contract is a REUSABLE interface. See section 5. |
| Operational mutation safety and cross-project portability | Operational mutation safety is a LOCAL concurrency and transaction property. Cross-project portability is a DISTRIBUTION property of the contract. Neither discharges the other. |
| Independent-agent continuity and distributed coordination safety | The first is one agent resuming a scoped obligation; the second is MULTIPLE actors converging. Neither is a qualification of the other. |
| Reconnaissance and implementation | Reconnaissance names the boundary; implementation is the separate engineering work of building the integration. |
| Baseline measurement and optimization | A baseline MEASURES the current surface. An optimization CHANGES it. A measured baseline never discharges the optimization obligation. |
| Compatibility-blocker enumeration and schema-evolution qualification | Enumeration NAMES the unsafe blockers. Qualification EXECUTES the schema-evolution work that removes them. A named blocker is not a removed blocker. |

## 6. Outstanding implementation intent

For each `PARTIAL` relationship above, the native ledger retains the actual
remaining engineering intent as the acceptance criteria of the native record.
The native records are the authoritative statement; this table is the
cross-reference.

| Native record | Retained outstanding intent |
|---------------|------------------------------|
| `FWL-07` | The closure integration boundary is implemented, not only published. |
| `FWL-08` | Evidence and criterion ergonomics are exercised and published as evidence. |
| `FWL-09` | Continuation efficiency is improved against the measured baseline. |
| `FWL-13` | Schema evolution and compatibility are qualified, not only enumerated. |
| `FWL-14` | Comparative productivity is qualified against a comparable baseline. |
| `FWL-06` | The migration/interchange REUSABLE surface is retained; the one-time historical migration stays `HISTORICAL`. |
| `FWL-05` | The operational overhead of the mutation-safe surface is measured. |

## 7. Why the suffix does not decide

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
stated by INTENT and is auditable against the native titles in section 3.

## 8. Conservations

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
- **Outstanding work**: the recovered obligations (`FWL-10`, `FWL-11`,
  `FWL-12`) are LIVE native records, not documentation.
- **Source provenance**: the recovered records carry an explicit
  `provenance` block naming this ACT as the source of the recovery.

## 9. Historical qualification scope

The ClineMM board carried historical qualifications. Those qualifications
remain SCOPE-QUALIFIED: they were qualified for the historical board, not
for the native ledger's obligations. No native acceptance evidence was
fabricated for them.

The recovered obligations `FWL-10`, `FWL-11` and `FWL-12` are LIVE native
records. `FWL-11` and `FWL-12` carry the actual native DEFERRED acceptance
state, not only a deferred title. They carry no evidence and no acceptance
decision.

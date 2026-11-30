# FWL-02 Criterion 3 Evidence: declared reuse boundary

Durable replacement for the ephemeral artifact
`build/fwl-adoption/criterion-reuse-boundary.md`.

ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-01, W1 and W4.

## SCOPE OF THIS EVIDENCE

This artifact records the DECLARED reuse boundary of the adoption contract.
It does NOT establish that an independent consumer repository has adopted
the contract.

The criterion it was associated with — "The adoption contract is reusable by
an independent consumer repository" — was WITHDRAWN from that association
by the native `evidence withdraw` operation, because the artifact itself
records that the independent-consumer qualification is NOT_EXECUTED. The
evidence record and its artifact identity are conserved; only the effective
criterion association was withdrawn.

## THE REUSE BOUNDARY (declared in docs/factory/work-ledger-adoption.md)

| Element | Portable? | Adaptation |
|---------|----------|------------|
| The commands | Yes | None |
| The canonical layout | Yes | None |
| The initialization semantics | Yes | None |
| The runtime exclusion path | Yes | None |
| The skill text | Yes | None |
| The epic and item identities | No | Consumer-defined |
| The agent-context declaration | Partly | The wording is the same; the scope names differ |
| The `.gitignore` entry | Yes | Append, never overwrite |

## PORTABILITY DISPOSITION

```text
PORTABLE_UNTIL_QUALIFIED=NOT_QUALIFIED
INDEPENDENT_CONSUMER_ADOPTION=NOT_EXECUTED
NEXT_ADOPTION_TARGET=Kurchatov
```

The independent-consumer qualification is FWL-06.B and is NOT_EXECUTED in
this ACT and in the parent ACT.

## WHERE THE QUALIFICATION LIVES

The qualification of independent consumer reuse is the native obligation
`EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-06B`. It is OPEN with PENDING acceptance
and it carries no evidence. The portable-contract acceptance that depends
on it is `EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-06C`, which is blocked by
FWL-06.B.

No additional independent consumer repository is required by this evidence:
the ACT retains the ORIGINAL thread definition of FWL-06.C and does not
silently require a second consumer repository.

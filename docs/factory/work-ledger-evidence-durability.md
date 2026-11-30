# Factory Work Ledger — Evidence Durability and Current Availability

Companion to [work-ledger-adoption.md](./work-ledger-adoption.md).

ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-01, W4 and W5.

## 1. Evidence durability

An evidence artifact must be **obtainable by a consumer**. An artifact under
an ignored path (for example a build directory) exists only in the
development checkout: a fresh clone then carries the canonical evidence
METADATA but not the artifact BYTES.

Register a **durable** artifact — one that the repository tracks:

```bash
git ls-files --error-unmatch <repo-relative-path>
```

The durable artifact and its canonical evidence record are separate
concerns. The record carries the artifact identity; the artifact carries
the bytes. Both must survive a clone.

A build output is NOT a durable artifact. The established convention in
this repository is a tracked document under `docs/close-reports/`.

## 2. Historical registration-time verification versus current availability

The `verified` flag on an evidence record records a HISTORICAL fact: the
artifact identity was checked WHEN THE RECORD WAS REGISTERED. It is not a
claim that the artifact is available now.

Current availability is a live property of the artifact. The
re-verification path establishes it:

```bash
leamas ledger evidence revalidate --id <EV>
```

A record whose artifact was removed, modified or replaced loses its
verified integrity. A record restored with its exact original bytes regains
it. A mismatched replacement never inherits the previous verification.

## 3. The downstream-prerequisite authority

The downstream-prerequisite authority takes current availability into
account: an accepted item whose supporting artifact is unavailable does not
satisfy a dependent obligation, even though its historical acceptance
record is preserved on the item.

The invalidation is reported, never silent:

| Situation | Historical acceptance record | Current availability |
|-----------|------------------------------|----------------------|
| The artifact is present and unchanged | preserved | available |
| The artifact is missing | preserved | unavailable |
| The artifact was modified | preserved | unavailable |
| The artifact was restored with the exact original bytes | preserved | available |
| A mismatched replacement was installed | preserved | unavailable |

## 4. What the domain contract promises

| Concern | Promise | Owner |
|---------|---------|-------|
| Validation | The canonical validation is a PURE function of the canonical state. It reports an accepted item whose evidence is no longer admissible, but it does not consult the filesystem. | `domain.ValidateLedger` |
| Lookup | The evidence lookup returns the canonical record, including its historical `verified` flag. It does not re-check the artifact. | `leamas ledger evidence lookup` |
| Revalidation | The revalidation re-checks the artifact identity against the repository and withdraws the verified status when the artifact no longer carries it. | `leamas ledger evidence revalidate` |
| Acceptance | The acceptance operation revalidates the SUPPORTING artifacts of the item it accepts, and refuses the acceptance when an artifact is stale. | `leamas ledger accept` |
| Ready work | The ready-work gate requires a blocking prerequisite to be CURRENTLY authorized: accepted AND backed by currently available artifacts. | `leamas ledger next` |

The distinction the contract guarantees is therefore:

- a MISSING artifact never silently becomes a currently verified artifact;
- a MISSING artifact never silently authorizes a dependent obligation;
- the HISTORICAL acceptance record is never erased by an invalidation.

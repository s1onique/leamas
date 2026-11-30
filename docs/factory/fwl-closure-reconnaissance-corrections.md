# FWL-07 Closure Integration Reconnaissance — Corrections

ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-01, W9.

This document CORRECTS the reconnaissance claims of the parent ACT without
implementing closure integration. `FWL-07` remains an IMPLEMENTATION
OBLIGATION, not a completed reconnaissance task.

## 1. The distinctions the parent report blurred

The parent report's reconnaissance section used several pairs of terms as if
they were interchangeable. They are not. Each distinction below is stated
with the mechanism that owns it.

### 1.1 Revision fencing is not idempotency

| Concern | Question | Owner |
|---------|----------|-------|
| Revision fencing | "Is the record I am about to change still the one I observed?" | The `--expect-revision` guard of every mutating operation. A stale revision is REFUSED; the canonical bytes do not change. |
| Idempotency | "Does running this again leave the same state?" | The operation's own semantics. A revision-guarded operation is generally NOT idempotent: the second run is REFUSED, not silently absorbed. |

A refusal is not a no-op that "happened to succeed". The caller observes a
distinct outcome and must re-read the record.

### 1.2 ACT closure is not engineering acceptance

| Concern | Question | Owner |
|---------|----------|-------|
| ACT closure | "Did this execution attempt reach a terminal verdict?" | The ACT execution record (`ActExecution`). Its `verdict` and `retained_obligation` say nothing about the engineering obligation. |
| Engineering acceptance | "Are the work item's obligations satisfied by admissible evidence?" | `domain.EvaluateAcceptance`, the SINGLE acceptance authority. |

A terminal ACT verdict never retires an engineering obligation. The
canonical validator REQUIRES a terminal ACT verdict to record that the
linked work item keeps its unfinished obligation.

### 1.3 Receipt persistence is not ledger reconciliation

| Concern | Question | Owner |
|---------|----------|-------|
| Receipt persistence | "Did the closure receipt get written durably?" | The closure transaction and its atomic publication. |
| Ledger reconciliation | "Does the canonical ledger account for every source record?" | `leamas ledger reconcile`, which compares a source board against the canonical state and produces durable reconciliation records. |

Writing a receipt says nothing about the ledger's accounting. A receipt can
be durable while the ledger is unreconciled.

### 1.4 Source commit identity is not the tested tree or the closure receipt identity

| Identity | What it is |
|----------|------------|
| Source commit | The revision the code was developed against (`Runner.VCSRevision`). |
| Tested subject tree | The tree of the SUBJECT that the verification actually exercised (`Subject.TreeOID`). |
| Closure receipt identity | The identity of the receipt artifact (`EvidencePath` + `EvidenceHash`). |

These are three different things. An embedded commit string is not a
substitute for the executable identity, and the tested subject tree is not
the closure receipt's identity.

### 1.5 A retry of the same request is not a conflicting request

| Concern | Question |
|---------|----------|
| Retry of the same request | "May I run the same request again?" The answer depends on the revision fence and the transaction state: an exactly identical replay is a semantic no-op, while a stale revision is REFUSED. |
| Conflicting request | "May I apply a DIFFERENT intent?" The answer is always NO: the request either matches the observed revision or it is refused. |

A retry that is refused is not a conflict. A conflict is never silently
resolved.

## 2. The minimal candidate integration boundary

The candidate boundary is UNCHANGED from the parent reconnaissance. It is
recorded here because it is the input to the `FWL-07` implementation
obligation, and it is explicitly NOT implemented by this ACT.

The boundary is a single adapter at the point where the closure path
publishes its receipt. The adapter would:

1. observe the closure receipt identity;
2. register the closure artifacts as ledger evidence records with their
   verified artifact identity;
3. bind them to the affected engineering obligation and to the criterion
   they support.

The adapter would NOT:

- introduce a closure transaction protocol;
- introduce an outbox, a daemon or a background worker;
- introduce a cross-store transaction;
- merge the closure verdict into the engineering acceptance.

## 3. What this ACT did NOT do

- No closure integration was implemented.
- No multi-writer implementation was implemented.
- No new closure protocol, daemon, outbox or cross-store transaction was
  introduced.
- No productivity optimization was implemented.
- No MCP or GUI was introduced.

## 4. The status of `FWL-07`

`EPIC-LEAMAS-FACTORY-EVOLUTION/FWL-07` remains OPEN with PENDING acceptance.
Its acceptance criteria are unchanged:

- The existing Factory closure execution path is inspected for ledger
  composition. — SATISFIED by the reconnaissance in the parent annex.
- A minimal candidate integration boundary is published. — SATISFIED by
  §2 of this document.
- No closure transaction protocol, outbox or daemon is introduced. —
  SATISFIED by §3.

The reconnaissance is INPUT to the implementation, not a substitute for it.
The implementation — the adapter that registers closure artifacts as
evidence — is NOT DONE. `FWL-07` therefore remains an outstanding
obligation with PENDING acceptance.

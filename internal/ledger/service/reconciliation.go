package service

import (
	"fmt"

	"github.com/s1onique/leamas/internal/ledger/domain"
	"github.com/s1onique/leamas/internal/ledger/store"
)

// reconciliation.go owns the ATTRIBUTION rule for a reconciliation of the
// declared obligations of a work item, and the generic update path that
// applies it.
//
// A reconciliation changes the declared obligations or the scope of a
// record. It must be attributable: the acting authority and the
// justification are recorded on the record itself, so the durable canonical
// state always names who reconciled what and why.

// UpdateItemOptions describes a work-item mutation.
type UpdateItemOptions struct {
	ScopedID    domain.ScopedItemID
	ExpectedRev int
	Title       *string
	Summary     *string
	Kind        *domain.ItemKind
	Lifecycle   *domain.LifecycleState
	// Acceptance is a REQUEST. It is never honoured by the generic update
	// path: the acceptance authority is exercised by the explicit Accept
	// operation only.
	Acceptance   *domain.AcceptanceState
	Priority     *domain.Priority
	Quality      *domain.EvidenceQuality
	Owner        *string
	Criteria     []string
	ExitCriteria []string
	RequiresLive *bool
	// CorrectionActor is the explicit authority that performs a
	// RECONCILIATION through this path.
	//
	// A reconciliation changes the declared obligations or the scope of a
	// record. It must be attributable: the acting authority and the
	// justification are recorded on the record itself, so the durable
	// canonical state always names who reconciled what and why.
	//
	// It is REQUIRED when the update REMOVES a declared obligation: that
	// field IS the obligation, and an unattributed removal would be an
	// invisible narrowing of the engineering state.
	CorrectionActor string
	// CorrectionNote records the operator justification of the
	// reconciliation.
	CorrectionNote string
}

// UpdateItem mutates a work item under an optimistic concurrency check.
//
// Three rules constrain the mutation:
//
//   - an existing owner is never silently replaced. The transfer must be an
//     explicit, bounded operation (see TransferOwnership);
//   - a semantic no-op does not increment the revision and does not
//     rewrite canonical state;
//   - a generic lifecycle update may never HIDE an unresolved obligation.
//     A work item whose acceptance obligation is still outstanding cannot
//     be moved into the closed or archived state through this path: the
//     generic update is not the operation that discharges an obligation.
//     Closing or archiving unfinished work goes through the explicit
//     acceptance or the explicit archival operation.
func (s *Service) UpdateItem(txID string, opts UpdateItemOptions) (domain.WorkItem, error) {
	var updated domain.WorkItem
	err := s.mutate(txID, func(l domain.Ledger, m *store.Mutation) error {
		it, ok := l.ItemByScoped(opts.ScopedID)
		if !ok {
			return fmt.Errorf("%w: %s", ErrNotFound, opts.ScopedID.String())
		}
		if err := checkRevision(opts.ExpectedRev, it.Revision); err != nil {
			return err
		}
		if opts.Owner != nil && *opts.Owner != it.Owner && it.Owner != "" {
			return fmt.Errorf("%w: %s is owned by %q; use an explicit ownership transfer",
				ErrOwnershipTransferRequired, opts.ScopedID.String(), it.Owner)
		}
		before := it

		// A SUPERSEDED record is never mutated into a live obligation
		// again: its obligation lives on the superseding item. The
		// generic update may therefore never change its acceptance state
		// or the obligations the carrier conserves.
		if err := checkSupersededRecordNotRewritten(it, opts); err != nil {
			return err
		}

		if opts.Title != nil {
			it.Title = *opts.Title
		}
		if opts.Summary != nil {
			it.Summary = *opts.Summary
		}
		if opts.Kind != nil {
			it.Kind = *opts.Kind
		}
		if opts.Lifecycle != nil {
			if err := checkLifecycleDoesNotHideObligation(it, *opts.Lifecycle); err != nil {
				return err
			}
			it.Lifecycle = *opts.Lifecycle
		}
		if opts.Acceptance != nil && *opts.Acceptance != it.Acceptance {
			return fmt.Errorf("%w: acceptance cannot be set by a generic update; use the explicit acceptance operation",
				ErrAcceptanceRejected)
		}
		if opts.Priority != nil {
			it.Priority = *opts.Priority
		}
		if opts.Quality != nil {
			it.Quality = *opts.Quality
		}
		if opts.Owner != nil {
			it.Owner = *opts.Owner
		}
		if opts.Criteria != nil {
			it.AcceptanceCriteria = opts.Criteria
		}
		if opts.ExitCriteria != nil {
			it.ExitCriteria = opts.ExitCriteria
		}
		if opts.RequiresLive != nil {
			it.RequiresLiveGate = *opts.RequiresLive
		}
		// A RECONCILIATION of the declared obligations must be
		// attributable. The acceptance criteria, the exit criteria and the
		// live-qualification requirement ARE the obligation: removing one
		// without a named acting authority would be an invisible edit of
		// the engineering state.
		if reconciliationTouchesObligation(it, before, opts) && opts.CorrectionActor == "" {
			return fmt.Errorf("%w: a reconciliation of the declared obligations "+
				"requires an explicit acting authority",
				ErrCorrectionAuthorityRequired)
		}
		if opts.CorrectionActor != "" {
			it.CorrectionActor = opts.CorrectionActor
			it.CorrectionNote = opts.CorrectionNote
		}
		if domain.SameWorkItemContent(before, it) {
			// A semantic no-op rewrites nothing: the revision stays and
			// the canonical bytes are not touched.
			updated = it
			return nil
		}
		it.Revision++
		updated = it
		return m.PutItem(it)
	})
	if err != nil {
		return domain.WorkItem{}, err
	}
	return updated, nil
}

// reconciliationTouchesObligation reports whether the update RECONCILES the
// DECLARED OBLIGATIONS of the record.
//
// The acceptance criteria, the exit criteria and the live-qualification
// requirement are the obligation itself. A REMOVAL of an obligation is a
// reconciliation: the record stops carrying what it carried. Such a change
// must be attributable to an explicit acting authority, because an
// unattributed removal would silently narrow the engineering state.
//
// The following are NOT reconciliations and are permitted without an acting
// authority, exactly as they were before this rule:
//
//   - an ADDITIVE change: declaring an additional criterion only
//     STRENGTHENS the obligation;
//   - a REPLACEMENT of the criterion TEXT at the same cardinality: the
//     record still carries exactly as many obligations as before. The
//     refinement of an obligation is ordinary maintenance, and the
//     revision-guarded update already bounds it;
//   - REQUIRING a live qualification the record did not require before:
//     that only strengthens the obligation.
//
// Only a REMOVAL and a WEAKENING change require an explicit acting
// authority.
func reconciliationTouchesObligation(after, before domain.WorkItem, opts UpdateItemOptions) bool {
	if opts.Criteria != nil && removesObligation(before.RequiredCriteria(), opts.Criteria) {
		return true
	}
	if opts.ExitCriteria != nil && removesObligation(before.ExitCriteria, opts.ExitCriteria) {
		return true
	}
	if opts.RequiresLive != nil && *opts.RequiresLive != before.RequiresLiveGate {
		// Requiring a live qualification STRENGTHENS the obligation and
		// is permitted. Dropping it would weaken it.
		if !*opts.RequiresLive {
			return true
		}
	}
	return false
}

// removesObligation reports whether the new obligation set drops an
// obligation that the old set carried.
//
// The cardinality decides: a set that carries at least as many obligations
// as the old one does not remove an obligation, even when the criterion
// TEXT changed. A set that carries FEWER obligations removes one.
func removesObligation(before, after []string) bool {
	return len(after) < len(before)
}

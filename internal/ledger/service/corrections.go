package service

import (
	"fmt"

	"github.com/s1onique/leamas/internal/ledger/domain"
	"github.com/s1onique/leamas/internal/ledger/store"
)

// UnlinkOptions describes the removal of an erroneous relationship.
type UnlinkOptions struct {
	// From is the work item that carries the erroneous edge.
	From domain.ScopedItemID
	// To is the target of the erroneous edge.
	To domain.ScopedItemID
	// Kind is the kind of the erroneous edge.
	Kind domain.DependencyKind
	// ExpectedRev is the expected revision of the source work item.
	ExpectedRev int
	// Actor is the explicit authority that performs the correction.
	Actor string
	// Note records the operator justification of the correction.
	Note string
}

// Unlink removes an erroneous dependency edge.
//
// The edge is REMOVED from the live relationship set and CONSERVED in the
// withdrawn-relations history of the record. The historical identity of the
// erroneous edge therefore survives the correction: nothing is silently
// dropped.
//
// The removal never creates a compensating obligation. A corrected direction
// is established by the operator with an explicit link operation afterwards.
func (s *Service) Unlink(txID string, opts UnlinkOptions) (domain.WorkItem, error) {
	var updated domain.WorkItem
	err := s.mutate(txID, func(l domain.Ledger, m *store.Mutation) error {
		if !domain.IsValidDependencyKind(opts.Kind) {
			return fmt.Errorf("invalid dependency kind %q", string(opts.Kind))
		}
		if opts.Actor == "" {
			return fmt.Errorf("%w: a correction requires an explicit acting authority",
				ErrCorrectionAuthorityRequired)
		}
		item, ok := l.ItemByScoped(opts.From)
		if !ok {
			return fmt.Errorf("%w: %s", ErrNotFound, opts.From.String())
		}
		if err := checkRevision(opts.ExpectedRev, item.Revision); err != nil {
			return err
		}
		kept := make([]domain.Dependency, 0, len(item.Dependencies))
		var withdrawn *domain.Dependency
		for i := range item.Dependencies {
			dep := item.Dependencies[i]
			if dep.Ref == opts.To && dep.Kind == opts.Kind {
				withdrawn = &dep
				continue
			}
			kept = append(kept, dep)
		}
		if withdrawn == nil {
			return fmt.Errorf("%w: %s has no %s dependency on %s",
				ErrNotFound, opts.From.String(), string(opts.Kind), opts.To.String())
		}
		item.Dependencies = kept
		// The COMPLETE original edge is conserved: its note, its required
		// outcome and its byte-exact source references survive the
		// correction verbatim. The correction justification is recorded
		// SEPARATELY in the correction fields of the record.
		item.WithdrawnRelations = append(item.WithdrawnRelations, *withdrawn)
		item.CorrectionActor = opts.Actor
		item.CorrectionNote = opts.Note
		item.Revision++
		updated = item
		return m.PutItem(item)
	})
	if err != nil {
		return domain.WorkItem{}, err
	}
	return updated, nil
}

// WithdrawEvidenceOptions describes the withdrawal of an evidence association.
type WithdrawEvidenceOptions struct {
	// ScopedID is the work item the evidence is associated with.
	ScopedID domain.ScopedItemID
	// EvidenceID is the evidence record whose association is withdrawn.
	EvidenceID domain.EvidenceID
	// ExpectedRev is the expected revision of the work item.
	ExpectedRev int
	// Actor is the explicit authority that performs the correction.
	Actor string
	// Note records the operator justification of the correction.
	Note string
}

// WithdrawEvidence withdraws an incorrect evidence-to-criterion association.
//
// The historical evidence record is NEVER deleted: the record stays in the
// ledger, keeps its artifact identity and keeps the withdrawn criterion
// visible in its withdrawn-criterion field. Only the EFFECTIVE association is
// withdrawn, so the evidence can no longer support any criterion.
//
// The withdrawn association is also removed from the work item, so the
// withdrawn evidence no longer stands between the item and its acceptance.
func (s *Service) WithdrawEvidence(txID string, opts WithdrawEvidenceOptions) (domain.WorkItem, error) {
	var updated domain.WorkItem
	err := s.mutate(txID, func(l domain.Ledger, m *store.Mutation) error {
		if opts.Actor == "" {
			return fmt.Errorf("%w: a correction requires an explicit acting authority",
				ErrCorrectionAuthorityRequired)
		}
		item, ok := l.ItemByScoped(opts.ScopedID)
		if !ok {
			return fmt.Errorf("%w: %s", ErrNotFound, opts.ScopedID.String())
		}
		if err := checkRevision(opts.ExpectedRev, item.Revision); err != nil {
			return err
		}
		record, ok := l.EvidenceByID(opts.EvidenceID)
		if !ok {
			return fmt.Errorf("%w: %s", ErrNotFound, string(opts.EvidenceID))
		}
		kept := make([]domain.EvidenceRef, 0, len(item.Evidence))
		found := false
		for _, ref := range item.Evidence {
			if ref.EvidenceID == opts.EvidenceID {
				found = true
				continue
			}
			kept = append(kept, ref)
		}
		if !found {
			return fmt.Errorf("%w: %s is not associated with %s",
				ErrNotFound, string(opts.EvidenceID), opts.ScopedID.String())
		}
		item.Evidence = kept
		// The quality of the item is RECOMPUTED from the evidence that
		// remains: the withdrawal of one association never discards the
		// quality of an unrelated evidence record.
		item.Quality = domain.EvidenceQualityNone
		for _, ref := range kept {
			item.Quality = promoteQuality(item.Quality, ref.Quality)
		}
		item.CorrectionActor = opts.Actor
		item.CorrectionNote = opts.Note
		item.Revision++

		// The evidence record is conserved: only its effective criterion
		// association is withdrawn, and the withdrawn criterion stays
		// visible in the record.
		withdrawn := record
		withdrawn.WithdrawnCriterion = record.Criterion
		withdrawn.Criterion = ""
		withdrawn.Revision++
		if err := m.PutEvidence(withdrawn); err != nil {
			return err
		}
		updated = item
		return m.PutItem(item)
	})
	if err != nil {
		return domain.WorkItem{}, err
	}
	return updated, nil
}

// DeferOptions describes an explicit deferral of a work item.
type DeferOptions struct {
	// ScopedID is the work item to defer.
	ScopedID domain.ScopedItemID
	// ExpectedRev is the expected revision of the work item.
	ExpectedRev int
	// Actor is the explicit authority that performs the correction.
	Actor string
	// Note records the operator justification of the deferral.
	Note string
}

// Defer explicitly defers a work item.
//
// The deferral NEVER grants acceptance: the acceptance state becomes
// deferred, which is not a terminal acceptance and never satisfies a
// downstream prerequisite. The deferred work stays visible on the board and
// keeps its outstanding obligation.
//
// A deferral is reversible through the ordinary reopen operation.
func (s *Service) Defer(txID string, opts DeferOptions) (domain.WorkItem, error) {
	var updated domain.WorkItem
	err := s.mutate(txID, func(l domain.Ledger, m *store.Mutation) error {
		if opts.Actor == "" {
			return fmt.Errorf("%w: a correction requires an explicit acting authority",
				ErrCorrectionAuthorityRequired)
		}
		item, ok := l.ItemByScoped(opts.ScopedID)
		if !ok {
			return fmt.Errorf("%w: %s", ErrNotFound, opts.ScopedID.String())
		}
		if err := checkRevision(opts.ExpectedRev, item.Revision); err != nil {
			return err
		}
		if domain.IsTerminalAcceptance(item.Acceptance) {
			return fmt.Errorf("%w: %s has terminal acceptance state %q and is not deferrable",
				ErrAcceptanceRejected, item.Scoped().String(), string(item.Acceptance))
		}
		before := item
		item.Acceptance = domain.AcceptanceDeferred
		item.CorrectionActor = opts.Actor
		item.CorrectionNote = opts.Note
		if domain.SameWorkItemContent(before, item) {
			// An IDENTICAL deferral is a semantic no-op: the revision
			// stays and the canonical bytes are not touched.
			updated = item
			return nil
		}
		item.Revision++
		updated = item
		return m.PutItem(item)
	})
	if err != nil {
		return domain.WorkItem{}, err
	}
	return updated, nil
}

// SupersedeOptions describes the supersession of a duplicate obligation.
type SupersedeOptions struct {
	// ScopedID is the duplicate work item that is superseded.
	ScopedID domain.ScopedItemID
	// SupersededBy is the work item that carries the obligation.
	SupersededBy domain.ScopedItemID
	// ExpectedRev is the expected revision of the superseded work item.
	ExpectedRev int
	// Actor is the explicit authority that performs the correction.
	Actor string
	// Note records the operator justification of the supersession.
	Note string
}

// Supersede supersedes an erroneous duplicate obligation.
//
// The superseded record KEEPS its identity: it stays in the ledger, keeps its
// history and keeps its evidence references. The obligation itself is
// withdrawn, so the duplicate never stands as a second lifecycle-bearing
// obligation next to the superseding item.
//
// The supersession never creates a compensating obligation: no successor edge
// and no replacement item is created by this operation.
//
// The SUPERSESSION CONTRACT is bounded and restrictive. A supersession is
// permitted only when it leaves EXACTLY ONE outstanding representative of the
// obligation:
//
//   - the record may not supersede itself;
//   - the carrier may not already be superseded: a superseded record carries
//     no obligation and can therefore never become the carrier;
//   - the carrier may not be withdrawn or rejected: it must be able to carry
//     the obligation;
//   - the carrier may not be the record itself, directly or through a chain:
//     a supersession cycle would leave the obligation nowhere;
//   - an existing supersession may not be re-pointed at another carrier;
//   - the carrier must CONSERVE the criteria of the superseded record: a
//     carrier that does not declare them would silently drop them.
//
// A rejected supersession changes no canonical byte. The operator reconciles
// the incompatible state explicitly.
func (s *Service) Supersede(txID string, opts SupersedeOptions) (domain.WorkItem, error) {
	var updated domain.WorkItem
	err := s.mutate(txID, func(l domain.Ledger, m *store.Mutation) error {
		if opts.Actor == "" {
			return fmt.Errorf("%w: a correction requires an explicit acting authority",
				ErrCorrectionAuthorityRequired)
		}
		if opts.ScopedID == opts.SupersededBy {
			return fmt.Errorf("%w: %s cannot supersede itself",
				ErrSupersessionRejected, opts.ScopedID.String())
		}
		item, ok := l.ItemByScoped(opts.ScopedID)
		if !ok {
			return fmt.Errorf("%w: %s", ErrNotFound, opts.ScopedID.String())
		}
		carrier, ok := l.ItemByScoped(opts.SupersededBy)
		if !ok {
			return fmt.Errorf("%w: %s", ErrNotFound, opts.SupersededBy.String())
		}
		if err := checkRevision(opts.ExpectedRev, item.Revision); err != nil {
			return err
		}

		// An EXACT replay of an existing supersession is a semantic no-op.
		// It is not a second supersession.
		if item.SupersededBy == opts.SupersededBy {
			updated = item
			return nil
		}
		// An existing supersession is never silently re-pointed at another
		// carrier: the operator reconciles the conflict explicitly.
		if item.SupersededBy != "" {
			return fmt.Errorf("%w: %s is already superseded by %s",
				ErrSupersessionRejected, item.Scoped().String(), item.SupersededBy.String())
		}
		// A superseded record carries no obligation and can therefore never
		// become the carrier of another one.
		if carrier.SupersededBy != "" {
			return fmt.Errorf("%w: %s is already superseded by %s and carries no obligation",
				ErrSupersessionRejected, carrier.Scoped().String(), carrier.SupersededBy.String())
		}
		// The carrier must be able to carry the obligation.
		if carrier.Acceptance == domain.AcceptanceWithdrawn ||
			carrier.Acceptance == domain.AcceptanceRejected {
			return fmt.Errorf("%w: %s has acceptance state %q and cannot carry an obligation",
				ErrSupersessionRejected, carrier.Scoped().String(), string(carrier.Acceptance))
		}
		// The carrier may not reach the superseded record through a chain of
		// supersessions: a cycle would leave the obligation nowhere.
		if supersessionReaches(l, carrier.Scoped(), opts.ScopedID) {
			return fmt.Errorf("%w: superseding %s by %s would create a supersession cycle",
				ErrSupersessionRejected, opts.ScopedID.String(), opts.SupersededBy.String())
		}
		// The carrier must CONSERVE the criteria of the superseded record.
		// The predicate is the canonical one: the canonical validator
		// enforces the same invariant on every later mutation of the
		// carrier.
		if missing := domain.MissingCriteria(item, carrier); len(missing) > 0 {
			return fmt.Errorf("%w: %s does not declare the criteria %q of %s; "+
				"reconcile the criteria explicitly before superseding",
				ErrSupersessionRejected, carrier.Scoped().String(), missing,
				item.Scoped().String())
		}
		// The carrier must preserve the LIVE QUALIFICATION requirement of
		// the superseded record.
		if domain.MissingQualification(item, carrier) {
			return fmt.Errorf("%w: %s does not require the live qualification of %s; "+
				"reconcile the qualification explicitly before superseding",
				ErrSupersessionRejected, carrier.Scoped().String(),
				item.Scoped().String())
		}
		// The carrier must CONSERVE the load-bearing prerequisites of the
		// superseded record: the blocking dependencies and the explicit
		// source blockers. The obligation of the superseded record
		// includes the constraint that made it unexecutable; a carrier
		// that does not conserve it would become executable independently
		// of it. No relationship is rewritten here: the operator
		// reconciles the dependencies or the blockers explicitly.
		if missing := domain.MissingPrerequisites(item, carrier); len(missing) > 0 {
			return fmt.Errorf("%w: %s does not conserve the load-bearing prerequisites %q of %s; "+
				"reconcile the dependencies or the blockers explicitly before superseding",
				ErrSupersessionRejected, carrier.Scoped().String(), missing,
				item.Scoped().String())
		}

		item.SupersededBy = opts.SupersededBy
		// The duplicate obligation is withdrawn: the obligation lives on
		// the superseding item, and the superseded record never becomes a
		// second lifecycle-bearing obligation.
		item.Acceptance = domain.AcceptanceWithdrawn
		item.CorrectionActor = opts.Actor
		item.CorrectionNote = opts.Note
		item.Revision++
		updated = item
		return m.PutItem(item)
	})
	if err != nil {
		return domain.WorkItem{}, err
	}
	return updated, nil
}

// supersessionReaches reports whether the supersession chain of `from`
// reaches `target`.
//
// It is the cycle guard of the supersession contract: a carrier that reaches
// the superseded record through a chain would close a cycle.
func supersessionReaches(l domain.Ledger, from, target domain.ScopedItemID) bool {
	seen := map[domain.ScopedItemID]bool{}
	current := from
	for i := 0; i < len(l.Items)+1; i++ {
		if current == target {
			return true
		}
		if seen[current] {
			return true
		}
		seen[current] = true
		next, ok := l.ItemByScoped(current)
		if !ok || next.SupersededBy == "" {
			return false
		}
		current = next.SupersededBy
	}
	return true
}

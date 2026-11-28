package domain

import (
	"fmt"
	"strings"
)

// Supersession conservation is the SINGLE authority of the CONSERVATION
// half of the supersession contract.
//
// The obligation of a superseded record does not disappear with the record:
// it lives on the SURVIVING CARRIER, the terminal record of the supersession
// chain. The canonical state is therefore unacceptable when:
//
//   - the surviving carrier does not declare the criteria of the superseded
//     record: the obligation would be silently lost;
//   - the surviving carrier is withdrawn or rejected: the obligation would
//     have no live representative.
//
// The predicate is evaluated at the CANONICAL VALIDATION BOUNDARY, so it
// holds for every mutation and not only for the mutation that established
// the supersession.

// MissingCriteria returns the acceptance criteria that `source` declares and
// that `carrier` does not declare.
//
// The comparison is on the TRIMMED criterion text: the carrier must declare
// the very same obligation the superseded record carried.
func MissingCriteria(source, carrier WorkItem) []string {
	return missingCriteriaFrom(source.RequiredCriteria(), carrier)
}

// MissingQualification reports whether the carrier loses the LIVE
// QUALIFICATION requirement of the superseded record.
//
// A record that requires a live qualification gate may only be superseded by
// a carrier that requires it as well: the qualification obligation would
// otherwise disappear with the record.
func MissingQualification(source, carrier WorkItem) bool {
	return source.RequiresLiveGate && !carrier.RequiresLiveGate
}

// MissingPrerequisites returns the load-bearing prerequisite requirements of
// `source` that `carrier` does not conserve.
//
// The load-bearing prerequisites of a record are:
//
//   - its BLOCKING dependency references: the obligations that must hold
//     before the record can proceed;
//   - its EXPLICIT source blockers: the blockers the source declared.
//
// The obligation of a superseded record INCLUDES the constraint that made it
// unexecutable. A carrier that does not conserve that constraint would
// become executable independently of it, and the constraint would be
// eliminated silently.
//
// The comparison is conservative in one direction only: the carrier may
// declare MORE prerequisites than the source, never fewer. No relationship
// is rewritten here: the predicate only reports what the carrier does not
// conserve, and the operator reconciles it explicitly.
func MissingPrerequisites(source, carrier WorkItem) []string {
	var missing []string
	conserved := map[ScopedItemID]bool{}
	for _, dep := range carrier.Dependencies {
		if dep.Kind.IsBlocking() {
			conserved[dep.Ref] = true
		}
	}
	for _, dep := range source.Dependencies {
		if !dep.Kind.IsBlocking() || conserved[dep.Ref] {
			continue
		}
		missing = append(missing, fmt.Sprintf("dependency %s", dep.Ref.String()))
	}
	carried := map[string]bool{}
	for _, blocker := range carrier.SourceBlockers {
		carried[strings.TrimSpace(blocker)] = true
	}
	for _, blocker := range source.SourceBlockers {
		trimmed := strings.TrimSpace(blocker)
		if trimmed == "" || carried[trimmed] {
			continue
		}
		missing = append(missing, fmt.Sprintf("source blocker %q", trimmed))
	}
	return missing
}

// missingCriteriaFrom returns the criteria of `required` that `carrier` does
// not declare.
func missingCriteriaFrom(required []string, carrier WorkItem) []string {
	declared := map[string]bool{}
	for _, c := range carrier.RequiredCriteria() {
		declared[c] = true
	}
	var missing []string
	for _, c := range required {
		if !declared[c] {
			missing = append(missing, c)
		}
	}
	return missing
}

// SupersessionChain returns the records that carry the obligation of `it`:
// the direct carrier first, the terminal carrier last.
//
// ok is false when the chain does not resolve: the carrier is unknown or the
// chain is cyclic. Both conditions are reported by the canonical validator
// on the record that carries them.
func SupersessionChain(l Ledger, it WorkItem) (chain []WorkItem, ok bool) {
	seen := map[ScopedItemID]bool{}
	current := it.SupersededBy
	for i := 0; i <= len(l.Items); i++ {
		if current == "" {
			return nil, false
		}
		if seen[current] {
			return nil, false
		}
		seen[current] = true
		carrier, found := l.ItemByScoped(current)
		if !found {
			return nil, false
		}
		chain = append(chain, carrier)
		if carrier.SupersededBy == "" {
			return chain, true
		}
		current = carrier.SupersededBy
	}
	return nil, false
}

// validateSupersessionConservation enforces the conservation invariants of
// the supersession contract at the canonical validation boundary.
//
// The obligation of the superseded record must be conserved by the SURVIVING
// carrier: the terminal record of the supersession chain. The carrier must
// declare every criterion of every superseded record of the chain, and it
// must be able to carry the obligation.
func validateSupersessionConservation(l Ledger, it WorkItem, path string, res *ValidationResult) {
	chain, ok := SupersessionChain(l, it)
	if !ok {
		// A broken or cyclic chain is reported by the canonical validator
		// on the record that carries the defect.
		return
	}
	carrier := chain[len(chain)-1]

	// The obligations of the whole chain must survive on the carrier.
	required := it.RequiredCriteria()
	for _, link := range chain[:len(chain)-1] {
		required = append(required, link.RequiredCriteria()...)
	}
	if missing := missingCriteriaFrom(required, carrier); len(missing) > 0 {
		res.add(path+".superseded_by", CodeSupersessionNotConserved,
			fmt.Sprintf("the surviving carrier %q does not declare the criteria %q of the superseded work item %q",
				carrier.Scoped().String(), missing, it.Scoped().String()))
	}
	// The live QUALIFICATION requirement must survive as well.
	for _, link := range append([]WorkItem{it}, chain[:len(chain)-1]...) {
		if MissingQualification(link, carrier) {
			res.add(path+".superseded_by", CodeSupersessionNotConserved,
				fmt.Sprintf("the surviving carrier %q does not require the live qualification of the superseded work item %q",
					carrier.Scoped().String(), link.Scoped().String()))
			break
		}
	}
	// The surviving carrier must be able to carry the obligation.
	if carrier.Acceptance == AcceptanceWithdrawn ||
		carrier.Acceptance == AcceptanceRejected {
		res.add(path+".superseded_by", CodeSupersessionCarrierInvalid,
			fmt.Sprintf("the surviving carrier %q has acceptance state %q and cannot carry the obligation of %q",
				carrier.Scoped().String(), string(carrier.Acceptance),
				it.Scoped().String()))
	}
}

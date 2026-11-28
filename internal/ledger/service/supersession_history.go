package service

import (
	"fmt"
	"strings"

	"github.com/s1onique/leamas/internal/ledger/domain"
)

// checkSupersededRecordNotRewritten refuses a generic mutation that would
// rewrite the HISTORY of a SUPERSEDED record.
//
// A superseded record keeps its identity, its history and the obligations
// the carrier conserves:
//
//   - its acceptance state is not updatable: the generic acceptance
//     rejection below already refuses that, and this guard names the
//     supersession reason explicitly;
//   - its acceptance criteria are not updatable: they ARE the obligations
//     the carrier conserves, and rewriting them would erase the very
//     obligation the supersession transferred;
//   - its live qualification requirement is not updatable: the carrier
//     conserves it as well.
//
// A live record is never restricted by this guard.
func checkSupersededRecordNotRewritten(it domain.WorkItem, opts UpdateItemOptions) error {
	if it.SupersededBy == "" {
		return nil
	}
	if opts.Acceptance != nil && *opts.Acceptance != it.Acceptance {
		return fmt.Errorf("%w: %s is superseded by %s and its acceptance state is not updatable",
			ErrSupersessionRejected, it.Scoped().String(), it.SupersededBy.String())
	}
	if opts.Criteria != nil && !sameCriteria(it.AcceptanceCriteria, opts.Criteria) {
		return fmt.Errorf("%w: %s is superseded by %s and its acceptance criteria are not updatable",
			ErrSupersessionRejected, it.Scoped().String(), it.SupersededBy.String())
	}
	if opts.RequiresLive != nil && *opts.RequiresLive != it.RequiresLiveGate {
		return fmt.Errorf("%w: %s is superseded by %s and its live qualification requirement is not updatable",
			ErrSupersessionRejected, it.Scoped().String(), it.SupersededBy.String())
	}
	return nil
}

// sameCriteria reports whether two acceptance criteria lists declare the
// same obligations.
func sameCriteria(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if strings.TrimSpace(a[i]) != strings.TrimSpace(b[i]) {
			return false
		}
	}
	return true
}

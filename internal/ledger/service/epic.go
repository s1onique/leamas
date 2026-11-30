package service

import (
	"errors"
	"fmt"

	"github.com/s1onique/leamas/internal/ledger/domain"
	"github.com/s1onique/leamas/internal/ledger/store"
)

// ErrInvalidEpic is returned when an epic scope declaration is
// incomplete.
var ErrInvalidEpic = errors.New("invalid epic scope")

// CreateEpicOptions describes a new epic scope.
type CreateEpicOptions struct {
	EpicID       domain.EpicID
	Title        string
	Summary      string
	Status       string
	Priority     domain.Priority
	ExitCriteria []string
}

// CreateEpic creates a new epic scope.
//
// The epic scope is a first-class canonical record. Without this operation an
// epic could only ever appear through the migration importer, so an ordinary
// adoption could not declare its own scopes.
//
// The operation is revision-guarded by identity, not by revision: an epic
// identity that already exists is refused and no canonical record changes.
func (s *Service) CreateEpic(txID string, opts CreateEpicOptions) (domain.Epic, error) {
	var created domain.Epic
	err := s.mutate(txID, func(l domain.Ledger, m *store.Mutation) error {
		if err := domain.ValidateEpicID(opts.EpicID); err != nil {
			return err
		}
		if opts.Title == "" {
			return fmt.Errorf("%w: epic title", ErrInvalidEpic)
		}
		for _, e := range l.Epics {
			if e.EpicID == opts.EpicID {
				return fmt.Errorf("%w: %s", ErrAlreadyExists, opts.EpicID)
			}
		}
		priority := opts.Priority
		if priority == "" {
			priority = domain.PriorityP2
		}
		created = domain.Epic{
			SchemaVersion: domain.LedgerSchemaVersion,
			EpicID:        opts.EpicID,
			Title:         opts.Title,
			Summary:       opts.Summary,
			Status:        opts.Status,
			Priority:      priority,
			Revision:      1,
			ExitCriteria:  opts.ExitCriteria,
		}
		return m.PutEpic(created)
	})
	if err != nil {
		return domain.Epic{}, err
	}
	return created, nil
}

package domain

import "testing"

// TestMissingPrerequisites proves the D1 conservation predicate: the
// load-bearing prerequisites of a superseded record must be conserved by the
// carrier.
//
// The carrier may declare MORE prerequisites than the source, never fewer.
func TestMissingPrerequisites(t *testing.T) {
	cases := []struct {
		name    string
		source  WorkItem
		carrier WorkItem
		missing bool
	}{
		{
			name: "the blocking dependency is conserved",
			source: WorkItem{Dependencies: []Dependency{
				{Kind: DependencyBlocks, Ref: "EPIC-A/ITEM-P"},
			}},
			carrier: WorkItem{Dependencies: []Dependency{
				{Kind: DependencyBlocks, Ref: "EPIC-A/ITEM-P"},
			}},
		},
		{
			name: "the blocking dependency is lost",
			source: WorkItem{Dependencies: []Dependency{
				{Kind: DependencyBlocks, Ref: "EPIC-A/ITEM-P"},
			}},
			carrier: WorkItem{},
			missing: true,
		},
		{
			name: "the blocking dependency is weakened to a relation",
			source: WorkItem{Dependencies: []Dependency{
				{Kind: DependencyBlocks, Ref: "EPIC-A/ITEM-P"},
			}},
			carrier: WorkItem{Dependencies: []Dependency{
				{Kind: DependencyRelates, Ref: "EPIC-A/ITEM-P"},
			}},
			missing: true,
		},
		{
			name: "a non-blocking relation is not load-bearing",
			source: WorkItem{Dependencies: []Dependency{
				{Kind: DependencyRelates, Ref: "EPIC-A/ITEM-P"},
			}},
			carrier: WorkItem{},
		},
		{
			name: "the explicit source blocker is conserved",
			source: WorkItem{SourceBlockers: []string{
				"the board decided",
			}},
			carrier: WorkItem{SourceBlockers: []string{
				"the board decided",
			}},
		},
		{
			name: "the explicit source blocker is lost",
			source: WorkItem{SourceBlockers: []string{
				"the board decided",
			}},
			carrier: WorkItem{},
			missing: true,
		},
		{
			name: "the carrier may declare more prerequisites",
			source: WorkItem{Dependencies: []Dependency{
				{Kind: DependencyBlocks, Ref: "EPIC-A/ITEM-P"},
			}},
			carrier: WorkItem{Dependencies: []Dependency{
				{Kind: DependencyBlocks, Ref: "EPIC-A/ITEM-P"},
				{Kind: DependencyBlocks, Ref: "EPIC-A/ITEM-Q"},
			}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			missing := MissingPrerequisites(tc.source, tc.carrier)
			if tc.missing && len(missing) == 0 {
				t.Fatalf("expected the lost prerequisites to be reported")
			}
			if !tc.missing && len(missing) > 0 {
				t.Fatalf("expected no missing prerequisite, got %v", missing)
			}
		})
	}
}

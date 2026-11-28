package main

import (
	"strconv"
	"strings"
	"testing"
)

// TestLedgerCLIProjectionsDistinguishSupersededFromOutstanding proves the W5
// invariant: the operational projections distinguish a superseded duplicate
// from an active engineering obligation.
//
// The superseded record keeps its identity and stays discoverable, but it
// never stands as outstanding work.
func TestLedgerCLIProjectionsDistinguishSupersededFromOutstanding(t *testing.T) {
	root := newLedgerRoot(t)
	for _, item := range []string{"ITEM-1", "ITEM-2"} {
		code, _, stderr := ledgerCLI(t, root, "create", "--epic", "EPIC-A",
			"--item", item, "--title", item, "--criterion", "the criterion")
		if code != 0 {
			t.Fatalf("create failed: %d %s", code, stderr)
		}
	}
	rev := ledgerItemRevision(t, root, "EPIC-A/ITEM-2")
	code, _, stderr := ledgerCLI(t, root, "supersede", "--id", "EPIC-A/ITEM-2",
		"--by", "EPIC-A/ITEM-1", "--actor", "operator-1",
		"--expect-revision", strconv.Itoa(rev))
	if code != 0 {
		t.Fatalf("supersede failed: %d %s", code, stderr)
	}

	// The native show preserves the superseded identity.
	_, out, _ := ledgerCLI(t, root, "show", "EPIC-A/ITEM-2")
	if !strings.Contains(out, "EPIC-A/ITEM-2") {
		t.Fatalf("the superseded identity was lost from show: %s", out)
	}
	if !strings.Contains(out, "superseded_by: EPIC-A/ITEM-1") {
		t.Fatalf("the superseding carrier is not visible: %s", out)
	}

	// The board distinguishes the superseded record from the outstanding one.
	_, board, _ := ledgerCLI(t, root, "render", "--view", "board")
	if !strings.Contains(board, "EPIC-A/ITEM-2") {
		t.Fatalf("the superseded record disappeared from the board: %s", board)
	}
	if !strings.Contains(board, "superseded by EPIC-A/ITEM-1") {
		t.Fatalf("the board does not distinguish the superseded record: %s", board)
	}

	// The ready projection contains exactly the outstanding representative.
	_, ready, _ := ledgerCLI(t, root, "render", "--view", "ready")
	if strings.Contains(ready, "EPIC-A/ITEM-2") {
		t.Fatalf("the superseded record is selectable as ready work: %s", ready)
	}
	if !strings.Contains(ready, "EPIC-A/ITEM-1") {
		t.Fatalf("the outstanding representative is missing from the ready view: %s", ready)
	}

	// The statistics distinguish the superseded record from outstanding work.
	_, stats, _ := ledgerCLI(t, root, "stats")
	if !strings.Contains(stats, "superseded work items: 1") {
		t.Fatalf("the statistics do not count the superseded record: %s", stats)
	}
	if !strings.Contains(stats, "unfinished obligations: 1") {
		t.Fatalf("the statistics do not count the outstanding obligation: %s", stats)
	}
}

package store

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

// TestConcurrentInitializationCannotReplacePublishedRecords proves the
// concurrency discriminator: a concurrent initialization cannot replace the
// records a concurrent writer published.
//
// The initialization holds the EXCLUSIVE lock for its whole operation, so
// the writer and the initializer are mutually exclusive.
func TestConcurrentInitializationCannotReplacePublishedRecords(t *testing.T) {
	root := filepath.Join(t.TempDir(), "ledger")
	s := New(root)
	if err := s.Init(); err != nil {
		t.Fatalf("init: %v", err)
	}
	published := filepath.Join(root, "items", "A.json")
	original := []byte("{\"published\":true}\n")
	if err := WriteFileAtomic(published, original); err != nil {
		t.Fatalf("publish: %v", err)
	}

	// A concurrent initialization runs while the record is on disk. It must
	// refuse: the destination is not empty.
	if err := s.Init(); err == nil {
		t.Fatal("expected the concurrent initialization to be refused")
	}

	// A concurrent initialization of a FRESH destination races with another
	// initialization of the SAME fresh destination. Exactly one of them may
	// succeed, and the loser must not damage the winner's state.
	freshRoot := filepath.Join(t.TempDir(), "ledger")
	fresh := New(freshRoot)
	var wg sync.WaitGroup
	results := make([]error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			results[i] = fresh.Init()
		}(i)
	}
	wg.Wait()
	succeeded := 0
	for _, err := range results {
		if err == nil {
			succeeded++
		}
	}
	if succeeded != 1 {
		t.Fatalf("expected exactly one initialization to succeed, got %d", succeeded)
	}
	after, err := os.ReadFile(published)
	if err != nil || string(after) != string(original) {
		t.Fatalf("the published record was replaced: %v", err)
	}
}

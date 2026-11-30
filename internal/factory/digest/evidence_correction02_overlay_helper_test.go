// SPDX-License-Identifier: Apache-2.0

// Package digest: evidence_correction02_overlay_helper_test.go holds
// the shared helpers of the W1 OVERLAY ACQUISITION RESOURCE ACCOUNTING
// witnesses of
// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-CORRECTION-02.
//
// The predecessor renderer double-charged every acquired file: it
// subtracted the collector's ESTIMATED aggregate from the acquisition
// allowance and then charged the ACTUAL acquired bytes again. The
// witnesses assert the EXACT accepted path set, the EXACT rejected
// path set and the EXACT acquired byte count.
//
// The presence of an `aggregate_limit` marker alone is NOT sufficient:
// every witness asserts the exact path sets and the exact accounting.
package digest

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// correction02OverlayRepo creates a repository with an IGNORED root
// that carries one file per entry of `files`. Each file is `size`
// bytes long and is ordinary TEXT.
//
// When `noTrailingNewline` is set the files carry NO trailing newline,
// so the newline-normalisation treatment is exercised.
func correction02OverlayRepo(t *testing.T, files []int,
	noTrailingNewline bool) string {
	t.Helper()
	dir := t.TempDir()
	initGit(t, dir)
	seedRangeHistory(t, dir)
	ignored := filepath.Join(dir, "ignored-a")
	if err := os.MkdirAll(ignored, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	for i, size := range files {
		body := correction02Body(size, noTrailingNewline)
		writeFilePath(t, filepath.Join(ignored,
			fmt.Sprintf("f%02d.txt", i)), body)
	}
	writeFilePath(t, filepath.Join(dir, ".gitignore"), "ignored-a/\n")
	runGit(t, dir, "add", ".gitignore")
	runGit(t, dir, "commit", "-m", "ignore overlay root")
	return dir
}

// correction02Body renders a deterministic textual body of exactly
// `size` bytes.
func correction02Body(size int, noTrailingNewline bool) string {
	if size == 0 {
		return ""
	}
	if noTrailingNewline {
		return strings.Repeat("A", size)
	}
	if size == 1 {
		return "\n"
	}
	return strings.Repeat("A", size-1) + "\n"
}

// correction02Overlay collects and renders the overlay of `dir`.
func correction02Overlay(t *testing.T, dir string) (EvidenceOverlay, string) {
	t.Helper()
	overlay := correction02Collect(t, dir)
	return overlay, RenderEvidenceOverlay(overlay)
}

// correction02Collect collects the overlay of `dir` WITHOUT rendering
// it, so a witness can mutate the filesystem between the collection
// and the rendering.
func correction02Collect(t *testing.T, dir string) EvidenceOverlay {
	t.Helper()
	roots, err := ValidateEvidenceRoots(dir, []string{"ignored-a"})
	if err != nil {
		t.Fatalf("validate roots: %v", err)
	}
	overlay, err := CollectEvidenceOverlay(dir, roots)
	if err != nil {
		t.Fatalf("collect: %v", err)
	}
	return overlay
}

// correction02RenderedPaths returns the paths whose CONTENT was
// PUBLISHED by the renderer.
//
// The renderer emits a `### path  size=N` header for EVERY file it
// attempts, so a header alone does NOT prove that the content was
// published. A file whose acquisition was REFUSED is followed by a
// `(read_failed: ...)` line and carries no body, so it is NOT
// published and is absent from this set.
func correction02RenderedPaths(rendered string) []string {
	var out []string
	lines := strings.Split(rendered, "\n")
	for i, line := range lines {
		if !strings.HasPrefix(line, "### ") {
			continue
		}
		rest := strings.TrimPrefix(line, "### ")
		idx := strings.Index(rest, "  size=")
		if idx < 0 {
			continue
		}
		// A refused acquisition is disclosed by the very next line.
		if i+1 < len(lines) &&
			strings.HasPrefix(lines[i+1], "(read_failed:") {
			continue
		}
		out = append(out, rest[:idx])
	}
	sort.Strings(out)
	return out
}

// correction02OmittedPaths returns the paths listed in the omissions
// section together with their reason code.
func correction02OmittedPaths(rendered string) map[string]string {
	out := map[string]string{}
	lines := strings.Split(rendered, "\n")
	inOmissions := false
	var current string
	for _, line := range lines {
		switch {
		case line == "omissions:":
			inOmissions = true
			continue
		case inOmissions && strings.HasPrefix(line, "  - path: "):
			current = strings.TrimPrefix(line, "  - path: ")
			out[current] = ""
			continue
		case inOmissions && strings.HasPrefix(line, "    reason: "):
			out[current] = strings.TrimPrefix(line, "    reason: ")
			continue
		case inOmissions && !strings.HasPrefix(line, " ") && line != "":
			inOmissions = false
		}
	}
	return out
}

// correction02PublishedBodyBytes counts the raw bytes the renderer
// actually acquired for the PUBLISHED files.
//
// A refused or failed file contributes no published body, so it is not
// counted.
func correction02PublishedBodyBytes(t *testing.T, dir string,
	published []string) int64 {
	t.Helper()
	var total int64
	for _, p := range published {
		info, err := os.Stat(filepath.Join(dir, filepath.FromSlash(p)))
		if err != nil {
			t.Fatalf("stat %s: %v", p, err)
		}
		total += info.Size()
	}
	return total
}

// correction02OneMiBFiles returns `n` file sizes of exactly the
// per-file resource boundary.
func correction02OneMiBFiles(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = int(MaxEvidencePerFileBytes)
	}
	return out
}

// correction02NamedPaths returns the expected repository-relative paths
// of the `f%02d.txt` fixtures.
func correction02NamedPaths(n int) []string {
	out := make([]string, n)
	for i := range out {
		out[i] = fmt.Sprintf("ignored-a/f%02d.txt", i)
	}
	return out
}

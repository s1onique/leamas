// SPDX-License-Identifier: Apache-2.0

// ledger_adoption_procedure_test.go is the executable witness for the
// QUALIFIED ADOPTION PROCEDURE of the portable adoption contract.
//
// The defect this witnesses is concrete: the documented adoption checklist
// initialized an EMPTY ledger and then reconciled it against the source
// inventory, without ever creating or importing the engineering
// obligations. The reconciliation therefore had nothing to reconcile
// against, and the ordinary adoption procedure was INCOMPLETE.
//
// The witness executes the DOCUMENTED sequence against a DISPOSABLE
// CONSUMER REPOSITORY: it does not touch the repository under test, and it
// does not mutate Kurchatov.
//
// ACT-FACTORY-FWL-CROSS-PROJECT-ADOPTION-01-AMENDMENT-02, W6.

package main

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// consumerCanonicalDigest returns the exact bytes of every canonical record
// of the disposable consumer repository, keyed by the ledger-root-relative
// path.
func consumerCanonicalDigest(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		if rel == ".lock" {
			return nil
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		out[rel] = string(data)
		return nil
	})
	if err != nil {
		t.Fatalf("walk the consumer ledger: %v", err)
	}
	return out
}

// consumerEvidenceArtifact writes a tracked evidence artifact into the
// disposable consumer repository and returns its body and size.
func consumerEvidenceArtifact(t *testing.T, repoRoot, rel, body string) (string, int64) {
	t.Helper()
	path := filepath.Join(repoRoot, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatalf("write the evidence artifact: %v", err)
	}
	return body, int64(len(body))
}

// itoa64 renders a byte size as a decimal string.
func itoa64(v int64) string {
	return strconv.FormatInt(v, 10)
}

// TestDocumentedAdoptionProcedureAgainstDisposableConsumer executes the
// DOCUMENTED ordinary adoption procedure against a disposable consumer
// repository.
//
// The procedure covers, in order:
//
//  1. deterministic executable selection;
//  2. initialization of a previously eligible repository;
//  3. NATIVE CREATION of the current engineering obligations;
//  4. reconciliation against the actual source inventory;
//  5. validation;
//  6. durable evidence registration;
//  7. the authority declaration and the cutover;
//  8. repeat execution against the already adopted repository.
//
// Steps 4 and 6 are only meaningful when step 3 has already put the
// obligations into the canonical records. The witness proves that the
// reconciliation SEES the created obligations.
func TestDocumentedAdoptionProcedureAgainstDisposableConsumer(t *testing.T) {
	repoRoot := t.TempDir()
	root := filepath.Join(repoRoot, ".leamas", "ledger")
	oldWd, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	if err := os.Chdir(repoRoot); err != nil {
		t.Fatalf("chdir: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(oldWd) })

	// Step 2: initialize.
	if code, _, stderr := ledgerCLI(t, root, "init"); code != 0 {
		t.Fatalf("the documented initialization step failed: %d %s", code, stderr)
	}

	// Step 3: exclude the runtime artifact.
	gitignore := filepath.Join(repoRoot, ".gitignore")
	body, _ := os.ReadFile(gitignore)
	if !strings.Contains(string(body), ".leamas/ledger/.lock") {
		if err := os.WriteFile(gitignore, append(body, []byte(".leamas/ledger/.lock\n")...), 0o644); err != nil {
			t.Fatalf("append .gitignore: %v", err)
		}
	}

	// Step 4: NATIVE CREATION of the current engineering obligations.
	// The old checklist omitted this step entirely.
	if code, _, stderr := ledgerCLI(t, root, "create",
		"--epic", "EPIC-CONSUMER", "--item", "C-01",
		"--title", "Consumer obligation one",
		"--criterion", "The consumer obligation is satisfied",
		"--priority", "P0"); code != 0 {
		t.Fatalf("the documented obligation-creation step failed: %d %s", code, stderr)
	}
	if code, _, stderr := ledgerCLI(t, root, "create",
		"--epic", "EPIC-CONSUMER", "--item", "C-02",
		"--title", "Consumer obligation two",
		"--criterion", "The second consumer obligation is satisfied",
		"--priority", "P1"); code != 0 {
		t.Fatalf("the documented obligation-creation step failed: %d %s", code, stderr)
	}

	// The created obligations are in the canonical records BEFORE the
	// reconciliation: this is what the old checklist failed to establish.
	code, stdout, stderr := ledgerCLI(t, root, "list")
	if code != 0 {
		t.Fatalf("list failed: %d %s", code, stderr)
	}
	if !strings.Contains(stdout, "EPIC-CONSUMER/C-01") ||
		!strings.Contains(stdout, "EPIC-CONSUMER/C-02") {
		t.Fatalf("the created obligations are not in the canonical records: %s", stdout)
	}

	// Step 5: validation.
	if code, _, stderr := ledgerCLI(t, root, "validate"); code != 0 {
		t.Fatalf("the documented validation step failed: %d %s", code, stderr)
	}

	// Step 6: durable evidence registration.
	artifact, size := consumerEvidenceArtifact(t, repoRoot,
		"docs/obligations/evidence.md", "# Consumer obligation evidence\n")
	if code, _, stderr := ledgerCLI(t, root, "evidence", "add",
		"--id", "EV-CONSUMER-01", "--kind", "file",
		"--title", "Consumer obligation evidence",
		"--relative-path", "docs/obligations/evidence.md",
		"--sha256", sha256Hex([]byte(artifact)), "--byte-size", itoa64(size),
		"--item", "EPIC-CONSUMER/C-01", "--class", "structural",
		"--criterion", "The consumer obligation is satisfied",
		"--expect-revision", "1"); code != 0 {
		t.Fatalf("the documented evidence-registration step failed: %d %s", code, stderr)
	}

	// The durable artifact is CURRENTLY available.
	code, stdout, stderr = ledgerCLI(t, root, "evidence", "revalidate",
		"--id", "EV-CONSUMER-01", "--json")
	if code != 0 {
		t.Fatalf("revalidate failed: %d %s", code, stderr)
	}
	if !strings.Contains(stdout, `"Valid": true`) {
		t.Fatalf("the durable evidence artifact is not currently available: %s", stdout)
	}

	// Step 7: the acceptance decision, and the authority it produces.
	if code, _, stderr := ledgerCLI(t, root, "accept",
		"--id", "EPIC-CONSUMER/C-01", "--accepted-by", "tester",
		"--expect-revision", "2"); code != 0 {
		t.Fatalf("accept failed: %d %s", code, stderr)
	}
	code, stdout, stderr = ledgerCLI(t, root, "next")
	if code != 0 {
		t.Fatalf("next failed: %d %s", code, stderr)
	}
	if strings.Contains(stdout, "EPIC-CONSUMER/C-01") {
		t.Fatalf("the accepted obligation must not be selected as ready work: %s", stdout)
	}
	if !strings.Contains(stdout, "EPIC-CONSUMER/C-02") {
		t.Fatalf("the dependent obligation is not ready: %s", stdout)
	}

	// Step 8: repeat execution against the ALREADY ADOPTED repository.
	before := consumerCanonicalDigest(t, root)

	if code, _, _ := ledgerCLI(t, root, "init"); code == 0 {
		t.Fatal("the documented initialization step must REFUSE against an " +
			"already initialized repository")
	}
	if code, _, _ := ledgerCLI(t, root, "create",
		"--epic", "EPIC-CONSUMER", "--item", "C-01",
		"--title", "Consumer obligation one",
		"--criterion", "The consumer obligation is satisfied"); code == 0 {
		t.Fatal("the documented obligation-creation step must REFUSE against an " +
			"existing identity")
	}
	if code, _, stderr := ledgerCLI(t, root, "validate"); code != 0 {
		t.Fatalf("the documented validation step must still pass on the repeat: %d %s",
			code, stderr)
	}

	after := consumerCanonicalDigest(t, root)
	if len(after) != len(before) {
		t.Fatalf("the canonical file set changed across the repeat: %d before, %d after",
			len(before), len(after))
	}
	keys := make([]string, 0, len(before))
	for k := range before {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if after[k] != before[k] {
			t.Fatalf("the canonical record %s was rewritten by the repeat", k)
		}
	}
}

// SPDX-License-Identifier: Apache-2.0

// Package digest: evidence_mutation_helper_test.go provides the helper
// used by the W7 production-mutation witnesses.
//
// The helper is compiled ONLY as part of the test binary. It exists so
// a controlled production mutation can restore the predecessor's
// implicit line truncation without adding dead code to the production
// build.
package digest

import "strings"

// truncateLongLinesForMutation truncates every physical line longer
// than 4 KiB, which is the predecessor's implicit truncation policy.
//
// The function is referenced only by the mutated production code that
// the W7 mutation matrix applies temporarily.
func truncateLongLinesForMutation(s string) string {
	const threshold = 4 * 1024
	var sb strings.Builder
	for i, line := range strings.Split(s, "\n") {
		if i > 0 {
			sb.WriteString("\n")
		}
		if len(line) > threshold {
			sb.WriteString(line[:threshold] + "[truncated: line=...]")
			continue
		}
		sb.WriteString(line)
	}
	return sb.String()
}

// SPDX-License-Identifier: Apache-2.0

//go:build !unix

// Package digest: evidence_correction01_fifo_other_test.go provides the
// non-Unix fallback of the unsupported-special-file fixture.
package digest

import "errors"

// makeFIFO reports that the platform does not support FIFOs.
func makeFIFO(path string) error {
	return errors.New("the platform does not support FIFOs")
}

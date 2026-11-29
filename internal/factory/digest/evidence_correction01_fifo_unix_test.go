// SPDX-License-Identifier: Apache-2.0

//go:build unix

// Package digest: evidence_correction01_fifo_unix_test.go creates a
// FIFO for the unsupported-special-file witness.
//
// The witness needs a genuinely NON-REGULAR filesystem object, because
// a directory is refused by a different (and already covered) branch.
package digest

import "syscall"

// makeFIFO creates a named pipe at the given path.
func makeFIFO(path string) error {
	return syscall.Mkfifo(path, 0o644)
}

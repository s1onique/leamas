// SPDX-License-Identifier: Apache-2.0

//go:build unix

// Package digest: evidence_acquisition_open_unix.go defines the
// platform-specific NONBLOCKING open used by the acquisition
// authority.
//
// CORRECTION-01 (W5): the acquisition opens the descriptor it uses as
// its authority. A FIFO (or any other special object) would BLOCK the
// open until a writer appears, so the open is performed with
// O_NONBLOCK. The descriptor is then inspected and a non-regular
// object is refused EXPLICITLY, so the refusal is deterministic and
// never a hang.
package digest

import (
	"os"
	"syscall"
)

// openAcquisitionDescriptor opens the path with NONBLOCKING semantics.
//
// The returned descriptor is the acquisition authority: the caller
// MUST inspect it and refuse a non-regular object.
func openAcquisitionDescriptor(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
}

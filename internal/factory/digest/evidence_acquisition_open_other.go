// SPDX-License-Identifier: Apache-2.0

//go:build !unix

// Package digest: evidence_acquisition_open_other.go defines the
// platform-specific open used by the acquisition authority on
// platforms without O_NONBLOCK.
package digest

import "os"

// openAcquisitionDescriptor opens the path read-only.
//
// The returned descriptor is the acquisition authority: the caller
// MUST inspect it and refuse a non-regular object.
func openAcquisitionDescriptor(path string) (*os.File, error) {
	return os.Open(path)
}

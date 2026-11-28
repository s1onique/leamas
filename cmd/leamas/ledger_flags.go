package main

import (
	"flag"
	"strings"
)

// repeatableString is a REPEATABLE string flag.
//
// The standard library string flag keeps only the LAST occurrence of a
// repeated flag, so a repeatable flag built on it silently discards the
// earlier values. This type accumulates every occurrence instead.
//
// The newline-separated form stays supported: each occurrence may itself
// carry newline-separated values, and every non-empty line becomes one
// element of the resulting list.
type repeatableString struct {
	// values holds the RAW occurrences, in the order they were given.
	values []string
}

// String renders the accumulated values. It satisfies the flag.Value
// interface.
func (r *repeatableString) String() string {
	if r == nil {
		return ""
	}
	return strings.Join(r.values, "\n")
}

// Set records one occurrence of the flag. It satisfies the flag.Value
// interface.
func (r *repeatableString) Set(value string) error {
	r.values = append(r.values, value)
	return nil
}

// Provided reports whether the flag occurred at least once.
//
// It distinguishes "the caller did not mention the flag" from "the caller
// mentioned the flag with an empty value".
func (r *repeatableString) Provided() bool {
	return r != nil && len(r.values) > 0
}

// List renders the accumulated values as the trimmed, non-empty list.
//
// Every occurrence may carry newline-separated values, so the list is the
// concatenation of the split lines of every occurrence, in order.
func (r *repeatableString) List() []string {
	out := []string{}
	if r == nil {
		return out
	}
	for _, occurrence := range r.values {
		for _, part := range strings.Split(occurrence, "\n") {
			trimmed := strings.TrimSpace(part)
			if trimmed == "" {
				continue
			}
			out = append(out, trimmed)
		}
	}
	return out
}

// repeatableStringFlag registers a repeatable string flag and returns the
// accumulator.
func repeatableStringFlag(fs *flag.FlagSet, name, usage string) *repeatableString {
	value := &repeatableString{}
	fs.Var(value, name, usage)
	return value
}

// Package main provides the factory digest command handler.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/s1onique/leamas/internal/factory/digest"
	"github.com/s1onique/leamas/internal/factory/output"
)

// digestArgs holds parsed arguments for the digest command.
type digestArgs struct {
	mode          digest.Mode
	hasDirty      bool
	hasStaged     bool
	hasRange      bool
	output        string
	rangeSpec     string
	evidencePaths []string
	// budget is the effective evidence budget policy.
	//
	// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01: the DEFAULT is
	// UNLIMITED. A finite budget is only ever used when the caller
	// explicitly requests one.
	budget digest.EvidenceBudget
}

// parseDigestArgs parses command-line arguments for the digest command.
func parseDigestArgs(args []string) (digestArgs, error) {
	result := digestArgs{}

	for i := 0; i < len(args); i++ {
		// The budget flags accept BOTH spellings (`--flag value` and
		// `--flag=value`). They are matched by PREFIX here because
		// the switch below matches exact argument strings. The
		// parsing itself lives in exactly ONE place: parseBudgetFlag.
		if args[i] == "--max-total-bytes" ||
			strings.HasPrefix(args[i], "--max-total-bytes=") {
			value, extra, err := parseBudgetFlag(args, i, "--max-total-bytes")
			if err != nil {
				return digestArgs{}, err
			}
			result.budget.MaxTotalBytes = value
			i += extra
			continue
		}
		if args[i] == "--max-file-bytes" ||
			strings.HasPrefix(args[i], "--max-file-bytes=") {
			value, extra, err := parseBudgetFlag(args, i, "--max-file-bytes")
			if err != nil {
				return digestArgs{}, err
			}
			result.budget.MaxFileBytes = value
			i += extra
			continue
		}
		switch args[i] {
		case "--dirty":
			result.hasDirty = true
			result.mode = digest.ModeDirty
		case "--staged":
			result.hasStaged = true
			result.mode = digest.ModeStaged
		case "--range":
			if i+1 >= len(args) {
				return digestArgs{}, errors.New("--range requires a revision range argument")
			}
			if strings.HasPrefix(args[i+1], "-") {
				return digestArgs{}, errors.New("--range requires a revision range argument")
			}
			result.hasRange = true
			result.rangeSpec = args[i+1]
			result.mode = digest.ModeRange
			i++
		case "--output":
			if i+1 >= len(args) {
				return digestArgs{}, errors.New("--output requires a path argument")
			}
			result.output = args[i+1]
			i++
		case "--evidence-path":
			if i+1 >= len(args) {
				return digestArgs{}, errors.New("--evidence-path requires a path argument")
			}
			if strings.HasPrefix(args[i+1], "-") && args[i+1] != "-" {
				return digestArgs{}, errors.New("--evidence-path requires a path argument")
			}
			result.evidencePaths = append(result.evidencePaths, args[i+1])
			i++
		default:
			return digestArgs{}, fmt.Errorf("unknown flag: %s", args[i])
		}
	}

	// Validate mutual exclusivity
	if result.hasDirty && result.hasStaged {
		return digestArgs{}, errors.New("cannot specify both --dirty and --staged")
	}
	if result.hasDirty && result.hasRange {
		return digestArgs{}, errors.New("cannot specify both --dirty and --range")
	}
	if result.hasStaged && result.hasRange {
		return digestArgs{}, errors.New("cannot specify both --staged and --range")
	}

	// Default to auto mode if no mode specified
	if result.mode == "" {
		result.mode = digest.ModeAuto
	}

	// Validate required --output
	if result.output == "" {
		return digestArgs{}, errors.New("--output is required")
	}

	// Validate the effective evidence budget BEFORE any evidence is
	// generated.
	//
	// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01: a negative budget is an
	// invalid configuration and is refused. The zero value means
	// UNLIMITED, which is the DEFAULT.
	if err := result.budget.Validate(); err != nil {
		return digestArgs{}, err
	}

	return result, nil
}

// parseBudgetFlag parses an evidence budget flag.
//
// Both spellings are accepted: `--max-total-bytes 4096` and
// `--max-total-bytes=4096`.
//
// The returned `extra` is the number of ADDITIONAL argument slots the
// flag consumes BEYOND the flag slot itself:
//
//	inline spelling (`--flag=value`) -> extra == 0
//	separated spelling (`--flag value`) -> extra == 1
//
// ACT-LEAMAS-DIGEST-UNBOUNDED-DEFAULT-01-AMENDMENT-01 (W1): the
// predecessor returned the TOTAL number of slots (2 for the
// separated spelling) and the caller advanced the cursor by that
// amount IN ADDITION to the loop increment. The value slot was
// therefore skipped twice and the argument following the budget
// value was silently consumed as if it were a flag.
//
// The value MUST be a non-negative decimal integer. A negative value,
// a malformed value and an overflowing value are all REJECTED.
func parseBudgetFlag(args []string, i int, flag string) (int64, int, error) {
	arg := args[i]
	if inline, ok := strings.CutPrefix(arg, flag+"="); ok {
		value, err := digest.ParseBudgetBytes(inline)
		if err != nil {
			return 0, 0, fmt.Errorf("invalid %s: %w", flag, err)
		}
		return value, 0, nil
	}
	if i+1 >= len(args) {
		return 0, 0, fmt.Errorf("%s requires a byte count argument", flag)
	}
	value, err := digest.ParseBudgetBytes(args[i+1])
	if err != nil {
		return 0, 0, fmt.Errorf("invalid %s: %w", flag, err)
	}
	return value, 1, nil
}

func formatElapsed(d time.Duration) string {
	return fmt.Sprintf("%.2fs", d.Seconds())
}

// runFactoryDigest runs the digest command with the given arguments.
// It returns 0 on success, non-zero on failure.
func runFactoryDigest(args []string, stdout, stderr io.Writer, writeDigest func(digest.Options) error) int {
	return runFactoryDigestWithClock(args, stdout, stderr, writeDigest, time.Now, time.Since)
}

func runFactoryDigestWithClock(
	args []string,
	stdout, stderr io.Writer,
	writeDigest func(digest.Options) error,
	now func() time.Time,
	since func(time.Time) time.Duration,
) int {
	startedAt := now()

	parsed, err := parseDigestArgs(args)
	if err != nil {
		fmt.Fprintf(stderr, "ERROR: %s\n", err)
		printDigestUsageTo(stderr)
		return 1
	}

	// Resolve the binary path that is producing this digest. The
	// authority resolver records the path, SHA-256, declared
	// version, and embedded VCS revision so downstream consumers
	// can detect incompatible stale binaries.
	binaryPath, binaryErr := os.Executable()
	if binaryErr != nil {
		fmt.Fprintf(stderr, "ERROR: cannot resolve executable path: %v\n", binaryErr)
		return 1
	}

	opts := digest.Options{
		Mode:           parsed.mode,
		Output:         parsed.output,
		ToolBinaryPath: binaryPath,
		EvidencePaths:  parsed.evidencePaths,
		Budget:         parsed.budget,
	}
	if parsed.hasRange {
		opts.Range = parsed.rangeSpec
	}

	if err := writeDigest(opts); err != nil {
		fmt.Fprintf(stderr, "ERROR: %v\n", err)
		return 1
	}
	elapsed := since(startedAt)

	// Use output package for consistent formatting
	result := output.NewResult("digest")
	result.SetOK()
	result.AddField("output", opts.Output)
	result.AddField("mode", string(parsed.mode))
	if len(parsed.evidencePaths) > 0 {
		result.AddField("evidence_paths", strings.Join(parsed.evidencePaths, ","))
	}
	result.AddField("time", formatElapsed(elapsed))
	output.WriteLine(stdout, *result)
	return 0
}

// handleFactoryDigest handles the `leamas factory digest` command.
func handleFactoryDigest() {
	os.Exit(runFactoryDigest(os.Args[3:], os.Stdout, os.Stderr, digest.Write))
}

// printDigestUsage prints usage information to stdout.
func printDigestUsage() {
	printDigestUsageTo(os.Stdout)
}

// printDigestUsageTo prints usage information to the given writer.
func printDigestUsageTo(w io.Writer) {
	fmt.Fprintln(w, "Usage: leamas factory digest [flags]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Flags:")
	fmt.Fprintln(w, "  --dirty                       Include unstaged, staged, and untracked changes")
	fmt.Fprintln(w, "  --staged                      Include only staged changes")
	fmt.Fprintln(w, "  --range <rev-range>           Include changes in revision range")
	fmt.Fprintln(w, "  --evidence-path <path>        Include ignored-untracked files under <path> as evidence overlay (repeatable)")
	fmt.Fprintln(w, "  --max-total-bytes <n>         Explicit aggregate evidence budget in bytes (default 0 = unlimited)")
	fmt.Fprintln(w, "  --max-file-bytes <n>          Explicit per-file evidence budget in bytes (default 0 = unlimited)")
	fmt.Fprintln(w, "  --output <path>               Output path (required)")
}

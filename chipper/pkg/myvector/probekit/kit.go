package probekit

import (
	"cmp"
	"fmt"
	"os"
	"slices"
)

// AtExit, when set, runs before Die exits: a probe's temp-dir cleanup.
var AtExit func()

// Die prints the message to stderr, runs AtExit and exits with code.
func Die(code int, format string, a ...any) {
	fmt.Fprintf(os.Stderr, format+"\n", a...)
	if AtExit != nil {
		AtExit()
	}
	os.Exit(code)
}

// Median is the upper median of xs (0 when empty); xs is not reordered.
func Median[T cmp.Ordered](xs []T) T {
	if len(xs) == 0 {
		var zero T
		return zero
	}
	s := slices.Clone(xs)
	slices.Sort(s)
	return s[len(s)/2]
}

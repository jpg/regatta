package regexp

import "sync/atomic"

// This file, and the lines marked "hook" in the other files, are not part of
// the change. Without a hook the package behaves as the change does.

// A Hook sets the limits of the DFA and counts what it did.
type Hook struct {
	// All sends every search to the DFA except those with Longest set, from
	// CompilePOSIX or from a reader, which it cannot run.
	All bool

	// These replace the constants of the same names. Zero keeps them.
	MaxStates, MaxOther int
	// NoBackoff tries the DFA again at once after it gave up.
	NoBackoff bool

	Others   atomic.Int64 // searches that the other matchers ran alone
	Skipped  atomic.Int64 // searches left to them after the DFA gave up
	Answered atomic.Int64 // searches that the DFA answered alone
	Started  atomic.Int64 // searches in which it found the start, and another matcher the groups
	GaveUp   atomic.Int64 // searches in which its cache filled up
	Resets   atomic.Int64 // caches cleared
	NoStart  atomic.Int64 // searches in which the two directions disagreed
}

// CompileHook is like Compile, or CompilePOSIX, with a hook attached.
func CompileHook(expr string, posix bool, h *Hook) (*Regexp, error) {
	compile := Compile
	if posix {
		compile = CompilePOSIX
	}
	re, err := compile(expr)
	if err != nil {
		return nil, err
	}
	re.hook = h
	return re, nil
}

func (h *Hook) maxStates() int {
	if h != nil && h.MaxStates > 0 {
		return h.MaxStates
	}
	return dfaMaxStates
}

func (h *Hook) maxOther() int {
	if h != nil && h.MaxOther > 0 {
		return h.MaxOther
	}
	return dfaMaxOther
}

// none stands for a missing hook, so that the counts have somewhere to go.
var none Hook

func (h *Hook) or() *Hook {
	if h == nil {
		return &none
	}
	return h
}

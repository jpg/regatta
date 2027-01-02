package regexp

import (
	"embed"
	"io"
	"strings"
	"sync/atomic"
)

// This file, and the lines marked "hook" in the other files, are the only
// differences between this package and Go's regexp.

// Matcher names one of Go's matchers.
type Matcher int

const (
	Auto Matcher = iota // choose as Go does
	OnePass
	Backtrack
	NFA
	numMatchers
)

func (m Matcher) String() string {
	return [...]string{"auto", "onepass", "backtrack", "nfa"}[m]
}

// maxForcedBits bounds the memory of a forced backtracker, in bits.
const maxForcedBits = 16 * maxBacktrackVector

// A Hook controls how a Regexp searches and records what it did.
type Hook struct {
	// Force sends every search to one matcher, whatever the input length.
	// If that matcher cannot run the search, Go's own choice runs instead
	// and the search is counted in Declined.
	Force Matcher

	// Next, if it is set, gives Force for each search in turn.
	Next func() Matcher

	// BitVector replaces maxBacktrackVector, the size limit in bits of the
	// backtracker's memory, when Go's own choice is made. Zero keeps it.
	BitVector int

	TooShort atomic.Int64              // searches ended by minInputLen
	Calls    [numMatchers]atomic.Int64 // searches run, by matcher
	Declined atomic.Int64              // searches the forced matcher refused
	Runes    [numMatchers]atomic.Int64 // characters read, by matcher
	Scanned  atomic.Int64              // bytes passed over by prefix search
}

// DefaultHook applies to patterns compiled by Compile and CompilePOSIX.
// It is for running Go's own tests, and must be set before compiling.
var DefaultHook *Hook

// CompileHook is like Compile, or CompilePOSIX, with a hook attached.
func CompileHook(expr string, posix bool, h *Hook) (*Regexp, error) {
	var re *Regexp
	var err error
	if posix {
		re, err = CompilePOSIX(expr)
	} else {
		re, err = Compile(expr)
	}
	if err != nil {
		return nil, err
	}
	re.setHook(h)
	return re, nil
}

func (re *Regexp) setHook(h *Hook) {
	re.hook = h
}

// ProgLen returns the number of instructions in the program.
func (re *Regexp) ProgLen() int { return len(re.prog.Inst) }

// HasOnePass reports whether Go would use the one-pass matcher.
func (re *Regexp) HasOnePass() bool { return re.onepass != nil }

// BitStateLen returns the input length from which Go stops backtracking.
func (re *Regexp) BitStateLen() int { return re.maxBitStateLen }

// AllWithin reports whether an NFA reads no more than limit characters of s to
// find every match. It stops at the match at which that is clear.
func (re *Regexp) AllWithin(s string, limit int64) bool {
	c := *re
	c.hook = &Hook{Force: NFA}
	within := func() bool { return c.hook.Runes[NFA].Load()+c.hook.Scanned.Load() <= limit }
	for range c.matches(s, nil, -1, 2) {
		if !within() {
			return false
		}
	}
	return within()
}

// choose returns the matcher for a search. TooShort reports that the search
// needs no matcher.
func (re *Regexp) choose(r io.RuneReader, n int) (m Matcher, tooShort bool) {
	h := re.hook
	force := h.Force
	if h.Next != nil {
		force = h.Next()
	}
	switch force {
	case OnePass:
		if re.onepass != nil {
			return OnePass, false
		}
		h.Declined.Add(1)
	case Backtrack:
		if r == nil && len(re.prog.Inst)*(n+1) <= maxForcedBits {
			return Backtrack, false
		}
		h.Declined.Add(1)
	case NFA:
		return NFA, false
	}
	if r == nil && n < re.minInputLen {
		return Auto, true
	}
	if re.onepass != nil {
		return OnePass, false
	}
	limit := re.maxBitStateLen
	if h.BitVector > 0 && limit > 0 {
		limit = h.BitVector / len(re.prog.Inst)
	}
	if r == nil && n < limit {
		return Backtrack, false
	}
	return NFA, false
}

// findHook is find with the choice of matcher made by the hook.
func (re *Regexp) findHook(r io.RuneReader, b []byte, s string, pos int, ncap int, dstCap []int) []int {
	matcher, short := re.choose(r, len(b)+len(s))
	if short {
		re.hook.TooShort.Add(1)
		return nil
	}
	re.hook.Calls[matcher].Add(1)
	if matcher != OnePass && re.onepass != nil {
		// The prefix kept for a one-pass program is the text after ^. The
		// other matchers expect the prefix of the whole program.
		re = re.withoutOnePass()
	}
	switch matcher {
	case OnePass:
		return re.doOnePass(r, b, s, pos, ncap, dstCap)
	case Backtrack:
		return re.backtrack(b, s, pos, ncap, dstCap)
	}
	return re.runNFA(r, b, s, pos, ncap, dstCap)
}

func (re *Regexp) withoutOnePass() *Regexp {
	c := *re
	c.onepass = nil
	c.prefix, c.prefixComplete = c.prog.Prefix()
	c.prefixBytes = []byte(c.prefix)
	c.prefixRune, c.prefixEnd = 0, 0
	for _, c.prefixRune = range c.prefix {
		break
	}
	return &c
}

// count records what a search read. It is called when the search ends.
func (i *inputs) count(re *Regexp, m Matcher) {
	if re.hook == nil {
		return
	}
	re.hook.Runes[m].Add(i.bytes.n + i.string.n + i.reader.n)
	re.hook.Scanned.Add(i.bytes.scanned + i.string.scanned)
	i.bytes.n, i.string.n, i.reader.n = 0, 0, 0
	i.bytes.scanned, i.string.scanned = 0, 0
}

func scanned(index, rest int) int64 {
	if index < 0 {
		return int64(rest)
	}
	return int64(index)
}

// TestData holds Go's test data, for use as patterns and texts.
//
//go:embed testdata/*.dat testdata/*.txt testdata/*.bz2 find_test.go
var TestData embed.FS

// ForceFromEnv sets DefaultHook from a matcher name, for Go's own tests.
func ForceFromEnv(name string) bool {
	for m := Auto; m < numMatchers; m++ {
		if strings.EqualFold(m.String(), name) {
			DefaultHook = &Hook{Force: m}
			return true
		}
	}
	return false
}

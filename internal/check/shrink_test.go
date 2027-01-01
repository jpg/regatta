package check

import (
	"testing"
	"time"
)

// A waiter misses a match in every text of two bytes or more, and never comes
// back from one of a single byte.
type waiter struct{ Regexp }

func (w waiter) FindStringIndex(s string) []int {
	switch len(s) {
	case 0:
		return w.Regexp.FindStringIndex(s)
	case 1:
		select {}
	}
	return nil
}

// Making a case smaller must end, whatever the engine does with the smaller ones.
func TestShrink(t *testing.T) {
	engines["waiter"] = func() *Engine {
		e := *refEngine
		e.Compile = func(pat string) (Regexp, error) {
			re, err := refEngine.Compile(pat)
			return waiter{re}, err
		}
		return &e
	}
	defer delete(engines, "waiter")
	d := &Difference{Engine: "waiter", Kind: "result", Mode: "perl", Method: "FindStringIndex", Pattern: "(a)+", Text: "aaaaaaa"}
	start := time.Now()
	if !shrinkFrom(d, nil, 200*time.Millisecond, false) {
		t.Fatal("the case does not fail")
	}
	if time.Since(start) > 10*time.Second || len(d.Text) < 2 || len(d.Text) > 6 || d.Want == d.Got || d.Want == "" {
		t.Errorf("after %v: %+v", time.Since(start), d)
	}
}

// Runs leave out the patterns that Go gets wrong, in all modes, as the functions
// of the package take Perl's syntax even then.
func TestGoFault(t *testing.T) {
	for _, mode := range Modes {
		for pat, want := range map[string]bool{
			GoFaultPattern:       true,
			`^ab\x{D800}c`:       true,
			`^(?:ab\x{DFFF})c`:   true,
			`ab\x{D800}c`:        false,
			`^ab\x{FFFD}c`:       false,
			`^a[\x{D800}\x{41}]`: false,
			`^(`:                 false,
		} {
			if got := goFault(pat, mode); got != want {
				t.Errorf("goFault(%q, %q) = %v", pat, mode, got)
			}
		}
	}
}

package regexp

import (
	"fmt"
	"os"
	"testing"
)

// TestMain runs Go's own tests with the matcher named by REGEXP_FORCE.
func TestMain(m *testing.M) {
	if name := os.Getenv("REGEXP_FORCE"); name != "" && !ForceFromEnv(name) {
		fmt.Fprintln(os.Stderr, "unknown matcher", name)
		os.Exit(2)
	}
	code := m.Run()
	if h := DefaultHook; h != nil {
		fmt.Printf("forced %v: tooshort=%d onepass=%d backtrack=%d nfa=%d declined=%d\n", h.Force, h.TooShort.Load(),
			h.Calls[OnePass].Load(), h.Calls[Backtrack].Load(), h.Calls[NFA].Load(), h.Declined.Load())
	}
	os.Exit(code)
}

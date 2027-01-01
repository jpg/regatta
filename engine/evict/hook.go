package regexp

import "sync/atomic"

// This file, and the lines marked "hook" in the other files, are not part of
// the engine. scripts/vendor-engine.sh adds them.

var hookCounts struct {
	answered, matched, gaveUp, nothing, others, clears, evicted atomic.Int64
}

func hookCount(result dfaResult, groups bool) {
	switch {
	case result == dfaGaveUp:
		hookCounts.nothing.Add(1)
	case result == dfaMatch && groups:
		hookCounts.matched.Add(1)
	default:
		hookCounts.answered.Add(1)
	}
}

// HookStats returns the searches that the DFAs answered alone, in which they
// found that another matcher had to find the captures, and in which they gave
// up; those they passed on without a try, and those that did not ask them; the
// tables cleared, and the patterns dropped for want of memory.
func HookStats() [7]int64 {
	c := &hookCounts
	gaveUp := c.gaveUp.Load()
	return [7]int64{c.answered.Load(), c.matched.Load(), gaveUp, c.nothing.Load() - gaveUp, c.others.Load(), c.clears.Load(), c.evicted.Load()}
}

// hookMaxStates is a limit on the states of a DFA, so that some forms have few.
var hookMaxStates = 1 << 30

const hookAll, hookNFA, hookWord = true, false, false

func init() {
	dfaWarmUp, dfaMinText, dfaMinTwice, dfaMaxSkipGroups, dfaNear, dfaSkip, dfaDropCost = 0, 0, 0, 0, 0, 0, 1<<30
	dfaTotalLimit, dfaEachLimit, dfaMaxIdle, dfaDropCost = 256<<10, 16<<10, 1, 1<<30
}

package check

import (
	"math/rand/v2"
	"testing"

	"github.com/jpg/regatta/ref/regexp/syntax"
)

// Large patterns have to pass the numbers that an engine may store in too few
// bits, but not use up the memory. Hard texts have to keep a DFA from using a
// state again.
func TestLarge(t *testing.T) {
	g := &generator{r: rand.New(rand.NewPCG(1, 0)), corpora: corpora()}
	instructions, kinds, ascii, waiting := 0, 0, 0, 0
	for range 400 {
		pat, _ := g.large()
		if _, err := compile(refEngine, pat, "perl"); err != nil {
			t.Fatalf("Go refuses %.100q: %v", pat, err)
		}
		s := newSampler(g, pat, syntax.Perl, true)
		instructions = max(instructions, len(s.prog.Inst))
		starts := map[rune]bool{}
		for i := range s.prog.Inst {
			for k, c := range s.prog.Inst[i].Rune {
				starts[c+rune(k%2)] = true // where a range starts, or the next character after it
			}
		}
		n := 0
		for c := range starts {
			if c < 0x80 {
				n++
			}
		}
		kinds, ascii = max(kinds, len(starts)), max(ascii, n)
		set := newThreads(s.prog)
		set.follow(uint32(s.prog.Start), -1)
		waiting = max(waiting, len(set.runes))
		if kept := 8 * s.prog.NumCap * len(set.runes); kept > 8<<20 {
			t.Errorf("Go's NFA takes %d MB for the groups of %.100q", kept>>20, pat)
		}
	}
	t.Logf("at most %d instructions, %d kinds of character, %d in ASCII, %d threads", instructions, kinds, ascii, waiting)
	if instructions < 1<<16 || kinds < 1000 || ascii < 60 || waiting < 1000 {
		t.Error("the patterns are not large enough")
	}

	for _, pat := range []string{"(?:a|b)*a[ab]{12}c", "a.{500}c", "(?i)(?:one|two|three|thirteen)[a-z]{40}!"} {
		s := newSampler(g, pat, syntax.Perl, true)
		states := func(text []byte) (met, n int) {
			now, next := newThreads(s.prog), newThreads(s.prog)
			now.follow(uint32(s.prog.Start), -1)
			all := map[uint64]bool{now.sum: true}
			for _, c := range string(text) {
				next.clear()
				for _, pc := range now.runes {
					if inst := &s.prog.Inst[pc]; inst.MatchRune(c) {
						next.follow(inst.Out, c)
					}
				}
				next.follow(uint32(s.prog.Start), c)
				all[next.sum] = true
				now, next = next, now
				n++
			}
			return len(all), n
		}
		hard, n := states(s.hard(2000))
		easy, _ := states(s.noise(nil, n))
		t.Logf("%s: %d states in %d hard characters, and %d in as many at random", pat, hard, n, easy)
		if hard < n*6/10 || hard < 2*easy {
			t.Errorf("%s: %d states in %d hard characters", pat, hard, n)
		}
	}
}

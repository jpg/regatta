package check

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/jpg/regatta/ref/regexp/syntax"
)

// This file makes large patterns, and texts that take an engine from one new
// state to the next. An engine that builds the states of a DFA as it goes finds
// both hard: a state holds many threads, the table has many columns, and its
// room is soon used up.

// size returns a number from lo to hi, as often below their geometric mean as
// above it.
func (g *generator) size(lo, hi int) int {
	return int(math.Round(float64(lo) * math.Pow(float64(hi)/float64(lo), g.r.Float64())))
}

// large returns a pattern of some hundred to some ten thousand instructions.
func (g *generator) large() (pat, source string) {
	flags := pick(g, []string{"", "", "", "(?i)", "(?m)", "(?s)"})
	switch g.r.IntN(8) {
	case 0, 1:
		return flags + g.longRepeats(), "long repeats"
	case 2, 3:
		return flags + g.longList(), "long lists"
	case 4:
		return flags + g.around(g.longWord(g.size(100, 20_000))), "long words"
	case 5:
		if g.oneIn(2) {
			return flags + g.nested(g.size(50, 300)), "deep nesting"
		}
		return flags + strings.Repeat(pick(g, []string{"(a)", "(a)?", "([ab])"}), g.size(50, 1000)), "many groups"
	}
	return flags + g.manyKinds(), "many kinds of character"
}

// longRepeats returns a pattern with counts of up to 1,000, the most that Go
// allows, also for a repeat inside another.
func (g *generator) longRepeats() string {
	parts := []string{"[ab]", "[ab]", ".", "\\w", "\\pL", "[^b]", "(a|b)", "(?:a|ab)", "(?:a|b|ba)", "(?:a?)", "(?:ab?)", "(?:a|é)", "(?:[ab]c?)", "(?:\\b|a)"}
	ends := []string{"", "", "b", "c", "\\d", "(c|é)", "\\n", "\\b", "$"}
	repeat := func(most int) string {
		n := min(most, pick(g, []int{1000, 999, 500, 257, 256, 255, g.size(20, 1000), g.size(20, 1000), g.size(20, 1000), g.size(20, 1000)}))
		return pick(g, parts) + fmt.Sprintf(pick(g, []string{"{%d}", "{%d}", "{%d}", "{%d,}", "{0,%d}", "{1,%d}"}), n) + pick(g, []string{"", "", "", "?"})
	}
	p := pick(g, []string{"", "a", "a", "[ac]", "(a)", "\\b", "^", "(a|b)*a", "(?:^|c)"})
	for range 1 + g.r.IntN(2) {
		if g.oneIn(4) {
			n := g.size(2, 50)
			p += "(?:" + repeat(1000/n) + pick(g, ends[2:]) + fmt.Sprintf("){%d}", n)
		} else {
			p += repeat(1000)
		}
		p += pick(g, ends)
	}
	return p
}

// around puts what programs write around a list.
func (g *generator) around(list string) string {
	return fmt.Sprintf(pick(g, []string{"%s", "(%s)", "\\b(?:%s)\\b", "^(?:%s)$", "id=(%s)", "(?:%s)\\d", "(?:%s)+ ", "(a|b)*(?:%s)"}), list)
}

// longList returns a list of 50 to 5,000 words, some of which begin others. One
// list in 20 has 12,000, for more instructions than 16 bits can number.
func (g *generator) longList() string {
	from := pick(g, []struct {
		first rune
		n     int
	}{{'a', 2}, {'a', 4}, {'a', 26}, {'a', 26}, {'α', 25}, {'一', 300}, {'一', 3000}})
	n, most, groups := g.size(50, 5000), 8, g.oneIn(6)
	switch {
	case groups: // Go's NFA has a place for each group in each thread, so more than this take gigabytes
		n = g.size(50, 500)
	case g.oneIn(20):
		n = 12_000
	}
	if from.n < 10 {
		most = 14
	}
	// Each may begin with a loop, as in .+ error|.+ warning. Most of an engine's
	// threads then stay where they are, and states differ in the last few.
	loops := g.oneIn(3)
	if loops {
		n = g.size(50, 500)
	}
	l := make([]string, n)
	for i := range l {
		if loops {
			l[i] = pick(g, []string{".*", ".+", "[^b]+", "(?:a|[^b])+", "[^ ]* ", "\\pL+", "\\w+"})
		} else if i > 0 && g.oneIn(4) {
			l[i] = pick(g, l[:i])
		}
		for range 1 + g.r.IntN(most) {
			l[i] += string(from.first + rune(g.r.IntN(from.n)))
		}
	}
	if groups { // one for each word, as programs do to learn which it was
		return g.around("(" + strings.Join(l, ")|(") + ")")
	}
	return g.around(strings.Join(l, "|"))
}

// manyKinds returns a pattern that tells up to several thousand kinds of
// character apart, some of them in ASCII.
func (g *generator) manyKinds() string {
	blocks := []struct{ first, n int }{{0x20, 80}, {0xA0, 300}, {0x400, 250}, {0x4E00, 2000}, {0x1F300, 700}}
	class := func() string {
		b := pick(g, blocks)
		lo := b.first + g.r.IntN(b.n)
		return fmt.Sprintf("[\\x{%X}-\\x{%X}]", lo, lo+g.r.IntN(16))
	}
	l := make([]string, g.size(50, 2000))
	if g.oneIn(2) {
		// One after the other, so that states have few threads and there is
		// room for many.
		for i := range l {
			l[i] = class() + pick(g, []string{"", "", "", "?", "*", "+"})
		}
		return strings.Join(l, "")
	}
	for i := range l {
		l[i] = class() + pick(g, []string{"a", "b", "c?", "+b", class(), class() + "a"})
	}
	return g.around(strings.Join(l, "|"))
}

// largeText returns a text for a large pattern. Two in three are hard, and most
// of those have a match in them, or nearly one.
func (s *sampler) largeText() (text string, damaged bool) {
	if s.oneIn(3) {
		return s.text(0)
	}
	hard := s.hard(s.size(50, 5000))
	if s.oneIn(4) {
		return string(hard), false
	}
	b := s.sample(nil, s.tree)
	if s.oneIn(3) {
		b = s.damage(b)
		damaged = true
	}
	i := pick(s.generator, []int{0, len(hard), len(hard), s.r.IntN(len(hard) + 1)})
	b = slices.Concat(hard[:i], b, hard[i:])
	if s.oneIn(4) { // the same again with a small change, for states that are nearly the same
		b = b[:min(len(b), 3000)]
		for l := slices.Clone(b); len(b) < 4*len(l); {
			b = s.again(b, l)
		}
	}
	return string(b), damaged
}

// hard returns a text of up to n characters, each of which takes a DFA to a
// state it has not met, if one of a few that are tried does. Of those it takes
// the one that leads to the most threads, and not to a match. The method is from
// "Counting in Regexes Considered Harmful" (USENIX Security 2022). The text is
// shorter if there are many threads, which make it slow to search.
func (s *sampler) hard(n int) (text []byte) {
	prog := s.prog
	now, next, best := newThreads(prog), newThreads(prog), newThreads(prog)
	now.follow(uint32(prog.Start), -1)
	met := map[uint64]bool{}
	for work := 0; n > 0 && work < 200_000; n-- {
		work += len(now.runes)
		found, score, last := rune(-1), -1, rune(-1)
		for range 4 {
			c := pick(s.generator, s.alphabet)
			if len(now.runes) > 0 && s.oneIn(2) { // one that a thread waits for
				if inst := &prog.Inst[pick(s.generator, now.runes)]; (inst.Op == syntax.InstRune || inst.Op == syntax.InstRune1) && len(inst.Rune) > 0 {
					c = pick(s.generator, inst.Rune)
				}
			}
			if c == last {
				continue
			}
			last = c
			next.clear()
			for _, pc := range now.runes {
				if inst := &prog.Inst[pc]; inst.MatchRune(c) {
					next.follow(inst.Out, c)
				}
			}
			next.follow(uint32(prog.Start), c)
			v := len(next.runes)
			if !met[next.sum] {
				v += len(prog.Inst)
			}
			if next.matched {
				v = 0
			}
			if v > score {
				found, score = c, v
				next, best = best, next
			}
		}
		text = s.rune(text, found, false)
		met[best.sum] = true
		now, best = best, now
	}
	return text
}

// threads are those of a program that wait for a character.
type threads struct {
	prog    *syntax.Prog
	seen    []uint32 // the round in which an instruction was last followed
	round   uint32
	runes   []uint32
	sum     uint64 // names the set
	matched bool
}

func newThreads(p *syntax.Prog) *threads {
	return &threads{prog: p, seen: make([]uint32, len(p.Inst)), round: 1}
}

func (t *threads) clear() {
	t.round++
	t.runes, t.sum, t.matched = t.runes[:0], 0, false
}

// follow adds the threads that pc leads to, after c or at the start of the text.
// It takes assertions about the next character to hold.
func (t *threads) follow(pc uint32, c rune) {
	for t.seen[pc] != t.round {
		t.seen[pc] = t.round
		inst := &t.prog.Inst[pc]
		switch inst.Op {
		case syntax.InstMatch:
			t.matched = true
			return
		case syntax.InstFail:
			return
		case syntax.InstAlt, syntax.InstAltMatch:
			t.follow(inst.Out, c)
			pc = inst.Arg
		case syntax.InstCapture, syntax.InstNop:
			pc = inst.Out
		case syntax.InstEmptyWidth:
			const before = syntax.EmptyBeginLine | syntax.EmptyBeginText
			if syntax.EmptyOp(inst.Arg)&before&^syntax.EmptyOpContext(c, 0) != 0 {
				return
			}
			pc = inst.Out
		default:
			t.runes = append(t.runes, pc)
			h := (uint64(pc) + 1) * 0x9E3779B97F4A7C15
			t.sum += h ^ h>>29
			return
		}
	}
}

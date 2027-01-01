package check

import (
	"bytes"
	"fmt"
	"math"
	"math/bits"
	"math/rand/v2"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/jpg/regatta/ref/regexp/syntax"
)

// A generator makes patterns and texts from a seeded source.
type generator struct {
	r       *rand.Rand
	corpora []*corpus
}

func pick[T any](g *generator, l []T) T { return l[g.r.IntN(len(l))] }

// oneIn reports true once in n calls.
func (g *generator) oneIn(n int) bool { return g.r.IntN(n) == 0 }

// Letters are few, so that parts of a pattern collide. K and s have case
// variants of another length (U+212A, U+017F), as do some others here.
var letters = []string{"a", "a", "a", "b", "b", "b", "c", "d", "k", "s", "K", "S", "A", "B", "x", "0", "1", "_", " ", "-", "é", "ß", "\u212A", "\u017F", "世", "Σ", "ς", "\\n", "\\t", "\\.", "\\x{FFFD}", "😀"}

// folding holds every letter with more than two case variants, such as theta.
var folding = func() (l []string) {
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if n := unicode.SimpleFold(r); n != r && unicode.SimpleFold(n) != r {
			l = append(l, string(r))
		}
	}
	return l
}()

// Where the number of bytes of a character changes, the surrogates, and what
// else has a place of its own in UTF-8.
var edges = []rune{0, 0x7F, 0x80, 0x7FF, 0x800, 0xD7FF, 0xD800, 0xDFFF, 0xE000, 0xFFFD, 0xFFFF, 0x10000, 0x10FFFF}

var words = []string{"set", "in", "for", "foo", "bar", "baz", "foobar", "error", "fatal", "panic", "pass", "kelvin", "key", "secret", "token", "is", "the", "th", "mask", "sky", "a", "ab", "abb", "abc", "b", "\u00e9t\u00e9", "\u00df", "stra\u00dfe", "\u043c\u0438\u0440", "\u6771\u4eac", "a\u4e16", "\U0001F600b"}

var classes = []string{"[ab]", "[^a]", "[a-c]", "[^b\\n]", "[k-s]", "[[:alpha:]]", "\\w", "\\W", "\\d", "\\D", "\\s", "\\S", "\\pL", "\\p{Lu}", "\\PL", "[^\\x00-\\x7F]", "[é-ü]", "[0-9a-f]", "[^\\x{FFFD}]", "[\\x{FFFD}a]", "[ \\t]", "[\\t\\n]", ".", ".", "."}

var anchors = []string{"^", "$", "\\A", "\\z", "\\b", "\\b", "\\B", "(?m:^)", "(?m:$)"}

var quantifiers = []string{"*", "+", "?", "*?", "+?", "??", "{2}", "{0,2}", "{1,3}?", "{2,}", "{0}", "{3,5}", "{1}", "{0,1}", "{1,}?"}

// expr writes a random pattern of about size nodes.
func (g *generator) expr(size int) string {
	if size <= 1 {
		return g.atom()
	}
	switch g.r.IntN(12) {
	case 0, 1, 2, 3:
		n := 1 + g.r.IntN(size-1)
		return g.expr(n) + g.expr(size-n)
	case 4, 5:
		n := 1 + g.r.IntN(size-1)
		if g.oneIn(3) {
			// Alternatives that begin alike, which the parser factors.
			start := g.expr(1 + g.r.IntN(2))
			other := start
			if g.oneIn(4) { // or would but for the case of letters
				start = strings.ToUpper(pick(g, words))
				other = "(?i:" + start + ")"
			}
			if g.oneIn(2) {
				start, other = other, start
			}
			return "(?:" + start + g.expr(n) + "|" + other + g.expr(size-n) + ")"
		}
		return "(?:" + g.expr(n) + "|" + g.expr(size-n) + ")"
	case 6:
		return "(" + g.expr(size-1) + ")"
	case 7:
		return fmt.Sprintf("(?%s:%s)", pick(g, []string{"i", "s", "U", "m", "-s", "is"}), g.expr(size-1))
	case 8:
		return pick(g, []string{"(?P<name>", "(?<x>"}) + g.expr(size-1) + ")"
	default:
		return "(?:" + g.expr(size-1) + ")" + pick(g, quantifiers)
	}
}

func (g *generator) atom() string {
	switch g.r.IntN(12) {
	case 0, 1, 2, 3, 4:
		switch g.r.IntN(24) {
		case 0, 1:
			return pick(g, folding)
		case 2:
			return fmt.Sprintf("\\x{%X}", pick(g, edges))
		}
		return pick(g, letters)
	case 5, 6:
		return pick(g, words)
	case 7, 8:
		if g.oneIn(6) {
			return g.wideClass()
		}
		return pick(g, classes)
	case 9:
		return pick(g, anchors)
	case 10:
		return pick(g, letters[:6]) + pick(g, quantifiers)
	default:
		return pick(g, []string{"", "(?:)", "(a|ab)", "(?:|a)", "(a*)", ".*", ".*?", "(?s:.)", "(?s:.)*", "[a-z]+", "[^\\x00-\\x{10FFFF}]"})
	}
}

// wideClass returns a class of one or two ranges between any characters.
func (g *generator) wideClass() string {
	c := func() rune { // as many of each length in UTF-8
		if g.oneIn(4) {
			return pick(g, edges)
		}
		limits := []int{0x20, 0x80, 0x800, 0x10000, unicode.MaxRune + 1}
		i := g.r.IntN(4)
		return rune(limits[i] + g.r.IntN(limits[i+1]-limits[i]))
	}
	class := "["
	if g.oneIn(4) {
		class += "^"
	}
	for range 1 + g.r.IntN(2) {
		lo, hi := c(), c()
		class += fmt.Sprintf("\\x{%X}-\\x{%X}", min(lo, hi), max(lo, hi))
	}
	return class + "]"
}

// wordList writes alternatives in which some words begin others.
func (g *generator) wordList(n int) string {
	var l []string
	for range n {
		var w string
		if g.oneIn(3) {
			w = pick(g, words)
		}
		for range 1 + g.r.IntN(4) {
			w += pick(g, []string{"b", "c", "d", "k", "s"})
		}
		if len(l) > 0 && g.oneIn(3) {
			w = pick(g, l) + w[:1]
		}
		l = append(l, w)
	}
	return strings.Join(l, "|")
}

// longWord returns a word of n letters. One in three repeats itself, which
// makes searching for it harder.
func (g *generator) longWord(n int) string {
	few := pick(g, []string{"ab", "abc", "abcdefghijklmnopqrstuvwxyz"})
	period := n
	if g.oneIn(3) {
		period = 1 + g.r.IntN(8)
	}
	var b strings.Builder
	for range min(n, period) {
		b.WriteByte(few[g.r.IntN(len(few))])
	}
	unit := b.String()
	for b.Len() < n {
		b.WriteString(unit)
	}
	word := b.String()[:n-1]
	return word + pick(g, []string{"a", "b", "c", "é"})
}

// nested returns a pattern with n parts, each inside the next. Those that the
// parser does not join make n choices before a character is read. Go allows a
// depth of 1,000, and each part can take three of that.
func (g *generator) nested(n int) string {
	open := "(?:"
	if n <= 200 && g.oneIn(2) {
		open = "("
	}
	end := pick(g, []string{"", "b", "b?", "|b", "|bc", "a*"}) + ")" + pick(g, []string{"", "", "?", "*", "+", "*?"})
	return strings.Repeat(open, n) + pick(g, letters[:6]) + strings.Repeat(end, n)
}

// shape writes patterns of the kinds programs use most.
func (g *generator) shape() string {
	list := func() string {
		if g.oneIn(3) {
			return g.wordList(2 + g.r.IntN(34))
		}
		var l []string
		for range 2 + g.r.IntN(6) {
			l = append(l, pick(g, words))
		}
		return strings.Join(l, "|")
	}
	flags := pick(g, []string{"", "", "(?i)", "(?m)", "(?s)", "(?im)"})
	switch g.r.IntN(12) {
	case 11: // sizes at which an engine may change its way
		switch n := g.size(8, 300); g.r.IntN(6) {
		case 0:
			return flags + g.longWord(n) + pick(g, []string{"", "", "$", "\\b", "[a-c]"})
		case 1:
			return flags + strings.Repeat(pick(g, []string{"(a)", "(a)?", "(a|b)", "([ab])"}), min(n, 120))
		case 2:
			p := flags
			for range n {
				p += pick(g, letters[:6]) + pick(g, []string{"", "", "", "?"}) + pick(g, []string{"", "", "", "[ab]", "."})
			}
			return p
		case 3:
			return flags + g.around(g.wordList(n))
		case 4:
			return flags + g.nested(n)
		default:
			return flags + pick(g, []string{"[ab]", ".", "(a|b)", "(?:a|ab)", "\\w"}) + fmt.Sprintf(pick(g, []string{"{%d}", "{%d,}", "{0,%d}", "{3,%d}"}), n)
		}
	case 10: // a DFA needs up to 2^n states for these, on texts of a and b
		n := 3 + g.r.IntN(12)
		return flags + pick(g, []string{"", "(a|b)*", "\\b", "(c|b)?"}) + pick(g, []string{"a", "(a)", "[ac]"}) + pick(g, []string{"[ab]", "(a|b)", "(?:a|b|ba)", "."}) + fmt.Sprintf("{%d}", n) + pick(g, []string{"", "c", "a", "$", "\\b", "é"})
	case 9: // ten groups or more, whose numbers have two digits
		p := flags
		for range 10 + g.r.IntN(4) {
			p += "(" + g.atom() + ")" + pick(g, []string{"", "", "", "?", "|"})
		}
		return p
	case 8: // a literal start, which matchers skip, and then an assertion
		p := flags + pick(g, []string{"^", "\\A", ""})
		for range 1 + g.r.IntN(3) {
			p += pick(g, letters)
		}
		return p + pick(g, anchors) + g.expr(2) + pick(g, []string{"", "$"})
	case 0:
		return flags + pick(g, words) + pick(g, []string{"", "", "\\d+", "$", "[a-z]*", "(k|s)"})
	case 1:
		return flags + "\\b(?:" + list() + ")\\b"
	case 2:
		return flags + "(" + list() + ")"
	case 3:
		return flags + list()
	case 4:
		class := pick(g, classes)
		if g.oneIn(4) {
			class = g.wideClass()
		}
		return flags + class + pick(g, quantifiers) + pick(g, words) + pick(g, []string{"", "$", "\\b"})
	case 5:
		return flags + "^" + g.expr(3) + "$"
	case 6:
		return flags + pick(g, words) + ".*" + pick(g, words)
	default:
		return flags + "(" + pick(g, classes) + "+)" + pick(g, []string{"-", "=", ":", " "}) + "(" + pick(g, classes) + "*)"
	}
}

// manyStates returns a pattern that needs more DFA states than CL 848107 keeps.
func (g *generator) manyStates() string {
	n := 11 + g.r.IntN(8)
	return pick(g, []string{"", "(?i)", "(?m)", "(?s)"}) + pick(g, []string{"", "\\b", "(c|b)?", "(a|b)*"}) + pick(g, []string{"a", "(a)", "[ac]"}) +
		pick(g, []string{"[ab]", "(a|b)", "(?:a|b|ba)", "."}) + fmt.Sprintf("{%d}", n) + pick(g, []string{"", "c", "c", "(c|é)", "\\n", "$", "\\b"})
}

// manyThreads returns a pattern with which an engine has to remember up to 250
// places in the pattern at a time.
func (g *generator) manyThreads() string {
	n := fmt.Sprintf("{%d}", g.size(20, 250))
	return pick(g, []string{"", "(?i)", "(?m)", "(?s)"}) + pick(g, []string{"", "\\b", "(c|b)?", "(a|b)*"}) + pick(g, []string{"a", "(a)", "[ac]"}) +
		pick(g, []string{"[ab]", "(?:a|b)", "."}) + n + pick(g, []string{"", "c", "b", "(c|é)", "\\n", "$", "\\b"})
}

// template returns a replacement template, often a malformed one.
func (g *generator) template() string {
	var t string
	for range 1 + g.r.IntN(4) {
		t += pick(g, []string{"$", "${", "$", "${", "$$", ""})
		t += pick(g, []string{"0", "1", "2", "9", "01", "10", "11", "12", "name", "x", "_", "", "999999999", "-1"})
		t += pick(g, []string{"", "", "}", "}", "é", "1", "a", "_", " ", "-", "٣", "\xff"})
	}
	return t
}

// mutate makes a small change to a pattern.
func (g *generator) mutate(p string) string {
	r := []rune(p)
	for range 1 + g.r.IntN(2) {
		i := g.r.IntN(len(r) + 1)
		j := min(len(r), i+1+g.r.IntN(4))
		switch g.r.IntN(9) {
		case 0:
			r = slices.Concat(r[:i], r[j:])
		case 1:
			r = slices.Concat(r[:j], r[i:])
		case 2:
			r = slices.Concat(r[:i], []rune(g.atom()), r[i:])
		case 3:
			r = slices.Concat(r[:i], []rune(g.atom()), r[j:])
		case 4:
			r = slices.Concat([]rune("(?:"), r, []rune(")"+pick(g, quantifiers)))
		case 5:
			r = slices.Concat(r, []rune("|"+pick(g, words)))
		case 6:
			r = slices.Concat([]rune(pick(g, []string{"^", "\\b", "(?i)", "(?m)", "(?U)", ".*", "(?m)^"})), r)
		case 7:
			r = slices.Concat(r, []rune(pick(g, []string{"$", "\\b", "\\B", ".*", "\\z", "(?:x|)"})))
		case 8:
			r = slices.Concat(r, []rune(g.corpusPattern()))
		}
		if len(r) > 400 {
			r = r[:400]
		}
	}
	return string(r)
}

// widen puts a character of several bytes in the place of one letter of a
// pattern. Where an engine counts characters and means bytes, a long text shows
// it if the character lies between two blocks.
func (g *generator) widen(pat string) string {
	re, err := syntax.Parse(pat, syntax.Perl)
	if err != nil {
		return pat
	}
	var literals []*syntax.Regexp
	var walk func(re *syntax.Regexp)
	walk = func(re *syntax.Regexp) {
		if re.Op == syntax.OpLiteral {
			literals = append(literals, re)
		}
		for _, sub := range re.Sub {
			walk(sub)
		}
	}
	walk(re)
	if len(literals) == 0 {
		return pat
	}
	// Mostly the beginning, which an engine may look for by itself.
	old, wide := literals[0].Rune[0], pick(g, []rune("é世Σ\u212A\U0001F600"))
	if g.oneIn(2) {
		old = pick(g, pick(g, literals).Rune)
	}
	for _, l := range literals {
		for i, r := range l.Rune {
			if r == old {
				l.Rune[i] = wide
			}
		}
	}
	return re.String()
}

func (g *generator) corpusPattern() string { return pick(g, pick(g, g.corpora).pats) }

// pattern returns a pattern and the name of its source.
func (g *generator) pattern() (pat, source string) {
	switch n := g.r.IntN(100); {
	case n < 35:
		return pick(g, []string{"", "", "", "(?i)", "(?m)", "(?s)"}) + g.expr(1+g.r.IntN(9)), "generated"
	case n < 55:
		return g.shape(), "shapes"
	case n < 75:
		return g.mutate(g.corpusPattern()), "mutated"
	}
	c := pick(g, g.corpora)
	return pick(g, c.pats), c.name
}

// A sampler writes texts for one pattern.
type sampler struct {
	*generator
	tree     *syntax.Regexp
	alphabet []rune
	states   bool         // long texts of a and b at random
	most     int          // bytes after which sample ends
	grow     int          // bytes up to which the next repeat without a limit goes on, or 0
	prog     *syntax.Prog // for large patterns and huge texts
}

func newSampler(g *generator, pat string, flags syntax.Flags, large bool) *sampler {
	s := &sampler{generator: g, alphabet: []rune("ab \n_"), most: 2000}
	letters := 200
	if large {
		s.most, letters = 20_000, 20_000
	}
	tree, err := syntax.Parse(pat, flags)
	if err != nil {
		panic(err) // the pattern has compiled
	}
	s.tree = tree
	if large {
		s.prog = must(syntax.Compile(tree.Simplify()))
	}
	var walk func(re *syntax.Regexp)
	walk = func(re *syntax.Regexp) {
		if len(s.alphabet) < letters && (re.Op == syntax.OpLiteral || re.Op == syntax.OpCharClass) {
			for _, c := range re.Rune[:min(len(re.Rune), 24)] {
				s.alphabet = append(s.alphabet, c)
				if re.Op == syntax.OpCharClass {
					s.alphabet = append(s.alphabet, max(0, c-1), min(unicode.MaxRune, c+1))
				}
			}
		}
		for _, sub := range re.Sub {
			walk(sub)
		}
	}
	walk(tree)
	return s
}

func (s *sampler) rune(b []byte, c rune, fold bool) []byte {
	if c == utf8.RuneError && s.oneIn(2) {
		return append(b, 0xff)
	}
	if fold {
		for range s.r.IntN(4) {
			c = unicode.SimpleFold(c)
		}
	}
	return utf8.AppendRune(b, c)
}

// sample appends a text that re matches, apart from anchors and boundaries.
func (s *sampler) sample(b []byte, re *syntax.Regexp) []byte {
	if len(b) > s.most {
		return b
	}
	times := func(lo, hi int) []byte {
		if s.grow > 0 && (re.Op == syntax.OpStar || re.Op == syntax.OpPlus || re.Max < 0) {
			for n := -1; n < len(b) && len(b) < s.grow; {
				n = len(b)
				b = s.sample(b, re.Sub[0])
			}
			s.grow = 0
			return b
		}
		for range lo + s.r.IntN(max(1, hi-lo+1)) {
			b = s.sample(b, re.Sub[0])
		}
		return b
	}
	switch re.Op {
	case syntax.OpLiteral:
		for _, c := range re.Rune {
			b = s.rune(b, c, re.Flags&syntax.FoldCase != 0)
		}
	case syntax.OpCharClass:
		if len(re.Rune) == 0 {
			return b
		}
		i := s.r.IntN(len(re.Rune)/2) * 2
		if s.oneIn(2) {
			i = 0
		}
		lo, hi := re.Rune[i], re.Rune[i+1]
		switch s.r.IntN(6) {
		case 0:
			return s.rune(b, hi, false)
		case 1: // anywhere, for ranges much wider than an alphabet
			return s.rune(b, lo+rune(s.r.IntN(int(hi-lo)+1)), false)
		}
		return s.rune(b, lo+rune(s.r.IntN(min(int(hi-lo)+1, 30))), false)
	case syntax.OpAnyChar, syntax.OpAnyCharNotNL:
		return s.rune(b, pick(s.generator, s.alphabet), false)
	case syntax.OpBeginLine:
		if len(b) > 0 && s.oneIn(2) {
			return append(b, '\n')
		}
	case syntax.OpEndLine:
		if s.oneIn(3) {
			return append(b, '\n')
		}
	case syntax.OpCapture:
		return s.sample(b, re.Sub[0])
	case syntax.OpStar:
		return times(0, 3)
	case syntax.OpPlus:
		return times(1, 3)
	case syntax.OpQuest:
		return times(0, 1)
	case syntax.OpRepeat:
		hi := re.Max
		if hi < 0 || hi > re.Min+3 {
			hi = re.Min + 3
		}
		return times(re.Min, hi)
	case syntax.OpConcat:
		for _, sub := range re.Sub {
			b = s.sample(b, sub)
		}
	case syntax.OpAlternate:
		return s.sample(b, pick(s.generator, re.Sub))
	}
	return b
}

// noise appends n characters from the pattern's alphabet.
func (s *sampler) noise(b []byte, n int) []byte {
	for range n {
		b = s.rune(b, pick(s.generator, s.alphabet), false)
	}
	return b
}

// damage makes one small change to a text.
func (s *sampler) damage(b []byte) []byte {
	if len(b) == 0 {
		return s.noise(b, 1)
	}
	i := s.r.IntN(len(b))
	switch s.r.IntN(10) {
	case 0: // lose a byte, perhaps from the middle of a character
		return slices.Delete(b, i, i+1)
	case 1:
		b[i] = pick(s.generator, []byte{0xff, 0x80, 0xc3, 0xe2, 0xf0, 0xed})
	case 2:
		b[i] = byte(pick(s.generator, s.alphabet))
	case 3:
		return b[:i]
	case 4:
		return b[i:]
	case 5:
		return slices.Insert(b, i, []byte(pick(s.generator, []string{"\n", " ", "x", "\uFFFD", "\xff", "é", "\u2028"}))...)
	case 6:
		b[i] ^= 0x20
	case 7:
		j := s.r.IntN(len(b))
		b[i], b[j] = b[j], b[i]
	case 8:
		r, n := utf8.DecodeRune(b[i:])
		return slices.Replace(b, i, i+n, tooLong(r, 2+s.r.IntN(3))...)
	case 9:
		return slices.Insert(b, i, []byte(pick(s.generator, []string{"\xc0\x80", "\xed\xa0\x80", "\xe0\x80\x80", "\xf0\x80\x80\x80", "\xf4\x90\x80\x80"}))...)
	}
	return b
}

// tooLong writes a character with n bytes if it needs fewer, which UTF-8 does
// not allow: a reader that only collects the bits takes it for the character.
func tooLong(r rune, n int) []byte {
	if need := utf8.RuneLen(r); need >= n {
		return utf8.AppendRune(nil, r)
	}
	b := make([]byte, n)
	for i := n - 1; i > 0; i-- {
		b[i] = 0x80 | byte(r&0x3F)
		r >>= 6
	}
	b[0] = byte(r) | []byte{2: 0xC0, 3: 0xE0, 4: 0xF0}[n]
	return b
}

// text returns a text and whether it was damaged after being built to match.
// Limit is a length at which Go changes matcher, or 0.
func (s *sampler) text(limit int) (text string, damaged bool) {
	var b []byte
	switch s.r.IntN(12) {
	case 0:
		return string(s.noise(nil, s.r.IntN(12))), false
	case 1:
		if t := pick(s.generator, s.corpora).texts; len(t) > 0 {
			return pick(s.generator, t), false
		}
	case 2:
		if s.oneIn(3) {
			return "", false
		}
	}
	if s.oneIn(2) {
		b = s.noise(b, s.r.IntN(6))
	}
	if s.oneIn(60) { // a match whose size is near a power of two, if the pattern can have one
		s.grow = len(b) + nearPower(s.generator, 5, 10)
	}
	for range 1 + s.r.IntN(3) {
		b = s.sample(b, s.tree)
		if s.oneIn(2) {
			b = s.noise(b, s.r.IntN(4))
		}
	}
	s.grow = 0
	if s.oneIn(2) {
		b = s.damage(b)
		damaged = true
	}
	switch {
	case limit > 0 && (limit < 3000 && s.oneIn(20) || limit < 20000 && s.oneIn(300) || s.oneIn(3000)):
		// Straddle the length at which Go leaves the backtracker.
		b = s.pad(b, limit-2+s.r.IntN(5))
	case s.oneIn(60):
		b = s.pad(b, nearPower(s.generator, 4, 12))
	case s.oneIn(25):
		b = s.pad(b, 50+s.r.IntN(300))
	case s.oneIn(400):
		b = s.pad(b, 1000+s.r.IntN(4000))
	}
	return string(b), damaged
}

// long returns a text of 600 bytes to 256 KB, or if huge is not 0, one of 600 KB
// to that size. Its length, and the place of the match, are often within a few
// bytes of the sizes engines work in: a vector, a page, a buffer. Filler that
// does not repeat makes an engine that builds states as it goes build many.
// With early, a huge text begins with such filler, and the match follows it.
func (s *sampler) long(huge int, early bool) (text string, damaged bool) {
	early = early && huge > 0
	near := func(x, unit int) int { return max(0, (x+unit/2)/unit*unit-3+s.r.IntN(7)) }
	most := s.most
	if s.oneIn(4) { // a long match, if the pattern can have one
		size := 1 << (8 + s.r.IntN(9))
		s.most, s.grow = 2*size, near(size, size)
	}
	b := s.sample(nil, s.tree)
	s.most, s.grow = most, 0
	if !early && s.oneIn(3) {
		b = s.damage(b)
		damaged = true
	}
	n := int(600 * math.Exp2(s.r.Float64()*6)) // to 38 KB
	if s.oneIn(12) {
		n = int(600 * math.Exp2(6+s.r.Float64()*2.7)) // to 250 KB
	}
	least := 600
	if huge > 0 {
		least = 600 << 10
		n = s.size(least, huge)
	}
	if s.oneIn(2) {
		n = max(least, near(n, 1<<(bits.Len(uint(n))-1)))
	}
	if len(b) >= n {
		return string(b), damaged
	}
	fill := make([]byte, 0, n+2000)
	kind := s.r.IntN(6)
	few := pick(s.generator, []string{"ab", "ab", "abc", "ab ", "abé\n"})
	if s.states {
		kind, few = 4, "ab"
	}
	unit := s.noise(nil, 1+s.r.IntN(40))
	for len(fill) < n-len(b) {
		switch kind {
		case 0:
			fill = append(fill, unit...)
		case 1:
			fill = s.noise(fill, 1)
		case 2: // nearly a match, again and again
			fill = append(fill, s.damage(s.sample(nil, s.tree))...)
			fill = s.noise(fill, 1)
		case 3:
			fill = append(fill, pick(s.generator, words)...)
			fill = append(fill, ' ')
		case 4: // no two parts alike, which fills the cache of a DFA
			fill = append(fill, few[s.r.IntN(len(few))])
		case 5: // nearly the same, again and again, for states that are nearly the same
			block := make([]byte, s.size(30, 3000))
			for i := range block {
				block[i] = few[s.r.IntN(len(few))]
			}
			for len(fill) < n-len(b) {
				fill = s.again(fill, block)
			}
		}
	}
	fill = fill[:n-len(b)]
	if s.oneIn(2) {
		// One long line, or one long run without some other character.
		c := byte('\n')
		if s.oneIn(4) {
			c = fill[s.r.IntN(len(fill))]
		}
		if c < utf8.RuneSelf {
			fill = bytes.ReplaceAll(fill, []byte{c}, []byte{pick(s.generator, []byte("-xa "))})
		}
		if s.oneIn(2) { // with the match on a line of its own, or beginning one
			b = append([]byte{'\n'}, b...)
			if s.oneIn(2) {
				b = append(b, '\n')
			}
		}
	}
	fill = fill[:min(len(fill), max(0, n-len(b)))]
	i := pick(s.generator, []int{0, len(fill), s.r.IntN(len(fill) + 1), s.r.IntN(len(fill) + 1)})
	if s.oneIn(2) {
		// The match begins or ends beside a boundary.
		i = near(i, pick(s.generator, []int{16, 32, 64, 256, 1024, 4096, 8192, 16384, 32768, 65536}))
		if s.oneIn(2) {
			i -= len(b)
		}
		i = min(max(i, 0), len(fill))
	}
	if early {
		// An engine gives itself more room early in so long a text, and only if it
		// makes new states all the time. So the text begins with such a part, and
		// the match comes right after it. Few searches then have to read the rest.
		head := s.hard(s.size(300, 10_000))
		i = copy(fill, head)
	}
	b = slices.Concat(fill[:i], b, fill[i:])
	if !early && s.oneIn(4) {
		s.across(b)
		damaged = true
	}
	return string(b), damaged
}

// across puts a match across the end of a block in b, for an engine that reads a
// text in blocks and loses something between two of them. Either it is the end of
// blocks of many sizes, or there is a match across the end of each block of one.
func (s *sampler) across(b []byte) {
	block := 1 << (bits.Len(uint(len(b)-1)) - 1)
	if s.oneIn(2) {
		block = 1 << (10 + s.r.IntN(7)) // to 64 KB
	}
	for len(b)/block > 64 {
		block *= 2
	}
	for at := block; at < len(b); at += block {
		m := s.sample(nil, s.tree)
		in := len(m)
		if s.oneIn(2) { // an engine may look for the beginning by itself
			in = min(in, 3)
		}
		if from := at - s.r.IntN(in+1); from >= 0 && from+len(m) <= len(b) {
			copy(b[from:], m)
		}
	}
}

// again adds block to b, often with two neighbours in the other order, or with one
// character in the place of another.
func (s *sampler) again(b, block []byte) []byte {
	i := len(b) + s.r.IntN(len(block))
	b = append(b, block...)
	switch s.r.IntN(4) {
	case 0, 1:
		if i+1 < len(b) && b[i] < utf8.RuneSelf && b[i+1] < utf8.RuneSelf {
			b[i], b[i+1] = b[i+1], b[i]
		}
	case 2:
		if b[i] < utf8.RuneSelf {
			b[i] = pick(s.generator, block) & 0x7F
		}
	}
	return b
}

// nearPower returns a power of two, from 1<<lo to 1<<hi, or one more or less.
func nearPower(g *generator, lo, hi int) int { return 1<<(lo+g.r.IntN(hi-lo+1)) - 1 + g.r.IntN(3) }

// pad brings b to n bytes with text before it, after it, or both.
func (s *sampler) pad(b []byte, n int) []byte {
	if n <= len(b) {
		return b
	}
	unit := s.noise(nil, 1+s.r.IntN(40))
	if s.oneIn(2) {
		unit = []byte("the quick brown fox, ")
	}
	fill := make([]byte, 0, n+len(unit))
	for len(fill) < n-len(b) {
		fill = append(fill, unit...)
	}
	fill = fill[:n-len(b)]
	i := pick(s.generator, []int{0, len(fill), len(fill), s.r.IntN(len(fill) + 1)})
	return slices.Concat(fill[:i], b, fill[i:])
}

package check

import (
	"cmp"
	"fmt"
	"math"
	"math/rand/v2"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/jpg/regatta/ref/regexp/syntax"
)

// This file counts what the cases of a run were like: their patterns, texts,
// answers and calls. A trait is something that a case can have, and each has a
// name here, so those that were never counted are the gaps of the run.

// A row is a number of traits that differ in one thing.
type row struct {
	format string // with % for the label
	labels []string
	at     int // the first trait
}

var (
	rows     []row
	traits   int // number of traits
	textPart int // the first trait of a text, after those of patterns
	callPart int // the first trait of a call, after those of texts
)

// group adds a row and returns its first trait.
func group(format string, labels ...string) int {
	rows = append(rows, row{format, labels, traits})
	traits += len(labels)
	return traits - len(labels)
}

// grid adds a row of parts for each part, which takes the place of #.
func grid(format string) int {
	at := traits
	for _, p := range parts {
		group(strings.Replace(format, "#", p, 1), parts...)
	}
	return at
}

// possible returns the traits that a pattern or a text can have. The parser
// turns some parts into others, such as one sequence inside another, so the
// patterns of everyPart show which are left.
var possible = sync.OnceValue(func() []bool {
	list := make([]bool, traits)
	for i := range list {
		list[i] = i < tInside || i >= tWhole && i < tBegins || i >= tAlternates.at
	}
	list[tText+surrogate] = false // a surrogate in a text is three invalid bytes
	list[tFirstHigh] = false      // NUL alone is no class but a literal, as is U+10FFFF
	list[tFirstLow+lastRune] = false
	r := newReach()
	for _, pat := range everyPart() {
		ref, err := compile(refEngine, pat, "perl")
		if err != nil {
			panic(err)
		}
		for _, t := range r.pattern(pat, "perl", ref) {
			list[t] = true
		}
	}
	return list
})

// everyPart returns patterns with each of the parts inside, before and after
// every other, at the start of a pattern, in the middle and at the end.
func everyPart() (list []string) {
	forms := []string{"(?:)", "a", "ab", "(?i:a)", "(?i:ab)", "[a-c]", `[^\x00-\x{10FFFF}]`, ".", "(?s:.)", "(?m:^)", "(?m:$)", `\A`, `\z`, `\b`, `\B`, "(a)", "a*", "a*?", "a+", "a+?", "a?", "a??", "a{2}", "a{2}?", "(?:b.)", `(?:bc|d\b)`}
	add := func(format string, v ...any) { list = append(list, fmt.Sprintf(format, v...)) }
	for _, x := range forms {
		for _, after := range []string{"*", "*?", "+", "+?", "?", "??", "{2}", "{2}?", `\d`, `|xy\b`} {
			add("(?:%s)%s", x, after)
		}
		add("(%s)", x)
		add(`\d(?:%s)`, x)
		add(`xy\b|(?:%s)`, x)
		for _, y := range forms {
			add("(?:%s)(?:%s)", x, y)
			add(`(?:%s)(?:%s)\d`, x, y)
			add(`\d(?:%s)(?:%s)`, x, y)
		}
	}
	return list
}

// inReal counts the patterns of .NET's list that have each trait, in percent.
var inReal = sync.OnceValue(func() []float64 {
	r := newReach()
	for _, pat := range dotNet().pats {
		if ref, err := compile(refEngine, pat, "perl"); err == nil {
			for _, t := range r.pattern(pat, "perl", ref) {
				r.One[t]++
			}
		}
	}
	list := make([]float64, traits)
	for i, n := range r.One {
		list[i] = 100 * float64(n) / float64(r.Patterns)
	}
	return list
})

// traitName returns the name of a trait.
func traitName(trait int) string {
	i, found := slices.BinarySearchFunc(rows, trait, func(r row, t int) int { return r.at - t })
	if !found {
		i--
	}
	r := rows[i]
	name := strings.Replace(r.format, "%", r.labels[trait-r.at], 1)
	if one := regexp.MustCompile(`\b1 (\w+)s\b`); r.labels[trait-r.at] == "1" {
		name = one.ReplaceAllString(name, "1 $1")
	}
	return name
}

// A Gap is a trait that a run had less than a few times.
type Gap struct {
	What, Label string // What holds ... in place of the label
	Times       int64
	Real        float64 // percentage of real patterns that have it, if it is one of patterns
}

// Gaps returns the gaps in their order, without what no pattern or text can
// have.
func (r *Reach) Gaps(few int64) (list []Gap) {
	possible, real := possible(), inReal()
	for _, row := range rows {
		for i, label := range row.labels {
			t := row.at + i
			if r.One[t] < few && (possible[t] || real[t] > 0 || r.One[t] > 0) {
				list = append(list, Gap{strings.Replace(row.format, "%", "...", 1), label, r.One[t], real[t]})
			}
		}
	}
	return list
}

// A Pair is a trait of patterns and one of texts or calls that a run never had
// together.
type Pair struct {
	Pattern, With string
	Expected      int64 // times, had they nothing to do with each other
}

// Pairs returns the pairs that chance alone would have brought at least a few
// times, the most expected first. Something in the way that cases are made
// keeps them apart. Parts inside and next to others are left out, as there are
// too many.
func (r *Reach) Pairs(few int64) (list []Pair) {
	wide := callPart - textPart
	for p := range textPart {
		if p >= tInside && p < tWhole || p >= tBegins && p < tAlternates.at {
			continue
		}
		for t := textPart; t < traits; t++ {
			n := int64(0)
			if t < callPart {
				n = r.TwoText[p*wide+t-textPart]
			} else {
				n = r.TwoCall[(t-callPart)*callPart+p]
			}
			expected := int64(float64(r.One[p]) * float64(r.One[t]) / float64(max(1, r.Texts)))
			if n == 0 && expected >= few && !apart(p, t) {
				list = append(list, Pair{traitName(p), traitName(t), expected})
			}
		}
	}
	slices.SortStableFunc(list, func(a, b Pair) int { return cmp.Compare(b.Expected, a.Expected) })
	return list
}

// apart reports whether a pattern with the trait p cannot have a match or a call
// with the trait t.
func apart(p, t int) bool {
	in := func(t, at, n int) bool { return at <= t && t < at+n }
	most := math.MaxInt // bytes of the match, if t says something about that
	switch {
	case tMatch.has(t):
		_, most = tMatch.bounds(t)
	case in(t, tNearMatch, 3*13):
		most = 1<<(4+(t-tNearMatch)/3) + (t-tNearMatch)%3 - 1
	case t == tTouching+1:
		most = 0
	}
	hit := in(t, tHit, 4)
	start, end := p == tAnchor || p == tAnchor+2, p == tAnchor+1 || p == tAnchor+2
	switch {
	case start && (tFrom.has(t) && t != tFrom.at || in(t, tBlock+1, 15) || hit),
		end && tTo.has(t) && t != tTo.at,
		(start || end) && (tCount.has(t) && t > tCount.at+1 || in(t, tTouching, 2)):
		return true // such a pattern matches once
	case tShortest.has(p):
		least, _ := tShortest.bounds(p)
		return most < least
	case tPrefix.has(p):
		least, _ := tPrefix.bounds(p)
		return most < least || least > 0 && hit
	case p == tWhole+surrogate:
		return tNone < t && t < callPart // no text has one
	case in(p, tWhole, len(runeKinds)):
		return most == 0 || hit || in(t, tGroup, 3) || t == tTemplate+7
	case in(p, tStart, len(runeKinds)):
		return hit
	case p == tGroups.at:
		return in(t, tGroup, 3) || t == tTemplate+7
	case p == tGroups.at+1:
		return t == tGroup+2
	}
	return false
}

// A scale is a row of traits for a size.
type scale struct {
	at     int
	limits []int
}

// sizes adds the traits for a size from 0 up, cut at the limits.
func sizes(format string, limits ...int) scale {
	var labels []string
	for i := range len(limits) + 1 {
		switch {
		case i == 0 && limits[0] <= 2:
			labels = append(labels, fmt.Sprint(limits[0]-1))
		case i == 0:
			labels = append(labels, "under "+thousands(limits[0]))
		case i == len(limits):
			labels = append(labels, thousands(limits[i-1])+" or more")
		case limits[i]-limits[i-1] == 1:
			labels = append(labels, thousands(limits[i-1]))
		default:
			labels = append(labels, thousands(limits[i-1])+" to "+thousands(limits[i]-1))
		}
	}
	return scale{group(format, labels...), limits}
}

func (s scale) of(n int) int {
	i, found := slices.BinarySearch(s.limits, n)
	if found {
		i++
	}
	return s.at + i
}

func (s scale) has(t int) bool { return s.at <= t && t <= s.at+len(s.limits) }

// bounds returns the least and the greatest size that count as t.
func (s scale) bounds(t int) (least, most int) {
	i := t - s.at
	least, most = 0, math.MaxInt
	if i > 0 {
		least = s.limits[i-1]
	}
	if i < len(s.limits) {
		most = s.limits[i] - 1
	}
	return least, most
}

// nearPowers adds traits for sizes at powers of two, where buffers and tables
// end.
func nearPowers(format string) int {
	var labels []string
	for k := 4; k <= 16; k++ {
		n := 1 << k
		labels = append(labels, thousands(n-1), thousands(n), thousands(n+1))
	}
	return group(format, labels...)
}

// blocks are sizes in which an engine may read a text.
var blocks = []int{1 << 10, 4 << 10, 16 << 10, 64 << 10}

func thousandsOf(list []int) (labels []string) {
	for _, n := range list {
		labels = append(labels, thousands(n))
	}
	return labels
}

// near returns the trait for n among those of nearPowers, or -1.
func near(at, n int) int {
	for k := 4; k <= 16; k++ {
		if d := n - 1<<k + 1; 0 <= d && d < 3 {
			return at + 3*(k-4) + d
		}
	}
	return -1
}

func thousands(n int) string {
	s := fmt.Sprint(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

// The parts of a pattern, as the parser sees them.
var parts = []string{"(?:)", "a literal", "a literal in either case", "a class", "a class that nothing matches", ".", "(?s:.)", "(?m:^)", "(?m:$)", `\A`, `\z`, `\b`, `\B`, "a group", "x*", "x*?", "x+", "x+?", "x?", "x??", "x{n}", "x{n}?", "a sequence", "alternatives"}

const (
	groupPart = 13
	surrogate = 15 // among runeKinds
	lastRune  = 21
)

func part(re *syntax.Regexp) int {
	lazy := 0
	if re.Flags&syntax.NonGreedy != 0 {
		lazy = 1
	}
	switch re.Op {
	case syntax.OpLiteral:
		if re.Flags&syntax.FoldCase != 0 {
			return 2
		}
		return 1
	case syntax.OpCharClass:
		if len(re.Rune) == 0 {
			return 4
		}
		return 3
	case syntax.OpAnyCharNotNL:
		return 5
	case syntax.OpAnyChar:
		return 6
	case syntax.OpBeginLine:
		return 7
	case syntax.OpEndLine:
		return 8
	case syntax.OpBeginText:
		return 9
	case syntax.OpEndText:
		return 10
	case syntax.OpWordBoundary:
		return 11
	case syntax.OpNoWordBoundary:
		return 12
	case syntax.OpCapture:
		return groupPart
	case syntax.OpStar:
		return 14 + lazy
	case syntax.OpPlus:
		return 16 + lazy
	case syntax.OpQuest:
		return 18 + lazy
	case syntax.OpRepeat:
		return 20 + lazy
	case syntax.OpConcat:
		return 22
	case syntax.OpAlternate:
		return 23
	}
	return 0
}

// Kinds of character. One can be of several kinds.
var runeKinds = []string{"NUL", "a control character", "a newline", "a digit", "a letter a to z", "a letter A to Z", "_", "another ASCII character", "U+007F", "U+0080", "a character of two bytes", "U+07FF", "U+0800", "a character of three bytes", "U+D7FF", "a surrogate", "U+E000", "U+FFFD", "U+FFFF", "U+10000", "a character of four bytes", "U+10FFFF",
	"a character with another case in ASCII (K, ſ)", "a character whose other case takes more or fewer bytes", "a character with three cases", "a character with four cases"}

func kindsOf(r rune) (set uint32) {
	add := func(i int) { set |= 1 << i }
	switch {
	case r == 0:
		add(0)
	case r == '\n':
		add(2)
	case r < ' ':
		add(1)
	case r == 0x7f:
		add(8)
	case '0' <= r && r <= '9':
		add(3)
	case 'a' <= r && r <= 'z':
		add(4)
	case 'A' <= r && r <= 'Z':
		add(5)
	case r == '_':
		add(6)
	case r < 0x80:
		add(7)
	case r < 0x800:
		add(10)
	case 0xd800 <= r && r < 0xe000:
		add(15)
	case r < 0x10000:
		add(13)
	default:
		add(20)
	}
	for i, edge := range map[int]rune{9: 0x80, 11: 0x7ff, 12: 0x800, 14: 0xd7ff, 16: 0xe000, 17: 0xfffd, 18: 0xffff, 19: 0x10000, 21: unicode.MaxRune} {
		if r == edge {
			add(i)
		}
	}
	if r >= 0x80 || 'A' <= r && r <= 'z' {
		cases := 1
		for c := unicode.SimpleFold(r); c != r; c = unicode.SimpleFold(c) {
			cases++
			if r >= 0x80 && c < 0x80 {
				add(22)
			}
			if utf8.RuneLen(c) != utf8.RuneLen(r) {
				add(23)
			}
		}
		if cases == 3 {
			add(24)
		} else if cases > 3 {
			add(25)
		}
	}
	return set
}

// inCharacter reports whether text[i] is in a character that begins before it.
func inCharacter(text string, i int) bool {
	for k := 1; k < utf8.UTFMax && k <= i; k++ {
		if utf8.RuneStart(text[i-k]) {
			_, n := utf8.DecodeRuneInString(text[i-k:])
			return n > k
		}
	}
	return false
}

// eachBit calls f for the bits of set.
func eachBit(set uint32, f func(int)) {
	for i := 0; set != 0; i, set = i+1, set>>1 {
		if set&1 != 0 {
			f(i)
		}
	}
}

var methodNames = func() (l []string) {
	for _, m := range slices.Concat(Methods, packageMethods) {
		name := m.Name
		if b, _, _ := strings.Cut(name, "("); slices.Contains(templateNames, b) {
			name = b
		}
		if !slices.Contains(l, name) {
			l = append(l, name)
		}
	}
	return l
}()

var (
	tMode, tPart, tInside, tAfter, tWhole, tStart, tLiteral, tFirstLow, tFirstHigh, tLow, tHigh, tRepeatForm, tBegins, tEnds, tAlike          int
	tAnchor, tText, tInvalid, tNear, tNone, tBlock, tNearMatch, tGroup, tTouching, tHit, tAcross, tCut, tMethod, tNil, tTemplate, tHow        int
	tRanges, tWidest, tInstr, tKinds, tGroups, tDepth, tChoices, tRepeat, tSequence, tAlternates, tLitLen, tPrefix, tShortest, tLength, tLine scale
	tLines, tFrom, tMatch, tTo, tCount                                                                                                        scale
)

// The order of these lines is the order of the report.
func init() {
	tMode = group("mode %", Modes...)
	tPart = group("%", parts...)
	tInside = grid("% in #")
	tAfter = grid("% after #")
	tWhole = group("a pattern that is one literal with %", runeKinds...)
	tStart = group("a pattern that starts with %", runeKinds...)
	tLiteral = group("a literal with %", runeKinds...)
	tFirstLow = group("a pattern that starts with a class that starts at %", runeKinds...)
	tFirstHigh = group("a pattern that starts with a class that ends at %", runeKinds...)
	tLow = group("a class with a range that starts at %", runeKinds...)
	tHigh = group("a class with a range that ends at %", runeKinds...)
	tRanges = sizes("a class of % ranges", 2, 4, 10, 50, 500)
	tWidest = sizes("a class with a range of % characters", 2, 30, 1000, 65536)
	tInstr = sizes("% instructions", 10, 100, 500, 1000, 10_000, 65_536)
	tKinds = sizes("% kinds of character to tell apart", 3, 10, 50, 129, 257, 1000)
	tGroups = sizes("% groups", 1, 2, 4, 10, 16, 64, 100)
	tDepth = sizes("nested % deep", 4, 10, 100, 500)
	tChoices = sizes("% choices inside one another before the first character", 2, 10, 50, 100, 500)
	tRepeat = sizes("a repeat of up to %", 1, 2, 10, 50, 100, 255, 500, 1000)
	tRepeatForm = group("a repeat of the form %", "{0}", "{n}", "{n,}", "{0,m}", "{n,m}")
	tSequence = sizes("a sequence of % parts", 3, 5, 10, 50, 500, 1000)
	tBegins = grid("a pattern that begins with # and then %")
	tEnds = grid("a pattern that ends with % and then #")
	tAlternates = sizes("% alternatives", 3, 10, 50, 500, 3000)
	tAlike = group("%", "alternatives that begin alike", "alternatives of which one begins another", "alternatives with an empty one", "the same alternative twice", "alternatives that begin with the same letter, one in either case")
	tLitLen = sizes("a literal of % characters", 2, 4, 8, 16, 32, 64, 256, 1000)
	tPrefix = sizes("a literal prefix of % bytes", 1, 2, 4, 8, 16, 32, 64, 256)
	tShortest = sizes("matches of at least % characters", 1, 2, 4, 16, 64, 1000)
	tAnchor = group("a pattern that holds only at the %", "start of the text", "end of the text", "start and the end of the text")

	textPart = traits
	tText = group("a text with %", runeKinds...)
	tInvalid = group("a text with %", "a continuation byte on its own", "a byte that UTF-8 never has", "a character cut short", "the bytes of a surrogate", "a character cut short at its end", "invalid bytes at its start", "a character of more bytes than it needs", "a character above U+10FFFF")
	tLength = sizes("a text of % bytes", 1, 2, 4, 8, 16, 32, 64, 128, 256, 512, 1<<10, 2<<10, 4<<10, 8<<10, 16<<10, 32<<10, 64<<10, 128<<10, 512<<10, 1<<20, 2<<20)
	tNear = nearPowers("a text of %")
	tLine = sizes("a longest line of % bytes", 1, 10, 100, 1000, 10_000, 65_536)
	tLines = sizes("% lines", 2, 3, 10, 100, 1000)
	tNone = group("%", "no match", "a match")
	tFrom = sizes("a match that starts after % bytes", 1, 2, 16, 64, 256, 1<<10, 4<<10, 16<<10, 32<<10, 64<<10, 128<<10, 512<<10, 1<<20)
	tBlock = group("a match that starts % bytes into a block of 16", "0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11", "12", "13", "14", "15")
	tMatch = sizes("a match of % bytes", 1, 2, 4, 16, 64, 256, 1<<10, 4<<10, 16<<10, 32<<10, 64<<10)
	tNearMatch = nearPowers("a match of %")
	tTo = sizes("a match with % bytes after it", 1, 2, 16, 64, 256, 1<<10, 4<<10, 16<<10, 64<<10)
	tGroup = group("a match with %", "a group that took no part", "an empty group", "a group that ends after the next begins")
	tCount = sizes("% places with a match", 1, 2, 3, 10, 100, 1000)
	tTouching = group("%", "two matches that touch", "an empty match inside a character")
	tHit = group("the first class matched %", "at the low end of a range", "at the high end of a range", "far from both ends of a range", "with a first byte that neither end of the range has")
	tAcross = group("a match that lies across a multiple of % bytes", thousandsOf(blocks)...)
	tCut = group("a match with a character that lies across a multiple of % bytes", thousandsOf(blocks)...)

	callPart = traits
	tMethod = group("%", methodNames...)
	tNil = group("%", "a nil slice as the text", "an empty slice as the text")
	tTemplate = group("a template with %", "$ at the end", "$$", "$0", "one digit", "two digits", "a leading zero", "a number above the groups", "a name of the pattern", "a name that the pattern lacks", "${ and no }", "${}", "a letter or digit outside ASCII next to a name", "an invalid byte")
	tHow = group("a pattern used %", "for the first time", "again", "in turn with others", "from 8 goroutines", "in turn with thousands")
}

// A Reach is what a run counted. One counts the texts tried with each trait of
// patterns and texts, and the calls with each of the calls. The others count
// the same for two traits at once.
type Reach struct {
	Patterns, Texts, Calls int64
	One                    []int64
	TwoText                []int64 // a trait of the pattern and one of the text
	TwoCall                []int64 // a trait of the call and one of the pattern or the text

	class *syntax.Regexp // what the pattern in hand begins with, if that is a class
}

func newReach() *Reach {
	return &Reach{One: make([]int64, traits), TwoText: make([]int64, textPart*(callPart-textPart)), TwoCall: make([]int64, (traits-callPart)*callPart)}
}

// Add adds the counts of o, if there are any.
func (r *Reach) Add(o *Reach) {
	if o == nil {
		return
	}
	if r.One == nil {
		*r = *newReach()
	}
	r.Patterns += o.Patterns
	r.Texts += o.Texts
	r.Calls += o.Calls
	for _, l := range [][2][]int64{{r.One, o.One}, {r.TwoText, o.TwoText}, {r.TwoCall, o.TwoCall}} {
		for i, n := range l[1] {
			l[0][i] += n
		}
	}
}

// aSet collects traits, each once.
type aSet []int

func (s *aSet) add(t int) {
	if t >= 0 && !slices.Contains(*s, t) {
		*s = append(*s, t)
	}
}

// pattern takes up a pattern that Go has compiled, and returns its traits.
func (r *Reach) pattern(pat, mode string, ref Regexp) []int {
	if r == nil {
		return nil // nobody asked
	}
	flags := syntax.Flags(syntax.Perl)
	if mode == "posix" {
		flags = syntax.POSIX
	}
	tree, err := syntax.Parse(pat, flags)
	if err != nil {
		panic(err) // the pattern has compiled
	}
	r.Patterns++
	s := aSet{tMode + slices.Index(Modes, mode)}
	seen := map[int]bool{} // for the traits that there are many of
	add := func(t int) {
		if !seen[t] {
			seen[t] = true
			s = append(s, t)
		}
	}
	first := leaf(tree)
	r.class = nil
	if first.Op == syntax.OpCharClass && len(first.Rune) > 0 {
		r.class = first
	}
	groups, depth, longest, most := 0, 0, 0, 0
	var walk func(re *syntax.Regexp, outer, level int)
	walk = func(re *syntax.Regexp, outer, level int) {
		p := part(re)
		add(tPart + p)
		if outer >= 0 {
			add(tInside + outer*len(parts) + p)
		}
		depth = max(depth, level)
		switch re.Op {
		case syntax.OpLiteral:
			longest = max(longest, len(re.Rune))
			for i, c := range re.Rune[:min(len(re.Rune), 100)] {
				eachBit(kindsOf(c), func(k int) {
					add(tLiteral + k)
					if re == tree {
						add(tWhole + k)
					}
					if re == first && i == 0 {
						add(tStart + k)
					}
				})
			}
		case syntax.OpCharClass:
			if len(re.Rune) == 0 {
				break
			}
			add(tRanges.of(len(re.Rune) / 2))
			widest := 0
			for i, c := range re.Rune {
				low := i%2 == 0
				if low {
					widest = max(widest, int(re.Rune[i+1]-c)+1)
				}
				if i >= 100 && i < len(re.Rune)-2 {
					continue
				}
				eachBit(kindsOf(c), func(k int) {
					switch {
					case low:
						add(tLow + k)
					default:
						add(tHigh + k)
					}
					switch {
					case re != first:
					case i == 0:
						add(tFirstLow + k)
					case i == len(re.Rune)-1:
						add(tFirstHigh + k)
					}
				})
			}
			add(tWidest.of(widest))
		case syntax.OpCapture:
			groups++
		case syntax.OpRepeat:
			most = max(most, re.Min, re.Max)
			form := 4
			switch {
			case re.Max == 0:
				form = 0
			case re.Min == re.Max:
				form = 1
			case re.Max < 0:
				form = 2
			case re.Min == 0:
				form = 3
			}
			add(tRepeatForm + form)
			add(tRepeat.of(max(re.Min, re.Max)))
		case syntax.OpConcat:
			add(tSequence.of(len(re.Sub)))
			if re == tree || outer == groupPart && level == 2 {
				n := len(re.Sub)
				add(tBegins + part(re.Sub[0])*len(parts) + part(re.Sub[1]))
				add(tEnds + part(re.Sub[n-1])*len(parts) + part(re.Sub[n-2]))
			}
			for i := 1; i < len(re.Sub); i++ {
				add(tAfter + part(re.Sub[i-1])*len(parts) + part(re.Sub[i]))
			}
		case syntax.OpAlternate:
			add(tAlternates.of(len(re.Sub)))
		}
		for _, sub := range re.Sub {
			walk(sub, p, level+1)
		}
	}
	walk(tree, -1, 1)
	alike(pat, add)
	add(tGroups.of(groups))
	add(tDepth.of(depth))
	if longest > 0 {
		add(tLitLen.of(longest))
	}
	prefix, _ := ref.LiteralPrefix()
	add(tPrefix.of(len(prefix)))
	add(tShortest.of(shortest(tree)))
	start, end := anchored(tree, true), anchored(tree, false)
	switch {
	case start && end:
		add(tAnchor + 2)
	case start:
		add(tAnchor)
	case end:
		add(tAnchor + 1)
	}
	prog := must(syntax.Compile(tree.Simplify()))
	add(tInstr.of(len(prog.Inst)))
	add(tKinds.of(kindsApart(prog)))
	add(tChoices.of(choices(prog)))
	return s
}

// alike looks at the alternatives as they are written, because the parser takes
// out what they begin with. It sees those of a pattern that has no class or
// escape with a bar or bracket in it.
func alike(pat string, add func(int)) {
	type open struct {
		from int
		alts []string
	}
	stack := []open{{}}
	end := func(i int) {
		o := &stack[len(stack)-1]
		o.alts = append(o.alts, pat[o.from:i])
		if len(o.alts) < 2 {
			return
		}
		l := slices.Clone(o.alts[:min(len(o.alts), 200)])
		if i := strings.Index(l[0], ":"); strings.HasPrefix(l[0], "?") && i > 0 {
			l[0] = l[0][i+1:]
		}
		slices.Sort(l)
		var plain, either [256]bool
		for i, a := range l {
			if rest, ok := strings.CutPrefix(a, "(?i:"); ok && rest != "" {
				either[rest[0]|0x20] = true
			} else if a != "" {
				plain[a[0]|0x20] = true
			}
			if a == "" {
				add(tAlike + 2)
			}
			if i == 0 {
				continue
			}
			switch b := l[i-1]; {
			case a == b:
				add(tAlike + 3)
			case b != "" && strings.HasPrefix(a, b):
				add(tAlike + 1)
			case b != "" && a[0] == b[0] && !strings.ContainsRune(`(\[`, rune(a[0])):
				add(tAlike)
			}
		}
		for c := 'a'; c <= 'z'; c++ {
			if plain[c] && either[c] {
				add(tAlike + 4)
			}
		}
	}
	for i := 0; i < len(pat); i++ {
		switch pat[i] {
		case '\\':
			i++
		case '[':
			if j := strings.IndexByte(pat[i+1:], ']'); j >= 0 {
				i += j + 1
			}
		case '(':
			stack = append(stack, open{from: i + 1})
		case '|':
			o := &stack[len(stack)-1]
			o.alts = append(o.alts, pat[o.from:i])
			o.from = i + 1
		case ')':
			if len(stack) == 1 {
				return
			}
			end(i)
			stack = stack[:len(stack)-1]
		}
	}
	end(len(pat))
}

// leaf returns what a pattern begins with, whatever groups and repeats are
// around it.
func leaf(re *syntax.Regexp) *syntax.Regexp {
	for len(re.Sub) > 0 {
		re = re.Sub[0]
	}
	return re
}

// anchored reports whether re holds only at the start of a text, or at its end.
func anchored(re *syntax.Regexp, start bool) bool {
	switch re.Op {
	case syntax.OpBeginText:
		return start
	case syntax.OpEndText:
		return !start
	case syntax.OpCapture, syntax.OpPlus:
		return anchored(re.Sub[0], start)
	case syntax.OpRepeat:
		return re.Min > 0 && anchored(re.Sub[0], start)
	case syntax.OpConcat:
		if start {
			return anchored(re.Sub[0], start)
		}
		return anchored(re.Sub[len(re.Sub)-1], start)
	case syntax.OpAlternate:
		for _, sub := range re.Sub {
			if !anchored(sub, start) {
				return false
			}
		}
		return true
	}
	return false
}

// shortest returns the length of the shortest match, in characters.
func shortest(re *syntax.Regexp) int {
	n := 0
	switch re.Op {
	case syntax.OpLiteral:
		return len(re.Rune)
	case syntax.OpCharClass, syntax.OpAnyChar, syntax.OpAnyCharNotNL:
		return 1
	case syntax.OpCapture, syntax.OpPlus:
		return shortest(re.Sub[0])
	case syntax.OpRepeat:
		return min(re.Min*shortest(re.Sub[0]), 1<<20)
	case syntax.OpConcat:
		for _, sub := range re.Sub {
			n = min(n+shortest(sub), 1<<20)
		}
	case syntax.OpAlternate:
		n = math.MaxInt
		for _, sub := range re.Sub {
			n = min(n, shortest(sub))
		}
	}
	return n
}

// choices returns how many choices lie inside one another at the start of a
// program. To follow them, an engine calls itself that often or keeps a list.
func choices(prog *syntax.Prog) (deepest int) {
	seen := make([]bool, len(prog.Inst))
	var follow func(pc uint32, depth int)
	follow = func(pc uint32, depth int) {
		for deepest = max(deepest, depth); !seen[pc]; {
			seen[pc] = true
			switch inst := &prog.Inst[pc]; inst.Op {
			case syntax.InstAlt, syntax.InstAltMatch:
				follow(inst.Out, depth+1)
				pc = inst.Arg
			case syntax.InstCapture, syntax.InstNop, syntax.InstEmptyWidth:
				pc = inst.Out
			}
		}
	}
	follow(uint32(prog.Start), 0)
	return deepest
}

// kindsApart counts the sets of characters that no instruction tells apart.
// Each instruction gets a random number, and the characters between two places
// where ranges begin or end belong to those whose numbers their sum holds.
func kindsApart(prog *syntax.Prog) int {
	type edge struct {
		at  rune
		sum uint64
	}
	rnd := rand.New(rand.NewPCG(1, 1))
	var edges []edge
	set := func(ranges ...rune) {
		n := rnd.Uint64()
		for i := 0; i < len(ranges); i += 2 {
			edges = append(edges, edge{ranges[i], n}, edge{ranges[i+1] + 1, n})
		}
	}
	done := map[string]bool{}
	boundary := false
	for i := range prog.Inst {
		inst := &prog.Inst[i]
		switch inst.Op {
		case syntax.InstRune, syntax.InstRune1:
			key := string(inst.Rune) + fmt.Sprint(inst.Arg)
			if done[key] {
				continue
			}
			done[key] = true
			if len(inst.Rune) > 1 {
				set(inst.Rune...)
				continue
			}
			var l []rune
			for _, c := range inst.Rune {
				l = append(l, c, c)
				if syntax.Flags(inst.Arg)&syntax.FoldCase != 0 {
					for f := unicode.SimpleFold(c); f != c; f = unicode.SimpleFold(f) {
						l = append(l, f, f)
					}
				}
			}
			set(l...)
		case syntax.InstRuneAnyNotNL:
			if !done["."] {
				done["."] = true
				set('\n', '\n')
			}
		case syntax.InstEmptyWidth:
			if !boundary && syntax.EmptyOp(inst.Arg)&(syntax.EmptyWordBoundary|syntax.EmptyNoWordBoundary) != 0 {
				boundary = true
				set('0', '9', 'A', 'Z', '_', '_', 'a', 'z')
			}
		}
	}
	slices.SortFunc(edges, func(a, b edge) int { return int(a.at - b.at) })
	sums := map[uint64]bool{0: true}
	sum := uint64(0)
	for i, e := range edges {
		sum ^= e.sum
		if i == len(edges)-1 || edges[i+1].at != e.at {
			sums[sum] = true
		}
	}
	return len(sums)
}

// text takes up a text for a pattern with the given traits, counts it with Go's
// answer, and returns its own.
func (r *Reach) text(pattern []int, ref Regexp, text string) []int {
	if r == nil {
		return nil
	}
	s := make(aSet, 0, 32)
	set, invalid := uint32(0), uint32(0)
	for i := 0; i < len(text); {
		c, n := utf8.DecodeRuneInString(text[i:])
		if c == utf8.RuneError && n == 1 {
			rest := text[i:]
			next := byte(0) // after a byte that begins a character
			if len(rest) > 1 && rest[1]&0xc0 == 0x80 {
				next = rest[1]
			}
			k := 1
			switch b := rest[0]; {
			case b < 0xc0:
				k = 0
			case b == 0xed && next >= 0xa0:
				k = 3
			case next != 0 && (b < 0xc2 || b == 0xe0 && next < 0xa0 || b == 0xf0 && next < 0x90):
				k = 6
			case b == 0xf4 && next >= 0x90:
				k = 7
			case b >= 0xc2 && b < 0xf5:
				k = 2
				if !utf8.FullRuneInString(rest) {
					invalid |= 1 << 4
				}
			}
			invalid |= 1 << k
			if i == 0 {
				invalid |= 1 << 5
			}
		} else if c < 0x80 {
			set |= asciiKinds[c]
		} else {
			set |= kindsOf(c)
		}
		i += n
	}
	eachBit(set, func(k int) { s.add(tText + k) })
	eachBit(invalid, func(k int) { s.add(tInvalid + k) })
	s.add(tLength.of(len(text)))
	s.add(near(tNear, len(text)))
	longest := 0
	for line := range strings.SplitSeq(text, "\n") {
		longest = max(longest, len(line))
	}
	s.add(tLine.of(longest))
	s.add(tLines.of(1 + strings.Count(text, "\n")))

	loc := ref.FindStringSubmatchIndex(text)
	if loc == nil {
		s.add(tNone)
	} else {
		s.add(tNone + 1)
		s.add(tFrom.of(loc[0]))
		s.add(tBlock + loc[0]%16)
		s.add(tMatch.of(loc[1] - loc[0]))
		s.add(near(tNearMatch, loc[1]-loc[0]))
		s.add(tTo.of(len(text) - loc[1]))
		for i, n := range blocks {
			for at := (loc[0]/n + 1) * n; at < loc[1]; at += n {
				s.add(tAcross + i)
				if inCharacter(text, at) {
					s.add(tCut + i)
				}
			}
		}
		for i := 2; i < len(loc); i += 2 {
			switch {
			case loc[i] < 0:
				s.add(tGroup)
			case loc[i] == loc[i+1]:
				s.add(tGroup + 1)
			}
			if i+2 < len(loc) && loc[i] >= 0 && loc[i+2] >= 0 && loc[i+1] > loc[i+2] {
				s.add(tGroup + 2)
			}
		}
		if c := r.class; c != nil && loc[1] > loc[0] {
			hit, _ := utf8.DecodeRuneInString(text[loc[0]:])
			for i := 0; i < len(c.Rune); i += 2 {
				lo, hi := c.Rune[i], c.Rune[i+1]
				if hit < lo || hit > hi {
					continue
				}
				if hit == lo {
					s.add(tHit)
				}
				if hit == hi {
					s.add(tHit + 1)
				}
				if hit-lo >= 30 && hi-hit >= 30 {
					s.add(tHit + 2)
				}
				if b := string(hit)[0]; b != string(lo)[0] && b != string(hi)[0] {
					s.add(tHit + 3)
				}
			}
		}
	}
	n := 1000
	if len(text) > 6000 {
		n = 3 // as searching once for each match can take quadratic time
	}
	all := ref.FindAllStringIndex(text, n)
	s.add(tCount.of(len(all)))
	for i := 1; i < len(all); i++ {
		if all[i][0] == all[i-1][1] {
			s.add(tTouching)
		}
	}
	for _, m := range all {
		if m[0] == m[1] && m[0] < len(text) && !utf8.RuneStart(text[m[0]]) {
			s.add(tTouching + 1)
			break
		}
	}
	r.Texts++
	wide := callPart - textPart
	for _, t := range s {
		r.One[t]++
	}
	for _, p := range pattern {
		r.One[p]++
		for _, t := range s {
			r.TwoText[p*wide+t-textPart]++
		}
	}
	return s
}

var asciiKinds = func() (l [128]uint32) {
	for i := range l {
		l[i] = kindsOf(rune(i))
	}
	return l
}()

// call counts a call on a pattern and a text with the given traits.
func (r *Reach) call(pattern, text []int, m *Method, ref Regexp, b []byte, how int) {
	if r == nil {
		return
	}
	r.Calls++
	name := m.Name
	base, arg, ok := strings.Cut(name, "(")
	set := make(aSet, 0, 8)
	if ok && slices.Contains(templateNames, base) {
		name = base
		templateTraits(strings.TrimSuffix(arg, ")"), ref, &set)
	}
	set.add(tMethod + slices.Index(methodNames, name))
	if len(b) == 0 {
		if b == nil {
			set.add(tNil)
		} else {
			set.add(tNil + 1)
		}
	}
	set.add(tHow + how)
	for _, c := range set {
		r.One[c]++
		row := r.TwoCall[(c-callPart)*callPart:]
		for _, p := range pattern {
			row[p]++
		}
		for _, t := range text {
			row[t]++
		}
	}
}

func templateTraits(t string, ref Regexp, s *aSet) {
	if !utf8.ValidString(t) {
		s.add(tTemplate + 12)
	}
	for {
		_, after, ok := strings.Cut(t, "$")
		if !ok {
			return
		}
		t = after
		if t == "" {
			s.add(tTemplate)
			return
		}
		if t[0] == '$' {
			s.add(tTemplate + 1)
			t = t[1:]
			continue
		}
		brace := t[0] == '{'
		if brace {
			t = t[1:]
		}
		n := 0
		for n < len(t) {
			c, size := utf8.DecodeRuneInString(t[n:])
			if c != '_' && !unicode.IsLetter(c) && !unicode.IsDigit(c) {
				break
			}
			if c >= 0x80 {
				s.add(tTemplate + 11)
			}
			n += size
		}
		name := t[:n]
		t = t[n:]
		if brace {
			if !strings.HasPrefix(t, "}") {
				s.add(tTemplate + 9)
				continue
			}
			t = t[1:]
			if name == "" {
				s.add(tTemplate + 10)
				continue
			}
		}
		if name == "" {
			continue
		}
		digits := strings.Trim(name, "0123456789") == ""
		if !digits {
			if slices.Contains(ref.SubexpNames(), name) {
				s.add(tTemplate + 7)
			} else {
				s.add(tTemplate + 8)
			}
			continue
		}
		switch {
		case name == "0":
			s.add(tTemplate + 2)
		case name[0] == '0':
			s.add(tTemplate + 5)
		case len(name) == 1:
			s.add(tTemplate + 3)
		case len(name) == 2:
			s.add(tTemplate + 4)
		}
		if len(name) > 4 || atoi(name) > ref.NumSubexp() {
			s.add(tTemplate + 6)
		}
	}
}

func atoi(s string) (n int) {
	for _, c := range s {
		n = n*10 + int(c-'0')
	}
	return n
}

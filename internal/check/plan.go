package check

import (
	"bufio"
	"bytes"
	"compress/bzip2"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"

	hooked "github.com/jpg/regatta/hooked/regexp"
	thirdparty "github.com/jpg/regatta/third_party"
)

// A plan lists the patterns of a run that takes them in order and leaves none
// out, where other runs draw them at random.
type plan struct {
	size int
	at   func(i int) planned
}

// A planned pattern is one of them.
type planned struct {
	pat, mode, source string
	texts             []string // those that came with it, or nil to make some
	more              bool     // make some as well
	brief             bool     // make one, and call few methods
	huge              int      // make one of up to this many bytes, or 0
}

// batches is the number of batches that take each pattern once.
func (p *plan) batches() uint64 { return uint64(p.size+patternsPerBatch-1) / patternsPerBatch }

// pattern returns the i-th pattern of batch n, if there is one. After the last
// batch the plan begins again. The batches jump about in the list, so that a
// run that stops early has seen some of every part.
func (p *plan) pattern(n uint64, i int) (planned, bool) {
	step := uint64(7919)
	for gcd(step, p.batches()) != 1 {
		step++
	}
	i += int(n%p.batches()*step%p.batches()) * patternsPerBatch
	if i >= p.size {
		return planned{}, false
	}
	return p.at(i), true
}

func gcd(a, b uint64) uint64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

// smallCases returns RE2's complete list of small patterns, each with every
// small text of its group, and the complete lists of ours. Like Go's own test of
// the first, it takes a pattern as it is and for the whole text, for the first
// match and for the longest.
func smallCases() *plan {
	type entry struct {
		pat, source string
		texts       []string
	}
	var list []entry
	var texts []string
	inTexts := false
	f := must(hooked.TestData.Open("testdata/re2-exhaustive.txt.bz2"))
	defer f.Close()
	for s := bufio.NewScanner(bzip2.NewReader(f)); s.Scan(); {
		switch line := s.Text(); {
		case line == "strings":
			texts, inTexts = nil, true
		case line == "regexps":
			inTexts = false
		case strings.HasPrefix(line, `"`) && inTexts:
			texts = append(texts, must(strconv.Unquote(line)))
		case strings.HasPrefix(line, `"`):
			list = append(list, entry{must(strconv.Unquote(line)), "go-exhaustive", texts})
		}
	}
	texts = []string{""}
	for from := 0; len(texts[from]) < 3; from++ { // every text of up to three of these
		for _, c := range "ab1\n" {
			texts = append(texts, texts[from]+string(c))
		}
	}
	for _, t := range texts { // and far enough from both ends to read several bytes at once
		texts = append(texts, "-----"+t+"-----")
	}
	for _, pat := range everyPart() {
		list = append(list, entry{pat, "every part", texts})
	}
	pats, texts := everyRange()
	for _, pat := range pats {
		list = append(list, entry{pat, "every range", texts})
	}
	return &plan{4 * len(list), func(i int) planned {
		e := list[i/4]
		p := planned{pat: e.pat, mode: "perl", source: e.source, texts: e.texts}
		if i&1 != 0 {
			p.pat = `\A(?:` + p.pat + `)\z`
		}
		if i&2 != 0 {
			p.mode = "longest"
		}
		return p
	}}
}

// everyRange returns classes with every range between two of the edges, and
// texts with each edge and the characters beside it, whole and cut short.
func everyRange() (pats, texts []string) {
	for i, lo := range edges {
		for _, hi := range edges[i:] {
			r := fmt.Sprintf(`\x{%X}-\x{%X}`, lo, hi)
			for _, format := range []string{"[%s]", "[^%s]", "[%sb]", "a[%s]", "[%s]a", "[%s]+a", "(?i)[%s]"} {
				pats = append(pats, fmt.Sprintf(format, r))
			}
		}
		for c := max(lo-1, 0); c <= min(lo+1, unicode.MaxRune); c++ {
			b := string(c)
			if 0xD800 <= c && c < 0xE000 { // which UTF-8 does not allow
				b = string([]byte{0xED, byte(0x80 | c>>6&0x3F), byte(0x80 | c&0x3F)})
			}
			texts = append(texts, b, "a"+b, b+"a", b+b, "-----"+b+"a-----")
			for n := 1; n < len(b); n++ {
				texts = append(texts, b[:n], "a"+b[:n]+"a", b[n:])
			}
		}
	}
	slices.Sort(texts)
	return pats, slices.Compact(texts)
}

// everyPattern returns every pattern of the lists in each mode, with its texts.
func everyPattern(lists []*corpus) *plan {
	var list []planned
	for _, c := range lists {
		for i, pat := range c.pats {
			p := planned{pat: pat, source: c.name, more: true}
			if c.own != nil {
				p.texts = c.own[i]
			}
			for _, p.mode = range Modes {
				list = append(list, p)
			}
		}
	}
	return &plan{len(list), func(i int) planned { return list[i] }}
}

// dotNet returns .NET's list of patterns from published packages. The options
// that Go has too become flags.
func dotNet() *corpus {
	data := thirdparty.DotNetPatterns
	var list []struct {
		Options int
		Pattern string
	}
	// The file begins with a comment.
	if err := json.Unmarshal(data[bytes.IndexByte(data, '['):], &list); err != nil {
		panic(err)
	}
	c := &corpus{name: "dotnet"}
	seen := map[string]bool{}
	for _, l := range list {
		flags := ""
		for _, o := range []struct {
			bit  int
			flag string
		}{{1, "i"}, {2, "m"}, {16, "s"}} {
			if l.Options&o.bit != 0 {
				flags += o.flag
			}
		}
		if flags != "" {
			flags = "(?" + flags + ")"
		}
		if p := flags + l.Pattern; !seen[p] {
			seen[p] = true
			c.pats = append(c.pats, p)
		}
	}
	return c
}

package check

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// This file makes patterns that an engine can search for with more than one
// character at a time, and texts with a match at every place up to some length,
// at the end, and cut off there. An engine that reads several bytes at once, or
// jumps to the next place of a byte, goes wrong at such places first.

// The parts of these patterns. Some begin alike, some hold letters with cases
// outside ASCII, or characters that share bytes.
var jumpWords = []string{"Sherlock", "Holmes", "Sky", "sk", "aab", "ab", "a", "=", "zz", "qux", "Шерлок", "Холмс", "é", "ſs", "京", "东京", "夏洛克", "\ufffd", "K", "x\ny", "==>"}

// jumps returns such a pattern with its texts.
func (g *generator) jumps() planned {
	word := pick(g, jumpWords)
	words := []string{word}
	for range g.r.IntN(5) {
		words = append(words, pick(g, jumpWords))
	}
	list := strings.Join(words, "|")
	stop := pick(g, []string{"s", "=", "a", "\\n", "é", "京", "\\x{FFFD}", "s-u", "0-9", "б-ю", "\\w"})
	class := pick(g, []string{"[A-Z]", "[a-c]", "[Ѐ-ӿ]", "[б-ю]", "[一-龥]", "[ab京]", "[\\x{7FF}-\\x{801}]", "[\\x{10000}-\\x{10FFF}]", "\\d", "[\\x{D7F0}-\\x{DB00}]", "[\\x{DF08}-\\x{EBFE}]", "[\\x{DFFF}-\\x{10400}]"})
	pat := pick(g, []string{"", "", "(?i)", "(?i)", "(?m)", "(?s)"})
	kind := g.r.IntN(18)
	switch kind {
	case 0, 1:
		pat += word
	case 2, 3:
		pat += list
	case 4:
		pat += fmt.Sprintf(pick(g, []string{"(%s)", "(?:%s)+", "\\b(?:%s)\\b", "(?:%s)\\w*", "(?:%s)$", "(?:%s)\\s+(\\w+)"}), list)
	case 5:
		pat += pick(g, []string{".*", ".*?", ".+", "(.*)"}) + word
	case 6:
		pat += word + pick(g, []string{".*", ".*$", "(.*)", ".*?" + word, ".*" + word})
	case 7:
		pat += "[^" + stop + "]" + pick(g, []string{"*", "+", "*?", "*" + word, "*[" + stop + "]"})
	case 8:
		pat += pick(g, []string{".*", "[^" + stop + "]*"}) + pick(g, []string{".*=.*", "$", "\\b", "\\n", "|" + word})
	case 9:
		pat += fmt.Sprintf("(?:%s|%s[^%s]*)", word, pick(g, jumpWords), stop)
	case 10:
		pat += fmt.Sprintf("%s%s|%s", class, word[len(word)-1:], word)
		if !utf8.ValidString(pat) {
			pat = class + word
		}
	case 11:
		pat += class + pick(g, []string{"+", "+" + stop[:1], word, "|" + word, "{2}"})
	case 12:
		pat += fmt.Sprintf(pick(g, []string{"%s\\B", "\\B%s", "%s+\\B", "\\B%s+", "\\B%s{2,}", "%s*\\b", "%s+?\\B", "%s+$"}), pick(g, []string{"\\w", "[a-z]", "[^" + stop + "]", ".", class}))
	}
	switch kind {
	case 13, 14: // a word in the middle or at the end
		before := pick(g, []string{"\\w+\\s+", "\\w+", "\\w*?", "[a-z]*", ".*", "[^" + stop + "]*", "[^" + stop + "]+?", ".", "(?:x|xx)", "(?:b+|\\w)", "\\D+", class, class + "+", class + "*"})
		after := pick(g, []string{"", "", "\\s*\\w+", "\\w*", "*", "?", "+", ".*", "\\b", "$", "|" + pick(g, jumpWords), class, "(?:" + pick(g, jumpWords) + "|$)"})
		pat += before + word + after
		if g.oneIn(4) {
			pat += before + pick(g, jumpWords)
		}
	case 15: // at the end of the text only
		pat += pick(g, []string{"\\w*", "[^" + stop + "]*", ".*", "", "\\b", class + "*?", "(?:a|ab|b)*"}) + pick(g, []string{"", word, "(?:" + list + ")"}) + pick(g, []string{"$", "\\z", "\\s*$", "$|" + word + "$", "$|" + word})
	case 17: // surrogates, which no text contains, though U+FFFD may look like one
		pat += fmt.Sprintf(pick(g, []string{"%[1]s", "%[2]s%[1]s", "%[1]s%[2]s", "(%[2]s%[1]s)", "%[1]s|%[2]s", "%[3]s%[1]s", "\\w*%[1]s", "%[2]s%[1]s?", "[%[1]s\\x{FFFD}]%[2]s"}), pick(g, []string{`\x{D800}`, `\x{D935}`, `\x{DC00}`, `\x{DFFF}`}), word, class)
		words = append(words, "\ufffd", word+"\ufffd", "\ufffd"+word, "\xed\xa0\x80", word+"\xff")
	case 16: // where Rust's search for the last word went wrong
		pat += fmt.Sprintf(pick(g, []string{".%[1]s|%[2]s", "(?:%[3]s%[1]s)?%[2]s", "(?:.%[1]s)*%[2]s", "%[3]s*?%[1]s|%[2]s"}), word, word[len(word)-1:], class)
		if !utf8.ValidString(pat) {
			pat = "." + word + "|" + class
		}
	}
	if g.oneIn(4) { // what a class can hold, as the word of some texts
		words = append(words, "Bc", "жя", "ъ", "龥", "万丁", "\u07ff\u0800", "\U00010400", "42", "abcabc", "tuuu", "\ud7ff", "\ue000", "\uebfe")
	}

	if g.oneIn(4) {
		words = append(words, "x "+word, "ab  "+word+" b", word+word, "abb", "b", word+"\n"+word)
	}

	// What surrounds a match: one character, many kinds, or much of a word.
	part := word[:g.r.IntN(len(word)+1)]
	fill := pick(g, []string{"x", "x", "b", " ", "é", "京", "\xff", "\n", "\xc0\x80", "\xed\xa0\x80", "\xe0\x80\x80", "\xc3", "s", "k", "the quick brown fox ", "xxxxxxx\n", part, part + "x", word[len(part):]})
	if fill == "" {
		fill = "-"
	}
	long := strings.Repeat(fill, 200/len(fill)+2)
	most := pick(g, []int{20, 40, 80})
	from := pick(g, []int{0, 0, 50, 100})
	after := pick(g, []string{"", "", "x", "\n", long[:g.r.IntN(len(long))], word, pick(g, jumpWords)})
	var texts []string
	for i := range most {
		at := pick(g, words)
		switch g.r.IntN(6) {
		case 0: // cut off, perhaps inside a character
			at = at[:g.r.IntN(len(at)+1)]
		case 1:
			at = strings.ToUpper(at)
		case 2:
			if c, n := utf8.DecodeRuneInString(at); c == 's' || c == 'S' {
				at = "ſ" + at[n:]
			} else if c == 'k' || c == 'K' {
				at = "K" + at[n:]
			}
		}
		texts = append(texts, long[:min(len(long), from+i)]+at+after)
	}
	mode := "perl"
	if g.oneIn(5) {
		mode = "longest"
	}
	return planned{pat: pat, mode: mode, source: "words and jumps", texts: texts}
}

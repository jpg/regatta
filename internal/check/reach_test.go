package check

import (
	"slices"
	"strings"
	"testing"
)

// The report of what a run never tried is only as good as the names it gives to
// what it did try.
func TestTraits(t *testing.T) {
	for _, tt := range []struct {
		pat, mode, text string
		has, lacks      []string
	}{
		{`(?:a|ab)(c|bcd)*`, "perl", "xabcd\n",
			[]string{"mode perl", "alternatives", "a group in x*", "x* after alternatives", "(?:) in alternatives", "a pattern that ends with alternatives and then x*", "alternatives of which one begins another", "1 group", "a literal prefix of 1 byte",
				"a match that starts after 1 byte", "a match of 4 to 15 bytes", "2 lines", "1 place with a match"},
			[]string{"alternatives after x*", "a class", "no match", "two matches that touch", "a text with a letter A to Z"}},
		{`^[\x{800}-\x{FFFF}]{2,5}$`, "longest", "\u0800\uffff",
			[]string{"mode longest", "a class with a range that starts at U+0800", "a class with a range that ends at U+FFFF", "a repeat of the form {n,m}", "a repeat of up to 2 to 9", "a pattern that holds only at the start and the end of the text", "a text with U+0800", "a match with 0 bytes after it"},
			[]string{"a pattern that starts with a class that starts at U+0800", "a literal with a character of three bytes", "a repeat of the form {n}"}},
		{`K|\x{D800}+`, "posix", "k\xed\xa0\x80\xe4\xb8",
			[]string{"a literal with a surrogate", "a pattern that starts with a letter A to Z", "a text with the bytes of a surrogate", "a text with a character cut short", "a text with a character cut short at its end", "no match"},
			[]string{"a pattern that is one literal with a surrogate", "a text with a surrogate", "a text with a byte that UTF-8 never has"}},
		{`(?m)^(a*)(b)??\b\d{300}`, "perl", "\xff",
			[]string{"(?m:^)", "a group after (?m:^)", "\\b after x??", "a repeat of up to 255 to 499", "matches of at least 64 to 999 characters", "a text with invalid bytes at its start"}, []string{`\A`, "x?"}},
		{`[^\x00-\x{10FFFF}]|(a)?()|b`, "perl", "",
			[]string{"a class that nothing matches in alternatives", "matches of at least 0 characters", "a match of 0 bytes", "a match with a group that took no part", "a match with an empty group"}, []string{"a class"}},
		{`[一-\x{9FFF}]+?(?:(x)|(y))+`, "perl", "0123456789012345界世xyyx一x鿿x",
			[]string{"a pattern that starts with a class that starts at a character of three bytes", "a match that starts 0 bytes into a block of 16", "a match with a group that ends after the next begins", "two matches that touch", "3 to 9 places with a match", "the first class matched far from both ends of a range"},
			[]string{"a match with a group that took no part", "the first class matched at the low end of a range"}},
		{"(?i)[k-m]é{0}|ς", "perl", "\u212A\na",
			[]string{"a literal with a character with three cases", "a repeat of the form {0}", "a class with a range that starts at a character with another case in ASCII (K, ſ)", "a text with a character whose other case takes more or fewer bytes", "a match of 2 to 3 bytes"}, nil},
	} {
		ref, err := compile(refEngine, tt.pat, tt.mode)
		if err != nil {
			t.Fatal(err)
		}
		r := newReach()
		pattern := r.pattern(tt.pat, tt.mode, ref)
		var names []string
		for _, trait := range append(pattern, r.text(pattern, ref, tt.text)...) {
			names = append(names, traitName(trait))
		}
		for _, n := range tt.has {
			if !slices.Contains(names, n) {
				t.Errorf("%s on %q lacks: %s", tt.pat, tt.text, n)
			}
		}
		for _, n := range tt.lacks {
			if slices.Contains(names, n) {
				t.Errorf("%s on %q has: %s", tt.pat, tt.text, n)
			}
		}
		if t.Failed() {
			t.Log(strings.Join(names, "; "))
		}
	}

	ref, _ := compile(refEngine, "(a)(?P<name>b)", "perl")
	for template, want := range map[string]string{
		"$": "$ at the end", "$$": "$$", "$0": "$0", "$1": "one digit", "${11}": "two digits", "$01": "a leading zero", "$3": "a number above the groups", "$name": "a name of the pattern", "$1x": "a name that the pattern lacks",
		"${1": "${ and no }", "${}": "${}", "$nameé": "a letter or digit outside ASCII next to a name", "\xff": "an invalid byte",
	} {
		var s aSet
		templateTraits(template, ref, &s)
		if !slices.ContainsFunc(s, func(trait int) bool { return traitName(trait) == "a template with "+want }) {
			t.Errorf("template %q is not: %s", template, want)
		}
	}
}

// A run reports what it lacked, and not what cannot be.
func TestGaps(t *testing.T) {
	r := newReach()
	for _, pat := range everyPart() {
		if strings.Contains(pat, "(?s:.)") || strings.Contains(pat, `\b`) && strings.Contains(pat, "a+?") {
			continue // the gaps to find
		}
		ref, err := compile(refEngine, pat, "perl")
		if err != nil {
			t.Fatal(err)
		}
		p := r.pattern(pat, "perl", ref)
		for _, text := range []string{"", "a", "ab", "b\na", "xy", "1a2"} {
			r.text(p, ref, text)
		}
	}
	gaps := map[string]bool{}
	for _, g := range r.Gaps(1) {
		gaps[strings.Replace(g.What, "...", g.Label, 1)] = true
	}
	for _, want := range []string{"(?s:.)", "(?s:.) in x*", "x+? after \\b", "mode posix", "a literal with U+0080", "a text with a digit at its end"} {
		if gaps[want] == (want == "a text with a digit at its end") {
			t.Errorf("gap %q: %v", want, gaps[want])
		}
	}
	for _, not := range []string{".", "x+?", "\\b", "x+ after \\b", "alternatives in alternatives", "a literal in a literal", "a text with a surrogate"} {
		if gaps[not] {
			t.Errorf("%q is not a gap", not)
		}
	}
	for _, p := range r.Pairs(1) {
		if p.Pattern == "a pattern that holds only at the start of the text" && p.With == "a match that starts after 1 byte" || p.Pattern == "0 groups" && p.With == "a match with an empty group" {
			t.Errorf("%s with %s cannot be", p.Pattern, p.With)
		}
	}
}

package check

import (
	"fmt"
	"slices"
	"testing"

	"github.com/jpg/regatta/ref/regexp/syntax"
)

// Each reader with a few lines in the format of its project.
func TestReaders(t *testing.T) {
	for _, tt := range []struct {
		file, data string
		want       []string // flags, pattern and texts
	}{
		{"basic.dat", "# a comment\nNOTE\tof no use\nE\tabc\txabcy\t(1,4)\nEi\tSAME\tABC\t(0,3)\nB\ta\\(b\\)*+\tab+\t(0,3)(1,2)\nE$\ta\\nb\ta\\nb\t(0,3)\n" +
			"S\ta*\tabc\t(0,3)\n:HA#1:E\tx|y\tNULL\tNOMATCH\n", []string{
			`"" "abc" ["xabcy"]`, `"i" "abc" ["ABC"]`, `"" "a(b)*\\+" ["ab+"]`, `"" "a\nb" ["a\nb"]`, `"" "x|y" [""]`}},
		{"testinput1", "# a comment\n/the quick/\n    the quick\n\\= Expect no match\n    The \\x{100}\\xe9\n\n/a\\/b\nc/ims,anchored\n    a/b\\=notbol\n\n/x{2}/BI\n    \\[xy]{3}\n", []string{
			`"" "the quick" ["the quick" "The Āé" "The Ā\xe9"]`, `"ims" "\\A(?:a/b\nc)" ["a/b"]`, `"BI" "x{2}" ["xyxyxy"]`}},
		{"regextst.txt", "\ufeff# a comment\n\"ab(c)\"  i  \"x<0>AB<1>C</1></0>\\u0041\"   # and more\n'a.b' Q 'a.b'\n", []string{
			`"i" "ab(c)" ["xABCA"]`, `"Q" "a\\.b" ["a.b"]`}},
		{"re_tests.py", "tests = [\n    # a comment\n    ('abc', 'xabcy', SUCCEED, 'found', 'abc'),\n    (r'\\x00\\b', '\\xffa\\n', FAIL),\n    (\"\"\"a\nb\"\"\", u'b', FAIL),\n]\n", []string{
			`"" "abc" ["xabcy"]`, `"" "\\x00\\b" ["ÿa\n" "\xffa\n"]`, `"" "a\nb" ["b"]`}},
		{"re_tests", "# the format\n__END__\nabc\txabcy\ty\t$&\tabc\n'(a)b'i\tAB\\n\ty\t$1\tA\n/x.y/s\t$foo\tn\t-\t-\n", []string{
			`"" "abc" ["xabcy"]`, `"i" "(a)b" ["AB\n"]`, `"s" "x.y" []`}},
	} {
		read, _ := readerOf(tt.file)
		var got []string
		read(tt.data, func(flags, pat string, texts ...string) {
			got = append(got, fmt.Sprintf("%q %q %q", flags, pat, texts))
		})
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s:\n got %s\nwant %s", tt.file, got, tt.want)
		}
	}
}

func TestForGo(t *testing.T) {
	for _, tt := range [][3]string{
		{"", `a(?:b|c)\d`, `a(?:b|c)\d`},
		{"im", `^a$`, `(?im)^a$`},
		{"ix", "a b # c\n [ #] \\ d", `(?i)ab[ #]\ d`},
		{"", `(?<=a)b(?!c)(?>d+)e++`, `(?:a)b(?:c)(?:d+)e+`},
		{"", `(a)(?<n>b)\1\k<n>(?P=n)\g{-1}`, `(a)(?<n>b)\w*\w*\w*\w*`},
		{"", `(?x-i:a)(?^s:b)(?i)`, `(?:a)(?s:b)(?i)`},
		{"", `\h\R\u0041\cA\e\Z[\u0041\h]`, `[ \t](?:\r\n|[\n\r])\x{41}\x01\x1B$[\x{0041} \t]`},
		{"", `\Qa++\Eb\o{101}\x1`, `\Qa++\Eb\x{41}\x{01}`},
		{"", `(?(1)a|b)`, `(?:a|b)`},
		{"", `a(`, ""},
	} {
		got, ok := forGo(tt[0], tt[1])
		if got != tt[2] || ok != (tt[2] != "") {
			t.Errorf("%q with %q: %q, want %q", tt[1], tt[0], got, tt[2])
		}
	}
}

// Every pattern of the tests is one that Go accepts, and no project's file is
// quietly read as an empty one.
func TestTests(t *testing.T) {
	want := map[string][2]int{ // patterns and texts
		"go-tables": {1000, 530}, "rust": {1258, 1258}, "att": {1053, 2024},
		"pcre2": {3302, 6042}, "icu": {660, 1908}, "python": {303, 383},
	}
	for _, c := range tests() {
		if got := [2]int{len(c.pats), len(c.texts)}; got != want[c.name] {
			t.Errorf("%s: %d patterns and texts, want %d", c.name, got, want[c.name])
		}
		delete(want, c.name)
		if len(c.own) != len(c.pats) {
			t.Errorf("%s: texts for %d patterns of %d", c.name, len(c.own), len(c.pats))
		}
		if c.name == "go-tables" || c.name == "rust" {
			continue // those hold patterns that Go has to refuse
		}
		for _, pat := range c.pats {
			if _, err := syntax.Parse(pat, syntax.Perl); err != nil {
				t.Errorf("%s: %v", c.name, err)
			}
		}
	}
	if len(want) > 0 {
		t.Errorf("missing: %v", want)
	}
}

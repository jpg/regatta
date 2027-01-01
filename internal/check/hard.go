package check

import (
	"encoding/hex"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/jpg/regatta/ref/regexp/syntax"
)

// This file reads the tests of other projects, for their patterns and texts.
// The results that they expect are left out, as Go says what is right.
//
// Patterns that Go refuses are changed until it accepts them: what looks ahead
// or behind and atomic groups become plain groups, possessive repeats plain
// ones, and references to groups \w*. They no longer mean the same, but they
// have the shapes that were hard for others, and their texts nearly match.

// A reader calls add for each pattern in a file, with flags in Go's letters, x
// for extended syntax, and the pattern's texts.
type reader func(data string, add func(flags, pat string, texts ...string))

// readerOf returns the reader for a file, and the project the file is from.
func readerOf(name string) (read reader, project string) {
	switch base := path.Base(name); {
	case strings.HasSuffix(base, ".dat"):
		return readATT, "att"
	case strings.HasPrefix(base, "testinput"):
		return readPCRE2, "pcre2"
	case base == "regextst.txt":
		return readICU, "icu"
	case base == "re_tests.py":
		return readPython, "python"
	case base == "re_tests":
		return readPerl, "perl"
	}
	return nil, ""
}

// readTests reads every test file in a folder and those below it, and returns a
// corpus for each project.
func readTests(files fs.FS) (list []*corpus, err error) {
	byName := map[string]*corpus{}
	index := map[string]int{} // of patterns, each after its project
	err = fs.WalkDir(files, ".", func(name string, d fs.DirEntry, err error) error {
		read, project := readerOf(name)
		if err != nil || d.IsDir() || read == nil {
			return err
		}
		data, err := fs.ReadFile(files, name)
		if err != nil {
			return err
		}
		c := byName[project]
		if c == nil {
			c = &corpus{name: project}
			byName[project] = c
			list = append(list, c)
		}
		read(string(data), func(flags, pat string, texts ...string) {
			pat, ok := forGo(flags, pat)
			if !ok {
				return
			}
			i, seen := index[project+pat]
			if !seen {
				i = len(c.pats)
				index[project+pat] = i
				c.add(pat)
			}
			for _, t := range texts {
				if !slices.Contains(c.own[i], t) {
					c.own[i] = append(c.own[i], t)
					c.texts = append(c.texts, t)
				}
			}
		})
		return nil
	})
	return list, err
}

// forGo writes a pattern in Go's syntax, if it can.
func forGo(flags, pat string) (string, bool) {
	if strings.Contains(flags, "x") {
		pat = compact(pat)
	}
	prefix := ""
	for _, f := range "imsU" {
		if strings.ContainsRune(flags, f) {
			prefix += string(f)
		}
	}
	if prefix != "" {
		prefix = "(?" + prefix + ")"
	}
	accepted := func(pat string) bool {
		_, err := syntax.Parse(prefix+pat, syntax.Perl)
		return err == nil
	}
	if !accepted(pat) {
		if pat = loosen(pat); !accepted(pat) {
			return "", false
		}
	}
	return prefix + pat, true
}

// compact takes the spaces and comments out of a pattern in extended syntax.
func compact(pat string) string {
	var b strings.Builder
	for i := 0; i < len(pat); {
		n := 1
		switch c := pat[i]; {
		case c == '[':
			n = classEnd(pat[i:])
		case c == '\\' && i+1 < len(pat):
			n = 2
		case c == '#':
			if n = strings.IndexByte(pat[i:], '\n'); n < 0 {
				return b.String()
			}
			i += n
			continue
		case strings.IndexByte(" \t\n\r\f\v", c) >= 0:
			i++
			continue
		}
		b.WriteString(pat[i : i+n])
		i += n
	}
	return b.String()
}

// classEnd returns the length of the class that s begins with.
func classEnd(s string) int {
	i := 1
	if strings.HasPrefix(s[i:], "^") {
		i++
	}
	if strings.HasPrefix(s[i:], "]") {
		i++
	}
	for i < len(s) {
		switch n := strings.Index(s[i:], ":]"); {
		case strings.HasPrefix(s[i:], "[:") && n > 0:
			i += n + 2
		case s[i] == '\\' && i+1 < len(s):
			i += 2
		case s[i] == ']':
			return i + 1
		default:
			i++
		}
	}
	return len(s)
}

// flagsForGo leaves of the flags in a pattern those that Go has.
func flagsForGo(m []string) string {
	flags := ""
	for _, f := range "imsU" {
		if strings.ContainsRune(m[1], f) {
			flags += string(f)
		}
	}
	if flags == "" && m[2] == ")" {
		return ""
	}
	return "(?" + flags + m[2]
}

func number(m []string, base int) string {
	n, _ := strconv.ParseInt(m[1], base, 32)
	return fmt.Sprintf(`\x{%X}`, n)
}

// unknown is what Go lacks, with what takes its place. The first that fits
// counts.
var unknown = func() (list []struct {
	re  *regexp.Regexp
	new func(m []string) string
}) {
	add := func(re string, new func(m []string) string) {
		list = append(list, struct {
			re  *regexp.Regexp
			new func(m []string) string
		}{regexp.MustCompile("^(?:" + re + ")"), new})
	}
	is := func(s string) func([]string) string { return func([]string) string { return s } }
	add(`\(\?#[^)]*\)|\(\?(?:R|[+-]?\d+|&\w+|P>\w+)\)|\(\*[A-Z][^()]*\)|\\g(?:<[^>]*>|'[^']*')|\\K`, is(""))
	add(`\(\?P=\w+\)|\\(?:[1-9]\d*|g\{?[-+]?\w+\}?|k(?:<\w+>|'\w+'|\{\w+\}))`, is(`\w*`))
	add(`\(\*\w+:|\(\?(?:>|\||=|!|<=|<!|\*|<\*)|\(\?\((?:[^()]|\([^()]*\))*\)`, is("(?:"))
	add(`\(\?'(\w+)'`, func(m []string) string { return "(?P<" + m[1] + ">" })
	add(`\(\?\^?([a-zA-Z]*)(?:-[a-zA-Z]*)?([:)])`, flagsForGo)
	add(`\\(?:u\{?([0-9a-fA-F]{4})\}?)`, func(m []string) string { return number(m, 16) })
	add(`\\(?:U([0-9a-fA-F]{8}))`, func(m []string) string { return number(m, 16) })
	add(`\\(?:x([0-9a-fA-F]?)(?:$|[^0-9a-fA-F{]))`, nil) // see loosen
	add(`\\o\{([0-7]+)\}`, func(m []string) string { return number(m, 8) })
	add(`\\c([@-_a-z])`, func(m []string) string { return fmt.Sprintf(`\x%02X`, strings.ToUpper(m[1])[0]^0x40) })
	add(`\\h`, is(`[ \t]`))
	add(`\\H`, is(`[^ \t]`))
	add(`\\R`, is(`(?:\r\n|[\n\r])`))
	add(`\\(?:V|X|N(?:\{[^}]*\})?)`, is("."))
	add(`\\G`, is(`\A`))
	add(`\\e`, is(`\x1B`))
	add(`\\Z`, is("$"))
	add(`\\[yYmMbB]\{\w+\}|\\[yYmM<>]`, is(`\b`))
	add(`\\([a-zA-Z])`, func(m []string) string {
		if strings.Contains("dDwWsSbBAzpPxnrtfavCQE", m[1]) {
			return m[0]
		}
		return m[1]
	})
	return list
}()

// loosen changes a pattern into one that Go may accept.
func loosen(pat string) string {
	var b strings.Builder
	for i := 0; i < len(pat); {
		rest := pat[i:]
		n, new := 1, ""
		switch {
		case rest[0] == '[':
			n = classEnd(rest)
			new = regexp.MustCompile(`\\(?:u([0-9a-fA-F]{4})|.)`).ReplaceAllStringFunc(rest[:n], func(e string) string {
				switch c := e[1]; {
				case len(e) > 2:
					return `\x{` + e[2:] + `}`
				case c == 'h':
					return ` \t`
				case c == 'b':
					return `\x08`
				case ('a' <= c|0x20 && c|0x20 <= 'z') && !strings.Contains("dDwWsSpPxnrtfav", e[1:]):
					return e[1:]
				}
				return e
			})
		case strings.HasPrefix(rest, `\Q`):
			if n = strings.Index(rest, `\E`) + 2; n < 2 {
				n = len(rest)
			}
			new = rest[:n]
		case rest[0] == '(' || rest[0] == '\\':
			for _, u := range unknown {
				if m := u.re.FindStringSubmatch(rest); m != nil {
					if u.new == nil { // a number of less than two digits, and what follows it
						n = 2 + len(m[1])
						new = `\x{0` + m[1] + `}`
					} else {
						n, new = len(m[0]), u.new(m)
					}
					break
				}
			}
			if new == "" && n == 1 {
				if rest[0] == '\\' && len(rest) > 1 {
					_, size := utf8.DecodeRuneInString(rest[1:])
					n += size
				}
				new = rest[:n]
			}
		default:
			new = rest[:1]
			// A plus after a repeat makes it possessive.
			if strings.IndexByte("*+?}", rest[0]) >= 0 && strings.HasPrefix(rest[1:], "+") {
				n = 2
			}
		}
		b.WriteString(new)
		i += n
	}
	return b.String()
}

var escape = regexp.MustCompile(`(?s)\\(?:x\{([0-9a-fA-F]+)\}|x([0-9a-fA-F]{1,2})|u([0-9a-fA-F]{4})|U([0-9a-fA-F]{8})|o\{([0-7]+)\}|([0-7]{1,3})|c(.)|(.))`)

// unescape reads the escapes of a text. Numbers from 128 to 255 can mean
// characters or bytes, so there may be two readings.
func unescape(s string) []string {
	two := false
	read := func(bytes bool) string {
		return string(escape.ReplaceAllFunc([]byte(s), func(e []byte) []byte {
			m := escape.FindSubmatch(e)
			for i, base := range []int{16, 16, 16, 16, 8, 8} {
				if m[i+1] == nil {
					continue
				}
				n, err := strconv.ParseInt(string(m[i+1]), base, 32)
				if err != nil {
					return nil
				}
				if 0x80 <= n && n < 0x100 {
					if two = true; bytes {
						return []byte{byte(n)}
					}
				}
				return utf8.AppendRune(nil, rune(n))
			}
			if m[7] != nil {
				return []byte{m[7][0]&^0x20 ^ 0x40}
			}
			if i := strings.IndexByte("nrtfave", m[8][0]); i >= 0 {
				return []byte{"\n\r\t\f\a\v\x1b"[i]}
			}
			return m[8]
		}))
	}
	l := []string{read(false)}
	if two {
		l = append(l, read(true))
	}
	return l
}

var attPrefix = regexp.MustCompile(`^[{}?|;]*(?::[^:]*:)?[{}?|;]*`)

// readATT reads the files of AT&T's testregex: flags, pattern, text and result,
// with tabs between them.
func readATT(data string, add func(flags, pat string, texts ...string)) {
	last := ""
	for line := range strings.Lines(data) {
		f := strings.FieldsFunc(strings.TrimRight(line, "\r\n"), func(r rune) bool { return r == '\t' })
		if len(f) < 3 || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "NOTE") {
			continue
		}
		spec, pat, text := attPrefix.ReplaceAllString(f[0], ""), f[1], f[2]
		if pat == "SAME" {
			pat = last
		}
		last = pat
		if !strings.ContainsAny(spec, "EAB") || strings.ContainsAny(spec, "/q") || pat == "NULL" {
			continue // not a regular expression, or not a search
		}
		if text == "NULL" {
			text = ""
		}
		texts := []string{text}
		if strings.Contains(spec, "$") {
			texts = unescape(text)
			if p := unescape(pat)[0]; utf8.ValidString(p) {
				pat = p
			}
		}
		if !strings.ContainsAny(spec, "EA") {
			pat = fromBasic(pat)
		}
		flags := ""
		for _, f := range []string{"ii", "nm", "cx"} { // theirs and ours
			if strings.Contains(spec, f[:1]) {
				flags += f[1:]
			}
		}
		add(flags, pat, texts...)
	}
}

// fromBasic turns a POSIX basic regular expression into an extended one.
func fromBasic(pat string) string {
	return regexp.MustCompile(`\\?[(){}]|[+?|]|\\.`).ReplaceAllStringFunc(pat, func(s string) string {
		switch {
		case len(s) == 1:
			return `\` + s
		case strings.Contains("(){}", s[1:]):
			return s[1:]
		}
		return s
	})
}

// readPCRE2 reads the input of pcre2test: a pattern between delimiters, over
// one line or more, with modifiers, and then texts up to an empty line.
func readPCRE2(data string, add func(flags, pat string, texts ...string)) {
	lines := strings.Split(data, "\n")
	for i := 0; i < len(lines); i++ {
		line := strings.TrimLeft(lines[i], " \t")
		if line == "" || strings.IndexByte("/!\"'`-=_:;,%&@~", line[0]) < 0 {
			continue
		}
		end := regexp.MustCompile(`(?s)^((?:[^\\` + line[:1] + `]|\\.)*)` + line[:1])
		if line[0] == '-' {
			end = regexp.MustCompile(`(?s)^((?:[^\\\-]|\\.)*)-`)
		}
		d := line[:1]
		line = line[1:]
		m := end.FindStringSubmatch(line)
		for ; m == nil && i+1 < len(lines); m = end.FindStringSubmatch(line) {
			i++
			line += "\n" + lines[i]
		}
		if m == nil {
			return
		}
		pat := strings.ReplaceAll(m[1], `\`+d, d)
		flags := ""
		for j, mod := range strings.Split(strings.TrimSpace(line[len(m[0]):]), ",") {
			switch mod = strings.TrimSpace(mod); {
			case mod == "caseless":
				flags += "i"
			case mod == "multiline":
				flags += "m"
			case mod == "dotall":
				flags += "s"
			case strings.HasPrefix(mod, "extended"):
				flags += "x"
			case mod == "ungreedy":
				flags += "U"
			case mod == "literal":
				pat = regexp.QuoteMeta(pat)
			case mod == "hex":
				pat = fromHex(pat)
			case mod == "expand":
				pat = expand(pat)
			case mod == "anchored":
				pat = `\A(?:` + pat + `)`
			case mod == "endanchored":
				pat = `(?:` + pat + `)\z`
			case j == 0 && strings.Trim(mod, "BIagimnsxr") == "":
				flags = mod
			}
		}
		var texts []string
		for ; i+1 < len(lines) && strings.TrimSpace(lines[i+1]) != ""; i++ {
			t := strings.TrimLeft(lines[i+1], " \t")
			if strings.HasPrefix(t, `\=`) || strings.HasPrefix(t, "#") {
				continue
			}
			t, _, _ = strings.Cut(t, `\=`)
			if strings.HasSuffix(t, `\`) && !strings.HasSuffix(t, `\\`) {
				t = t[:len(t)-1]
			}
			texts = append(texts, unescape(expand(t))...)
		}
		add(flags, pat, texts...)
	}
}

var repeated = regexp.MustCompile(`\\\[((?:[^\]\\]|\\.)+)\]\{(\d+)\}`)

// expand writes out \[abc]{3} as abcabcabc.
func expand(s string) string {
	return repeated.ReplaceAllStringFunc(s, func(r string) string {
		m := repeated.FindStringSubmatch(r)
		n, _ := strconv.Atoi(m[2])
		return strings.Repeat(m[1], min(n, 2_000/len(m[1])))
	})
}

func fromHex(s string) string {
	var b strings.Builder
	for _, m := range regexp.MustCompile(`'[^']*'|"[^"]*"|[0-9a-fA-F]{2}`).FindAllString(s, -1) {
		if m[0] == '\'' || m[0] == '"' {
			b.WriteString(m[1 : len(m)-1])
		} else {
			h, _ := hex.DecodeString(m)
			b.Write(h)
		}
	}
	return b.String()
}

var (
	perlQuoted = regexp.MustCompile(`^(?:'(.*)'|/(.*)/|:(.*):)([a-z]*)$`)
	perlName   = regexp.MustCompile(`(?:^|[^\\])[$@]\w|\$\{`)
)

// readPerl reads t/re/re_tests: pattern, text and results, with tabs between
// them.
func readPerl(data string, add func(flags, pat string, texts ...string)) {
	_, data, _ = strings.Cut(data, "__END__\n")
	for line := range strings.Lines(data) {
		f := strings.Split(strings.TrimRight(line, "\r\n"), "\t")
		if len(f) < 3 || strings.HasPrefix(line, "#") || strings.Contains(f[0], "${") {
			continue
		}
		pat, flags := f[0], ""
		if m := perlQuoted.FindStringSubmatch(pat); m != nil {
			pat, flags = m[1]+m[2]+m[3], m[4]
		}
		if perlName.MatchString(f[1]) { // a variable, whose value is not known here
			add(flags, pat)
		} else {
			add(flags, pat, unescape(f[1])...)
		}
	}
}

var (
	icuLine = regexp.MustCompile(`^\s*(?:"(.*?)"|'(.*?)'|/(.*?)/)\s*([a-zA-Z0-9]*)\s*(?:"(.*?)"|'(.*?)'|/(.*?)/)`)
	icuTag  = regexp.MustCompile(`</?(?:\d+|r)>`)
)

// readICU reads regextst.txt: a pattern in quotes, flags, and a text in quotes
// in which tags show the groups.
func readICU(data string, add func(flags, pat string, texts ...string)) {
	for line := range strings.Lines(strings.TrimPrefix(data, "\ufeff")) {
		if m := icuLine.FindStringSubmatch(line); m != nil {
			pat, text := m[1]+m[2]+m[3], icuTag.ReplaceAllString(m[5]+m[6]+m[7], "")
			if strings.Contains(m[4], "Q") {
				pat = regexp.QuoteMeta(pat)
			}
			add(strings.ReplaceAll(m[4], "U", ""), pat, unescape(text)...)
		}
	}
}

const pythonString = `([rRuU]?)(?:"""((?s:.*?))"""|'''((?s:.*?))'''|"((?:[^"\\\n]|\\.)*)"|'((?:[^'\\\n]|\\.)*)')`

var pythonTuple = regexp.MustCompile(`\(\s*` + pythonString + `\s*,\s*` + pythonString)

// readPython reads Lib/test/re_tests.py, a list of tuples that begin with a
// pattern and a text.
func readPython(data string, add func(flags, pat string, texts ...string)) {
	value := func(m []string) []string {
		s := strings.Join(m[1:], "")
		if strings.EqualFold(m[0], "r") {
			return []string{s}
		}
		return unescape(s)
	}
	for _, m := range pythonTuple.FindAllStringSubmatch(data, -1) {
		if pat := value(m[1:6])[0]; utf8.ValidString(pat) {
			add("", pat, value(m[6:11])...)
		}
	}
}

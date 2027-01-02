package check

import (
	"io"
	"regexp"
	"strings"
	"unicode/utf8"

	hooked "github.com/jpg/regatta/hooked/regexp"
)

// Go's own matchers do not agree on one rare kind of pattern: the one-pass
// matcher takes a surrogate for U+FFFD, and the backtracker and the NFA do not.
// See docs/go-surrogate-prefix.md.
//
// An engine has to give Go's answer there too, bug and all. But a form of it
// that is made to search where Go would use the one-pass matcher cannot know
// that answer. It may give that of the other two, and nothing else. Runs count
// this apart from the differences, and show an example.

var surrogates = regexp.MustCompile(`\\x\{0*[dD][89a-fA-F][[:xdigit:]]{2}\}`)

// goFault reports whether Go gets a pattern wrong in that way. Then U+FFFD in
// the prefix of its one-pass program stands for a surrogate.
func goFault(pat, mode string) bool {
	if !surrogates.MatchString(pat) {
		return false
	}
	wrong := func(posix bool) bool {
		h, err := hooked.CompileHook(pat, posix, nil)
		if err != nil || !h.HasOnePass() {
			return false
		}
		prefix, _ := h.LiteralPrefix()
		return strings.ContainsRune(prefix, utf8.RuneError)
	}
	// The functions of the package take Perl's syntax in every mode.
	return wrong(false) || mode == "posix" && wrong(true)
}

// GoFault reports whether d shows that bug and no more: Go gets its pattern
// wrong, and in each search d's engine gave either Go's answer or the one that
// Go's backtracker and its NFA both give.
func (d *Difference) GoFault() bool {
	m, ok := FindMethod(d.Method)
	if !ok || !goFault(d.Pattern, d.Mode) {
		return false
	}
	// A method can search several times. A form may leave some of the searches to
	// Go's choice, when it has no room or is asked for the longest match. So find
	// out which gave the answer of the other two: most often all of them.
	all, some, searches, other := true, map[int]bool{}, 0, hooked.NFA
	h := &hooked.Hook{Next: func() hooked.Matcher {
		if searches++; all || some[searches] {
			return other
		}
		return hooked.Auto
	}}
	e := forced(h)
	re, err := compile(e, d.Pattern, d.Mode)
	if err != nil {
		return false
	}
	call := func() string {
		searches = 0
		return string(m.call(e, re, d.Text, textBytes(d.Text, d.Nil), nil))
	}
	if call() != d.Got {
		all = false
		// Results are written in the order of the searches. So the next one that
		// has to change is the next that brings more of them in line.
		got := call()
		for i, n := 1, searches; got != d.Got && i <= n; i++ {
			some[i] = true
			if now := call(); common(now, d.Got) > common(got, d.Got) {
				got, n = now, searches
			} else {
				delete(some, i)
			}
		}
		if got != d.Got {
			return false
		}
	}
	// The backtracker leaves a text that is too long for it to Go's choice too.
	other = hooked.Backtrack
	return call() == d.Got || h.Declined.Load() > 0
}

// common returns the length of the longest common prefix.
func common(a, b string) int {
	n := 0
	for n < min(len(a), len(b)) && a[n] == b[n] {
		n++
	}
	return n
}

// forced returns Go's regexp with h in every search, also in those that the
// functions of the package make.
func forced(h *hooked.Hook) *Engine {
	e := hookedEngine(h)
	perl := func(s string) Regexp { return must(e.Compile(s)) }
	e.pkg = funcs{
		mustCompile:      perl,
		mustCompilePOSIX: func(s string) Regexp { return must(e.CompilePOSIX(s)) },
		unmarshalText:    func(_ bool, b []byte) (Regexp, error) { return perl(string(b)), nil },
		copied:           e.pkg.copied,
		match:            func(s string, b []byte) (bool, error) { return perl(s).Match(b), nil },
		matchString:      func(s, text string) (bool, error) { return perl(s).MatchString(text), nil },
		matchReader:      func(s string, r io.RuneReader) (bool, error) { return perl(s).MatchReader(r), nil },
	}
	return e
}

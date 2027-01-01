package check

import (
	"regexp"
	"strings"
	"unicode/utf8"

	hooked "github.com/jpg/regatta/hooked/regexp"
)

// GoFault is a pattern and a text for which Go's own matchers do not agree: its
// one-pass matcher takes the surrogate for U+FFFD.
const (
	GoFaultPattern = `^\x{DC04}$`
	GoFaultText    = "\ufffd"
)

// GoFault returns Go's answer for that case and the engine's. Runs leave out
// the patterns that Go gets wrong in this way, and count them.
func GoFault(engine string) (ours, gos bool, err error) {
	e, err := NewEngine(engine)
	if err != nil {
		return false, false, err
	}
	re, err := compile(e, GoFaultPattern, "perl")
	if err != nil {
		return false, false, err
	}
	g, err := compile(refEngine, GoFaultPattern, "perl")
	if err != nil {
		return false, false, err
	}
	return re.MatchString(GoFaultText), g.MatchString(GoFaultText), nil
}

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

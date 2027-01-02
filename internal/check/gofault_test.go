package check

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	hooked "github.com/jpg/regatta/hooked/regexp"
)

func TestGoFaultPatterns(t *testing.T) {
	for _, mode := range Modes {
		for pat, want := range map[string]bool{
			`^\x{DC04}$`:         true,
			`^ab\x{D800}c`:       true,
			`^(?:ab\x{DFFF})c`:   true,
			`\A[\x{00dabc}]`:     true,
			`ab\x{D800}c`:        false,
			`^ab\x{FFFD}c`:       false,
			`^a[\x{D800}\x{41}]`: false,
			`^\x{D800}a*`:        false, // the one-pass matcher wants a $ after the repeat
			`^\x{D800}a*$`:       true,
			`^(\x{D800})`:        false,
			`^a*\x{D800}$`:       false,
			`^[\x{D800}]$`:       true,
			`^(`:                 false,
		} {
			if mode == "posix" && pat[0] == '\\' {
				continue // POSIX has no \A
			}
			if got := goFault(pat, mode); got != want {
				t.Errorf("goFault(%q, %q) = %v", pat, mode, got)
			}
		}
	}
}

// onGoFaults runs an engine on patterns that Go gets wrong, and on two others.
func onGoFaults(t *testing.T, engine string) (*EngineStats, []*Difference) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "failures.txt")
	list := "`^\\x{DC04}$` \"\\ufffd\"\n`^a\\x{D83D}\\x{DE00}b*$` \"a\\ufffd\\ufffdbb\"\n`^\\x{FFFD}$` \"\\ufffd\"\n`\\x{DC04}` \"\\ufffd\"\n"
	if err := os.WriteFile(path, []byte(list), 0o666); err != nil {
		t.Fatal(err)
	}
	st, diffs, err := Run(Config{Engines: []string{engine}, Seed: 1, Workers: 2, Old: true, Failures: path, Examples: 9})
	if err != nil {
		t.Fatal(err)
	}
	if st.GoFault != 2*int64(len(Modes)) {
		t.Errorf("%s: %d patterns that Go gets wrong, want %d", engine, st.GoFault, 2*len(Modes))
	}
	if e := st.Engines[engine]; (st.GoFaultExample != nil) != (e.GoFault > 0) {
		t.Errorf("%s: %d answers that show Go's bug, and as an example %+v", engine, e.GoFault, st.GoFaultExample)
	}
	return st.Engines[engine], diffs
}

// An engine as written has to give Go's answer where Go is wrong. A form that
// searches where Go would use its one-pass matcher gives that of Go's others.
func TestGoFault(t *testing.T) {
	for _, name := range slices.Concat(GoEngines, DFAEngines, OwnEngines) {
		e := must(NewEngine(name))
		if st, diffs := onGoFaults(t, name); len(diffs) > 0 || (st.GoFault > 0) != e.Forced {
			t.Errorf("%s: forced %v, %d answers that show Go's bug, and %d differences", name, e.Forced, st.GoFault, len(diffs))
		}
		// Runs try the functions of the package only now and then.
		for _, m := range packageMethods {
			pat, text := `^a\x{D83D}\x{DE00}b*$`, "a\ufffd\ufffdbb"
			want := m.call(refEngine, must(refEngine.Compile(pat)), text, []byte(text), nil)
			got := m.call(e, must(e.Compile(pat)), text, []byte(text), nil)
			d := &Difference{Mode: "perl", Method: m.Name, Pattern: pat, Text: text, Want: string(want), Got: string(got)}
			if d.Got != d.Want && !(e.Forced && d.GoFault()) {
				t.Errorf("%s, %s: got %s, want %s", name, m.Name, d.Got, d.Want)
			}
		}
	}
}

// A form may leave some of the searches of one call to Go's choice.
func TestGoFaultInSomeSearches(t *testing.T) {
	engines["mixed"] = func() *Engine {
		var n atomic.Int64
		e := forced(&hooked.Hook{Next: func() hooked.Matcher {
			if n.Add(1)%3 == 0 {
				return hooked.Auto
			}
			return hooked.NFA
		}})
		e.Forced = true
		return e
	}
	defer delete(engines, "mixed")
	if st, diffs := onGoFaults(t, "mixed"); st.GoFault == 0 || len(diffs) > 0 {
		t.Errorf("%d answers that show Go's bug, and %d differences", st.GoFault, len(diffs))
		for _, d := range diffs {
			t.Errorf("%+v", d)
		}
	}
	right, wrong := "true[0 3 ] [0 3 ] [0 3 ] ", "falsenil nil nil "
	for got, want := range map[string]bool{
		wrong + wrong + wrong + wrong:                       true,
		wrong + wrong + right + wrong:                       true,
		right + right + right + "false[0 3 ] nil [0 3 ] ":   true,
		wrong + wrong + "true[0 3 ] [0 1 ] [0 3 ] ":         false,
		wrong + wrong + "true[0 2 ] [0 3 ] [0 3 ] " + wrong: false,
		wrong + wrong + right:                               false,
	} {
		d := &Difference{Pattern: `^\x{DC04}$`, Mode: "perl", Method: "Copy", Text: "\ufffd", Got: got}
		if d.GoFault() != want {
			t.Errorf("%q: %v", got, !want)
		}
	}
}

// liar answers as Go does, but for one method.
type liar struct {
	Regexp
	lie func(s string, right []int) []int
}

func (l liar) FindStringIndex(s string) []int { return l.lie(s, l.Regexp.FindStringIndex(s)) }

// The bug in Go excuses nothing else.
func TestGoFaultHidesNothing(t *testing.T) {
	add := func(name string, forced bool, h *hooked.Hook, lie func(s string, right []int) []int) {
		engines[name] = func() *Engine {
			e := hookedEngine(h)
			inner := *e
			if lie != nil {
				e.Compile = func(expr string) (Regexp, error) {
					re, err := inner.Compile(expr)
					return liar{re, lie}, err
				}
			}
			e.Forced = forced
			return e
		}
		t.Cleanup(func() { delete(engines, name) })
	}
	// Mended, but as an engine is released: a program that moves to it would see
	// another answer.
	add("mended", false, &hooked.Hook{Force: hooked.NFA}, nil)
	// Neither Go's answer nor that of its other matchers.
	add("short", true, &hooked.Hook{}, func(s string, right []int) []int {
		if right != nil && strings.Contains(s, "\ufffd") {
			return []int{0, right[1] - 1}
		}
		return right
	})
	// The answer of Go's others, and one match too many elsewhere.
	add("more", true, &hooked.Hook{Force: hooked.NFA}, func(s string, right []int) []int {
		if right == nil && !strings.HasPrefix(s, "\ufffd") && !strings.HasPrefix(s, "a\ufffd") {
			return []int{0, 0}
		}
		return right
	})
	// Right for these patterns, but U+FFFD in a pattern matches nothing.
	add("nothing", true, &hooked.Hook{}, func(s string, right []int) []int {
		if s == "\ufffd" {
			return nil
		}
		return right
	})
	for _, name := range []string{"mended", "short", "more", "nothing"} {
		st, diffs := onGoFaults(t, name)
		if len(diffs) == 0 {
			t.Errorf("%s: no differences, and %d answers that show Go's bug", name, st.GoFault)
		}
		for _, d := range diffs {
			if d.GoFault() != (name == "mended") {
				t.Errorf("%s: GoFault() = %v for %+v", name, d.GoFault(), d)
			}
		}
	}
}

// Go's backtracker leaves this text to the one-pass matcher, as it is too long.
func TestGoFaultLongText(t *testing.T) {
	text := "\ufffd" + strings.Repeat("x", 5<<20)
	for got, want := range map[string]bool{"nil ": true, "[0 4 ] ": false, "[0 1 ] ": false} {
		d := &Difference{Pattern: `^\x{DC04}`, Mode: "perl", Method: "FindStringIndex", Text: text, Got: got}
		if d.GoFault() != want {
			t.Errorf("%q: %v", got, !want)
		}
	}
}

// A case of the bug is made small like any other, and another wrong answer never
// shrinks to the bug.
func TestGoFaultShrinks(t *testing.T) {
	engines["mended"] = func() *Engine {
		e := hookedEngine(&hooked.Hook{Force: hooked.NFA})
		e.Forced = false
		return e
	}
	defer delete(engines, "mended")
	engines["z"] = func() *Engine {
		e := hookedEngine(&hooked.Hook{Force: hooked.NFA})
		inner := *e
		e.Compile = func(expr string) (Regexp, error) {
			re, err := inner.Compile(expr)
			return liar{re, func(s string, right []int) []int {
				if strings.HasPrefix(s, "\ufffd") && strings.Contains(s, "z") {
					return []int{0, 1}
				}
				return right
			}}, err
		}
		return e
	}
	defer delete(engines, "z")
	d := &Difference{Engine: "mended", Kind: "result", Mode: "perl", Method: "MatchString", Pattern: `^\x{DA94}(?:ab)?[c-e]*$`, Text: "\ufffdabcde"}
	shrink(d)
	if !d.Alone || !d.GoFault() || d.Pattern != `^\x{DA94}` || d.Text != "\ufffd" {
		t.Errorf("made small: %+v", d)
	}
	d = &Difference{Engine: "z", Kind: "result", Mode: "perl", Method: "FindStringIndex", Pattern: `^\x{DA94}[a-z]*$`, Text: "\ufffdabzcd"}
	shrink(d)
	if !d.Alone || d.GoFault() || !strings.Contains(d.Text, "z") || len(d.Text) > 4 {
		t.Errorf("made small: %+v", d)
	}
}

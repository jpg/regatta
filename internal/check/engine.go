// Package check compares regexp engines with a frozen copy of Go's own.
package check

import (
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/coregx/coregex"
	grafana "github.com/grafana/regexp"

	cl "github.com/jpg/regatta/cl848107/regexp"
	hooked "github.com/jpg/regatta/hooked/regexp"
	ref "github.com/jpg/regatta/ref/regexp"

	std "regexp"
)

// Regexp is the method set of *regexp.Regexp, apart from Copy, whose type
// differs between packages, and AppendText and UnmarshalText.
type Regexp interface {
	Expand(dst []byte, template []byte, src []byte, match []int) []byte
	ExpandString(dst []byte, template string, src string, match []int) []byte
	Find(b []byte) []byte
	FindAll(b []byte, n int) [][]byte
	FindAllIndex(b []byte, n int) [][]int
	FindAllString(s string, n int) []string
	FindAllStringIndex(s string, n int) [][]int
	FindAllStringSubmatch(s string, n int) [][]string
	FindAllStringSubmatchIndex(s string, n int) [][]int
	FindAllSubmatch(b []byte, n int) [][][]byte
	FindAllSubmatchIndex(b []byte, n int) [][]int
	FindIndex(b []byte) []int
	FindReaderIndex(r io.RuneReader) []int
	FindReaderSubmatchIndex(r io.RuneReader) []int
	FindString(s string) string
	FindStringIndex(s string) []int
	FindStringSubmatch(s string) []string
	FindStringSubmatchIndex(s string) []int
	FindSubmatch(b []byte) [][]byte
	FindSubmatchIndex(b []byte) []int
	LiteralPrefix() (prefix string, complete bool)
	Longest()
	MarshalText() ([]byte, error)
	Match(b []byte) bool
	MatchReader(r io.RuneReader) bool
	MatchString(s string) bool
	NumSubexp() int
	ReplaceAll(src, repl []byte) []byte
	ReplaceAllFunc(src []byte, repl func([]byte) []byte) []byte
	ReplaceAllLiteral(src, repl []byte) []byte
	ReplaceAllLiteralString(src, repl string) string
	ReplaceAllString(src, repl string) string
	ReplaceAllStringFunc(src string, repl func(string) string) string
	Split(s string, n int) []string
	String() string
	SubexpIndex(name string) int
	SubexpNames() []string
}

// An Engine is one regexp implementation. Each worker makes its own, so that
// the counts in Hook belong to one goroutine unless a test shares them.
type Engine struct {
	Name         string
	Compile      func(string) (Regexp, error)
	CompilePOSIX func(string) (Regexp, error)
	QuoteMeta    func(string) string
	pkg          funcs
	Hook         *hooked.Hook // nil if the engine is not Go's own
	DFA          *cl.Hook     // nil if the engine is not CL 848107
	Forced       bool         // searches even where Go would use its one-pass matcher: see gofault.go

	// Global counts for the whole program what our own engine did, or is nil.
	Global func() [7]int64
}

func adapt[R Regexp](compile func(string) (R, error)) func(string) (Regexp, error) {
	return func(expr string) (Regexp, error) {
		re, err := compile(expr)
		if err != nil {
			return nil, err
		}
		return re, nil
	}
}

// funcs are a package's other ways to compile and to match.
type funcs struct {
	mustCompile, mustCompilePOSIX func(string) Regexp
	unmarshalText                 func(used bool, b []byte) (Regexp, error) // into a new Regexp, or one in use
	copied                        func(Regexp) Regexp
	match                         func(string, []byte) (bool, error)
	matchString                   func(string, string) (bool, error)
	matchReader                   func(string, io.RuneReader) (bool, error)
}

// pointer is a package's *Regexp, where T is its Regexp.
type pointer[T any] interface {
	*T
	Regexp
	Copy() *T
	UnmarshalText([]byte) error
}

// newEngine returns an engine with the functions of a package that has those of
// Go's regexp.
func newEngine[T any, R pointer[T]](
	compile, compilePOSIX func(string) (R, error), mustCompile, mustCompilePOSIX func(string) R, quoteMeta func(string) string,
	match func(string, []byte) (bool, error), matchString func(string, string) (bool, error), matchReader func(string, io.RuneReader) (bool, error),
) *Engine {
	return &Engine{Compile: adapt(compile), CompilePOSIX: adapt(compilePOSIX), QuoteMeta: quoteMeta, pkg: funcs{
		mustCompile:      func(s string) Regexp { return mustCompile(s) },
		mustCompilePOSIX: func(s string) Regexp { return mustCompilePOSIX(s) },
		unmarshalText: func(used bool, b []byte) (Regexp, error) {
			re := R(new(T))
			if used {
				re = mustCompilePOSIX("(a|ab)(c|bcd)*")
				re.FindStringSubmatch("abcd")
			}
			return re, re.UnmarshalText(b)
		},
		copied: func(re Regexp) Regexp { return R(re.(R).Copy()) },
		match:  match, matchString: matchString, matchReader: matchReader,
	}}
}

func hookedEngine(h *hooked.Hook) *Engine {
	compile := func(posix bool) func(string) (*hooked.Regexp, error) {
		return func(expr string) (*hooked.Regexp, error) { return hooked.CompileHook(expr, posix, h) }
	}
	e := newEngine(compile(false), compile(true), hooked.MustCompile, hooked.MustCompilePOSIX, hooked.QuoteMeta, hooked.Match, hooked.MatchString, hooked.MatchReader)
	e.Hook = h
	e.Forced = h.Force == hooked.Backtrack || h.Force == hooked.NFA
	return e
}

func dfaEngine(h *cl.Hook) *Engine {
	compile := func(posix bool) func(string) (*cl.Regexp, error) {
		return func(expr string) (*cl.Regexp, error) { return cl.CompileHook(expr, posix, h) }
	}
	e := newEngine(compile(false), compile(true), cl.MustCompile, cl.MustCompilePOSIX, cl.QuoteMeta, cl.Match, cl.MatchString, cl.MatchReader)
	e.DFA = h
	e.Forced = h.All
	return e
}

// engines makes each engine that can be named. To check one more, add it here or
// in a file of your own: see docs/your-own-engine.md.
var engines = map[string]func() *Engine{
	"ref": func() *Engine {
		return newEngine(ref.Compile, ref.CompilePOSIX, ref.MustCompile, ref.MustCompilePOSIX, ref.QuoteMeta, ref.Match, ref.MatchString, ref.MatchReader)
	},
	"std": func() *Engine {
		return newEngine(std.Compile, std.CompilePOSIX, std.MustCompile, std.MustCompilePOSIX, std.QuoteMeta, std.Match, std.MatchString, std.MatchReader)
	},
	"go-auto":      func() *Engine { return hookedEngine(&hooked.Hook{}) },
	"go-onepass":   func() *Engine { return hookedEngine(&hooked.Hook{Force: hooked.OnePass}) },
	"go-backtrack": func() *Engine { return hookedEngine(&hooked.Hook{Force: hooked.Backtrack}) },
	"go-nfa":       func() *Engine { return hookedEngine(&hooked.Hook{Force: hooked.NFA}) },
	// The backtracker's limit falls to a few characters, so that Go's choice
	// between it and the NFA changes on ordinary texts.
	"go-tiny": func() *Engine { return hookedEngine(&hooked.Hook{BitVector: 256}) },
	// CL 848107 as written, then for every search it can run, then with room
	// for only eight states and no pause after its cache fills.
	"dfa":     func() *Engine { return dfaEngine(&cl.Hook{}) },
	"dfa-all": func() *Engine { return dfaEngine(&cl.Hook{All: true}) },
	// The full cache, cleared at once when it fills. For check run -states.
	"dfa-full": func() *Engine { return dfaEngine(&cl.Hook{All: true, NoBackoff: true}) },
	// Room for 100 states, and the pause of 64 searches after they fill.
	"dfa-pause": func() *Engine { return dfaEngine(&cl.Hook{All: true, MaxStates: 100}) },
	"dfa-tiny": func() *Engine {
		return dfaEngine(&cl.Hook{All: true, MaxStates: 8, MaxOther: 1, NoBackoff: true})
	},
	"grafana": func() *Engine {
		return newEngine(grafana.Compile, grafana.CompilePOSIX, grafana.MustCompile, grafana.MustCompilePOSIX, grafana.QuoteMeta, grafana.Match, grafana.MatchString, grafana.MatchReader)
	},
	"coregex": func() *Engine {
		return newEngine(coregex.Compile, coregex.CompilePOSIX, coregex.MustCompile, coregex.MustCompilePOSIX, coregex.QuoteMeta, coregex.Match, coregex.MatchString, coregex.MatchReader)
	},
}

// GoEngines are the engines built from the hooked copy of Go's regexp.
var GoEngines = []string{"go-auto", "go-onepass", "go-backtrack", "go-nfa", "go-tiny"}

// DFAEngines are the engines built from CL 848107.
var DFAEngines = []string{"dfa", "dfa-all", "dfa-pause", "dfa-tiny"}

// NewEngine returns a new instance of the named engine.
func NewEngine(name string) (*Engine, error) {
	f := engines[name]
	if f == nil {
		return nil, fmt.Errorf("unknown engine %q, want one of %s", name, strings.Join(EngineNames(), ", "))
	}
	e := f()
	e.Name = name
	return e, nil
}

// EngineNames lists every engine.
func EngineNames() []string {
	var names []string
	for name := range engines {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

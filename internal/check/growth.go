package check

import (
	"fmt"
	"math/rand/v2"
	"runtime"
	"slices"
	"strings"
	"time"

	hooked "github.com/jpg/regatta/hooked/regexp"
	"github.com/jpg/regatta/ref/regexp/syntax"
)

// A Growth is a search whose cost rises faster with the length of the text
// than it does in Go.
type Growth struct {
	Engine, Pattern, Mode, Method, Unit string
	Lengths                             []int
	Go, Got                             []float64 // characters read, or nanoseconds
	Timed                               bool
}

// GrowthStats counts what CheckGrowth did.
type GrowthStats struct {
	Patterns, Compared int
	LiveGo, Live       int64 // bytes still held for each pattern after searching, while it is in use
}

var growthMethods = []string{"MatchString", "FindStringSubmatchIndex", "FindReaderIndex", "FindAllStringSubmatchIndex(-1)", "ReplaceAllString(x)"}

// reads returns the characters read and bytes scanned so far.
func reads(h *hooked.Hook) (n int64) {
	for i := range h.Runes {
		n += h.Runes[i].Load()
	}
	return n + h.Scanned.Load()
}

// CheckGrowth runs patterns on texts of doubling length. Engines with hooks
// are compared by characters read, which do not vary between runs, and the
// others by time, which has to be far out before it counts.
func CheckGrowth(engine string, seed uint64, limit time.Duration, corpora0 string) (*GrowthStats, []Growth, error) {
	e, err := NewEngine(engine)
	if err != nil {
		return nil, nil, err
	}
	goAuto, _ := NewEngine("go-auto")
	sources := corpora()
	if corpora0 != "" {
		more, err := loadPatterns(corpora0)
		if err != nil {
			return nil, nil, err
		}
		sources = slices.Concat(sources, more)
	}
	g := &generator{r: rand.New(rand.NewPCG(seed, 0)), corpora: sources}
	st := &GrowthStats{}
	var out []Growth
	lengths := []int{500, 1000, 2000, 4000}
	for start := time.Now(); time.Since(start) < limit; {
		pat, _ := g.pattern()
		mode := pick(g, []string{"perl", "perl", "longest"})
		a, err1 := compile(goAuto, pat, mode)
		b, err2 := compile(e, pat, mode)
		if err1 != nil || err2 != nil {
			continue
		}
		st.Patterns++
		s := newSampler(g, pat, syntax.Perl, false)
		// Text that repeats something close to a match is the hard case.
		unit := string(s.noise(nil, g.r.IntN(3)))
		if !g.oneIn(4) {
			unit += string(s.damage(s.sample(nil, s.tree)))
		}
		if len(unit) == 0 || len(unit) > 250 {
			continue
		}
		name := pick(g, growthMethods)
		m, _ := FindMethod(name)
		gr := Growth{Engine: engine, Pattern: pat, Mode: mode, Method: name, Unit: unit, Lengths: lengths, Timed: e.Hook == nil}
		cost := func(en *Engine, re Regexp, n int) float64 {
			text := strings.Repeat(unit, n/len(unit)+1)
			if e.Hook != nil {
				before := reads(en.Hook)
				m.call(e, re, text, nil, nil)
				return float64(reads(en.Hook) - before)
			}
			best := time.Duration(1 << 62)
			for range 3 {
				t := time.Now()
				m.call(e, re, text, nil, nil)
				best = min(best, time.Since(t))
				if best > 100*time.Millisecond {
					break // far beyond noise, and slow to repeat
				}
			}
			return float64(best.Nanoseconds())
		}
		measure := func() bool {
			gr.Go, gr.Got = nil, nil
			for _, n := range lengths {
				gr.Go = append(gr.Go, cost(goAuto, a, n))
				gr.Got = append(gr.Got, cost(e, b, n))
				if gr.Timed && gr.Got[len(gr.Got)-1] > 5e8 {
					break
				}
			}
			last := len(gr.Got) - 1
			if last == 0 {
				return true // half a second for 500 bytes
			}
			ours, theirs := gr.Got[last]/max(gr.Got[0], 1), gr.Go[last]/max(gr.Go[0], 1)
			if gr.Timed {
				return gr.Got[last] > 200_000 && ours > 3*max(theirs, float64(lengths[last]/lengths[0]))
			}
			// A count may start near zero, when a search ends early.
			return gr.Got[last] > 4*float64(lengths[last]) && ours > 1.5*max(theirs, float64(lengths[last]/lengths[0]))
		}
		st.Compared++
		// A time has to be out three times running, unless it is hopeless.
		if measure() && (!gr.Timed || gr.Got[len(gr.Got)-1] > 5e8 || measure() && measure()) {
			out = append(out, gr)
		}
	}
	st.LiveGo, st.Live = live(goAuto, seed), live(e, seed)
	return st, out, nil
}

// forgetDFAs collects garbage until our engine has dropped all its DFAs, which it
// does when no search has used them for ten collections. Otherwise those of earlier
// patterns count before, and not after.
func forgetDFAs() {
	for range 14 {
		runtime.GC()
		time.Sleep(time.Millisecond) // it drops them in a goroutine
	}
}

// live returns the bytes each compiled and used pattern keeps from the
// garbage collector.
func live(e *Engine, seed uint64) int64 {
	g := &generator{r: rand.New(rand.NewPCG(seed, 1)), corpora: corpora()}
	m, _ := FindMethod("FindAllStringSubmatchIndex(-1)")
	const n = 2000
	kept := make([]Regexp, 0, n)
	var before, after runtime.MemStats
	forgetDFAs()
	runtime.ReadMemStats(&before)
	for len(kept) < n {
		pat, _ := g.pattern()
		re, err := compile(e, pat, "perl")
		if _, refErr := compile(refEngine, pat, "perl"); err != nil || refErr != nil {
			continue
		}
		s := newSampler(g, pat, syntax.Perl, false)
		for range 5 {
			text, _ := s.text(0)
			m.call(e, re, text, nil, nil)
		}
		kept = append(kept, re)
	}
	forgetDFAs()
	runtime.ReadMemStats(&after)
	runtime.KeepAlive(kept)
	return (int64(after.HeapAlloc) - int64(before.HeapAlloc)) / n
}

func (g Growth) String() string {
	what := "characters read"
	if g.Timed {
		what = "nanoseconds"
	}
	return fmt.Sprintf("%s %s, pattern %+q, %s, text repeats %+q\n  length %v\n  go     %.0f %s\n  %s %.0f", g.Engine, g.Method, g.Pattern, g.Mode, g.Unit, g.Lengths, g.Go, what, g.Engine, g.Got)
}

package check

import (
	"errors"
	"fmt"
	"maps"
	"math/rand/v2"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	hooked "github.com/jpg/regatta/hooked/regexp"
	"github.com/jpg/regatta/ref/regexp/syntax"
)

// Config describes a run.
type Config struct {
	Engines  []string
	Seed     uint64
	First    uint64        // first batch
	Batches  uint64        // number of batches, 0 for no limit
	Cases    int64         // stop after this many cases, 0 for no limit
	Duration time.Duration // stop after this long, 0 for no limit
	Workers  int
	Long     bool                   // texts of 600 bytes to 256 KB, and some of up to 4 MB
	States   bool                   // patterns with thousands of DFA states, and texts that reach them
	Large    bool                   // patterns of up to some ten thousand instructions, and texts hard for a DFA
	Jumps    bool                   // patterns that an engine can jump to, and texts with a match at every place
	Small    bool                   // every pattern and text of RE2's list of small cases, in order
	Real     bool                   // every pattern of .NET's list and of Patterns, in order
	Hard     bool                   // every pattern in the tests of other projects and in Patterns, in order, with its own texts and others
	Old      bool                   // only the failures of the past, in order
	NoOld    bool                   // do not begin with those
	Stop     bool                   // stop at the first difference
	Examples int                    // examples to shrink and report for each engine
	Keep     func(*Difference) bool // ignore other differences, nil to keep all
	Hang     time.Duration          // report a call that takes longer
	Patterns string                 // file of further patterns
	Reach    bool                   // count what the patterns, texts and calls are like
	OnHang   func(*Difference)      // called with the case that hangs
	Failures string                 // file with the failures of the past, or "" for those built in
}

// Modes are the ways a pattern is compiled.
var Modes = []string{"perl", "longest", "posix"}

func compile(e *Engine, pat, mode string) (re Regexp, err error) {
	defer func() {
		if p := recover(); p != nil {
			re, err = nil, fmt.Errorf("panic: %v", p)
		}
	}()
	if mode == "posix" {
		return e.CompilePOSIX(pat)
	}
	re, err = e.Compile(pat)
	if err == nil && mode == "longest" {
		re.Longest()
	}
	return re, err
}

// A Difference is a result that is not Go's.
type Difference struct {
	Engine, Kind, Mode, Method string
	Pattern, Text              string
	Want, Got                  string
	Batch                      uint64
	Old                        bool   // found among the old failures, before the run's own batches
	Before                     []Call // the engine's earlier calls in the batch, or once shrunk those needed
	Shrunk                     bool   // the example repeats, alone or after Before
	Alone                      bool   // repeats with a freshly compiled pattern
	Nil                        bool   // the text was a nil slice, not an empty one
}

// A Call is one method run on one text.
type Call struct {
	Pattern, Mode, Method, Text string
	Nil                         bool
}

// textBytes returns text as a fresh slice, or nil.
func textBytes(text string, isNil bool) []byte {
	if isNil {
		return nil
	}
	return []byte(text)
}

// nilOnly is the kind of a difference that is only nil against empty.
const nilOnly = "nil-or-empty"

// onlyNil reports whether two encoded results differ only in that.
func onlyNil(want, got string) bool {
	r := strings.NewReplacer("nil ", "0: ", "[] ", "0: ")
	return want != got && r.Replace(want) == r.Replace(got)
}

// Signature names the kind of difference, for counting.
func (d *Difference) Signature() string {
	m, _, _ := strings.Cut(d.Method, "(")
	return d.Engine + " " + d.Kind + " " + d.Mode + " " + m
}

func (d *Difference) size() int { return len(d.Pattern) + len(d.Text) }

// EngineStats counts what one engine did.
type EngineStats struct {
	Cases       int64 // results compared
	Declined    int64 // of those, results in which a forced matcher refused a search
	Differences int64
	GoFault     int64    // answers that are not Go's only because of Go's own bug, in a forced form
	Calls       [4]int64 // searches, by matcher
	TooShort    int64
	Runes       [4]int64
	Kinds       map[string]int64 // differences by signature
	DFA         DFAStats         // of CL 848107
}

// DFAStats counts what became of each search, and the caches cleared.
type DFAStats struct {
	Answered, Started, GaveUp, Skipped, Others int64 // see cl848107/regexp/hook.go
	Resets, NoStart                            int64 // for our own engine, NoStart counts the DFAs dropped for want of memory
}

func (d *DFAStats) add(o DFAStats) {
	d.Answered += o.Answered
	d.Started += o.Started
	d.GaveUp += o.GaveUp
	d.Skipped += o.Skipped
	d.Others += o.Others
	d.Resets += o.Resets
	d.NoStart += o.NoStart
}

// Stats counts what a run did.
type Stats struct {
	Cases                       int64
	Patterns, Refused, GoFault  int64 // patterns tried, those Go does not accept, and those that it gets wrong because of its own bug
	Texts, Matched, Near, Other int64 // Near: built to match, damaged, and no match
	Sequence, Concurrent        int64 // cases run in turn with other patterns, and from 8 goroutines
	Sources                     map[string]int64
	Modes                       map[string]int64
	Engines                     map[string]*EngineStats
	Elapsed                     time.Duration
	Batches                     uint64
	Reach                       *Reach      // nil if nobody asked
	GoFaultExample              *Difference // the smallest of those that Engines counts as GoFault, or nil
}

func (s *Stats) add(o *Stats) {
	s.Cases += o.Cases
	s.Patterns += o.Patterns
	s.Refused += o.Refused
	s.GoFault += o.GoFault
	s.Texts += o.Texts
	s.Matched += o.Matched
	s.Near += o.Near
	s.Other += o.Other
	s.Sequence += o.Sequence
	s.Concurrent += o.Concurrent
	s.Batches += o.Batches
	s.example(o.GoFaultExample)
	if o.Reach != nil {
		if s.Reach == nil {
			s.Reach = newReach()
		}
		s.Reach.Add(o.Reach)
	}
	for k, v := range o.Sources {
		s.Sources[k] += v
	}
	for k, v := range o.Modes {
		s.Modes[k] += v
	}
	for k, v := range o.Engines {
		e := s.Engines[k]
		if e == nil {
			e = &EngineStats{Kinds: map[string]int64{}}
			s.Engines[k] = e
		}
		e.Cases += v.Cases
		e.Declined += v.Declined
		e.DFA.add(v.DFA)
		e.Differences += v.Differences
		e.GoFault += v.GoFault
		e.TooShort += v.TooShort
		for i := range v.Calls {
			e.Calls[i] += v.Calls[i]
			e.Runes[i] += v.Runes[i]
		}
		for k, n := range v.Kinds {
			e.Kinds[k] += n
		}
	}
}

func (s *Stats) example(d *Difference) {
	if d != nil && (s.GoFaultExample == nil || d.size() < s.GoFaultExample.size()) {
		s.GoFaultExample = d
	}
}

func newStats() *Stats {
	return &Stats{Sources: map[string]int64{}, Modes: map[string]int64{}, Engines: map[string]*EngineStats{}}
}

// Run compares the engines with the reference.
func Run(cfg Config) (*Stats, []*Difference, error) {
	var sources, public []*corpus
	if !cfg.Old {
		sources = corpora()
	}
	if cfg.Patterns != "" {
		var err error
		if public, err = loadPatterns(cfg.Patterns); err != nil {
			return nil, nil, err
		}
	}
	lists := 0
	for _, used := range []bool{cfg.Old, cfg.Small, cfg.Real, cfg.Hard, cfg.States, cfg.Large, cfg.Jumps} {
		if used {
			lists++
		}
	}
	failures, err := readFailures(cfg.Failures)
	if err != nil {
		return nil, nil, err
	}
	var plan *plan
	switch {
	case lists > 1:
		return nil, nil, errors.New("old failures, small cases, real patterns, hard cases, many states, large patterns and jumps cannot be mixed")
	case (cfg.Small || cfg.Large || cfg.Jumps) && (cfg.Long || cfg.Patterns != ""):
		return nil, nil, errors.New("small cases, large patterns and jumps have texts and patterns of their own")
	case cfg.Old:
		plan = oldFailures(failures)
	case cfg.Small:
		plan = smallCases()
	case cfg.Real:
		plan = everyPattern(append([]*corpus{dotNet()}, public...))
	case cfg.Hard:
		plan = everyPattern(slices.Concat(tests(), public))
	default:
		sources = slices.Concat(sources, public)
	}
	if plan != nil && cfg.Batches == 0 && cfg.Cases == 0 && cfg.Duration == 0 {
		cfg.Batches = plan.batches() - cfg.First%plan.batches()
	}
	start := time.Now()
	total := newStats()
	diffs := map[string][]*Difference{}
	const perSignature = 3
	var (
		mu    sync.Mutex
		wg    sync.WaitGroup
		next  atomic.Uint64
		cases atomic.Int64
		stop  atomic.Bool
	)
	workers := make([]*worker, cfg.Workers)
	for i := range workers {
		w := &worker{cfg: &cfg, corpora: sources, plan: plan, stats: newStats(), ref: refEngine}
		if cfg.Reach {
			w.stats.Reach = newReach()
		}
		for _, name := range cfg.Engines {
			e, err := NewEngine(name)
			if err != nil {
				return nil, nil, err
			}
			w.engines = append(w.engines, e)
			w.stats.Engines[name] = &EngineStats{Kinds: map[string]int64{}}
		}
		w.found = func(d *Difference) {
			if cfg.Keep != nil && !cfg.Keep(d) {
				return
			}
			mu.Lock()
			defer mu.Unlock()
			key := d.Signature()
			l := diffs[key]
			if len(l) >= perSignature || slices.ContainsFunc(l, func(o *Difference) bool { return o.Pattern == d.Pattern && o.Text == d.Text }) {
				return
			}
			d.Before = slices.Clone(d.Before)
			diffs[key] = append(l, d)
			if cfg.Stop {
				stop.Store(true)
			}
		}
		workers[i] = w
	}
	done := make(chan struct{})
	if cfg.Hang > 0 {
		go watch(workers, cfg.Hang, cfg.OnHang, done)
	}
	if !cfg.Old && !cfg.NoOld && cfg.First == 0 {
		old := oldFailures(failures)
		for _, w := range workers {
			wg.Go(func() {
				w.plan, w.old = old, true
				for n := next.Add(1) - 1; n < old.batches(); n = next.Add(1) - 1 {
					w.batch(n, &stop)
				}
				w.busy.Store(nil)
				w.plan, w.old = plan, false
				w.stats.Batches = 0
			})
		}
		wg.Wait()
		next.Store(0)
		start = time.Now() // the run's own cases get all of its time
	}
	for _, w := range workers {
		wg.Go(func() {
			for !stop.Load() {
				n := next.Add(1) - 1
				if cfg.Batches > 0 && n >= cfg.Batches || cfg.Duration > 0 && time.Since(start) > cfg.Duration || cfg.Cases > 0 && cases.Load() >= cfg.Cases {
					break
				}
				before := w.stats.Cases
				w.batch(cfg.First+n, &stop)
				cases.Add(w.stats.Cases - before)
			}
			w.busy.Store(nil)
		})
	}
	wg.Wait()
	close(done)
	for _, w := range workers {
		for _, e := range w.engines {
			if h := e.Hook; h != nil {
				st := w.stats.Engines[e.Name]
				st.TooShort = h.TooShort.Load()
				for i := range st.Calls {
					st.Calls[i], st.Runes[i] = h.Calls[i].Load(), h.Runes[i].Load()
				}
			}
			if h := e.DFA; h != nil {
				w.stats.Engines[e.Name].DFA = DFAStats{h.Answered.Load(), h.Started.Load(), h.GaveUp.Load(), h.Skipped.Load(), h.Others.Load(), h.Resets.Load(), h.NoStart.Load()}
			}
		}
		total.add(w.stats)
	}
	for _, e := range workers[0].engines {
		if e.Global != nil {
			n := e.Global()
			total.Engines[e.Name].DFA = DFAStats{n[0], n[1], n[2], n[3], n[4], n[5], n[6]}
		}
	}
	total.Elapsed = time.Since(start)
	return total, examples(diffs, cfg.Examples), nil
}

// examples picks differences to report, n for each engine, and shrinks them.
// It runs when the engines are idle, so that nothing else touches their pools.
func examples(diffs map[string][]*Difference, n int) []*Difference {
	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(1))
	byEngine := map[string][]*Difference{}
	for rank := range 3 {
		// The first of each signature comes before the second of any.
		var level []*Difference
		for _, k := range slices.Sorted(maps.Keys(diffs)) {
			l := diffs[k]
			slices.SortStableFunc(l, func(a, b *Difference) int { return a.size() - b.size() })
			if rank < len(l) {
				level = append(level, l[rank])
			}
		}
		slices.SortStableFunc(level, func(a, b *Difference) int { return a.size() - b.size() })
		for _, d := range level {
			byEngine[d.Engine] = append(byEngine[d.Engine], d)
		}
	}
	var out []*Difference
	for _, e := range slices.Sorted(maps.Keys(byEngine)) {
		var l []*Difference
		same := map[string]int{}
		for _, d := range byEngine[e] {
			if len(l) == n {
				break
			}
			// A few of each kind, so that one fault does not hide others.
			if key := d.Kind + d.Mode; same[key] < max(1, n/3) {
				same[key]++
				shrink(d)
				if !slices.ContainsFunc(l, func(o *Difference) bool { return o.Pattern == d.Pattern && o.Text == d.Text }) {
					l = append(l, d)
				}
			}
		}
		slices.SortStableFunc(l, func(a, b *Difference) int { return a.size() - b.size() })
		out = append(out, l...)
	}
	return out
}

// A task is the call a worker is making.
type task struct {
	engine, pat, mode, method, text string
	batch                           uint64
	old                             bool
}

// watch reports a call that takes longer than limit. It counts ticks instead of
// reading the clock, which goes on while the whole program is stopped.
func watch(workers []*worker, limit time.Duration, report func(*Difference), done chan struct{}) {
	const ticks = 4
	tick := time.NewTicker(limit / ticks)
	defer tick.Stop()
	last := make([]*task, len(workers))
	seen := make([]int, len(workers))
	for {
		select {
		case <-done:
			return
		case <-tick.C:
		}
		for i, w := range workers {
			t := w.busy.Load()
			if t == nil || t != last[i] {
				last[i], seen[i] = t, 0
			} else if seen[i]++; seen[i] == ticks {
				report(&Difference{Engine: t.engine, Kind: "hang", Mode: t.mode, Method: t.method, Pattern: t.pat, Text: t.text, Batch: t.batch, Old: t.old})
			}
		}
	}
}

type worker struct {
	cfg     *Config
	corpora []*corpus
	plan    *plan // nil to draw patterns at random
	old     bool  // the plan is the old failures, before the run's own
	ref     *Engine
	engines []*Engine
	stats   *Stats
	found   func(*Difference)
	busy    atomic.Pointer[task]
	want    []byte
	got     []byte
	log     []Call // results compared in this batch, in order
	traits  []int  // of the text in hand
}

// A subject is one pattern compiled by every engine.
type subject struct {
	pat, mode string
	old       bool // one of the old failures
	ref       Regexp
	res       []Regexp // by engine, nil if the engine refused it
	calls     []result
	traits    []int
	used      bool // after the first call
}

// A result is a call with Go's answer.
type result struct {
	m      *Method
	text   string
	want   string
	null   bool  // the bytes were nil
	traits []int // of the text
}

const (
	patternsPerBatch = 16
	textsPerPattern  = 10
	methodsPerText   = 10

	batchesPerCrowd  = 2000
	firstCrowd       = 500
	patternsPerCrowd = 10_000

	batchesPerRush = 200
	firstRush      = 20
	rushText       = 16 << 10
	rushMatches    = 500 // at most, as some patterns match at every place

	batchesPerHuge = 20
	hugeText       = 4 << 20
	hugeWork       = 200 << 20 // at most, bytes of text times instructions of the pattern
)

// batch runs a set of patterns that depends only on the seed and n.
func (w *worker) batch(n uint64, stop *atomic.Bool) {
	w.stats.Batches++
	w.log = w.log[:0]
	g := &generator{r: rand.New(rand.NewPCG(w.cfg.Seed, n)), corpora: w.corpora}
	if c := w.cfg; w.plan == nil && !c.Long && !c.States && !c.Large && !c.Jumps && n%batchesPerCrowd == firstCrowd {
		w.crowd(g, n, stop)
		return
	} else if w.plan == nil && !c.Long && !c.States && !c.Large && !c.Jumps && n%batchesPerRush == firstRush {
		w.rush(g, n)
		return
	} else if w.plan == nil && c.Long && n%batchesPerHuge == batchesPerHuge-1 {
		w.huge(g, n)
		return
	}
	var subjects []*subject
	for i := range patternsPerBatch {
		if stop.Load() {
			return
		}
		var s *subject
		if w.plan == nil {
			s = w.subject(g, w.draw(g), n)
		} else if p, ok := w.plan.pattern(n, i); ok {
			s = w.subject(g, p, n)
		}
		if s != nil {
			subjects = append(subjects, s)
		}
	}
	if len(subjects) == 0 {
		return
	}
	// Many patterns in turn, against states left by the others.
	for range 100 {
		if s := pick(g, subjects); len(s.calls) > 0 {
			w.again(g, s, n, 2)
		}
	}
	shared := pick(g, subjects)
	for _, s := range subjects {
		if s == shared || s.old {
			w.concurrent(s, n)
		}
	}
}

// crowd uses thousands of patterns in turn, three times over, as a program does
// that has a rule for each of many things. An engine that remembers something of
// each pattern has to forget some of them.
func (w *worker) crowd(g *generator, n uint64, stop *atomic.Bool) {
	var subjects []*subject
	for range patternsPerCrowd {
		if stop.Load() {
			return
		}
		p := w.draw(g)
		p.brief = true
		if s := w.subject(g, p, n); s != nil && len(s.calls) > 0 {
			subjects = append(subjects, s)
		}
	}
	w.log = w.log[:0] // too many calls to look through
	for range 3 {
		g.r.Shuffle(len(subjects), func(i, j int) { subjects[i], subjects[j] = subjects[j], subjects[i] })
		for _, s := range subjects {
			w.again(g, s, n, 4)
		}
	}
}

// rush has 8 goroutines use one pattern, each now and then to go through
// hundreds of matches. An engine that gives its memory up between two matches,
// for the sake of the caller, may find that somebody else has taken it.
func (w *worker) rush(g *generator, n uint64) {
	for range 100 { // patterns, until one matches often enough
		p := w.draw(g)
		p.mode, p.brief = "perl", true
		s := w.subject(g, p, n)
		if s == nil {
			continue
		}
		i := slices.IndexFunc(s.calls, func(c result) bool { return c.text != "" && s.ref.MatchString(c.text) })
		if i < 0 {
			continue
		}
		short := s.calls[i].text
		long := strings.Repeat(short, rushText/len(short)+1)
		all := s.ref.FindAllStringIndex(long, rushMatches)
		if len(all) < 200 {
			continue
		}
		if long = long[:all[len(all)-1][1]]; !quick(s.pat, s.mode, long) {
			continue
		}
		s.calls = nil
		for range 4 {
			for _, name := range []string{"FindAllStringIndex(-1)", "FindAllStringSubmatchIndex(-1)", "ReplaceAllString(<$0>)"} {
				m, _ := FindMethod(name)
				s.calls = append(s.calls, result{m: &m, text: long, want: string(m.call(w.ref, s.ref, long, nil, nil))})
				for range 5 {
					m := g.method()
					s.calls = append(s.calls, result{m: m, text: short, want: string(m.call(w.ref, s.ref, short, []byte(short), nil))})
				}
			}
		}
		w.concurrent(s, n)
		return
	}
}

// huge searches a text of 600 KB to 4 MB. In so long a text an engine may give
// itself more room than usual, or another way to search. Patterns with many
// instructions take Go too long there, and are left out.
func (w *worker) huge(g *generator, n uint64) {
	for {
		p := w.draw(g)
		switch g.r.IntN(4) {
		case 0, 1:
			p.pat, p.source = g.manyThreads(), "many threads"
		case 2:
			p.pat, p.source = g.manyStates(), "many states"
		}
		re, err := syntax.Parse(p.pat, syntax.Perl)
		if err != nil || p.mode == "posix" {
			continue
		}
		p.huge = min(hugeText, hugeWork/len(must(syntax.Compile(re.Simplify())).Inst))
		if p.huge >= 600<<10 {
			w.subject(g, p, n)
			return
		}
	}
}

// again makes a call with one of several patterns in turn.
func (w *worker) again(g *generator, s *subject, n uint64, how int) {
	c := pick(g, s.calls)
	b := textBytes(c.text, c.null)
	w.stats.Reach.call(s.traits, c.traits, c.m, s.ref, b, how)
	for i, e := range w.engines {
		if s.res[i] != nil {
			w.stats.Sequence++
			w.compare(e, s, s.res[i], c.m, c.text, b, []byte(c.want), n, "in turn")
		}
	}
	w.log = append(w.log, Call{s.pat, s.mode, c.m.Name, c.text, c.null})
}

// concurrent uses one compiled pattern from 8 goroutines.
func (w *worker) concurrent(s *subject, n uint64) {
	for i, e := range w.engines {
		re := s.res[i]
		if re == nil || len(s.calls) == 0 {
			continue
		}
		if i == 0 {
			for _, c := range s.calls {
				w.stats.Reach.call(s.traits, c.traits, c.m, s.ref, textBytes(c.text, c.null), 3)
			}
		}
		var bad, example atomic.Pointer[Difference]
		var goFaults atomic.Int64
		var wg sync.WaitGroup
		w.busy.Store(&task{e.Name, s.pat, s.mode, "8 goroutines", s.calls[0].text, n, w.old})
		for k := range 8 {
			wg.Go(func() {
				var buf []byte
				for j := range s.calls {
					c := &s.calls[(j+k*len(s.calls)/8)%len(s.calls)]
					buf = c.m.call(e, re, c.text, textBytes(c.text, c.null), buf)
					if string(buf) == c.want {
						continue
					}
					d := &Difference{Engine: e.Name, Kind: "concurrent", Mode: s.mode, Method: c.m.Name, Pattern: s.pat, Text: c.text, Want: c.want, Got: string(buf), Batch: n, Nil: c.null}
					if !e.Forced || !d.GoFault() {
						bad.Store(d)
						return
					}
					goFaults.Add(1)
					example.Store(d)
				}
			})
		}
		wg.Wait()
		w.busy.Store(nil)
		st := w.stats.Engines[e.Name]
		k := int64(8 * len(s.calls))
		st.Cases += k
		w.stats.Cases += k
		w.stats.Concurrent += k
		st.GoFault += goFaults.Load()
		w.stats.example(example.Load())
		if d := bad.Load(); d != nil {
			w.report(d)
		}
	}
}

func (w *worker) report(d *Difference) {
	if d.Kind != "compile" && onlyNil(d.Want, d.Got) {
		d.Kind = nilOnly
	}
	d.Old = w.old
	st := w.stats.Engines[d.Engine]
	st.Differences++
	st.Kinds[d.Signature()]++
	w.found(d)
}

// draw picks a pattern and a mode at random.
func (w *worker) draw(g *generator) planned {
	if w.cfg.Jumps {
		return g.jumps()
	}
	pat, source := g.pattern()
	switch {
	case w.cfg.States:
		pat, source = g.manyStates(), "many states"
	case w.cfg.Large:
		pat, source = g.large()
	}
	mode := "perl"
	switch n := g.r.IntN(10); {
	case n < 2:
		mode = "longest"
	case n == 2 && !w.cfg.Large: // POSIX has no (?:
		mode = "posix"
	case w.cfg.Long && g.oneIn(3):
		pat = g.widen(pat)
	}
	return planned{pat: pat, mode: mode, source: source}
}

// subject compiles one pattern everywhere and runs it on a set of texts.
func (w *worker) subject(g *generator, p planned, n uint64) *subject {
	pat, mode := p.pat, p.mode
	w.stats.Patterns++
	w.stats.Sources[p.source]++
	w.stats.Modes[mode]++

	s := &subject{pat: pat, mode: mode, old: p.source == "old failures", res: make([]Regexp, len(w.engines))}
	var refErr error
	s.ref, refErr = compile(w.ref, pat, mode)
	diff := func(e *Engine, kind, want, got string) {
		w.report(&Difference{Engine: e.Name, Kind: kind, Mode: mode, Pattern: pat, Want: want, Got: got, Batch: n})
	}
	var about []byte
	if refErr == nil {
		about = describe(s.ref, nil)
	}
	for i, e := range w.engines {
		w.busy.Store(&task{e.Name, pat, mode, "Compile", "", n, w.old})
		re, err := compile(e, pat, mode)
		w.busy.Store(nil)
		w.stats.Cases++
		w.stats.Engines[e.Name].Cases++
		switch {
		case (err == nil) != (refErr == nil):
			diff(e, "compile", fmt.Sprint(refErr), fmt.Sprint(err))
			continue
		case err != nil:
			if err.Error() != refErr.Error() {
				diff(e, "error-text", refErr.Error(), err.Error())
			}
			continue
		}
		s.res[i] = re
		if got := describe(re, nil); string(got) != string(about) {
			diff(e, "describe", string(about), string(got))
		}
		if want, got := w.ref.QuoteMeta(pat), e.QuoteMeta(pat); want != got {
			diff(e, "quotemeta", want, got)
		}
	}
	if refErr != nil {
		w.stats.Refused++
		for i := range packageMethods {
			m := &packageMethods[i]
			w.want = m.call(w.ref, refused{pat: pat}, "", nil, w.want)
			for _, e := range w.engines {
				w.compare(e, s, refused{pat: pat}, m, "", nil, w.want, n, "refused")
			}
		}
		return nil
	}
	if goFault(pat, mode) {
		w.stats.GoFault++
	}
	limit := 0
	if h, err := hooked.CompileHook(pat, mode == "posix", nil); err == nil {
		limit = h.BitStateLen()
	}
	s.traits = w.stats.Reach.pattern(pat, mode, s.ref)
	if p.texts != nil {
		w.small(g, s, p.texts, n)
		if !p.more {
			return s
		}
	}

	flags := syntax.Flags(syntax.Perl)
	if mode == "posix" {
		flags = syntax.POSIX
	}
	smp := newSampler(g, pat, flags, w.cfg.Large || p.huge > 0)
	smp.states = w.cfg.States
	index, _ := FindMethod("FindStringSubmatchIndex")
	// Shorter texts than shared are used again later in the batch. Longer ones
	// than all are not for methods that search once for each match, which takes
	// quadratic time for some patterns, unless a trial shows that it does not.
	texts, shared, all := textsPerPattern, 600, 6000
	switch {
	case p.huge > 0:
		texts, shared = 4, 0
	case w.cfg.Long:
		texts, shared = 3, 20_000
	case p.brief:
		texts = 1
	case w.cfg.Large:
		texts = 4
		shared = min(2000, 1_000_000/len(smp.prog.Inst))
		all = shared
	}
	for i := range texts {
		text, damaged := "", false
		switch {
		case w.cfg.Long:
			text, damaged = smp.long(p.huge, i > 0 || p.huge < hugeText)
		case w.cfg.Large:
			text, damaged = smp.largeText()
		default:
			text, damaged = smp.text(limit)
		}
		if p.brief {
			text = string(smp.pad([]byte(text), 40+g.r.IntN(100))) // not too short for a DFA
		}
		b := []byte(text)
		if text == "" && g.oneIn(2) {
			b = nil
		}
		w.stats.Texts++
		w.traits = w.stats.Reach.text(s.traits, s.ref, text)
		w.want = index.call(w.ref, s.ref, text, b, w.want)
		switch {
		case string(w.want) != "nil ":
			w.stats.Matched++
		case damaged:
			w.stats.Near++
		default:
			w.stats.Other++
		}
		all := all
		if w.cfg.Long && p.huge == 0 && len(text) > all && g.oneIn(3) && quick(pat, mode, text) {
			all = len(text)
		}
		methods, few := methodsPerText, len(text) > 600 || w.cfg.Large || p.brief
		if few {
			methods = 3
		}
		if p.huge > 0 {
			methods = 1
		}
		w.run(s, &index, text, b, n, shared)
		for k := 0; k < methods; {
			m := g.method()
			if m.All && len(text) > all && !m.Few {
				continue
			}
			w.run(s, m, text, b, n, shared)
			k++
		}
		if string(b) != text {
			// Every engine shares b. The one at fault is found by hand.
			w.report(&Difference{Engine: w.engines[0].Name, Kind: "text-changed", Mode: mode, Pattern: pat, Text: text, Want: text, Got: string(b), Batch: n})
		}
	}
	return s
}

// quick reports whether finding every match in a text takes little more than
// reading it three times.
func quick(pat, mode, text string) bool {
	h, err := hooked.CompileHook(pat, mode == "posix", nil)
	if err != nil {
		return false
	}
	if mode == "longest" {
		h.Longest()
	}
	return h.AllWithin(text, 3*int64(len(text)))
}

// smallMethods are the calls that take the different ways through an engine:
// with groups, with places, with neither, and from the middle of a text.
var smallMethods = func() (l []Method) {
	for _, name := range []string{"FindStringSubmatchIndex", "FindStringIndex", "MatchString", "FindAllStringIndex(-1)"} {
		m, _ := FindMethod(name)
		l = append(l, m)
	}
	return l
}()

// small runs a pattern on all the texts that came with it. There are too many
// calls to keep all for later in the batch, and for the small cases to keep any.
func (w *worker) small(g *generator, s *subject, texts []string, n uint64) {
	for _, text := range texts {
		shared := 0
		if s.old {
			shared = 600
		}
		if (w.cfg.Jumps || w.cfg.Hard) && g.oneIn(4) {
			shared = 600
		}
		b := []byte(text)
		if text == "" && g.oneIn(2) {
			b = nil
		}
		w.stats.Texts++
		w.traits = w.stats.Reach.text(s.traits, s.ref, text)
		for i := range smallMethods {
			w.run(s, &smallMethods[i], text, b, n, shared)
			if i > 0 {
				continue
			}
			if string(w.want) != "nil " {
				w.stats.Matched++
			} else {
				w.stats.Other++
			}
		}
		if !s.old || len(text) > 1000 {
			w.run(s, g.method(), text, b, n, shared)
			continue
		}
		for i := range Methods {
			w.run(s, &Methods[i], text, b, n, shared)
		}
	}
}

func (w *worker) run(s *subject, m *Method, text string, b []byte, n uint64, shared int) {
	w.want = m.call(w.ref, s.ref, text, b, w.want)
	how := 1
	if !s.used {
		s.used, how = true, 0
	}
	w.stats.Reach.call(s.traits, w.traits, m, s.ref, b, how)
	for i, e := range w.engines {
		if s.res[i] != nil {
			w.compare(e, s, s.res[i], m, text, b, w.want, n, "result")
		}
	}
	w.log = append(w.log, Call{s.pat, s.mode, m.Name, text, b == nil})
	if len(text) < shared {
		s.calls = append(s.calls, result{m, text, string(w.want), b == nil, w.traits})
	}
}

func (w *worker) compare(e *Engine, s *subject, re Regexp, m *Method, text string, b, want []byte, n uint64, kind string) {
	var declined int64
	if e.Hook != nil {
		declined = e.Hook.Declined.Load()
	}
	w.busy.Store(&task{e.Name, s.pat, s.mode, m.Name, text, n, w.old})
	w.got = m.call(e, re, text, b, w.got)
	w.busy.Store(nil) // what follows is up to Go or this checker
	st := w.stats.Engines[e.Name]
	st.Cases++
	w.stats.Cases++
	if e.Hook != nil && e.Hook.Declined.Load() != declined {
		st.Declined++
	}
	if string(w.got) == string(want) {
		return
	}
	d := &Difference{Engine: e.Name, Kind: kind, Mode: s.mode, Method: m.Name, Pattern: s.pat, Text: text, Want: string(want), Got: string(w.got), Batch: n, Nil: b == nil}
	if e.Forced && d.GoFault() {
		st.GoFault++
		w.stats.example(d)
		return
	}
	d.Before = w.log // copied if the difference is kept
	w.report(d)
}

package check

import (
	"fmt"
	"math/rand/v2"
	"runtime"
	"slices"
	"sync"
	"time"

	"github.com/jpg/regatta/ref/regexp/syntax"
)

// A CostConfig says which searches of large patterns CheckCost and InTurn time.
type CostConfig struct {
	Engine   string
	Seed     uint64
	First    uint64 // the first case
	Cases    uint64 // how many, or 0 for no limit
	Duration time.Duration
	Patterns int // used in turn
	Rounds   int // of those, after one that is not timed
}

// A Cost is what a case takes in Go and with another engine: searches of one
// large pattern in different texts.
type Cost struct {
	Case                  uint64
	Engine, Source        string
	Pattern, Method, Text string // the first text
	Kind                  string // of texts
	Instructions          int
	Texts, Length         int // of all texts together
	Goroutines            int
	Once                  bool          // the pattern is compiled for each search
	InTurn                int           // patterns searched in turn, if more than this one
	Go, Got               time.Duration // of one search
	GoBytes, GotBytes     int64         // allocated for it, not measured if InTurn
}

// Times is how many times as long as Go the engine takes.
func (c *Cost) Times() float64 { return float64(c.Got) / float64(max(c.Go, 1)) }

// High reports whether c is more than a DFA that is no use may cost: three
// times as long as Go, or an allocation with nearly every search. A DFA for a
// new pattern may take 512 KB, and a search may need three.
func (c *Cost) High() bool {
	most := int64(64 << 10)
	if c.Once {
		most = 3 * 512 << 10
	}
	return c.Got > 3*c.Go && c.Got-c.Go > 2*time.Microsecond || c.GotBytes-c.GoBytes > most
}

func (c *Cost) String() string {
	return fmt.Sprintf("case %d: %v in Go, %v with %s, %.1f times as long; %d and %d bytes allocated", c.Case, c.Go, c.Got, c.Engine, c.Times(), c.GoBytes, c.GotBytes)
}

// The DFA of our own engine rests for 64 searches after it gave up, so that
// many searches show what trying it again costs.
const costTexts = 64

// largeCase makes the pattern of a case, which depends on nothing else.
func largeCase(seed, i uint64) (*sampler, *Cost) {
	g := &generator{r: rand.New(rand.NewPCG(seed, i)), corpora: corpora()}
	pat, source := g.large()
	s := newSampler(g, pat, syntax.Perl, true)
	return s, &Cost{Case: i, Source: source, Pattern: pat, Instructions: len(s.prog.Inst)}
}

// CheckCost times searches of large patterns against Go's own, and passes each
// case to found.
func CheckCost(cfg CostConfig, found func(*Cost)) error {
	e, err := NewEngine(cfg.Engine)
	if err != nil {
		return err
	}
	goAuto, _ := NewEngine("go-auto")
	start := time.Now()
	for i := cfg.First; cfg.Cases == 0 || i < cfg.First+cfg.Cases; i++ {
		if cfg.Duration > 0 && time.Since(start) > cfg.Duration {
			break
		}
		s, c := largeCase(cfg.Seed, i)
		c.Engine = cfg.Engine
		c.Goroutines = pick(s.generator, []int{1, 1, 8})
		c.Once = s.oneIn(4)
		least := 10
		if c.Once {
			c.Goroutines = 1
			least = 1000 // our own engine makes no DFA for a pattern that has read less than 2 KB
		}
		m, _ := FindMethod(pick(s.generator, []string{"MatchString", "FindStringIndex", "FindStringSubmatchIndex"}))
		c.Method = m.Name
		texts, kind := s.costTexts(least)
		// Go may take ten milliseconds for all the texts.
		re := must(goAuto.Compile(c.Pattern))
		t := time.Now()
		for i, text := range texts {
			if m.call(goAuto, re, text, nil, nil); i >= 3 && time.Since(t) > 10*time.Millisecond {
				texts = texts[:i+1]
				break
			}
		}
		c.Kind, c.Text, c.Texts = kind, texts[0], len(texts)
		for _, t := range texts {
			c.Length += len(t)
		}
		c.Go, c.GoBytes = c.measure(goAuto, &m, texts)
		c.Got, c.GotBytes = c.measure(e, &m, texts)
		// What is out has to be so three times running.
		for range 2 {
			if !c.High() {
				break
			}
			again := *c
			again.Go, again.GoBytes = c.measure(goAuto, &m, texts)
			again.Got, again.GotBytes = c.measure(e, &m, texts)
			if !again.High() || again.Times() < c.Times() {
				c = &again
			}
		}
		found(c)
	}
	return nil
}

// costTexts returns up to 64 different texts for a large pattern, of one kind
// and of least to 3,000 characters.
func (s *sampler) costTexts(least int) (texts []string, kind string) {
	n := s.size(least, 3000)
	if s.oneIn(3) { // in which Go often sees at once that there is no match
		for range costTexts {
			texts = append(texts, string(s.noise(nil, n)))
		}
		return texts, "any characters"
	}
	kind = "hard"
	var match []byte
	if s.oneIn(2) {
		match, kind = s.sample(nil, s.tree), "hard, then a match"
	}
	hard := []rune(string(s.hard(n * costTexts)))
	n = min(n, len(hard)) // it can be shorter, for patterns with many threads
	n = max(n/4, min(n, len(hard)/costTexts))
	for l := range slices.Chunk(hard, n) {
		if len(texts) < costTexts {
			texts = append(texts, string(l)+string(match))
		}
	}
	return texts, kind
}

// measure returns the time and the memory that a search takes with e on average
// over the texts. Of three averages it takes the shortest.
func (c *Cost) measure(e *Engine, m *Method, texts []string) (best time.Duration, bytes int64) {
	re := must(e.Compile(c.Pattern))
	search := func(re Regexp, i int) { m.call(e, re, texts[i%len(texts)], nil, nil) }
	if !c.Once {
		start := time.Now()
		for i := 0; i < costTexts && time.Since(start) < time.Second; i++ { // as a pattern in use
			search(re, i)
		}
	}
	// All the texts in turn, for at least 1 ms, but not for much more than 50.
	round := func(from int) (n int) {
		for start := time.Now(); ; n++ {
			if took := time.Since(start); n >= costTexts && took > time.Millisecond || n > 0 && took > 50*time.Millisecond {
				return n
			}
			if c.Once {
				re = must(e.Compile(c.Pattern))
			}
			search(re, from+n)
		}
	}
	best = 1 << 62
	for range 3 {
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		start := time.Now()
		n := 0
		if c.Goroutines == 1 {
			n = round(0)
		} else {
			var wg sync.WaitGroup
			counts := make([]int, c.Goroutines)
			for i := range counts {
				wg.Go(func() { counts[i] = round(i * len(texts) / len(counts)) })
			}
			wg.Wait()
			for _, k := range counts {
				n += k
			}
		}
		took := time.Since(start) * time.Duration(c.Goroutines) / time.Duration(n)
		runtime.ReadMemStats(&after)
		if took < best {
			best, bytes = took, int64(after.TotalAlloc-before.TotalAlloc)/int64(n)
		}
	}
	return best, bytes
}

// InTurn times searches with many large patterns, each used in turn by 8
// goroutines, as programs use lists of rules. There may not be room for a DFA
// for each. After few rounds what it took to make one still weighs on the time,
// after many it hardly does. InTurn also returns the bytes that Go and the
// engine keep after that, while the patterns are in use.
func InTurn(cfg CostConfig) (costs []*Cost, goKept, kept int64, err error) {
	e, err := NewEngine(cfg.Engine)
	if err != nil {
		return nil, 0, 0, err
	}
	goAuto, _ := NewEngine("go-auto")
	const goroutines = 8
	patterns, rounds := cfg.Patterns, max(cfg.Rounds, 1)
	hard := make([]string, patterns)
	texts := make([][]string, patterns)
	for i := range patterns {
		s, c := largeCase(cfg.Seed, uint64(i))
		c.Engine, c.Method, c.Kind, c.Goroutines, c.InTurn = cfg.Engine, "MatchString", "any characters", goroutines, patterns
		hard[i] = string(s.hard(2000))
		for range 1 + rounds {
			t := string(s.noise(nil, 3000))
			texts[i] = append(texts[i], t)
			c.Length += len(t)
		}
		c.Text, c.Texts = texts[i][0], len(texts[i])
		costs = append(costs, c)
	}
	// run returns the time that a search takes with each pattern.
	run := func(e *Engine) (times []time.Duration, kept int64) {
		res := make([]Regexp, patterns)
		for i, c := range costs {
			res[i] = must(e.Compile(c.Pattern))
		}
		var before, after runtime.MemStats
		flushPools()
		runtime.ReadMemStats(&before)
		took := make([][goroutines]time.Duration, patterns)
		var wg sync.WaitGroup
		for k := range goroutines {
			wg.Go(func() {
				for j := range 1 + rounds {
					for i := range patterns {
						i = (i + k*patterns/goroutines) % patterns
						if j == 0 { // these take up the room for DFAs
							res[i].MatchString(hard[i])
							res[i].FindStringIndex(hard[i])
						}
						start := time.Now()
						res[i].MatchString(texts[i][j])
						if j > 0 {
							took[i][k] += time.Since(start)
						}
					}
				}
			})
		}
		wg.Wait()
		flushPools()
		runtime.ReadMemStats(&after)
		runtime.KeepAlive(res)
		for _, l := range took {
			// A goroutine that had to wait for a processor says little.
			slices.Sort(l[:])
			times = append(times, l[goroutines/2]/time.Duration(rounds))
		}
		return times, int64(after.HeapAlloc) - int64(before.HeapAlloc)
	}
	for n := range 3 {
		theirs, a := run(goAuto)
		ours, b := run(e)
		goKept, kept = max(goKept, a), max(kept, b)
		high := false
		for i, c := range costs {
			again := *c
			again.Go, again.Got = theirs[i], ours[i]
			if n == 0 || c.High() && again.Times() < c.Times() {
				*c = again
			}
			high = high || c.High()
		}
		if !high {
			break
		}
	}
	return costs, goKept, kept, nil
}

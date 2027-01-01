package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/jpg/regatta/internal/check"
)

// A costSummary is what "cost -json" prints.
type costSummary struct {
	Costs        []*check.Cost // the slowest first, next to Go
	GoKept, Kept int64         // bytes, for patterns used in turn
}

// high returns the cases over the line.
func (s *costSummary) high() (l []*check.Cost) {
	for _, c := range s.Costs {
		if c.High() {
			l = append(l, c)
		}
	}
	return l
}

// keepMost is more than an engine may keep for patterns in use beyond what Go
// keeps. Our own allows itself 16 MB for its DFAs.
const keepMost = 24 << 20

func (s *costSummary) keepsTooMuch() bool { return s.Kept-s.GoKept > keepMost }

func cost(args []string) {
	fs := flag.NewFlagSet("cost", flag.ExitOnError)
	cfg := check.CostConfig{}
	fs.StringVar(&cfg.Engine, "engine", "own", "engine")
	fs.Uint64Var(&cfg.Seed, "seed", 1, "seed")
	fs.Uint64Var(&cfg.First, "first", 0, "first case, to repeat one from a report")
	fs.Uint64Var(&cfg.Cases, "cases", 0, "number of cases")
	fs.DurationVar(&cfg.Duration, "for", time.Minute, "stop after this long")
	fs.IntVar(&cfg.Patterns, "patterns", 60, "patterns to use in turn, which also shows the memory kept for them, or 0 to leave that out")
	fs.IntVar(&cfg.Rounds, "rounds", 15, "timed searches with each of these, from each goroutine and after one that is not timed")
	worst := fs.Int("worst", 12, "cases to show")
	asJSON := fs.Bool("json", false, "print a summary for programs")
	fs.Parse(args)

	var s costSummary
	if cfg.Patterns > 0 {
		var err error
		if s.Costs, s.GoKept, s.Kept, err = check.InTurn(cfg); err != nil {
			fatal(err)
		}
	}
	if err := check.CheckCost(cfg, func(c *check.Cost) { s.Costs = append(s.Costs, c) }); err != nil {
		fatal(err)
	}
	slices.SortFunc(s.Costs, func(a, b *check.Cost) int { return cmp.Compare(b.Times(), a.Times()) })
	high := s.high()
	if *asJSON {
		for _, c := range s.Costs {
			c.Pattern, c.Text = fmt.Sprintf("%+q", c.Pattern), fmt.Sprintf("%+q", c.Text)
			if !c.High() {
				c.Pattern, c.Text = "", ""
			}
		}
		if err := json.NewEncoder(os.Stdout).Encode(s); err != nil {
			fatal(err)
		}
	} else {
		printCost(cfg, s.Costs, s, *worst)
	}
	if len(high) > 0 || s.keepsTooMuch() {
		os.Exit(1)
	}
}

// costStep is how many cases costFaults tries before it looks at them.
const costStep = 200

// costFaults looks for mistakes that change no answer, only what a search takes.
// It tries one after the other, because it times them. Large patterns can be
// over the line without a mistake too, so each case is compared with the same
// one there, and a case that got worse has to do so three times more.
func costFaults(patches []string, tmp string, seed uint64, limit time.Duration) (missed int) {
	none, err := buildPatched("", filepath.Join(tmp, "none"))
	if err != nil {
		fatal(err)
	}
	try := func(bin string, first uint64, cases, patterns int) (*costSummary, error) {
		limit := "0"
		if cases == 0 {
			limit = "1ns" // only those in turn
		}
		cmd := exec.Command(bin, "cost", "-engine", "own", "-seed", fmt.Sprint(seed), "-for", limit, "-first", fmt.Sprint(first),
			"-cases", fmt.Sprint(cases), "-patterns", fmt.Sprint(patterns), "-json")
		cmd.Stderr = os.Stderr
		out, err := cmd.Output()
		if exit := (*exec.ExitError)(nil); err != nil && (!errors.As(err, &exit) || exit.ExitCode() != 1) {
			return nil, err
		}
		s := &costSummary{}
		return s, json.Unmarshal(out, s)
	}
	// both returns what got worse, and the whole of both summaries.
	both := func(bin string, first uint64, cases, patterns int, before *costSummary) (worse []*check.Cost, was, is *costSummary, err error) {
		if was = before; was == nil {
			if was, err = try(none, first, cases, patterns); err != nil {
				return nil, nil, nil, err
			}
		}
		if is, err = try(bin, first, cases, patterns); err != nil {
			return nil, nil, nil, err
		}
		return is.worse(was), was, is, nil
	}
	var without []*costSummary // a mistake, of each step
	fmt.Println("| Mistake | Found | Cases | What showed it |\n|---|---|---|---|")
	for _, patch := range patches {
		name := strings.TrimSuffix(filepath.Base(patch), ".patch")
		bin, err := buildPatched(patch, filepath.Join(tmp, name))
		found, cases := "", 0
		start := time.Now()
		for step := 0; err == nil && found == "" && time.Since(start) < limit; step++ {
			if step == len(without) {
				without = append(without, nil)
			}
			patterns := 0
			if step == 0 {
				patterns = 60
			}
			worse, was, is, err2 := both(bin, uint64(step*costStep), costStep, patterns, without[step])
			if err = err2; err != nil {
				break
			}
			without[step] = was
			cases += len(is.Costs)
			if is.keepsTooMuch() && !was.keepsTooMuch() {
				found = fmt.Sprintf("the patterns in turn keep %d MB, and %d without it", (is.Kept-is.GoKept)>>20, (was.Kept-was.GoKept)>>20)
			}
			inTurn := 0
			for _, c := range worse {
				if c.InTurn > 0 {
					inTurn++
					continue
				}
				again := 0
				for ; again < 3 && found == "" && err == nil; again++ {
					var l []*check.Cost
					if l, _, _, err = both(bin, c.Case, 1, 0, nil); len(l) == 0 {
						break
					}
				}
				if again == 3 {
					found = c.String()
				}
			}
			for again := 0; inTurn > 2 && found == "" && err == nil; again++ {
				if again == 3 {
					found = fmt.Sprintf("%d of the patterns in turn", inTurn)
					break
				}
				worse, _, _, err = both(bin, 0, 0, patterns, nil)
				inTurn = len(worse)
			}
		}
		switch {
		case err != nil:
			fmt.Printf("| %s | ERROR %v |\n", name, err)
			missed++
		case found == "":
			fmt.Printf("| %s | no | %d |\n", name, cases)
			missed++
		default:
			fmt.Printf("| %s | yes | %d | %s |\n", name, cases, found)
		}
	}
	cases, high := 0, 0
	for _, s := range without {
		if s != nil { // the run without a mistake failed
			cases += len(s.Costs)
			high += len(s.high())
		}
	}
	fmt.Printf("\nWithout a mistake %d of %d cases are over the line.\n", high, cases)
	return missed
}

// worse returns the cases that are over the line and take at least twice as long
// as the same ones in without, or twice as much memory beyond what Go takes.
func (s *costSummary) worse(without *costSummary) (l []*check.Cost) {
	type name struct {
		number uint64
		inTurn bool
	}
	before := map[name]*check.Cost{}
	for _, c := range without.Costs {
		before[name{c.Case, c.InTurn > 0}] = c
	}
	for _, c := range s.high() {
		b := before[name{c.Case, c.InTurn > 0}]
		if b == nil || c.Times() >= 2*b.Times() || c.GotBytes-c.GoBytes >= 2*max(b.GotBytes-b.GoBytes, 32<<10) {
			l = append(l, c)
		}
	}
	return l
}

func printCost(cfg check.CostConfig, all []*check.Cost, s costSummary, worst int) {
	fmt.Printf("%s %s/%s, %s against Go 1.27.5, seed %d, %d cases\n\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, cfg.Engine, cfg.Seed, len(all))
	fmt.Println("| Searches | Cases | Half take at most | 9 in 10 | 99 in 100 | Most | Faster than Go | More than it may be |\n|---|---|---|---|---|---|---|---|")
	for _, row := range []struct {
		name string
		in   func(*check.Cost) bool
	}{
		{"of a new pattern", func(c *check.Cost) bool { return c.Once }},
		{"of one in use", func(c *check.Cost) bool { return !c.Once && c.Goroutines == 1 }},
		{"of one in use, from 8 goroutines", func(c *check.Cost) bool { return c.InTurn == 0 && c.Goroutines > 1 }},
		{fmt.Sprintf("of %d in turn, from 8 goroutines", cfg.Patterns), func(c *check.Cost) bool { return c.InTurn > 0 }},
	} {
		var l []*check.Cost // the slowest first
		faster, high := 0, 0
		for _, c := range all {
			if row.in(c) {
				l = append(l, c)
				if c.Got < c.Go {
					faster++
				}
				if c.High() {
					high++
				}
			}
		}
		if len(l) > 0 {
			fmt.Printf("| %s | %d | %.2f | %.2f | %.2f | %.2f | %d%% | %d |\n", row.name, len(l), l[len(l)/2].Times(), l[len(l)/10].Times(), l[len(l)/100].Times(), l[0].Times(), 100*faster/len(l), high)
		}
	}
	fmt.Println("\nIn times as long as Go.")
	if cfg.Patterns > 0 {
		fmt.Printf("Memory kept for the patterns used in turn: %.1f MB, and %.1f in Go\n", float64(s.Kept)/(1<<20), float64(s.GoKept)/(1<<20))
	}
	// The ones over the line first. Some are over it only for what they allocate.
	for i, c := range append(s.high(), slices.DeleteFunc(all, (*check.Cost).High)...) {
		if i == worst {
			break
		}
		high := ""
		if c.High() {
			high = "HIGH "
		}
		use := ""
		again := fmt.Sprintf("-seed %d -first %d -cases 1 -patterns 0", cfg.Seed, c.Case)
		switch {
		case c.Once:
			use = ", compiled for each search"
		case c.InTurn > 0:
			use = fmt.Sprintf(", used in turn with %d others", c.InTurn-1)
			again = fmt.Sprintf("-seed %d -cases 1 -patterns %d -rounds %d", cfg.Seed, c.InTurn, cfg.Rounds)
		}
		fmt.Printf("\n%s%v\n  pattern %s, %d instructions%s\n  method  %s, goroutines: %d\n  texts   %d, %s, %d bytes in all, first %s\n  repeat  check cost -engine %s %s\n",
			high, c, brief(c.Pattern), c.Instructions, use, c.Method, c.Goroutines, c.Texts, c.Kind, c.Length, brief(c.Text), c.Engine, again)
	}
}

func brief(s string) string {
	if r := []rune(s); len(r) > 60 {
		return fmt.Sprintf("%+q... (%d bytes)", string(r[:60]), len(s))
	}
	return fmt.Sprintf("%+q", s)
}

// Command check compares regexp engines with a frozen copy of Go's regexp.
//
//	check run -engines go,grafana -cases 1000000
//	check one -engine grafana -method FindString -pattern '(?i)kelvin' -text "\u212Aelvin"
//	check faults
package main

import (
	"cmp"
	"encoding/json"
	"flag"
	"fmt"
	"maps"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jpg/regatta/internal/check"
)

func main() {
	if len(os.Args) < 2 {
		usage()
	}
	switch args := os.Args[2:]; os.Args[1] {
	case "run":
		run(args)
	case "one":
		one(args)
	case "growth":
		growth(args)
	case "cost":
		cost(args)
	case "reach":
		reach(args)
	case "faults":
		faults(args)
	default:
		usage()
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, "usage: check run|one|reach|growth|cost|faults [flags]\nengines:", strings.Join(check.EngineNames(), ", ")+"\ngroups: go, cl848107, regolar")
	os.Exit(2)
}

func fatal(v ...any) {
	fmt.Fprintln(os.Stderr, append([]any{"check:"}, v...)...)
	os.Exit(2)
}

func run(args []string) {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	list := fs.String("engines", "go", "engines, separated by commas; go stands for all of Go's own matchers, and regolar for Regolar's five forms")
	asJSON := fs.Bool("json", false, "print a summary for programs")
	cfg := check.Config{Failures: check.FailuresFile()}
	cfg.OnHang = func(d *check.Difference) {
		s := fmt.Sprintf("%s ran for more than %v: %s of %s, %s, on %s: %s", d.Engine, cfg.Hang, d.Method, short(d.Pattern), d.Mode, short(d.Text), command(cfg, d))
		if *asJSON {
			json.NewEncoder(os.Stdout).Encode(summary{Hang: s})
		} else {
			stacks := make([]byte, 16<<20)
			os.Stderr.Write(stacks[:runtime.Stack(stacks, true)]) // where every goroutine is
			fmt.Println("HANG", s)
			save(cfg, []*check.Difference{d})
		}
		os.Exit(3)
	}
	fs.Uint64Var(&cfg.Seed, "seed", 1, "seed")
	fs.Uint64Var(&cfg.First, "first", 0, "first batch, to repeat one from a report")
	fs.Uint64Var(&cfg.Batches, "batches", 0, "number of batches")
	fs.Int64Var(&cfg.Cases, "cases", 0, "stop after about this many cases")
	fs.DurationVar(&cfg.Duration, "for", 0, "stop after this long")
	fs.IntVar(&cfg.Workers, "workers", runtime.GOMAXPROCS(0), "goroutines")
	fs.BoolVar(&cfg.Long, "long", false, "use texts of 600 bytes to 256 KB, and some of up to 4 MB, which are otherwise rare")
	fs.BoolVar(&cfg.States, "states", false, "use patterns with thousands of DFA states, and long texts that reach them")
	fs.BoolVar(&cfg.Large, "large", false, "use very large patterns, and texts that take a DFA to a new state with nearly every character")
	fs.BoolVar(&cfg.Jumps, "jumps", false, "use patterns that an engine can search for several bytes at a time, and texts with a match at every place")
	fs.BoolVar(&cfg.Small, "small", false, "use RE2's complete list of small patterns, each on all its small texts, and stop at its end")
	fs.BoolVar(&cfg.Real, "real", false, "use every pattern in .NET's list from published packages, and in -patterns, and stop after the last")
	fs.BoolVar(&cfg.Hard, "hard", false, "use every pattern in the tests of other projects, and in -patterns, each on its own texts and on others, and stop after the last")
	fs.BoolVar(&cfg.Old, "old", false, "use only the failures of the past, internal/check/failures.txt, which every other run from batch 0 tries first, and stop after the last")
	fs.BoolVar(&cfg.NoOld, "no-old", false, "do not begin with the failures of the past, and add none to them")
	fs.BoolVar(&cfg.Stop, "stop", false, "stop at the first difference")
	fs.IntVar(&cfg.Examples, "examples", 6, "examples to shrink and report for each engine")
	fs.DurationVar(&cfg.Hang, "hang", 30*time.Second, "give up on a call that takes this long")
	fs.StringVar(&cfg.Patterns, "patterns", "", "file of further patterns, one on each line, or folder with test files of other projects")
	fs.BoolVar(&cfg.Reach, "reach", false, "also report which kinds of pattern, text and call the run never tried")
	fs.Parse(args)
	cfg.Long = cfg.Long || cfg.States
	cfg.Engines = engineNames(*list)
	if cfg.Batches == 0 && cfg.Cases == 0 && cfg.Duration == 0 && !cfg.Old && !cfg.Small && !cfg.Real && !cfg.Hard {
		cfg.Cases = 5_000_000
	}
	st, diffs, err := check.Run(cfg)
	if err != nil {
		fatal(err)
	}
	if *asJSON {
		s := summary{Cases: st.Cases, Seconds: st.Elapsed.Seconds(), Found: diffs, Reach: st.Reach}
		if err := json.NewEncoder(os.Stdout).Encode(s.quoted(strconv.QuoteToASCII)); err != nil {
			fatal(err)
		}
	} else {
		print(cfg, st, diffs)
		save(cfg, diffs)
		if cfg.Reach {
			gaps(st.Reach, 10, 30)
		}
	}
	if len(diffs) > 0 {
		os.Exit(1)
	}
}

// engineNames reads a list of engines, in which a group stands for its members.
func engineNames(list string) (names []string) {
	groups := map[string][]string{"go": check.GoEngines, "cl848107": check.DFAEngines, "engine": check.OwnEngines, "regolar": check.OwnEngines}
	for name := range strings.SplitSeq(list, ",") {
		if l := groups[name]; l != nil {
			names = append(names, l...)
		} else {
			names = append(names, name)
		}
	}
	return names
}

func print(cfg check.Config, st *check.Stats, diffs []*check.Difference) {
	fmt.Printf("%s %s/%s, reference Go 1.27.5, seed %d, batches %d to %d\n", runtime.Version(), runtime.GOOS, runtime.GOARCH, cfg.Seed, cfg.First, cfg.First+st.Batches-1)
	fmt.Printf("%d cases in %.1fs: %d in turn with other patterns, %d from 8 goroutines at once\n", st.Cases, st.Elapsed.Seconds(), st.Sequence, st.Concurrent)
	fmt.Printf("%d patterns, %d refused by Go, %d left out for its known fault. Sources: %s. Modes: %s\n", st.Patterns, st.Refused, st.GoFault, counts(st.Sources), counts(st.Modes))
	fmt.Printf("%d texts: %d matched, %d nearly matched, %d neither\n\n", st.Texts, st.Matched, st.Near, st.Other)
	fmt.Printf("%-13s %12s %12s %11s %12s %12s %12s %12s\n", "engine", "cases", "declined", "different", "too short", "one-pass", "backtrack", "nfa")
	for _, name := range cfg.Engines {
		e := st.Engines[name]
		fmt.Printf("%-13s %12d %12d %11d %12d %12d %12d %12d\n", name, e.Cases, e.Declined, e.Differences, e.TooShort, e.Calls[1], e.Calls[2], e.Calls[3])
	}
	head := false
	for _, name := range cfg.Engines {
		if d := st.Engines[name].DFA; d != (check.DFAStats{}) {
			if !head {
				fmt.Printf("\n%-13s %14s %14s %12s %12s %12s %12s %12s\n", "searches", "DFA answered", "DFA, + groups", "DFA gave up", "passed on", "DFA not used", "cache reset", "no start*")
				head = true
			}
			fmt.Printf("%-13s %14d %14d %12d %12d %12d %12d %12d\n", name, d.Answered, d.Started, d.GaveUp, d.Skipped, d.Others, d.Resets, d.NoStart)
		}
	}
	if head {
		fmt.Println("* For our own engine: DFAs dropped to make room. Passed on: the pattern had too little text for a DFA yet, or the DFA was resting after giving up or after close matches.")
	}
	goFault(cfg)
	if len(diffs) == 0 {
		fmt.Println("\nno differences")
		return
	}
	fmt.Println("\nDifferences by kind, mode and method:")
	for _, name := range cfg.Engines {
		kinds := st.Engines[name].Kinds
		sums := map[string]int64{}
		for k, n := range kinds {
			f := strings.SplitN(k, " ", 2)
			sums[f[1]] += n
		}
		keys := slices.SortedFunc(maps.Keys(sums), func(a, b string) int { return cmp.Or(cmp.Compare(sums[b], sums[a]), cmp.Compare(a, b)) })
		for i, k := range keys {
			if i == 12 {
				fmt.Printf("  %s: %d more kinds\n", name, len(keys)-i)
				break
			}
			fmt.Printf("  %s: %s %d\n", name, k, sums[k])
		}
	}
	for _, d := range diffs {
		fmt.Printf("\nDIFFERENT %s (%s)\n", d.Engine, d.Kind)
		fmt.Printf("  pattern %s, %s\n", short(d.Pattern), d.Mode)
		if d.Method != "" {
			null := ""
			if d.Nil && d.Text == "" {
				null = " (nil)"
			}
			fmt.Printf("  method  %s\n  text    %s%s\n", d.Method, short(d.Text), null)
		}
		fmt.Printf("  want    %s\n  got     %s\n", short(d.Want), short(d.Got))
		switch {
		case d.Alone:
			fmt.Printf("  repeat  check one -engine %s -mode %s -method %s -pattern %s -e -text %s", d.Engine, d.Mode, shell(d.Method), shell(d.Pattern), shell(escape(d.Text)))
			if d.Nil && d.Text == "" {
				fmt.Print(" -nil")
			}
			fmt.Println()
		case d.Shrunk:
			for i, c := range d.Before {
				if i == 5 {
					fmt.Printf("  after   %d more calls\n", len(d.Before)-i)
					break
				}
				fmt.Printf("  after   %s of %s, %s, on %s\n", c.Method, short(c.Pattern), c.Mode, short(c.Text))
			}
		case d.Kind == "concurrent":
			fmt.Println("  only when several goroutines use the pattern")
		default:
			fmt.Println("  not repeated outside its batch")
		}
		fmt.Printf("  found   %s\n", command(cfg, d))
	}
}

// command returns the command that repeats the batch in which d was found.
func command(cfg check.Config, d *check.Difference) string {
	long := ""
	if cfg.Long {
		long = " -long"
	}
	if cfg.States {
		long = " -states"
	}
	if cfg.Large {
		long += " -large"
	}
	if cfg.Jumps {
		long += " -jumps"
	}
	if cfg.Small {
		long += " -small"
	}
	if cfg.Real {
		long += " -real"
	}
	if cfg.Hard {
		long += " -hard"
	}
	if d.Old || cfg.Old {
		long = " -old"
	}
	if cfg.Patterns != "" {
		long += " -patterns " + shell(cfg.Patterns)
	}
	return fmt.Sprintf("check run%s -engines %s -seed %d -first %d -batches 1 -workers 1", long, d.Engine, cfg.Seed, d.Batch)
}

// save adds the differences of our own engine to the failures that later runs
// try first. Other engines have faults that nobody here will mend.
func save(cfg check.Config, diffs []*check.Difference) {
	diffs = slices.DeleteFunc(slices.Clone(diffs), func(d *check.Difference) bool { return !slices.Contains(check.OwnEngines, d.Engine) })
	if cfg.NoOld || len(diffs) == 0 {
		return
	}
	if cfg.Failures == "" {
		fmt.Println("\nNot kept for later runs, as this one is not in the repository.")
		return
	}
	lines, err := check.SaveFailures(cfg.Failures, diffs, 10, func(d *check.Difference) string {
		return fmt.Sprintf("%s: %s %s, %s: want %s, got %s\n%s", time.Now().Format(time.DateOnly), d.Engine, d.Kind, d.Method, brief(d.Want), brief(d.Got), command(cfg, d))
	})
	if err != nil {
		fatal(err)
	}
	if len(lines) > 0 {
		fmt.Printf("\nAdded to %s, for later runs to try first:\n  %s\n", cfg.Failures, strings.Join(lines, "\n  "))
	}
}

// goFault shows the known fault in Go, and which engines do not have it.
func goFault(cfg check.Config) {
	var same, other []string
	gos := false
	for _, name := range cfg.Engines {
		ours, g, err := check.GoFault(name)
		if err != nil {
			fatal(err)
		}
		if gos = g; ours == g {
			same = append(same, name)
		} else {
			other = append(other, name)
		}
	}
	fmt.Printf("\nKnown fault in Go: %s in %s is %v.", check.GoFaultPattern, strconv.QuoteToASCII(check.GoFaultText), gos)
	if len(same) > 0 {
		fmt.Printf(" The same: %s.", strings.Join(same, ", "))
	}
	if len(other) > 0 {
		fmt.Printf(" Different: %s.", strings.Join(other, ", "))
	}
	fmt.Println()
}

func short(s string) string {
	if len(s) > 300 {
		return fmt.Sprintf("%+q... (%d bytes)", s[:300], len(s))
	}
	return strconv.QuoteToASCII(s)
}

// shell quotes s for a POSIX shell.
func shell(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// escape writes s with Go escapes and no quotes, for the -e flag.
func escape(s string) string {
	q := strconv.QuoteToASCII(s)
	return strings.ReplaceAll(q[1:len(q)-1], `\"`, `"`)
}

func counts(m map[string]int64) string {
	var l []string
	for k, v := range m {
		l = append(l, fmt.Sprintf("%s %d", k, v))
	}
	slices.Sort(l)
	return strings.Join(l, ", ")
}

// unquote reads Go escapes, so that any bytes can be given on a command line.
func unquote(s string) string {
	if v, err := strconv.Unquote(`"` + strings.ReplaceAll(s, `"`, `\"`) + `"`); err == nil {
		return v
	}
	return s
}

func one(args []string) {
	fs := flag.NewFlagSet("one", flag.ExitOnError)
	engine := fs.String("engine", "go-auto", "engine")
	mode := fs.String("mode", "perl", strings.Join(check.Modes, ", "))
	method := fs.String("method", "FindStringSubmatchIndex", "method, or empty to compare what the pattern alone decides")
	pattern := fs.String("pattern", "", "pattern")
	text := fs.String("text", "", "text")
	null := fs.Bool("nil", false, "pass a nil slice, with an empty text")
	escapes := fs.Bool("e", false, "read Go escapes such as \\xff in the text")
	fs.Parse(args)
	if *escapes {
		*text = unquote(*text)
	}
	want, got, err := check.Compare(*engine, check.Call{Pattern: *pattern, Mode: *mode, Method: *method, Text: *text, Nil: *null}, nil)
	if err != nil {
		fatal(err)
	}
	fmt.Printf("go  %q\n%s  %q\n", want, *engine, got)
	if want != got {
		os.Exit(1)
	}
}

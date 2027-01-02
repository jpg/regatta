package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jpg/regatta/internal/check"
)

// A summary is what "run -json" prints.
type summary struct {
	Cases   int64
	Seconds float64
	Hang    string
	Found   []*check.Difference
	GoFault int64        `json:",omitempty"` // answers that are not Go's only because of its own bug
	Reach   *check.Reach `json:",omitempty"`
}

// quoted returns s with each text in Found passed through f. JSON cannot hold
// invalid UTF-8, so they travel quoted.
func (s summary) quoted(f func(string) string) summary {
	for _, d := range s.Found {
		for _, p := range []*string{&d.Pattern, &d.Text, &d.Want, &d.Got} {
			*p = f(*p)
		}
		for i := range d.Before {
			b := &d.Before[i]
			b.Pattern, b.Text = f(b.Pattern), f(b.Text)
		}
	}
	return s
}

func mustUnquote(s string) string {
	v, err := strconv.Unquote(s)
	if err != nil {
		panic(err)
	}
	return v
}

// A published fault is one in an engine used as its authors released it.
type published struct {
	name, engine string
	call         check.Call                   // the example it is known by
	keep         func(*check.Difference) bool // recognizes the fault among others
}

func lost(d *check.Difference) bool {
	return d.Kind != "compile" && d.Kind != "describe" && (d.Got == "nil " || d.Got == "false") && d.Want != d.Got
}

func ascii(s string) bool {
	return strings.IndexFunc(s, func(r rune) bool { return r >= 0x80 }) < 0
}

var publishedFaults = []published{
	{"A letter whose other case is longer (k)", "grafana", check.Call{Pattern: `(?i)kelvin`, Mode: "perl", Method: "FindStringSubmatchIndex", Text: "\u212Aelvin"},
		func(d *check.Difference) bool {
			return lost(d) && strings.Contains(d.Text, "\u212A") && !strings.Contains(d.Text, "\u017F")
		}},
	{"The same, with the long s", "grafana", check.Call{Pattern: `(?i)pass`, Mode: "perl", Method: "FindStringSubmatchIndex", Text: "pa\u017Fs"},
		func(d *check.Difference) bool {
			return lost(d) && strings.Contains(d.Text, "\u017F") && !strings.Contains(d.Text, "\u212A")
		}},
	{"Wrong choice in a long list", "grafana", check.Call{Pattern: longList, Mode: "perl", Method: "FindStringSubmatchIndex", Text: "bk"},
		func(d *check.Difference) bool {
			return !lost(d) && d.Kind != "describe" && strings.Count(d.Pattern, "|") >= 20 && ascii(d.Text) && ascii(d.Pattern)
		}},
	{"A word in a list is missed", "coregex", check.Call{Pattern: `(?m)\b(?:in order|in order|to|foo|setup)\b`, Mode: "perl", Method: "MatchString", Text: "_  9\" )to\" ab clogin\"(x-y. "},
		func(d *check.Difference) bool {
			return lost(d) && strings.Contains(d.Pattern, `\b(`) && strings.Contains(d.Pattern, "|") && ascii(d.Text) && ascii(d.Pattern) && d.Method == "MatchString" && d.Mode == "perl"
		}},
}

// Neither bc nor bd is ordered against b, but bc comes before bd, so the
// comparison Grafana's fork sorts by is not an order. Lists of more than 20
// words are sorted in blocks, and b can then move past a word it begins.
const longList = `c|kb|bs|f|bs|k|dc|k|bt|fo|k|kp|b|bd|e|dk|cd|c|kd|d|bk`

// faults runs the checker on copies of Go's regexp with known mistakes, and
// on published engines with known faults. It exits with 0 only if every fault
// is found and the copy without one passes.
func faults(args []string) {
	fs := flag.NewFlagSet("faults", flag.ExitOnError)
	dir := fs.String("dir", "faults", "folder of patches")
	list := fs.String("engines", "go", "engines to check, which must be ones the patches change")
	only := fs.String("only", "", "run only the patches whose names contain this")
	cases := fs.Int64("cases", 60_000_000, "give up on a fault after this many cases")
	seed := fs.Uint64("seed", 1, "seed")
	long := fs.Duration("long", 3*time.Minute, "time to go on with long texts if a fault is not found")
	parallel := fs.Int("parallel", 3, "faults to run at the same time")
	workers := fs.Int("workers", 3, "goroutines for each fault")
	small := fs.Bool("small", false, "use only RE2's list of small cases, once")
	real := fs.Bool("real", false, "use only the real patterns, once and then with long texts")
	states := fs.Bool("states", false, "use only patterns with thousands of DFA states, for the time that -long says")
	large := fs.Bool("large", false, "use only very large patterns, for the time that -long says")
	jumps := fs.Bool("jumps", false, "use only patterns that an engine can search for several bytes at a time, for the time that -long says")
	cost := fs.Bool("cost", false, "check the time and memory of our own engine on very large patterns, for the time that -long says, and not its answers")
	patterns := fs.String("patterns", "", "file of further patterns")
	jsonOut := fs.String("json", "", "write the results to this file")
	fs.Parse(args)
	limit := 3 * time.Minute // for a published fault
	if *small || *real {
		*cases, limit = 0, 0 // the list ends by itself
	}
	others := *dir == "faults" && *list == "go" && *only == "" // also try published engines with known faults

	patches, err := filepath.Glob(filepath.Join(*dir, "*.patch"))
	if err != nil {
		fatal(err)
	}
	patches = slices.DeleteFunc(patches, func(p string) bool { return !strings.Contains(p, *only) })
	if len(patches) == 0 {
		fatal("no patches in", *dir)
	}
	tmp, err := os.MkdirTemp("", "faults")
	if err != nil {
		fatal(err)
	}
	defer os.RemoveAll(tmp)
	if *cost {
		missed := costFaults(patches, tmp, *seed, *long)
		fmt.Printf("\n%d patches, %d not found or in error\n", len(patches), missed)
		if missed > 0 {
			os.RemoveAll(tmp)
			os.Exit(1)
		}
		return
	}

	type outcome struct {
		Name    string
		Err     string
		Summary summary
		Repeats bool
		Long    bool // found, or passed, with long texts
	}
	results := make([]outcome, 1+len(patches)) // the first is without a fault
	slots := make(chan bool, *parallel)
	var wg sync.WaitGroup
	for i := range results {
		wg.Go(func() {
			slots <- true
			defer func() { <-slots }()
			o := &results[i]
			patch := ""
			o.Name = "none"
			if i > 0 {
				patch = patches[i-1]
				o.Name = strings.TrimSuffix(filepath.Base(patch), ".patch")
			}
			bin, err := buildPatched(patch, filepath.Join(tmp, o.Name))
			if err != nil {
				o.Err = err.Error()
				return
			}
			run := func(args ...string) (s summary, err error) {
				cmd := exec.Command(bin, append([]string{"run", "-engines", *list, "-json", "-stop", "-no-old", "-examples", "1", "-hang", "20s", "-seed", fmt.Sprint(*seed),
					"-small=" + fmt.Sprint(*small), "-real=" + fmt.Sprint(*real), "-states=" + fmt.Sprint(*states), "-large=" + fmt.Sprint(*large), "-jumps=" + fmt.Sprint(*jumps), "-patterns", *patterns}, args...)...)
				var stderr bytes.Buffer
				cmd.Stderr = &stderr
				out, err := cmd.Output()
				if exit := (*exec.ExitError)(nil); errors.As(err, &exit) && exit.ExitCode() != 2 {
					err = nil
				}
				if s.Hang = fatalError.FindString(stderr.String()); err != nil && s.Hang != "" {
					return s, nil // the engine brought the whole program down
				}
				if err != nil {
					return s, fmt.Errorf("%w: %s", err, stderr.Bytes())
				}
				err = json.Unmarshal(out, &s)
				return s.quoted(mustUnquote), err
			}
			amount := []string{"-cases", fmt.Sprint(*cases)}
			if *states || *large || *jumps {
				amount = []string{"-for", long.String()}
			}
			o.Summary, err = run(append(amount, "-workers", fmt.Sprint(*workers))...)
			if err != nil {
				o.Err = err.Error()
				return
			}
			first := o.Summary
			if len(first.Found) == 0 && first.Hang == "" && *long > 0 && !*small && !*states && !*large && !*jumps {
				o.Long = true
				o.Summary, err = run("-long", "-for", long.String(), "-workers", fmt.Sprint(*workers))
				if err != nil {
					o.Err = err.Error()
					return
				}
				o.Summary.Cases += first.Cases
				o.Summary.Seconds += first.Seconds
			}
			if l := o.Summary.Found; len(l) > 0 {
				again, err := run("-long="+fmt.Sprint(o.Long), "-first", fmt.Sprint(l[0].Batch), "-batches", "1", "-workers", "1")
				o.Repeats = err == nil && (len(again.Found) > 0 || again.Hang != "")
			}
		})
	}
	wg.Wait()

	missed := 0
	fmt.Println("| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |\n|---|---|---|---|---|---|---|---|---|---|---|")
	for i, o := range results {
		s := o.Summary
		switch {
		case o.Err != "":
			fmt.Printf("| %s | ERROR %s |\n", o.Name, o.Err)
			missed++
		case s.Hang != "":
			what := "hang"
			if fatalError.MatchString(s.Hang) {
				what = "crash"
			}
			fmt.Printf("| %s | %s | %d | %.1f | | %s |\n", o.Name, what, s.Cases, s.Seconds, s.Hang)
			if i == 0 {
				missed++
			}
		case len(s.Found) == 0:
			fmt.Printf("| %s | no | %d | %.1f |\n", o.Name, s.Cases, s.Seconds)
			if i > 0 {
				missed++
			}
		default:
			d := s.Found[0]
			yes := "yes"
			if o.Long {
				yes = "yes, long texts"
			}
			fmt.Printf("| %s | %s | %d | %.1f | %s | %s | %s | %s | %s | %s | %s |\n", o.Name, yes, s.Cases, s.Seconds, strings.TrimPrefix(d.Engine, "go-"), how(d, o.Repeats),
				cell(d.Method), code(d.Pattern), code(d.Text), code(strings.TrimSpace(d.Want)), code(strings.TrimSpace(d.Got)))
			if i == 0 {
				missed++
			}
		}
	}

	if others {
		fmt.Println("\n| Published fault | Engine | Its example | Found by itself | Cases | Method | Pattern | Text | Go | Got |\n|---|---|---|---|---|---|---|---|---|---|")
		for _, p := range publishedFaults {
			if *large && p.engine == "coregex" {
				continue // it took over 12 GB for these patterns
			}
			want, got, err := check.Compare(p.engine, p.call, nil)
			if err != nil {
				fatal(err)
			}
			direct := "right"
			if want != got {
				direct = "wrong: " + code(strings.TrimSpace(got))
			}
			st, found, err := check.Run(check.Config{Engines: []string{p.engine}, Seed: *seed, Cases: *cases, Duration: limit, Workers: *parallel * *workers, Stop: true, Examples: 1, NoOld: true, Keep: p.keep, Small: *small, Real: *real, States: *states, Large: *large, Patterns: *patterns})
			if err != nil {
				fatal(err)
			}
			if len(found) == 0 {
				fmt.Printf("| %s | %s | %s | no | %d |\n", p.name, p.engine, direct, st.Cases)
				missed++
				continue
			}
			d := found[0]
			fmt.Printf("| %s | %s | %s | yes, %s | %d | %s | %s | %s | %s | %s |\n", p.name, p.engine, direct, how(d, false), st.Cases, cell(d.Method), code(d.Pattern), code(d.Text), code(strings.TrimSpace(d.Want)), code(strings.TrimSpace(d.Got)))
		}
	}
	if *jsonOut != "" {
		for _, o := range results {
			o.Summary.quoted(strconv.QuoteToASCII)
		}
		data, err := json.MarshalIndent(results, "", " ")
		if err == nil {
			err = os.WriteFile(*jsonOut, data, 0o644)
		}
		if err != nil {
			fatal(err)
		}
	}
	fmt.Printf("\n%d patches, %d not found or in error\n", len(patches), missed)
	if missed > 0 {
		os.RemoveAll(tmp)
		os.Exit(1)
	}
}

// fatalError is what Go prints when it stops a program that cannot recover, such
// as one whose goroutines write to a map at the same time.
var fatalError = regexp.MustCompile(`(?m)^fatal error: .*`)

// how says what it takes to see a difference again.
func how(d *check.Difference, batch bool) string {
	switch {
	case d.Alone:
		return "one call"
	case d.Shrunk:
		return fmt.Sprintf("after %d calls", len(d.Before))
	case d.Kind == "concurrent":
		return "8 goroutines"
	case batch:
		return "its batch"
	}
	return "not repeated"
}

func cell(s string) string { return strings.ReplaceAll(s, "|", "\\|") }

func code(s string) string {
	s = short(s)
	if len(s) > 80 {
		s = s[:77] + "..."
	}
	return "`" + cell(strings.ReplaceAll(s, "`", "'")) + "`"
}

// buildPatched builds this command with a patch applied to the folder that it
// names, such as hooked/ or cl848107/, or to every form of our own engine if it
// names none. It leaves the repository as it is.
func buildPatched(patch, dir string) (bin string, err error) {
	root, err := os.Getwd()
	if err != nil {
		return "", err
	}
	replace := map[string]string{}
	copied := func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		to := filepath.Join(dir, path)
		replace[filepath.Join(root, path)] = to
		if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
			return err
		}
		return os.WriteFile(to, data, 0o644)
	}
	if patch != "" {
		abs, err := filepath.Abs(patch)
		if err != nil {
			return "", err
		}
		text, err := os.ReadFile(patch)
		if err != nil {
			return "", err
		}
		dirs, folder := []string{dir}, "engine"
		if m := regexp.MustCompile(`(?m)^\+\+\+ b/([^/\s]+)/`).FindSubmatch(text); m != nil {
			folder = string(m[1])
		}
		if err := filepath.WalkDir(folder, copied); err != nil {
			return "", err
		}
		if folder == "engine" {
			if dirs, err = filepath.Glob(filepath.Join(dir, "engine", "*")); err != nil {
				return "", err
			}
		}
		for _, d := range dirs {
			if out, err := exec.Command("patch", "-p1", "-s", "-f", "-d", d, "-i", abs).CombinedOutput(); err != nil {
				return "", fmt.Errorf("patch: %w: %s", err, out)
			}
		}
	}
	data, err := json.Marshal(map[string]any{"Replace": replace})
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	overlay := filepath.Join(dir, "overlay.json")
	if err := os.WriteFile(overlay, data, 0o644); err != nil {
		return "", err
	}
	bin = filepath.Join(dir, "check")
	if out, err := exec.Command("go", "build", "-overlay", overlay, "-o", bin, "./cmd/check").CombinedOutput(); err != nil {
		return "", fmt.Errorf("build: %w: %s", err, out)
	}
	return bin, nil
}

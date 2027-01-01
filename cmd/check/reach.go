package main

import (
	"bufio"
	"bytes"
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
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jpg/regatta/internal/check"
)

// kinds are the kinds of run, by their flags for "check run".
var kinds = []string{"old", "", "long", "states", "large", "jumps", "small", "real", "hard"}

// reach reports what the kinds of run never reach, one by one and all
// together: lines of the engine, and kinds of pattern, text and call. It runs
// each kind in a program of its own that counts its lines.
func reach(args []string) {
	fs := flag.NewFlagSet("reach", flag.ExitOnError)
	engine := fs.String("engine", "regolar", "engines to run: regolar, go or cl848107, whose lines are followed, or another, and NAME=./FOLDER follows the lines of one in this repository")
	names := fs.String("kinds", strings.Join(kinds, ","), "kinds of run by their flags, with nothing for the usual one")
	each := fs.Duration("for", time.Minute, "time for each kind of run")
	seed := fs.Uint64("seed", 1, "seed")
	parallel := fs.Int("parallel", runtime.GOMAXPROCS(0), "runs at the same time, with one goroutine each")
	few := fs.Int64("few", 10, "also report what was reached less often than this")
	pairs := fs.Int("pairs", 30, "most pairs to list of what was never tried together")
	patterns := fs.String("patterns", "", "file or folder of further patterns for the usual run, -long, -real and -hard")
	fs.Parse(args)
	name, folder, _ := strings.Cut(*engine, "=")
	if f := map[string]string{"engine": "./engine/...", "regolar": "./engine/...", "go": "./hooked/regexp", "cl848107": "./cl848107/regexp"}[name]; folder == "" {
		folder = cmp.Or(f, "./cmd/check") // Go counts nothing without the main package
	}

	tmp, err := os.MkdirTemp("", "reach")
	if err != nil {
		fatal(err)
	}
	defer os.RemoveAll(tmp)
	bin := filepath.Join(tmp, "check")
	build := exec.Command("go", "build", "-cover", "-covermode=count", "-coverpkg=./cmd/check,"+folder, "-o", bin, "./cmd/check")
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		fatal("cannot build a program that counts its lines:", err)
	}

	type column struct {
		name string
		summary
		lines map[block]int64
		err   error
	}
	var columns []*column
	slots := make(chan bool, *parallel)
	var wg sync.WaitGroup
	for kind := range strings.SplitSeq(*names, ",") {
		c := &column{name: cmp.Or(kind, "usual")}
		columns = append(columns, c)
		wg.Go(func() {
			slots <- true
			defer func() { <-slots }()
			args := []string{"run", "-json", "-reach", "-no-old", "-engines", name, "-seed", fmt.Sprint(*seed), "-for", each.String(), "-workers", "1", "-hang", "2m"}
			if kind != "" {
				args = append(args, "-"+kind)
			}
			if *patterns != "" && (kind == "" || kind == "long" || kind == "real" || kind == "hard") {
				args = append(args, "-patterns", *patterns)
			}
			dir := filepath.Join(tmp, c.name)
			if c.err = os.Mkdir(dir, 0o755); c.err != nil {
				return
			}
			cmd := exec.Command(bin, args...)
			cmd.Env = append(os.Environ(), "GOCOVERDIR="+dir)
			cmd.Stderr = os.Stderr
			out, err := cmd.Output()
			if exit := (*exec.ExitError)(nil); errors.As(err, &exit) && exit.ExitCode() != 2 {
				err = nil // there are differences
			}
			if c.err = err; err == nil {
				if c.err = json.Unmarshal(out, &c.summary); c.err == nil {
					c.lines, c.err = linesReached(dir)
				}
			}
		})
	}
	wg.Wait()

	all := map[block]int64{}
	runs := map[block]int{} // that reached it
	sum := &check.Reach{}
	total, bad := 0, false
	for _, c := range columns {
		if c.err != nil {
			os.RemoveAll(tmp)
			fatal(c.name, c.err)
		}
		if c.Hang != "" {
			bad = true
			fmt.Println("HANG", c.Hang)
		}
		for _, d := range c.quoted(mustUnquote).Found {
			bad = true
			fmt.Printf("DIFFERENT %s: %s of %s, %s, on %s: want %s, got %s\n", d.Engine, d.Method, short(d.Pattern), d.Mode, short(d.Text), short(d.Want), short(d.Got))
		}
		if c.Reach != nil {
			sum.Add(c.Reach)
		}
		for b, n := range c.lines {
			if all[b] += n; n > 0 {
				runs[b]++
			}
		}
	}
	for b := range all {
		total += b.statements
	}
	fmt.Println("| Run | Seconds | Patterns | Texts | Calls | Statements reached | Only by this run |\n|---|---|---|---|---|---|---|")
	share := func(n int) string { return fmt.Sprintf("%.1f%%", 100*float64(n)/float64(max(1, total))) }
	reached := 0
	for _, c := range columns {
		own, only := 0, 0
		for b, n := range c.lines {
			if n > 0 {
				own += b.statements
				if runs[b] == 1 {
					only += b.statements
				}
			}
		}
		r := cmp.Or(c.Reach, &check.Reach{})
		fmt.Printf("| %s | %.0f | %d | %d | %d | %s | %d |\n", c.name, c.Seconds, r.Patterns, r.Texts, r.Calls, share(own), only)
	}
	for b, n := range all {
		if n > 0 {
			reached += b.statements
		}
	}
	fmt.Printf("| all | | %d | %d | %d | %s of %d | |\n", sum.Patterns, sum.Texts, sum.Calls, share(reached), total)

	list := func(head string, least, most int64) {
		var blocks []block
		for b, n := range all {
			if least <= n && n < most {
				blocks = append(blocks, b)
			}
		}
		fmt.Printf("\n%s: %d\n", head, len(blocks))
		slices.SortFunc(blocks, func(a, b block) int { return cmp.Or(cmp.Compare(a.file, b.file), a.from-b.from, a.to-b.to) })
		for _, b := range blocks {
			fmt.Printf("  %s:%d\t%s\n", b.file, b.from, b.source())
		}
	}
	list("Parts of the engine that no run reached", 0, 1)
	list(fmt.Sprintf("Parts reached less than %d times", *few), 1, *few)
	gaps(sum, *few, *pairs)
	if bad {
		os.RemoveAll(tmp)
		os.Exit(1)
	}
}

// gaps prints what the patterns, texts and calls of a run never had, or hardly
// ever, and first what real patterns have.
func gaps(r *check.Reach, few int64, most int) {
	list := r.Gaps(few)
	show := func(head string, which func(check.Gap) bool) {
		what, n := "", 0
		for _, g := range list {
			if !which(g) {
				continue
			}
			if n++; n == 1 {
				fmt.Printf("\n%s:", head)
			}
			if g.What != what {
				what = g.What
				fmt.Printf("\n  %s: %s", what, g.Label)
			} else {
				fmt.Printf(", %s", g.Label)
			}
			if g.Real > 0 {
				fmt.Printf(" (%.2g%%)", g.Real)
			}
		}
		if n > 0 {
			fmt.Println()
		}
	}
	show("Never tried, with the share of .NET's real patterns that have it", func(g check.Gap) bool { return g.Times == 0 && g.Real > 0 })
	show("Never tried, and not in those patterns", func(g check.Gap) bool { return g.Times == 0 && g.Real == 0 })
	show(fmt.Sprintf("Tried less than %d times", few), func(g check.Gap) bool { return g.Times > 0 })
	pairs := r.Pairs(few)
	fmt.Printf("\nNever tried together, though chance alone would have done so at least %d times: %d\n", few, len(pairs))
	for _, p := range pairs[:min(len(pairs), most)] {
		fmt.Printf("  %s, with %s: %d times\n", p.Pattern, p.With, p.Expected)
	}
}

// A block is a part of an engine's source that runs as a whole. The forms of
// our own engine count as one, as their lines are the same.
type block struct {
	file       string // within any form
	path       string // of one form
	from, to   int
	statements int
}

func (b block) source() string {
	data, err := os.ReadFile(b.path)
	if err != nil {
		return ""
	}
	lines := strings.Split(string(data), "\n")
	var l []string
	for _, line := range lines[b.from-1 : min(b.to, len(lines))] {
		l = append(l, strings.TrimSpace(line))
	}
	s := strings.Join(l, " ")
	if len(s) > 120 {
		s = s[:120] + "..."
	}
	return s
}

// linesReached returns how often each block of the engine ran in a program that
// left its counts in dir.
func linesReached(dir string) (map[block]int64, error) {
	out := filepath.Join(dir, "lines.txt")
	if msg, err := exec.Command("go", "tool", "covdata", "textfmt", "-i="+dir, "-o="+out).CombinedOutput(); err != nil {
		return nil, fmt.Errorf("%w: %s", err, msg)
	}
	data, err := os.ReadFile(out)
	if err != nil {
		return nil, err
	}
	sums := map[block]int64{}
	first := map[string]string{}
	for s := bufio.NewScanner(bytes.NewReader(data)); s.Scan(); {
		// github.com/jpg/regatta/engine/own/dfa.go:10.2,12.3 2 5
		path, rest, ok := strings.Cut(s.Text(), ":")
		path, ok2 := strings.CutPrefix(path, "github.com/jpg/regatta/")
		if !ok || !ok2 {
			continue // the first line
		}
		f := strings.FieldsFunc(rest, func(r rune) bool { return r == '.' || r == ',' || r == ' ' })
		var n [6]int
		for i := range n {
			n[i], _ = strconv.Atoi(f[i])
		}
		file := path
		if p := strings.Split(path, "/"); p[0] == "cmd" || filepath.Base(path) == "hook.go" {
			continue
		} else if p[0] == "engine" {
			file = p[2]
		}
		if first[file] == "" {
			first[file] = path
		}
		sums[block{file, first[file], n[0], n[2], n[4]}] += int64(n[5])
	}
	return sums, nil
}

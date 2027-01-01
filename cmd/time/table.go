package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// A change counts as real when chance would produce one like it, anywhere in
// the whole table, less than once in 20 tables of an engine against itself.
const level = 0.05

// The limits in docs/pass-marks.md.
const (
	limitRatio = 1.05
	limitNanos = 1
)

type comparison struct {
	name     string
	old, new float64 // medians, in nanoseconds
	p        float64 // of the Mann-Whitney test
	real     bool
	noisy    bool // the times vary too much to show a change at the limit
}

func (c *comparison) ratio() float64 { return c.new / c.old }
func (c *comparison) fails() bool {
	return c.real && c.ratio() > limitRatio && c.new-c.old > limitNanos
}

// table writes how each engine compares with the first.
func table(dir string, w io.Writer) error {
	data, err := os.ReadFile(filepath.Join(dir, "about.json"))
	if err != nil {
		return err
	}
	var about struct{ Engines []string }
	if err := json.Unmarshal(data, &about); err != nil {
		return err
	}
	var names []string
	for _, e := range about.Engines {
		name, _, _ := strings.Cut(e, "=")
		names = append(names, name)
	}
	base, order, err := read(filepath.Join(dir, names[0]+".txt"))
	if err != nil {
		return err
	}
	all := map[string][]comparison{}
	fmt.Fprintf(w, "Against %s. A change is real if it is unlikely to be chance (p < %v after Holm's correction for the number of benchmarks). A benchmark is too noisy if its times vary so much that a slowdown of %.0f%% might not be found.\n\n", names[0], level, 100*(limitRatio-1))
	fmt.Fprintln(w, "| Engine | Benchmarks | Really slower | Really faster | No real change | Too noisy to say | Over the limit | Time, geometric mean |\n|---|---|---|---|---|---|---|---|")
	for _, name := range names[1:] {
		other, _, err := read(filepath.Join(dir, name+".txt"))
		if err != nil {
			return err
		}
		l := compare(base, other, order)
		all[name] = l
		var slower, faster, noisy, over int
		var sum float64
		for i := range l {
			c := &l[i]
			sum += math.Log(c.ratio())
			switch {
			case c.real && c.new > c.old:
				slower++
			case c.real:
				faster++
			case c.noisy:
				noisy++
			}
			if c.fails() {
				over++
			}
		}
		fmt.Fprintf(w, "| %s | %d | %d | %d | %d | %d | %d | %+.1f%% |\n", name, len(l), slower, faster, len(l)-slower-faster-noisy, noisy, over, 100*(math.Exp(sum/float64(len(l)))-1))
	}
	for _, name := range names[1:] {
		fmt.Fprintf(w, "\n## %s\n\n| Benchmark | %s | %s | Change | p | |\n|---|---|---|---|---|---|\n", name, names[0], name)
		for _, c := range all[name] {
			mark := ""
			switch {
			case c.fails():
				mark = "over the limit"
			case c.real && c.new > c.old:
				mark = "slower"
			case c.real:
				mark = "faster"
			case c.noisy:
				mark = "too noisy"
			}
			fmt.Fprintf(w, "| %s | %s | %s | %+.1f%% | %.2g | %s |\n", c.name, nanos(c.old), nanos(c.new), 100*(c.ratio()-1), c.p, mark)
		}
	}
	return nil
}

// read returns the times of each benchmark in a file, and their order.
func read(file string) (map[string][]float64, []string, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	times := map[string][]float64{}
	var order []string
	pkg := ""
	for sc := bufio.NewScanner(f); sc.Scan(); {
		if p, ok := strings.CutPrefix(sc.Text(), "pkg: "); ok {
			pkg = p[strings.LastIndexByte(p, '/')+1:]
			continue
		}
		l := strings.Fields(sc.Text())
		if len(l) < 4 || !strings.HasPrefix(l[0], "Benchmark") || l[3] != "ns/op" {
			continue
		}
		v, err := strconv.ParseFloat(l[2], 64)
		if err != nil {
			return nil, nil, err
		}
		name := pkg + " " + strings.TrimPrefix(l[0], "Benchmark")
		if i := strings.LastIndexByte(name, '-'); i > 0 {
			if _, err := strconv.Atoi(name[i+1:]); err == nil {
				name = name[:i]
			}
		}
		if times[name] == nil {
			order = append(order, name)
		}
		times[name] = append(times[name], v)
	}
	return times, order, nil
}

func compare(base, other map[string][]float64, order []string) []comparison {
	var l []comparison
	for _, name := range order {
		if other[name] != nil {
			l = append(l, comparison{name: name, old: median(base[name]), new: median(other[name]), p: mannWhitney(base[name], other[name])})
		}
	}
	byP := make([]*comparison, len(l))
	for i := range l {
		byP[i] = &l[i]
	}
	slices.SortStableFunc(byP, func(a, b *comparison) int {
		switch {
		case a.p < b.p:
			return -1
		case a.p > b.p:
			return 1
		}
		return 0
	})
	for i, c := range byP {
		if c.p*float64(len(l)-i) >= level {
			break
		}
		c.real = true
	}
	for i := range l {
		c := &l[i]
		c.noisy = !shows(base[c.name], len(l)) || !shows(other[c.name], len(l))
	}
	return l
}

// shows reports whether these times and the same made slower by the limit
// would differ enough to count, in a table of n benchmarks.
func shows(times []float64, n int) bool {
	slower := make([]float64, len(times))
	for i, t := range times {
		slower[i] = t * limitRatio
	}
	return mannWhitney(times, slower)*float64(n) < level
}

func median(l []float64) float64 {
	l = slices.Sorted(slices.Values(l))
	n := len(l)
	return (l[(n-1)/2] + l[n/2]) / 2
}

// mannWhitney returns the exact two-sided p value of the Mann-Whitney test.
// Equal values count half for each side, which makes p a little too large.
func mannWhitney(a, b []float64) float64 {
	u := 0.0
	for _, x := range a {
		for _, y := range b {
			switch {
			case x < y:
				u++
			case x == y:
				u += 0.5
			}
		}
	}
	n, m := len(a), len(b)
	u = min(u, float64(n*m)-u)
	// ways[i][k] counts the orders of i values of a and j of b, for j up to
	// m, in which k pairs have the value of a first.
	ways := make([][]float64, n+1)
	for i := range ways {
		ways[i] = make([]float64, n*m+1)
		ways[i][0] = 1
	}
	for j := 1; j <= m; j++ {
		for i := 1; i <= n; i++ {
			next := make([]float64, n*m+1)
			for k := range next {
				next[k] = ways[i][k]
				if k >= j {
					next[k] += ways[i-1][k-j]
				}
			}
			ways[i] = next
		}
	}
	total, tail := 0.0, 0.0
	for k, w := range ways[n] {
		total += w
		if float64(k) <= math.Ceil(u) {
			tail += w
		}
	}
	return min(1, 2*tail/total)
}

func nanos(x float64) string {
	switch {
	case x >= 1e9:
		return fmt.Sprintf("%.3g s", x/1e9)
	case x >= 1e6:
		return fmt.Sprintf("%.3g ms", x/1e6)
	case x >= 1e3:
		return fmt.Sprintf("%.3g µs", x/1e3)
	}
	return fmt.Sprintf("%.3g ns", x)
}

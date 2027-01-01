// Command memory measures what Go's regexp keeps and allocates. Build it with
// each engine's toolchain: scripts/memory.sh does so. It runs one case, named
// by its arguments, because each needs a fresh process.
package main

import (
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

func main() {
	switch os.Args[1] {
	case "many":
		many(os.Args[2], number(os.Args[3]), number(os.Args[4]), os.Args[5:])
	case "first":
		first()
	case "full":
		full()
	default:
		panic("unknown case")
	}
}

func number(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return n
}

func heap() (live, total uint64) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return m.HeapAlloc, m.TotalAlloc
}

func mb(n uint64) float64 { return float64(n) / (1 << 20) }

// many compiles n patterns, searches every text with each of them from every
// goroutine, and prints the memory in use then, and after each collection.
func many(source string, n, goroutines int, dirs []string) {
	var pats []string
	if source == "gitleaks" {
		pats = gitleaksPatterns()
		n = len(pats)
	} else {
		pats = generated(n)
	}
	var texts []string
	for _, d := range dirs {
		texts = append(texts, read(d, 1<<20)...)
	}
	var res []*regexp.Regexp
	for _, p := range pats {
		res = append(res, regexp.MustCompile(p))
	}
	runtime.GC()
	runtime.GC()
	before, total := heap()

	// The highest level is sampled, so that a run can be compared with the
	// 32 MB the plan allows.
	stop, done := make(chan bool), make(chan uint64)
	go func() {
		var top uint64
		for {
			select {
			case <-stop:
				done <- top
				return
			case <-time.After(5 * time.Millisecond):
				live, _ := heap()
				top = max(top, live)
			}
		}
	}()
	start := time.Now()
	var wg sync.WaitGroup
	for g := range goroutines {
		wg.Go(func() {
			for i := range res {
				re := res[(i+g*7)%len(res)]
				for j := g % len(texts); j < len(texts); j += max(1, goroutines/8) {
					re.MatchString(texts[j])
				}
			}
		})
	}
	wg.Wait()
	took := time.Since(start)
	stop <- true
	top := <-done
	_, end := heap()
	fmt.Printf("%s patterns %d goroutines %d: %.2f s, highest %.1f MB, allocated %.0f MB, kept after 0 to 3 collections",
		source, n, goroutines, took.Seconds(), mb(top-min(top, before)), mb(end-total))
	for i := range 4 {
		live, _ := heap()
		fmt.Printf(" %.1f", mb(live-min(live, before)))
		if i < 3 {
			runtime.GC()
			time.Sleep(20 * time.Millisecond) // for cleanups
		}
	}
	fmt.Println(" MB")
	runtime.KeepAlive(res)
}

// first prints what the first search of a new pattern costs, and the second.
func first() {
	text := strings.Repeat("the quick brown fox jumps over the lazy dog. ", 3)[:100]
	for _, p := range []string{`(?i)fox|dog`, `\w+\s\d+`, `[a-z]+@[a-z]+\.com`, `(?i)(?:key|token|secret)[\w-]{0,20}\s*[:=]\s*['"]?([0-9a-z]{20,40})`} {
		const n = 2000
		res := make([]*regexp.Regexp, n)
		for i := range res {
			res[i] = regexp.MustCompile(p)
		}
		runtime.GC()
		var took [2]time.Duration
		var bytes [2]uint64
		for i := range 2 {
			_, a := heap()
			start := time.Now()
			for _, re := range res {
				re.MatchString(text)
			}
			took[i] = time.Since(start) / n
			_, b := heap()
			bytes[i] = (b - a) / n
		}
		fmt.Printf("first search of %q in 100 bytes: %v and %d bytes, second %v and %d bytes\n", p, took[0], bytes[0], took[1], bytes[1])
	}
}

// full searches with a pattern that needs more states than the DFA allows.
func full() {
	r := rand.New(rand.NewPCG(1, 2))
	b := make([]byte, 1<<20)
	for i := range b {
		b[i] = "ab"[r.IntN(2)]
	}
	for _, c := range []struct {
		name, pat string
		size, n   int
	}{
		{"cache fills in one long text", `(a|b)*a(a|b){12}c`, 1 << 20, 3},
		{"cache fills over 8 KB texts", `(a|b)*a(a|b){12}c`, 8 << 10, 2000},
		{"cache does not fill", `(a|b)*a(a|b){6}c`, 1 << 20, 3},
	} {
		re := regexp.MustCompile(c.pat)
		text := string(b)
		runtime.GC()
		_, from := heap()
		start := time.Now()
		size := 0
		for i := range c.n {
			at := (i * c.size) % (len(text) - c.size + 1)
			re.MatchString(text[at : at+c.size])
			size += c.size
		}
		took := time.Since(start)
		live, to := heap()
		m := float64(size) / (1 << 20)
		fmt.Printf("%s: %.1f ms and %.2f MB allocated for each MB of text, %.1f MB in use at the end\n", c.name, took.Seconds()*1000/m, mb(to-from)/m, mb(live))
	}
}

// gitleaksPatterns reads the patterns of gitleaks' default rules.
func gitleaksPatterns() (l []string) {
	data, err := os.ReadFile(".cache/programs/gitleaks/config/gitleaks.toml")
	if err != nil {
		panic(err)
	}
	for _, m := range regexp.MustCompile(`(?m)^regex = '''(.*)'''$`).FindAllStringSubmatch(string(data), -1) {
		l = append(l, m[1])
	}
	return l
}

func generated(n int) (l []string) {
	r := rand.New(rand.NewPCG(3, 3))
	word := func() string {
		w := make([]byte, 4+r.IntN(5))
		for i := range w {
			w[i] = "abcdefghiklmnoprstu"[r.IntN(19)]
		}
		return string(w)
	}
	for i := range n {
		switch i % 3 {
		case 0:
			l = append(l, `\b`+word()+`_[0-9a-f]{`+fmt.Sprint(16+r.IntN(25))+`}\b`)
		case 1:
			l = append(l, `(?i)(?:`+word()+`|`+word()+`)[\w-]{0,20}\s*[:=]\s*['"]?([0-9a-z]{20,40})`)
		case 2:
			l = append(l, `[A-Z][a-z]+ `+word()+`$`)
		}
	}
	return l
}

// read returns the Go files in dir, up to size bytes.
func read(dir string, size int) (l []string) {
	filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || size <= 0 {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		size -= len(data)
		l = append(l, string(data))
		return nil
	})
	return l
}

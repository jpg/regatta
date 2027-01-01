//go:build ignore

// Fresh makes a benchmark for rebar from patterns that nobody has tuned an
// engine for: real ones from .NET's list, chosen at random, each on one of
// rebar's texts. Look only at the totals, or the set is of no further use.
//
// usage: go run rebar/fresh.go -seed N -n 120 REBAR > REBAR/benchmarks/definitions/fresh.toml
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	thirdparty "github.com/jpg/regatta/third_party"
)

func main() {
	seed := flag.Uint64("seed", 1, "seed")
	n := flag.Int("n", 120, "patterns")
	flag.Parse()
	data := thirdparty.DotNetPatterns
	var list []struct {
		Options int
		Pattern string
	}
	if err := json.Unmarshal(data[bytes.IndexByte(data, '['):], &list); err != nil {
		panic(err)
	}
	texts := []string{"opensubtitles/en-sampled.txt", "opensubtitles/ru-sampled.txt", "sherlock.txt", "wild/UnicodeData-15.0.0.txt", "wild/cpython-226484e4.py", "imported/mariomka.txt"}
	r := rand.New(rand.NewPCG(*seed, 0))
	seen := map[string]bool{}
	for made := 0; made < *n; {
		l := list[r.IntN(len(list))]
		file := texts[r.IntN(len(texts))]
		flags := ""
		for _, o := range []struct {
			bit  int
			flag string
		}{{1, "i"}, {2, "m"}, {16, "s"}} {
			if l.Options&o.bit != 0 {
				flags += o.flag
			}
		}
		pat := l.Pattern
		if flags != "" {
			pat = "(?" + flags + ")" + pat
		}
		re, err := regexp.Compile(pat)
		if err != nil || seen[pat] || strings.Contains(pat, "'''") || strings.ContainsAny(pat, "\r\x00") {
			continue
		}
		seen[pat] = true
		text, err := os.ReadFile(filepath.Join(flag.Arg(0), "benchmarks/haystacks", file))
		if err != nil {
			panic(err)
		}
		start := time.Now()
		count := len(re.FindAllIndex(text, -1))
		if time.Since(start) > 3*time.Second {
			fmt.Fprintln(os.Stderr, "left out, as Go takes over 3 s")
			continue
		}
		made++
		fmt.Printf("[[bench]]\nmodel = \"count\"\nname = \"p%03d\"\nregex = '''\n%s'''\nhaystack = { path = %q }\ncount = %d\nengines = ['go/regexp', 'go/regolar', 'rust/regex-current', 're2']\nanalysis = ''\n\n", made, pat, file, count)
	}
}

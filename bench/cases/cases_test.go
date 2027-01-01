// Package cases times what a new engine may make slower, and what Go's own
// benchmarks leave out.
package cases

import (
	"fmt"
	"math/rand/v2"
	"regexp"
	"strings"
	"testing"
)

// patterns are of the kinds public programs use, by the matcher Go gives them.
var patterns = []struct{ name, pat, hit string }{
	{"Literal", `connection refused`, "connection refused"},
	{"OnePass", `^(\w+)://([^/:]+)(:\d+)?(/.*)?$`, "https://example.org:8080/a/b"},
	{"Date", `(\d{4})-(\d{2})-(\d{2})`, "2026-12-31"},
	{"Email", `[\w.+-]+@[\w-]+\.[\w.-]+`, "someone@example.org"},
	{"FoldWord", `(?i)\b(?:error|warning|failed)\b`, "Failed"},
	{"KeyValue", `(?i)(?:key|token|secret)['"]?\s{0,3}[:=]\s{0,3}['"]?([0-9a-z]{16,40})`, `Token = "0123456789abcdef0123"`},
	{"Unicode", `\p{Lu}\p{Ll}+`, "Élan"},
	{"WordList", `(?:january|february|march|april|may|june|july|august|september|october|november|december)`, "october"},
}

const filler = "the build ran on a small machine and took some time, then it stopped with no output; "

// around returns n bytes with hit in the middle.
func around(hit string, n int) string {
	pad := strings.Repeat(filler, n/len(filler)+1)
	left := (n - len(hit)) / 2
	return pad[:left] + hit + pad[:n-len(hit)-left]
}

func BenchmarkCompile(b *testing.B) {
	for _, p := range patterns {
		b.Run(p.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				regexp.MustCompile(p.pat)
			}
		})
	}
}

// BenchmarkCompileAndSearch compiles a pattern and searches 100 bytes once.
func BenchmarkCompileAndSearch(b *testing.B) {
	for _, p := range patterns {
		text := around(p.hit, 100)
		b.Run(p.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				regexp.MustCompile(p.pat).MatchString(text)
			}
		})
	}
}

// BenchmarkFirstSearch times the first search of each of 100 new Regexps.
func BenchmarkFirstSearch(b *testing.B) {
	for _, p := range patterns {
		text := around(p.hit, 1000)
		b.Run(p.name, func(b *testing.B) {
			res := make([]*regexp.Regexp, 100)
			for range b.N {
				b.StopTimer()
				for i := range res {
					res[i] = regexp.MustCompile(p.pat)
				}
				b.StartTimer()
				for _, re := range res {
					re.MatchString(text)
				}
			}
		})
	}
}

func BenchmarkSearch(b *testing.B) {
	for _, p := range patterns {
		for _, n := range []int{100, 10_000} {
			for _, hit := range []string{p.hit, ""} {
				name := "hit"
				if hit == "" {
					name = "miss"
				}
				text := around(hit, n)
				re := regexp.MustCompile(p.pat)
				b.Run(fmt.Sprintf("%s/%d/%s", p.name, n, name), func(b *testing.B) {
					b.SetBytes(int64(n))
					for b.Loop() {
						re.FindStringSubmatchIndex(text)
					}
				})
			}
		}
	}
}

// Common words, written for this file.
var languages = []struct{ name, text string }{
	{"French", "le café était fermé, mais la forêt près du château où l'élève a passé l'été est très belle; "},
	{"Russian", "сегодня утром поезд пришёл вовремя, и мы пошли пешком через старый город к реке; "},
	{"Japanese", "今日は朝から雨が降っていたので、駅の近くの店でコーヒーを飲みながら本を読みました。"},
}

func BenchmarkNotASCII(b *testing.B) {
	for _, l := range languages {
		text := strings.Repeat(l.text, 10_000/len(l.text)+1)
		for _, p := range []struct{ name, pat string }{
			{"Words", `\p{L}+`},
			{"Dot", `(?m)^.*zz.*$`},
			{"FoldMiss", `(?i)\b(?:été|город|error)x`},
			{"Class", `[^\x00-\x7F]{3}x`},
			{"ASCIIMiss", `[a-z]+\d+@`},
		} {
			re := regexp.MustCompile(p.pat)
			b.Run(l.name+"/"+p.name, func(b *testing.B) {
				b.SetBytes(int64(len(text)))
				for b.Loop() {
					re.FindAllStringIndex(text, -1)
				}
			})
		}
	}
}

// BenchmarkManyStates has patterns whose DFA has thousands of states or more,
// so a cache of states fills up.
func BenchmarkManyStates(b *testing.B) {
	r := rand.New(rand.NewPCG(1, 1))
	ab := make([]byte, 20_000)
	for i := range ab {
		ab[i] = "ab"[r.IntN(2)]
	}
	for _, p := range []struct{ name, pat string }{
		{"Tail12", `[ab]*a[ab]{12}c`},
		{"Tail20", `a[ab]{20}c`},
		{"Counted", `(?:a[ab]{1,30}){3}c`},
		{"Words", `(?:\w{3,20}[ab]){2}\d`},
	} {
		re := regexp.MustCompile(p.pat)
		b.Run(p.name, func(b *testing.B) {
			b.SetBytes(int64(len(ab)))
			for b.Loop() {
				re.Match(ab)
			}
		})
	}
}

// BenchmarkDenseMatches has a match every few bytes, so that starting a search
// costs more than searching.
//
// At 10,000 bytes Go's times vary by a tenth or more from run to run, whether
// or not the matches are kept. At 1,000 they are steady.
func BenchmarkDenseMatches(b *testing.B) {
	for _, size := range []int{1000, 10_000} {
		text := strings.Repeat(filler, size/len(filler)+1)
		run := func(name, pat string, f func(re *regexp.Regexp)) {
			re := regexp.MustCompile(pat)
			b.Run(fmt.Sprintf("%s/%d", name, size), func(b *testing.B) {
				b.SetBytes(int64(len(text)))
				for b.Loop() {
					f(re)
				}
			})
		}
		all := func(re *regexp.Regexp) { re.FindAllStringIndex(text, -1) }
		run("Letter", `[a-z]`, all)
		run("Word", `\w+`, all)
		run("Space", ` `, all)
		run("Empty", ``, all)
		run("Boundary", `\b`, all)
		run("Pair", `(\w)(\w)`, all)
		run("Replace", `(\w+) (\w+)`, func(re *regexp.Regexp) { re.ReplaceAllString(text, "$2 $1") })
	}
}

// BenchmarkInTurn uses 222 patterns one after another on short texts, as
// secret scanners and mail filters do, so that no pattern stays in the CPU's
// caches.
func BenchmarkInTurn(b *testing.B) {
	r := rand.New(rand.NewPCG(2, 2))
	word := func() string {
		w := make([]byte, 4+r.IntN(5))
		for i := range w {
			w[i] = "abcdefghiklmnoprstu"[r.IntN(19)]
		}
		return string(w)
	}
	var res []*regexp.Regexp
	for i := range 222 {
		var pat string
		switch i % 4 {
		case 0:
			pat = `\b` + word() + `_[0-9a-f]{` + fmt.Sprint(16+r.IntN(25)) + `}\b`
		case 1:
			pat = `(?i)(?:` + word() + `|` + word() + `)[\w-]{0,20}\s*[:=]\s*['"]?([0-9a-z]{20,40})`
		case 2:
			pat = `(?:` + word() + `|` + word() + `|` + word() + `)\d+`
		case 3:
			pat = `[A-Z][a-z]+ ` + word() + `$`
		}
		res = append(res, regexp.MustCompile(pat))
	}
	for _, n := range []int{100, 1000} {
		text := around("Token: none", n)
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			b.SetBytes(int64(222 * n))
			for b.Loop() {
				for _, re := range res {
					re.MatchString(text)
				}
			}
		})
	}
}

// BenchmarkLarge has lists of words with thousands of instructions, up to sizes
// that a cache of states may have no memory for. Then a search must not pay to
// find that out each time.
func BenchmarkLarge(b *testing.B) {
	r := rand.New(rand.NewPCG(3, 3))
	words := make([]string, 5000)
	for i := range words {
		w := make([]byte, 6+r.IntN(5))
		for k := range w {
			w[k] = byte('a' + r.IntN(26))
		}
		words[i] = string(w)
	}
	for _, n := range []int{1000, 3000, 5000} {
		list := "(?:" + strings.Join(words[:n], "|") + ")"
		for _, p := range []struct{ name, pat string }{
			{"Prefix", "id=" + list},
			{"Words", `\b` + list + `\b`},
		} {
			re := regexp.MustCompile(p.pat)
			for _, size := range []int{100, 4000} {
				text := around("", size)
				name := fmt.Sprintf("%d/%s/%d", n, p.name, size)
				b.Run(name, func(b *testing.B) {
					for b.Loop() {
						re.MatchString(text)
					}
				})
				if p.name == "Prefix" {
					b.Run(name+"/Together", func(b *testing.B) {
						b.RunParallel(func(pb *testing.PB) {
							for pb.Next() {
								re.MatchString(text)
							}
						})
					})
				}
			}
		}
	}
}

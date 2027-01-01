package cases

import (
	"fmt"
	"math/rand/v2"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
)

// BenchmarkLargeInTurn is BenchmarkInTurn with lists of words, as in a program
// that holds each text against many lists. An engine that keeps a cache of
// states for each pattern may not have room for all of them. Then it must not
// drop, for each search, the one that it needs again soonest. With Prefix Go
// sees at once that there is no match, so any work for a cache shows. With Words
// Go has to work, so a cache is worth something, also to a part of the patterns.
func BenchmarkLargeInTurn(b *testing.B) {
	// A digit ends each word, so that none is on a list.
	text := strings.Repeat("none1 of2 these3 words4 stands5 on6 any7 of8 the9 lists0 ", 80)[:4096]
	for _, c := range []struct{ patterns, words int }{{60, 30}, {200, 30}, {60, 100}, {20, 300}, {5, 1000}} {
		for _, k := range []struct{ name, pat string }{{"Prefix", "id=(?:%s)"}, {"Words", `\b(?:%s)\b`}} {
			r := rand.New(rand.NewPCG(1, 2))
			rules := make([]*regexp.Regexp, c.patterns)
			for i := range rules {
				words := make([]string, c.words)
				for j := range words {
					w := make([]byte, 3+r.IntN(6))
					for l := range w {
						w[l] = byte('a' + r.IntN(26))
					}
					words[j] = string(w)
				}
				rules[i] = regexp.MustCompile(fmt.Sprintf(k.pat, strings.Join(words, "|")))
			}
			name := fmt.Sprintf("%dx%d/%s", c.patterns, c.words, k.name)
			b.Run(name, func(b *testing.B) {
				for i := 0; b.Loop(); i++ {
					rules[i%len(rules)].MatchString(text)
				}
			})
			b.Run(name+"/Together", func(b *testing.B) {
				var first atomic.Int64
				b.RunParallel(func(pb *testing.PB) {
					for i := int(first.Add(7)); pb.Next(); i++ {
						rules[i%len(rules)].MatchString(text)
					}
				})
			})
		}
	}
}

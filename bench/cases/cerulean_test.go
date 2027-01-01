package cases

// The Cerulean cases are like the patterns and texts of a job site of that name.
// They are made up from common words, with nothing copied from the site.

import (
	"fmt"
	"math/rand/v2"
	"regexp"
	"strings"
	"testing"
)

var words = strings.Fields("the and of to in with for on a our your team store client service product manage support ensure daily sales stock report train plan lead develop build maintain review customer standards process system project quality experience strong skills ability work environment flexible hours week month pay benefits annual base range position full time part degree years minimum required preferred knowledge language written spoken")

func text(r *rand.Rand, n int, html bool, digits int) string {
	var b strings.Builder
	for b.Len() < n {
		if html && r.IntN(14) == 0 {
			b.WriteString([]string{"<p style=\"margin:0;font-size:14px\">", "</p>", "<ul>", "</ul>", "<li>", "</li>", "<br/>", "<span class=\"x\">", "</span>", "<strong>", "</strong>"}[r.IntN(11)])
		}
		if r.IntN(1000) < digits {
			fmt.Fprintf(&b, "%d ", r.IntN(5000))
			continue
		}
		b.WriteString(words[r.IntN(len(words))])
		b.WriteString([]string{" ", " ", " ", " ", " ", " ", ", ", ". "}[r.IntN(8)])
	}
	return b.String()[:n]
}

type tc struct {
	name, pat string
	n         int
	html      bool
	op        func(*regexp.Regexp, string)
}

func alt(prefixes, mids, units []string) string {
	var out []string
	for _, p := range prefixes {
		out = append(out, `\b`+p+`\b(?:[ \t]+(?:base|gross|net|starting)){0,3}(?:[ \t]+(?:pay|salary|wage|rate|range)){1,2}`)
	}
	for _, u := range units {
		out = append(out, `\p{Sc}[ \t]*\d[\d.,]*(?:[ \t]*[-–][ \t]*\p{Sc}?[ \t]*\d[\d.,]*)?[ \t]*(?:/|per|an|a)[ \t]*`+u+`\b`)
	}
	for _, m := range mids {
		out = append(out, `\b(?:pay|salary|wage|compensation)\b[^.\n]{0,40}\b`+m+`\b`)
	}
	return `(?i)(?:` + strings.Join(out, "|") + `)`
}

var match = func(re *regexp.Regexp, s string) { re.MatchString(s) }
var repl = func(re *regexp.Regexp, s string) { re.ReplaceAllString(s, " ") }
var all = func(re *regexp.Regexp, s string) { re.FindAllStringIndex(s, -1) }

var cases = []tc{
	{"big-alternation-NFA", alt([]string{"hourly", "daily", "weekly", "monthly", "yearly", "annual"}, []string{"hour", "day", "week", "month", "year"}, []string{"hour", "hr", "h", "day", "week", "month", "year"}), 4200, false, match},
	{"phrase-battery-reject", `(?i)\bthe (?:job )?(?:page|notice|bulletin|entry|sheet|feed)\b|\bthe (?:sample )?record (?:also )?(?:says|shows|holds|names)\b|\bnot (?:clearly |fully )?(?:shown|named|held|kept|known)\b|\bno (?:date|price|name|colour) (?:is|was) (?:shown|named|held)\b`, 390, false, all},
	{"digit-led", `\b(\d{1,2})(?:[:.h]\d{2})?\s?(?:pm|p\.m\.)`, 3200, false, all},
	{"currency-led", `(\p{Sc}[ \t]*\d{1,3})[ \t]+((?:,\d{3})+\.\d{2})\b`, 3200, false, repl},
	{"html-tags", `(?s)<[^>]*>`, 4150, true, repl},
	{"style-attribute", `\s+style=(?:"[^"]*"|'[^']*')`, 4900, true, repl},
	{"letters", `[\p{L}]+`, 1500, false, all},
	{"title-word-battery", `\b(?:shoes?|boots|sandals|trainers|footwear|slippers|clogs)\b`, 27, false, match},
	{"user-agent-words", `bot|crawl|spider|headless|python|curl|wget|java/|okhttp|axios|scrapy|httpclient|preview|monitor|scan`, 108, false, match},
}

func BenchmarkCerulean(b *testing.B) {
	for _, c := range cases {
		re := regexp.MustCompile(c.pat)
		r := rand.New(rand.NewPCG(1, 2))
		var in []string
		for range 64 {
			in = append(in, text(r, c.n, c.html, 25))
		}
		b.Run(c.name, func(b *testing.B) {
			b.SetBytes(int64(c.n))
			i := 0
			for b.Loop() {
				c.op(re, in[i&63])
				i++
			}
			b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N)/float64(c.n), "ns/B")
		})
	}
}

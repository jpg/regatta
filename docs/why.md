# Why I built Regatta

By John Philip Green, 2 January 2027

I have a dream that Go could have world class regex performance. This dream has been shared by many, for over a
decade. [Here's who tried, and how far they got](https://github.com/jpg/regolar/blob/main/docs/why.md)

So it's not for lack of ideas, or of speed. I think what's missing is **trust**. In December
[Vale](https://github.com/errata-ai/vale/releases/tag/v3.33.1), a popular linter for prose, tried
[coregex](https://github.com/coregx/coregex) and [took it out 17 days
later](https://github.com/vale-cli/vale/commit/9f6492d976c4e3cf7a3961fe60ae177c8d3f3f11), because it could miss a
match

It seems to me like the first thing we need is an airtight correctness check. However fast an engine is, nobody should
switch to it if they can't count on its answers

So I built Regatta. It makes up patterns and texts, runs them through the new engine and through Go's current regexp,
and compares every answer of every method, down to nil against an empty slice. One difference is a failure, unless it
comes from the bug in Go below

## The best ideas of 25 others

I looked at how about 25 other projects test theirs, and added the best ideas:

- **RE2:** try every small pattern on every small text. That's 95,912 patterns and 5.2 million pairs
- **.NET:** use real patterns. It collected 18,964 of them from published packages, and I added a list from public Go
  code
- **V8:** report what a run never reached, so you know what it didn't test
- **Rust:** keep every failure, and try the old ones first in every run
- **AT&T, PCRE2, ICU and Python:** borrow their hard cases, 5,300 patterns with 10,400 texts
- **[A study from 2022](https://www.usenix.org/conference/usenixsecurity22/presentation/turonova):** build texts that
  blow up a DFA, with repeats of up to 1,000

## And who checks the checker?

I planted 90 mistakes in copies of Go's regexp. 53 of them get past Go's own tests. Regatta caught 80 at first. I'm up
to [174 now](../faults/README.md), some of them in [Alexandre Daubois's lazy
DFA](https://go-review.googlesource.com/c/go/+/848107) and in [Regolar](https://github.com/jpg/regolar), and it
catches them all

Is it airtight? Not quite. A mistake that shows in very few cases can still slip through, and it only looks where I
thought of looking

## It already found a bug in Go

Regatta in fact found a bug in Go's current regexp library, it is that rigorous:

```go
regexp.MustCompile(`^\x{DC04}$`).MatchString("\ufffd") // true
regexp.MustCompile(`\x{DC04}`).MatchString("\ufffd")   // false
```

Both should be false. `\x{DC04}` is half of a UTF-16 pair, which valid text never holds. For some patterns that start
with `^`, Go takes a fast path that mixes it up with `\ufffd`, the character that stands in for broken text. It's a
small bug, and [here's everything I know about it](go-surrogate-prefix.md)

Regatta found mistakes in coregex and [Grafana's fork](https://github.com/grafana/regexp) too, and in early versions
of my own engine

```go
// coregex v0.12.30 misses this error, and the second line crashes it
coregex.MustCompile(`(?i)\b(error|fatal)\b`).MatchString("12:04:05 error: disk full")
coregex.Compile(`([^\S\s])`)

// Grafana's fork, at 92b3ad5, doesn't find this one
regexp.MustCompile(`(?i)straße`).MatchString("STRAẞE")
```

## Then the benchmarks

With Regatta on hand for correctness, the next thing we need is benchmarks.
[rebar](https://github.com/BurntSushi/rebar) is nearly perfect for that. It's by Andrew Gallant, who wrote Rust's
regex. It can run the same searches on Go, Rust, RE2, PCRE2 and more, and check their answers too

I added a few things, and they're in this repo too:

- **120 patterns nobody tuned for**, drawn at random from .NET's list. Everyone looks good on benchmarks they've seen
  before
- **238 benchmarks against Go**, its own among them, to catch anything that gets slower
- **Whole programs:** gitleaks, Coraza with the OWASP rules, and GoAWK

The timing script gets tested too. It has to find no difference between Go and itself, and it has to notice when I
slow Go down by 5%

## Iterate together

Now we can collectively iterate. I made a start with [Regolar](https://github.com/jpg/regolar), a drop-in replacement
for regexp. The goal is to get it into Go itself, one change at a time

I can't do this alone. If you're working on a regex engine for Go, please [put it through
Regatta](your-own-engine.md). It takes one short file. If a pattern ever gave you a wrong answer, please open an issue
with it. If you have no time for that, but want a better Go, emotional support is welcome during what may be a long
road ahead

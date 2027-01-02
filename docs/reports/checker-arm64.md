# The checker: how it was tested, and what it found

31 December 2026, on an Apple M1 Max (10 cores, 64 GB, macOS 27.3.1) with Go 1.27.5, at commit 94106f6 unless a row says otherwise. The final runs, on the Mac and on Intel Linux, are at 4bf80c1.
Raw output is in [data/checker-arm64-2026-12-31](data/checker-arm64-2026-12-31).

## In short

- **Go agrees with itself.** Its matchers, each forced in turn, gave the same answers over 1 billion cases on the Mac, and again over 1 billion on Intel Linux. Later runs, on more kinds of patterns, found [one rare bug](../go-surrogate-prefix.md).
- **Go 1.28's release candidate gives the same answers as Go 1.27.5** over 113 million cases.
- **The checker finds planted faults, but it did not find all of them at first.** It found 44 of the first 50. After the gaps were closed, it found 19 of 20 fresh ones, and then 17 of 20 harder ones, eight of which need long texts. It now finds all 90, but every set has been used to improve it, so the fair figures are the first runs: 80 of 90.
- **All five known faults are found**, three of them in Grafana's fork and one in Coregex as published.
- **To judge a new engine, make both runs:** `check run` and `check run -long`. Some faults show only on long texts.

## Part 1: Go's own tests through every matcher

`REGEXP_FORCE=<matcher> go test -count=1 ./hooked/regexp` at a2ec7af. All pass. A matcher that cannot run a pattern hands it to Go's normal choice, and that is counted.

| Forced | Searches by one-pass | By the backtracker | By the NFA | Handed on |
|---|---|---|---|---|
| Nothing | 19,917,750 | 17,929,342 | 177 | |
| One-pass | 22,743,918 | | | 18,899,079 |
| Backtracker | | 41,642,809 | | 188 |
| NFA | | | 41,642,997 | 0 |

Left alone, Go's tests reach the NFA only 177 times, so they say little about it unless it is forced.

## Part 2: random checking

A case is one result of one method, compared with the frozen copy for one engine. It covers every method of `Regexp` and the package's functions, in Perl, leftmost-longest and POSIX modes. Patterns are generated, taken from Go's and Rust's tests, or changed from those. Each batch then repeats calls in random order across patterns, and from 8 goroutines at once.

| Run | Cases | Differences |
|---|---|---|
| Go's five modes, `check run -engines go -seed 100 -cases 1000000000` (201 s) | 1,000,123,225 | 0 |
| Go's five modes at 4bf80c1, `-seed 300 -cases 1000000000` (260 s) | 1,000,121,480 | 0 |
| The same with long texts, `-long -seed 300 -for 2m` | 9,169,020 | 0 |
| Intel Linux at 4bf80c1, `-seed 1000 -cases 1000000000 -hang 2m` (576 s) | 1,000,046,050 | 0 |
| The same with long texts, `-long -seed 1000 -for 5m -hang 2m` | 9,308,555 | 0 |
| Go's five modes with the race detector, 40 s | 4,422,685 | 0, and no race |
| Go 1.27.5's standard library, 40 s | 110,503,521 | 0 |
| Go 1.28rc1's regexp in a copy of the 1.27.5 toolchain, 40 s | 112,662,007 | 0 |
| Go's five modes with 26,852 patterns from public Go code (2017), 20 s, at a2ec7af | 67,795,680 | 0 |
| Grafana's fork, 92b3ad5, 20 s | 80,531,180 | 187,604 |
| Coregex v0.12.30, 20 s | 9,749,914 | 90,827, at least 40,301 of them only nil against empty |

Long texts are 600 bytes to 256 KB, with sizes and match places near powers of two, and often one very long line. The Intel machine was a Linux container on a Xeon at 2.10 GHz with 4 virtual CPUs; its figures are [copied from a summary](data/checker-amd64-2026-12-31/intel.txt).

Go 1.28's new iterator methods are not covered, because Go 1.27.5 has nothing to compare them with. The race, growth and two standard-library runs were made at 9b85794, just before letters with more than two case forms were added.

**Growth and memory** (`check growth`, 8 s for each engine, texts of 500 to 4,000 bytes)

| Engine | Patterns compared | Grow faster than Go | Memory kept per used pattern |
|---|---|---|---|
| Go's five modes | 13,867 to 16,961 each | 0 | 1.7 KB |
| Grafana's fork | 6,744 | 0 | 1.6 KB |
| Coregex | 741 | 3, all with the square of the length | 161 KB |

## Part 3: does it find faults?

The planted faults were written without sight of the checker's code, five of each of ten kinds, then two of each, then two of each again. Each is a small, believable mistake in Go's regexp. 53 of the 90 pass Go's own tests. A run stops after 60 million cases, about 25 seconds. If nothing is found, a run with long texts follows, for up to three minutes.

| Set | First run | Now |
|---|---|---|
| First 50 | 44 | 50, also with seeds 2 and 3 |
| Fresh 20, written after the gaps were closed | 19 | 20 |
| Third 20, eight of them needing long texts | 17, with all eight long ones | 20, also with seed 2 |
| The copy without a fault | passes | passes |

At 4bf80c1, half of the first set and Rust's old fault are found within 24,935 cases, well under a second. The slowest of those 51 took 6.6 million cases, and the slowest of the second set 10 million, about 7 seconds. In the third set, four faults were found only by the long run, 41 to 72 seconds from the start.

**What the misses showed**

| Missed | Gap | Change |
|---|---|---|
| 13, 24 | Replacement templates came from a short fixed list | Random templates, many malformed |
| 40 | `MustCompile`, `MustCompilePOSIX`, `UnmarshalText` and the package's match functions were never called | All are called |
| 06 | Alternatives rarely began alike | Some now share a random start |
| 34 | A literal start was rarely followed by a boundary | Its own pattern shape |
| 26 | The list of letters had an ordinary K in place of the Kelvin sign | Fixed |
| 62 | No letters with four case forms, such as theta | Every letter with more than two forms is included |
| 72 | Classes with very wide ranges were tried only at their ends | Characters from anywhere in the range, and random wide classes |
| 86 | `UnmarshalText` was only called on a new `Regexp` | Also on one already in use |
| 88 | `Longest` was only called before the first search | Also after searches, and `Copy` is now checked |

**Found by luck.** Repeats showed that 55, 79 and 83 were found on some runs and missed on others. The generator made too few patterns with ten groups or more, too few long lines, and too few non-ASCII words near block boundaries. It now makes more. Each was then found with every seed tried, three or four for each.

**The five known faults**

| Fault | Result |
|---|---|
| Rust's wrong start, fixed in regex 1.13.1 | The same reasoning, planted in Go's copy: found after 914,350 cases on its first run. `.abb\|b` on `zabb` gives 2 to 3, where 0 to 4 is right |
| Grafana's fork: a letter whose other case is longer (k) | Confirmed. `(?i)kelvin` does not match a word that starts with the Kelvin sign, and `(?i)straße` does not match `STRAẞE` |
| The same with the long s | Confirmed. `(?i)pass` does not match `paſs` |
| Grafana's fork: long lists | Confirmed. `c\|kb\|bs\|f\|bs\|k\|dc\|k\|bt\|fo\|k\|kp\|b\|bd\|e\|dk\|cd\|c\|kd\|d\|bk` on `bk` must match `b`, and matches `bk`. The fork sorts alternatives by a comparison that is not an order (`b` equals both `bd` and `bk`, which differ). The faults found had more than 20 alternatives |
| Coregex: missed words | Confirmed. `(?m)\b(?:in order\|in order\|to\|foo\|setup)\b` on `_  9" )to" ab clogin"(x-y. ` must match, and does not. We ran the random test that the Vale project wrote when it dropped Coregex, with 20 seeds: 755 of 120,000 answers were wrong, some missed and some false. The two fixed examples in that test are answered correctly here, and on Linux amd64 for the one tried there, so those two are not reproduced |

Coregex differs in other ways too: offsets from a reader are wrong after invalid UTF-8, and some answers change after earlier searches. For `(?i)\b(error|fatal)\b` on `12:04:05 error: disk full`, `MatchString` says false, though `FindString` finds `error`. It also crashes on a class that nothing matches beside a group, such as `([^\S\s])` or `[^\S\s]()`: `Compile` and `MustCompile` of v0.12.30 panic with "index out of range", where Go compiles the pattern. Random cases seldom make such a pattern. This repeats it:

```
bin/check one -engine coregex -mode perl -method '' -pattern '([^\S\s])' -text ''
```

None of this had been reported to the projects when this was written.

## What is open

- **Linux timings** on Intel, AMD and Graviton.
- **Luck.** A fault that shows in very few cases can still be missed by one run. Use several seeds for a new engine.
- **Faults it could still miss:** those that need texts over 256 KB or very large patterns ([both added since](reach-arm64.md)), or a rare timing between goroutines. The planted faults are mistakes in Go's present design. A new engine can fail in ways of its own, such as a DFA whose cache fills, so it should bring its own planted faults.
- **One false alarm, fixed.** A run stopped on a supposed hang. It was a slow pattern whose whole turn took over 30 seconds, not one stuck call. The checker now times each call.

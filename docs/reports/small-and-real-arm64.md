# Every small case, and real patterns

1 January 2027, on an Apple M1 Max (10 cores, 64 GB, macOS 27.3) with Go 1.27.5, at commit 7091f80. Regolar is part two, 215f4e3. Raw output is in [data/small-and-real-arm64-2027-01-01](data/small-and-real-arm64-2027-01-01).

## In short

- **Regatta can now go through two complete lists.** `check run -small` takes RE2's list of small cases, every pattern on every small text of its group. `check run -real` takes the patterns in .NET's list from published packages, which is now in this repository, and those in the 2017 list from public Go code, which a script fetches.
- **Regolar gave Go's answer every time,** in all five forms: 523 million cases on the small list and 104 million on the real patterns.
- **It is quick.** With Regolar the small list took 89 seconds and the real patterns 55, on four of the Mac's processors while other checks ran.
- **The lists find planted faults, but not all of them.** Of the 28 in Regolar, the small cases alone find 19 and the real patterns alone 26. Random runs find all 28, so the lists come on top of them and replace nothing.
- **Ordinary runs are as they were.** The same seed still gives the same cases.

## What a run does

| | Small cases | Real patterns |
|---|---|---|
| Patterns | 107,012. Go accepts 95,912, and the others use `\C`, which Go does not have | 16,638 from .NET, of which Go accepts 14,602, and 30,952 from Go code, of which it accepts 29,625 |
| Each is tried | as it is and for the whole text, for the first match and for the longest | in all three modes: Perl, leftmost-longest and POSIX |
| Texts | All those of its group, which makes 5.2 million pairs, and 20.8 million in the four ways | 10 that Regatta makes from the pattern |
| Calls on each text | With groups, with places only, with neither, all matches, and one method picked at random | 10 methods picked at random, then again in random order and from 8 goroutines |

For the small cases Go's own tests compare Go's answers with RE2's written ones, so this compares Regolar with those too.

.NET's list has 18,964 entries. They become 16,638 patterns, because many differ only in options that Go does not have. The options for case, lines and dots became `(?i)`, `(?m)` and `(?s)`. The Go list has 26,852 entries. Those with doubled backslashes are taken in both readings, because the list does not say which was meant. Together the two lists hold 43,585 different patterns that Go accepts.

## Answers

| Engine | Small cases | Real patterns | Differences |
|---|---|---|---|
| Regolar as written | 105 million | 21 million | 0 |
| Its four forced forms | 418 million | 83 million | 0 |
| Go's matchers, in five modes | 523 million | 104 million | 0 |
| CL 848107, in four forms | 418 million | 83 million | 0 |
| Part three of Regolar, 61f248a, in five forms and with two seeds | not run here | 209 million | 0 |

**How often Regolar's DFAs took part**

| | Small cases | Real patterns |
|---|---|---|
| As written | 0.7% of searches | 5% |
| With every search sent to the DFAs | 50% | 39% |

The other half of the small cases ask for the longest match, and Regolar leaves those to Go's matchers. So do two thirds of the real patterns, which are tried in the longest and POSIX modes too.

## Planted faults

`check faults` with `-small` or `-real` uses one list and nothing else. The 28 in Regolar fit only its first two versions, so they are no longer in `faults/`. Those of `candidate-1` took their place.

| Faults | Small cases alone | Real patterns alone |
|---|---|---|
| Part one's 14 | 10 | 14 |
| Part two's 14 | 9 | 12 |
| Four published ones, in Grafana's fork and Coregex | 0 | 3 |
| The copy without a fault | passes | passes |

- **Every fault that the small cases found, the real patterns found too.**
- **Neither found two of part two's:** 01, which loses the order of preference around `\b`, and 14, which mixes up two runes with the same last 16 bits.
- **The small cases missed seven more.** Two need long texts, two need letters in other cases or outside ASCII, one needs `(?m)`, and two need `\b` or `\B` inside a larger pattern.
- **This trial cannot show what the lists add,** because random runs had found all 28 before. What they add is that nothing on them is left to chance.

## What this does not show

- **Little about the engine as written on small cases.** It leaves texts under 16 bytes to Go's matchers, so the evidence for its DFAs there comes from the forced forms.
- **The real patterns do not come with real texts.** Regatta makes the texts.
- **Large sizes.** Small cases are small, and few real patterns have long repeats.

## Also changed

A call is now taken for a hang after a number of ticks. Before, a run that had been paused was reported as a hang, because the clock went on.

## To repeat it

```
scripts/get-public-patterns.sh
go build -o bin/check ./cmd/check
bin/check run -small -engines regolar
bin/check run -real -patterns .cache/github-regexp.csv -engines regolar
bin/check faults -dir faults/candidate-1 -engines regolar -small
bin/check faults -dir faults/candidate-1 -engines regolar -real -patterns .cache/github-regexp.csv -long 60s
```

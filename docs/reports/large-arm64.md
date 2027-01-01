# Very large patterns

1 January 2027, on an Apple M1 Max (10 cores, 64 GB, macOS 27.3) with Go 1.27.5. Three versions of Regolar were tried: part two (215f4e3), part three (762b2de), which was not finished, and a trial version after it (a0e37be). All are older than the version in `engine/`. Raw output is in [data/large-arm64-2027-01-01](data/large-arm64-2027-01-01).

## In short

- **Regatta now tries patterns that are large in three ways:** repeats up to Go's limit of 1,000, lists of up to 12,000 words, and thousands of kinds of character. `check run -large` compares the answers, and `check cost` the time and memory.
- **Regolar gave Go's answer every time,** in all five forms: 624,000 cases with part two and 1.26 million with the trial version.
- **Part two was far slower than Go in two cases.** A single list of 3,000 words or more could take over 2,000 times as long on a short text. Many lists used in turn could take 800 times as long, because each search made a DFA and dropped one that was needed soon after.
- **The trial version is level with Go on both.** Its worst case here takes 8 times as long, a long repeat among 60 patterns used in turn.
- **The large patterns find what other runs miss.** Of 7 planted faults that take a large size to show, they find 6, and 3 of those are found by nothing else that Regatta had. `check cost` finds all 5 that only cost time or memory.
- **Ordinary runs are as they were.** The same seed still gives the same cases.

## What a run does

| Kind of pattern | How large | What it strains |
|---|---|---|
| Long repeats | `{n}`, `{n,}`, `{0,n}` and `{1,n}` with n up to 1,000, also one repeat inside another | The number of states |
| Long lists | 50 to 5,000 words, and 12,000 in about one list of 20, with 2 to 3,000 different letters. One list in 6 has each word in a group of its own, and then at most 500 words | The threads in each state, and numbers over 65,536 |
| Many kinds of character | 50 to 2,000 classes of up to 16 characters, in ASCII and in four other blocks, as a list or one after the other | The width of the table |

In a sample of 400, the largest had 128,165 instructions, another 3,001 kinds of character, and another 11,899 threads at the start.

**Two texts in three are hard for a DFA.** Up to four characters are tried for each place. The one is taken that leads to a set of threads not met before, and among those to the largest. This is the method of a [2022 study](https://www.usenix.org/conference/usenixsecurity22/presentation/turonova) of such engines. Most of these texts also have a match in them, or nearly one.

| Pattern | Characters | States, hard text | States, random text |
|---|---|---|---|
| `(?:a\|b)*a[ab]{12}c` | 2,000 | 1,362 | 63 |
| `a.{500}c` | 1,030 | 1,029 | 271 |
| `(?i)(?:one\|two\|three\|thirteen)[a-z]{40}!` | 2,000 | 1,461 | 7 |

Each pattern gets 4 texts, most of them under 5,000 characters, 3 methods for each and then repeats from 8 goroutines. That is less than in other runs, because one search can take milliseconds.

## Answers

| Engine | Patterns | Cases | Differences |
|---|---|---|---|
| Regolar, part two, in five forms | 4,800 | 624,280 | 0 |
| Regolar, trial version, in five forms | 9,600 | 1,260,830 | 0 |
| Go's matchers, in five modes | 4,800 | 634,535 | 0 |
| CL 848107, in four forms | 4,800 | 497,636 | 0 |

**The patterns do strain the DFA.** In an earlier run with long texts, part two's DFA gave up in 1 of every 3.3 million searches that it took on. Here it gave up in 1 of 28.

## Time and memory

`check cost` times searches with the patterns of `-large` against Go, and looks at what they allocate. It takes one pattern alone, in use or compiled for each search, from one goroutine or eight, on up to 64 different texts. Then it takes 60 patterns in turn from eight goroutines, which need more room than Regolar allows itself, and goes through them 15 times after a first time that does not count. Anything over three times Go's time is reported, if three measurements agree. That is a line for finding faults and not a pass mark.

The same 518 cases, in times as long as Go. Each cell has what half take at most, 9 in 10, and the worst:

| Searches | Part two | Part three | Trial version |
|---|---|---|---|
| With a new pattern | 1.03, 1.78, 2.4 | 1.02, 1.74, 2.4 | 1.02, 1.25, 2.4 |
| With one in use | 0.79, 1.03, 11 | 0.58, 1.02, 13 | 0.76, 1.02, 1.6 |
| With one in use, from 8 goroutines | 0.26, 1.02, 1.5 | 0.16, 1.03, 1.5 | 0.15, 1.03, 1.6 |
| With 60 in turn, from 8 goroutines | 4.10, 16.5, 234 | 2.94, 17.2, 238 | 1.43, 2.86, 8 |
| Cases over the line | 42 | 32 | 4 |
| Memory kept for the 60 | 4.2 MB | 8.8 MB | 12.4 MB |

- **The four that are left in the trial version** are three long repeats and a chain of classes, not lists of words. The worst is `^(?:(?:[ab]c?){0,29}c){34}(c|é)`, 2.7 µs in Go and 21 µs in Regolar. Go sees after a few characters that the text does not match at its start.
- **Making a DFA costs more at first.** If each pattern is timed only 3 times, the worst takes 11 times as long. After 60 times it takes 4.6.
- **A later trial version (a9bc5ed)** has three cases over the line, all of them such repeats, and its worst takes 5.6 times as long.
- **One pattern with a long repeat** took parts two and three 11 to 13 times as long as Go: `(?:^|c)(?:a|ab){1,999}c`. They look for the start of a match by reading back from its end. Read that way, the repeat can be at any of its 999 counts, so each new state holds a thousand threads or more. With `{1,99}` instead they are faster than Go on the same texts. The trial version takes a tenth of Go's time with `{1,999}`.
- **Three more minutes with one pattern at a time** put part two over the line in 19 of 1,008 cases, 16 of them only for the memory they allocate, and the trial version in 1 of 1,162: `(a)(?:[ab]c?){0,999}?c`, at 4 times.
- **CL 848107** was given 20 patterns in turn and 3 rounds, because its room is for each pattern and not in all. They kept 21 MB. It had 34 of 327 cases over the line, 29 of them with a new pattern, and the worst took 61 times as long.

**The two slow cases have benchmarks of their own.** Time per search, with 10 goroutines at once:

| | Go | Part two | Part three | Trial version |
|---|---|---|---|---|
| One list, `id=(?:…)` with 3,000 words, 100 bytes | 0.012 µs | 25 µs | 0.021 µs | 0.006 µs |
| One list with 5,000 words, 4 KB | 0.32 µs | 535 µs | 0.35 µs | 0.31 µs |
| 200 lists of 30 words in turn, 4 KB | 0.10 µs | 4.5 µs | 4.5 µs | 0.09 µs |
| 5 lists of 1,000 words in turn, 4 KB | 0.10 µs | 79 µs | 79 µs | 0.09 µs |

Go is so quick here because it looks for `id=` first, and that is not in the text. Without such a start, as in `\b(?:…)\b`, one search with 5,000 words takes Go 163 ms. Parts two and three are level with Go there, and the trial version takes 8 µs. With lists in turn all three are faster than Go.

## Planted faults

Seven faults were planted that take a large size to show, six of them before the patterns were written. `check faults` looked for each with the large patterns alone, and with each kind of run that Regatta had before. The figures are the cases it took.

| Fault | Large patterns | Random patterns | Patterns with many states | Real patterns |
|---|---|---|---|---|
| 01: a kind of character is kept in 8 bits | 510 | missed | missed | 37 million |
| 02: kinds of character keep numbers over 255 | 680 | 4.3 million | missed | 1.1 million |
| 03: only the first 64 threads of a state are compared | 9,225 | missed | missed | missed |
| 04: the name of a state is cut to 16 bits | 850 | missed | missed | missed |
| 05: threads after the first 1,000 are dropped | 510 | missed | missed | missed |
| 06: where threads end is cut to 16 bits | 1,615 | 21 million | 6,955 | missed |
| 07: the hash table stops growing | missed | found, it hangs | found at once, it hangs | missed |
| The copy without a fault | passes | passes | passes | passes |

- **Three are found by nothing else that Regatta had:** 03, 04 and 05. The large patterns find six within 8 seconds each.
- **07 needs small states.** It shows once a DFA has over 4,096 of them, and the room seldom holds so many for a large pattern.
- **04 was missed at first.** Chains of classes, one after the other, were added to the patterns for it.
- **Large patterns also find one of three published faults in Grafana's fork by themselves,** the wrong choice in a long list. Coregex took over 12 GB for some of these patterns, so its run was stopped, and `-large` now leaves it out.

Five more change no answer and only cost time or memory. `check cost` finds all five, and the copy without a fault is under the line for one pattern at a time:

| Fault | What showed it |
|---|---|
| 01: threads are not counted as memory | 40 MB allocated for one new pattern |
| 02: places are counted where bytes are meant | 3 MB for one new pattern |
| 03: a state is looked for among all others | 12 times as long as Go |
| 04: each set of characters is compared with every range | 34 times |
| 05: the DFA never gives up | 4.5 times |

The first version of that check missed 01 and 04. Its texts began with easy ones, and were too short for a new pattern.

## What this does not show

- **Texts from real programs.** Patterns and texts are made by Regatta, and the large ones are far from what most programs use.
- **Long texts.** In a sample of 2,400 texts for these patterns the longest had 6,654 characters.
- **Thousands of groups.** Go's own NFA keeps a place for every group in every thread. With a group for each of 12,000 words that is gigabytes for one search, and one run took 44 GB before the groups were capped at 500.
- **POSIX mode.** These patterns use `(?:`, which POSIX does not have.
- **Other machines.** The times are from one Mac, which was quiet but not set aside for this.

## To repeat it

```
go build -o bin/check ./cmd/check
bin/check run -large -engines regolar -batches 300
bin/check cost -engine own
bin/check faults -dir faults/large -engines regolar -large -long 60s
bin/check faults -dir faults/large -engines regolar -states -long 60s -only hash
bin/check faults -dir faults/large/cost -cost -long 30s
go test ./bench/cases -run '^$' -bench LargeInTurn
```

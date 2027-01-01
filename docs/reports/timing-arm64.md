# The timing script: how steady it is, and two engines timed with it

31 December 2026, on an Apple M1 Max (10 cores, 64 GB, macOS 27.3) with Go 1.27.5, at commit 2425f1d.
Raw results, one file for each engine, the full tables and benchstat's own are in [data/timing-arm64-2026-12-31](data/timing-arm64-2026-12-31).

```
bin/time -engines go,go-again,slow5,grafana,go1.28rc1 -rounds 20 -benchtime 50ms -out DIR    # 42 minutes
```

## In short

- **Both tests pass.** Go against itself shows no real change in any of 198 benchmarks. A planted 5% slowdown shows as really slower in 191, and in every benchmark that it should reach and that is steady enough to tell.
- **gitleaks is too noisy to judge a 5% change.** So are 14 to 16 of the 198 results for each engine, its two included. The table names them.
- **Go 1.28's release candidate is as fast as Go 1.27.5**, or faster in two benchmarks. None is really slower.
- **Grafana's fork is a mixed result**: 24 benchmarks really faster, 26 really slower, and almost nothing gained in the three programs.
- **These figures are for one ARM Mac.** Intel, AMD and Graviton are not done.

## How it works

An engine is a folder that takes the place of `src/regexp` in a copy of the Go toolchain. Benchmarks and whole programs are then built unchanged. Each round runs every engine once, and the order changes from round to round.

A change is real when the exact Mann-Whitney test, corrected for the number of benchmarks (Holm), gives p below 0.05. It is over the limit when it is real, over 5% and over 1 ns. A benchmark that shows no change is marked too noisy if its own times, made 5% slower, might not have been told apart.

| Benchmarks | Number |
|---|---|
| Go's own, for `regexp` and `regexp/syntax` | 72 |
| Ours: compile, compile then search 100 bytes, first search, search with and without a match, text that is not ASCII, too many states, dense matches, 222 patterns in turn, and patterns like those of a job site (`Cerulean`) | 100 |
| GoAWK 3ac14d1, its four regexp benchmarks | 4 |
| Coraza c2d25b4: its rule patterns, and whole requests | 20 |
| gitleaks 5f6ec56, scanning Go's `src/crypto`: elapsed and CPU time | 2 |

Coraza uses the rules version in its own `go.mod`, v4.30.0. Rebar's engine comparisons are not repeated here.

Regexp's share of the CPU time, from one profile each: 64% in gitleaks, 44% in Coraza's whole requests, 97% in its rule patterns, 34% in GoAWK's four. This limits what a faster engine can do for each.

## The two tests

| Against Go 1.27.5 | Really slower | Really faster | No real change | Too noisy to say | Over the limit | Mean change |
|---|---|---|---|---|---|---|
| Go again, the same source | 0 | 0 | 182 | 16 | 0 | +0.1% |
| Planted 5% slowdown | 191 | 0 | 4 | 3 | 182 | +8.6% |

- **The slowdown is more than 5% on short calls**, because the code that causes it costs a few nanoseconds itself. For benchmarks of 1 µs or more the median is +5.7%.
- **Not found, and should not be:** four benchmarks that never run a search or compile (`QuoteMeta` and two in `syntax`).
- **Not found, too noisy:** gitleaks' two, and a 46 ns search. gitleaks searches from many goroutines, and there the planted slowdown reaches less than 5%, so it is no fair test. Its times also vary by a quarter from run to run.
- **Real but not over the limit:** nine, measured at +4.1% to +5.0%. A change close to 5% can fall on either side.

**What the first run showed.** With 10 rounds of 100 ms, Go against itself also had no real change in 191 benchmarks, and the slowdown was found in 180. But 48 would have been too noisy to be sure of, because two odd timings in ten are enough to hide 5%. So the default is now 20 rounds of 50 ms.

Dense matches in 10,000 bytes vary by a tenth or more from run to run, even in Go alone, and in one trial by up to four times. At first we blamed the garbage collector. That was wrong: running it less often changed nothing, and `ReplaceAll`, which allocates little, varies as much. The cause is not known. The same cases with 1,000 bytes were added, which are steady apart from one.

## Two engines

| Against Go 1.27.5 | Really slower | Really faster | No real change | Too noisy to say | Over the limit | Mean change |
|---|---|---|---|---|---|---|
| Grafana's fork, 92b3ad5 | 26 | 24 | 134 | 14 | 12 | -6.2% |
| Go 1.28rc1, `regexp` only | 0 | 2 | 180 | 16 | 0 | -0.2% |

**Grafana's fork**

| Where | Change |
|---|---|
| A literal in either case, `(?i)`, in Go's own benchmarks, from 32 bytes of text | 54% to 93% less time |
| An anchored literal that does not match | 74% less |
| Matching one pattern from several goroutines, each with its copy | 34% more, or 4 ns |
| Compiling a list of words | 18% more |
| Searching with classes such as `\p{L}` | 11% to 13% more |
| Words in French and Russian text | 6% to 7% more |
| GoAWK, Coraza | -3% to +2% |
| gitleaks | too noisy to say |

The fork also gives some wrong answers, listed in [the checker's report](checker-arm64.md), so its gains are not all available.

**Go 1.28rc1** is faster in `FindAllTenMatches` (10% less time) and in GoAWK's split (4% less). Only its `regexp` folder is used, with the 1.27.5 compiler and runtime.

Coregex cannot be timed this way, because it needs packages from outside the standard library. Rebar covers it.

## What is open

- **gitleaks.** It needs a steadier measurement before it can support a 5% limit, such as one goroutine or a longer scan.
- **Memory.** benchstat's table has bytes and allocations, but nothing here judges them against a limit.
- **Linux timings** on Intel, AMD and Graviton.

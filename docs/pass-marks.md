# Pass marks

Written on 31 December 2026, before any engine was timed for this repository.
A change to this file after a timing run needs a reason in its commit message.

## Any engine that means to replace Go's regexp

| What | Limit |
|---|---|
| Results | Identical to the Go release it follows: positions, captures, empty matches, invalid UTF-8, Longest and POSIX. No list of accepted differences |
| Time against text length | One search takes time in step with the length of the text, whatever the pattern |
| FindAll, ReplaceAll, Split | No new case where the total grows with the square of the length, and none made worse |
| Characters read | May not grow faster than in Go's own regexp |
| Memory | Two fixed limits, one for each cache and one for all caches together, however many patterns and goroutines there are. A cleared cache reuses its memory |
| Compiling a pattern | At most 5% slower |
| Compiling and then searching 100 bytes once | At most 5% slower |
| Every benchmark in Go's own regexp package | Not slower by more than 5% or 1 ns, whichever is larger |

## The timing method

| What | Requirement |
|---|---|
| Runs | At least ten of each, alternating old and new, compared with benchstat |
| Go timed against itself | No difference |
| A planted slowdown of 5% | Found |
| Machines | Apple M1 Max, and Linux on Intel, AMD and Graviton. A result from one machine is labelled as such |
| Reporting | Every result, with raw data. Losses are listed with the gains |

Rebar is the exception to alternating runs: it uses its own method, the median
of many iterations, engine by engine. It is a comparison with Rust and RE2 and
decides no pass mark above.

## The checker

| What | Requirement |
|---|---|
| Known faults | All five found, or a suspected one cleared |
| Planted faults | All 50 found, with the unpatched copy passing |
| The long run | 1 billion cases on Intel and on ARM |
| Differences between Go's own matchers | Each one explained |

## When to change course

- Go's own matchers disagree: each case is a bug in Go, to be written up.
- Go 1.28 is slower than Go 1.27: that is the best first change to send to Go.
- A difference cannot be explained: stop and report it.

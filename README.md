# Regatta

Checks whether a regexp engine gives exactly the answers of Go's `regexp`, and how fast it is.

Regatta makes up patterns and texts, asks the engine and an unchanged copy of Go 1.27.5 the same question, and compares
the answers. Each difference is made as small as it can and comes with a command that repeats it.
[You can check an engine of your own](docs/your-own-engine.md), with one short file.

For why it exists, and where its ideas come from, read [Why I built Regatta](docs/why.md).

## Try it

It needs Go 1.27.5 or later.

```
git clone https://github.com/jpg/regatta && cd regatta
go build -o bin/check ./cmd/check
bin/check run                       # Go's own matchers, each against the copy: 5 million cases
bin/check run -engines regolar      # Regolar, in five forms
bin/check run -engines grafana      # Grafana's fork, which has known faults
```

## What it has found

| Engine | Answers |
|---|---|
| Go 1.27.5, each of its matchers forced in turn | The same in 2 billion cases, apart from [one rare bug](#a-rare-bug-in-go) |
| Go 1.28's release candidate | The same as Go 1.27.5 in 113 million cases |
| [CL 848107](docs/reports/cl848107-arm64.md), Alexandre Daubois's lazy DFA for Go | The same in 2 billion cases |
| [Regolar](https://github.com/jpg/regolar), by the same author | The same in a billion cases on Intel and over 13 billion on ARM, most of them from RE2's list of small patterns. Earlier versions did give [wrong answers](internal/check/failures.txt) |
| [Grafana's fork](https://github.com/grafana/regexp), 92b3ad5 | Some differ. With `(?i)` it misses letters whose other case is longer: `(?i)straße` does not match `STRAẞE`. It can also take the wrong word from a list of more than 20 |
| [Coregex](https://github.com/coregx/coregex) v0.12.30 | Many differ. It misses matches, and finds some that are not there. For `(?i)\b(error\|fatal)\b` on `12:04:05 error: disk full`, `MatchString` says false, though `FindString` finds `error`. `Compile` panics on `([^\S\s])` |

[The report on the checker](docs/reports/checker-arm64.md) has an example of each, and the runs behind the figures.

## A rare bug in Go

Go can take a surrogate at the start of a pattern for `�`, the replacement character U+FFFD:

```go
re := regexp.MustCompile(`^\x{DC04}$`)
re.MatchString("\ufffd")                    // true, and wrong
re.MatchReader(strings.NewReader("\ufffd")) // false
```

Go 1.25, 1.26 and 1.27 all do it. If a pattern of yours matches `�` and should not, look for `\x{D800}` to `\x{DFFF}` in
it. [Which patterns have it, what to do, and why it happens](docs/go-surrogate-prefix.md).

Regatta holds an engine to Go's answer here too. Only the forms that are made for testing, and search where Go would use
the matcher with the bug, may say what Go's other matchers say. Each run counts that in a column of its own.

## What a run does

- **Patterns** are random, or come from the tests of Go, RE2, Rust, PCRE2, AT&T, ICU and Python and from published
  packages, or are changed from those.
- **Texts** are made from the pattern, so that most match or nearly do. Some have bytes that are not UTF-8.
- **Calls** cover every method of `Regexp` and every function of the package, in Perl, leftmost-longest and POSIX modes.
  Patterns are used alone, in turn with others, and from 8 goroutines at once.

| `bin/check run` | What it tries |
|---|---|
| | Random patterns on short texts |
| `-long` | Texts of 600 bytes to 256 KB, and some of up to 4 MB |
| `-states` | Patterns that need thousands of DFA states |
| `-large` | Repeats up to 1,000, lists of thousands of words, hundreds of kinds of character |
| `-jumps` | Patterns that an engine can search for several bytes at a time |
| `-small` | Complete lists: RE2's small patterns on all their small texts, every part of a pattern next to every other, every range between two places where UTF-8 changes |
| `-real` | Every pattern in .NET's list from published packages |
| `-hard` | Every pattern in the tests of other projects, on its own texts and on others |
| `-old` | Only the cases that were once answered wrongly, and Go's bug. Every other run tries them first |

`scripts/night.sh` makes all of these, one after the other, in about 25 minutes. GitHub does that each night on
Intel and ARM ([check.yml](.github/workflows/check.yml)).

Three more commands look at other things:

```
bin/check growth -engines coregex   # time against the length of the text, and memory
bin/check cost -engine own          # very large patterns, one alone and 60 in turn, next to Go
bin/check reach                     # what none of the runs ever tried
```

## Would it notice a mistake?

`bin/check faults` answers that. It puts small, believable mistakes into an engine, one at a time, and sees whether the
checker finds them. There are [174 of them](faults/README.md): 91 in Go's own code, 12 in CL 848107 and the rest in
Regolar. It finds them all, and passes the copies without one.

It did not at first. Of the first 90 it found 80, and each miss showed a kind of case that had never been tried. So did
12 mistakes planted only where `check reach` had named a gap: the cases of that time found 4. Expect it to miss some of
yours too.

## What it cannot tell

- **Right means what Go 1.27.5 answers,** faults included.
- **A mistake that shows in very few cases can be missed.** Use several seeds, and more time.
- **It looks where we thought of looking.** An engine that works in a new way can fail in a new way. Plant mistakes in it,
  and lower its limits, as [the guide](docs/your-own-engine.md) says.
- **Go 1.28's new iterator methods** are not covered, as Go 1.27.5 has nothing to compare them with.

## How fast is it?

`bin/time` builds Go's own benchmarks, ours, and three programs (gitleaks, Coraza and GoAWK) with each engine in the place
of Go's `regexp`, and runs all of them, 238 benchmarks, in turn. It was tested with Go against itself, which should show no
change, and with a planted slowdown of 5%, which it should find. Nobody has tried it on Windows.

```
scripts/get-programs.sh             # fetches gitleaks, Coraza and GoAWK
go build -o bin/time ./cmd/time
bin/time -engines go,go-again,slow5 -out .cache/time/first
```

[The limits we hold an engine to](docs/pass-marks.md) were written before anything was timed. `rebar/` adds Regolar,
Grafana's fork and Coregex to [rebar](https://github.com/BurntSushi/rebar), which compares engines of many languages. An
engine can be tuned to tests that its author has seen, so `rebar/fresh.go` also draws 120 of .NET's patterns at random, and
we look only at their totals. All times so far are from one Apple M1 Max.

## Reports

| | |
|---|---|
| [The checker](docs/reports/checker-arm64.md) | How it was tested, and what it found in five engines |
| [What no run had tried](docs/reports/reach-arm64.md) | The gaps in the cases, how they were closed, and the newest runs on Regolar |
| [Every small case, and real patterns](docs/reports/small-and-real-arm64.md) | Complete lists |
| [Very large patterns](docs/reports/large-arm64.md) | Answers, time and memory |
| [CL 848107](docs/reports/cl848107-arm64.md) | Its answers, speed and memory |
| [The timing script](docs/reports/timing-arm64.md) | How steady it is, and Grafana's fork and Go 1.28 |
| [Go in rebar](docs/reports/rebar-baseline-arm64.md), [Regolar in rebar](docs/reports/rebar-regolar-arm64.md) | Next to Rust, RE2 and PCRE2 |
| [Is there something worth sending to Go?](docs/explore.md) | The log of what was tried for Regolar, with what failed |

Commit ids in the older reports are from before the repositories were public, so they can't be looked up.

## Folders

| Folder | What it is |
|---|---|
| `cmd/check`, `internal/check` | The checker |
| `cmd/time`, `bench/`, `timing/` | The timing script and its benchmarks |
| `ref/` | Go 1.27.5's `regexp`, unchanged but for one import path. `scripts/vendor-ref.sh verify` shows that |
| `hooked/` | The same with small hooks, to force each of Go's matchers and to plant mistakes |
| `cl848107/` | CL 848107, with hooks for testing |
| `engine/` | Regolar in five forms: as written, for every search, and with little room in three ways |
| `faults/` | The planted mistakes, with notes on each set |
| `third_party/` | Tests and patterns of other projects, with their licences |
| `rebar/` | A patch for rebar, and scripts to run it |

Two sets have licences that are stricter, or none, so scripts fetch them: `scripts/get-other-tests.sh` for Perl's tests and
six files of AT&T's (`check run -hard -patterns .cache/tests`), and `scripts/get-public-patterns.sh` for a list of patterns
in public Go code from 2017 (`check run -real -patterns .cache/github-regexp.csv`).

## A failure is kept

A run that finds a new wrong answer of Regolar's adds it to `internal/check/failures.txt`, made as small as it can. Every
later run tries that list first, in each mode, alone and far into a long text, which takes about 3 seconds. Commit the line
with the mend, and say above it what was wrong. `-no-old` leaves the list alone.

## Credits

Before the cases were finished, we read the tests and checkers of about 25 other projects. Complete lists of small cases are
RE2's idea, real patterns from published packages .NET's, a report on what was never reached V8's, and trying old failures
first Rust's.

- **Go's `regexp`**, which is the measure here and most of the code in `ref/`, `hooked/`, `cl848107/` and `engine/`, is by
  the Go authors.
- **The tests** are by the people behind RE2, Rust's regex, PCRE2, ICU, Python and .NET, and by Glenn Fowler at AT&T.
- **Making a text that is hard for a DFA** follows a [2022 study](https://www.usenix.org/conference/usenixsecurity22/presentation/turonova)
  by Turoňová and others.

## Licence

Regatta's own code has the same BSD licence as Go, in [LICENSE](LICENSE). Each copied folder keeps its own. Regatta is not a
Go project, and the Go team has not endorsed it.

# What no run had tried

1 and 2 January 2027, on an Apple M1 Max (10 cores, 64 GB, macOS 27.3) with Go 1.27.5. Regolar is [fa4149f](https://github.com/jpg/regolar/commit/fa4149f), and a newer one is under "Answers". Raw output is in [data/reach-arm64-2027-01-01](data/reach-arm64-2027-01-01).

## In short

- **Regatta now names what its runs never tried.** `check reach` counts 2,917 traits of patterns, texts and calls. In a minute of each kind of run, 361 of them never came up at first, and now 92. In ten minutes, all come up.
- **The gaps were real.** Of 12 mistakes planted in them, the cases of before found 4. Those of today find all 12.
- **The tests of four more projects are in:** 5,318 patterns with 10,357 texts from AT&T, PCRE2, ICU and Python. A script fetches another 2,447 patterns from Perl and AT&T, whose licences are stricter.
- **Regolar gave Go's answer every time,** in all five forms: 1.9 billion cases.
- **All 174 planted mistakes are found,** the older ones too. Four of those were missed at first, or found only by luck, which showed three more gaps.
- **A failure found once is kept.** A run adds it to a file, and every later run tries that file first.

## What is counted

| Of each | Traits | For example |
|---|---|---|
| Pattern | 2,616 | each of 24 parts inside, before and after each other, sizes, and the characters at which a class starts and ends |
| Text | 220 | its length, its invalid bytes, and where its match starts, how long it is, and which ends of blocks it lies across |
| Call | 81 | the method, the kind of template, and whether the pattern was new, used before, used in turn or from 8 goroutines |

Lengths are counted near each power of two from 16 to 65,536, as that is where buffers and tables end. Some traits cannot occur, because Go's parser turns those parts into something else.

The report lists three things: lines of the engine that never ran, traits that never came up, and pairs of traits that chance should have brought together at least ten times and did not. Counting slows a usual run by 1%.

## What it named

| Gap | What was added |
|---|---|
| Most parts of a pattern had never stood next to a class that nothing matches, `(?:)` or `(?s:.)` | A complete list: each of 26 parts next to each other one, alone, before and after something else. 2,730 patterns on 170 texts |
| Ranges that start or end where UTF-8 changes its length, such as U+07FF and U+FFFF | A complete list: every range between two such places. 637 patterns on 186 texts |
| Words of 256 characters or more, and groups nested 100 deep | Both, also choices inside one another that the parser does not join |
| A character written with more bytes than it needs | Such texts |
| Patterns that Go refuses, in the functions that take a pattern | `MustCompile`, `Match` and `UnmarshalText` with them, and a look at the old Regexp afterwards |
| Functions of the caller that search with the same Regexp, or panic, in the middle of a replacement | Both, in `ReplaceAllFunc` and `ReplaceAllStringFunc` |
| Callers that add to a result they were given | The results are kept and added to |
| Templates were picked from a fixed list | They are made from parts, so `$1x`, `${`, `$$1` and names outside ASCII come up in every order |
| Matches whose length is near a power of two | Texts that are made to such a length |
| A line of Regolar that only runs with more than 4,096 patterns in use | Batches that use 10,000 patterns in turn |

**What the report could not name.** Four older planted mistakes were missed at first, or found only by luck. They needed things that were not among the traits either, such as a text over 256 KB. Now the cases have them, and two of the three kinds are counted too.

| Mistake | What it needs | Before | What was added | Now |
|---|---|---|---|---|
| `large/` 03 and 06 | A table that has grown. Regolar lets one grow only while 512 KB of text or more are left | Missed, as no text was over 256 KB | Texts of 600 KB to 4 MB, one batch in twenty of `-long`, and lists of words that begin with a loop, such as `.+ error` | 03 found after 10,000 cases of `-large`, and 06 with each of three seeds |
| `engine-6/` 07 | Two goroutines that share memory for a moment, between two matches of a loop | Found once after 11 million cases, and missed twice in 21 million | 8 goroutines that go through 200 to 500 matches with one pattern, one batch in 200 | Found with each of ten seeds, within 4 seconds |
| `third/` 79 | A match across the end of a 16 KB block, where that falls inside a character | Missed by 4 of 5 runs, of one to five minutes | Long texts with a match across the ends of such blocks, and wider characters in their patterns | Found with each of three seeds |

**Parts of the engine that never ran.** The runs reach 97% of Regolar's 1,890 statements. Of the 53 parts left, 47 are in files that come from Go. 16 of those belong to iterator methods that are written but not public yet, and most of the others are panics and cases that Go's parser and compiler never produce. The other six are in Regolar's own files, and none of them can run: two panics, two for an instruction that the compiler leaves in no program, one for ranges that overlap, which the parser never makes, and one for a search that starts in an empty state.

**What is still missing.** After ten minutes of each kind of run, no trait is left that never came up. Six came up fewer than ten times, such as a match that starts more than 512 KB into a text. 592 pairs of traits never came together, though chance alone would have brought them together ten times or more. Some of these cannot, such as a pattern of one long word and a match of one byte. Many others are patterns from the complete lists, which are tried only on their own texts and from one goroutine.

## Does the report see a gap?

Ten gaps were made on purpose, each by taking one thing out of a copy of Regatta. Then the report was asked, after runs of 20 seconds.

| Taken out | What the report named |
|---|---|
| Templates made from parts | seven kinds of template, such as `${}` and `$` at the end, and five parts of the engine |
| The package's functions, `Copy` and `UnmarshalText` | each of them, and 23 parts of the engine |
| Letters whose other case is in another script | them |
| Characters at which UTF-8 changes its length | them, in words and at the ends of classes |
| Ten groups or more | 10 to 15 groups |
| Long words, lists, deep nesting and large counts | each, with its sizes |
| `\B` in the patterns for `-jumps` | it |
| Bytes that are not UTF-8 | nothing, and rightly. Other tests still bring them, and two planted mistakes that need them were found as before |
| Characters far from the ends of a wide class | nothing, and rightly, for the same reason |
| Functions of the caller that search | nothing. They are not counted, so the report cannot miss them |

With at most nine groups, a planted mistake that needs ten was no longer found. So there the gap was real, and the report named it.

## Mistakes planted in the gaps

Each was written for something that the first report had named. [The list](../../faults/gaps/NOTES.md) says what each one does. 01 was in code that Regolar no longer has, so 11 are left.

| | Cases of before | Cases of today |
|---|---|---|
| Found | 4 of 12 | 12 of 12 |
| Missed | 01, 03, 04, 05, 06, 09, 11, 12 | none |

The new cases missed six of them at first, so the report alone is not enough: a gap it names has to be closed in the right way, and a planted mistake shows whether it was.

## All planted mistakes

Each was tried with the command in its notes:

| Set | In | Planted | Found |
|---|---|---|---|
| The first three | Go's own code | 91 | 91 |
| `dfa/` | CL 848107 | 12 | 12 |
| `candidate-1/`, `engine-4/`, `engine-5/`, `engine-6/` | Regolar | 48 | 48 |
| `gaps/` | Regolar | 11 | 11 |
| `large/` | Regolar | 7 | 7 |
| `large/cost/`, which cost only time or memory | Regolar | 5 | 5 |

The copies without a mistake passed each time. They got all the cases, and the long texts after them.

The table is for seed 1. 25 of the mistakes were tried again with two more seeds and fewer cases than usual. Seed 2 found all of them. Seed 3 missed two, `third/` 76 and `gaps/` 06, and found both with the usual number.
`large/` 04 is the hardest to find. With five more seeds, four found it after 30,000 to 86,000 cases of `-large`, and one had not after 141,000. Three minutes of `-large` on all ten cores make about 790,000.

The command for the last five judged too coarsely before. It counted a mistake only if some pattern went over the line and none did without the mistake, and one of the new patterns does. Now each pattern is compared with itself, and a find has to show three times more. Two copies with a change that does nothing both pass.

## Tests of other projects

| Project | Patterns | Texts | Licence | Where |
|---|---|---|---|---|
| PCRE2 | 3,302 | 6,042 | BSD | in the repository |
| AT&T, 22 files | 1,053 | 2,024 | its own, as free as MIT | in the repository |
| ICU | 660 | 1,908 | Unicode | in the repository |
| Python | 303 | 383 | Python | in the repository |
| Perl | 1,263 | 1,777 | GPL or Artistic | fetched by `scripts/get-other-tests.sh` |
| AT&T, 6 files | 1,184 | 2,153 | taken from projects with terms of their own | fetched by the same script |

These are the patterns that Go accepts or nearly accepts, each once. Syntax that Go lacks, such as looking ahead, is left out. Only patterns and texts are used, as Go gives the answers. `check run -hard` tries each pattern on its own texts, on others from the same file and on some made from the pattern. Usual runs pick from them too.

## Answers

| Run | Cases | Time | Wrong |
|---|---|---|---|
| Usual | 423,802,735 | 5 min | 0 |
| `-long` | 10,927,215 | 6 min | 0 |
| `-states` | 684,135 | 4 min | 0 |
| `-large` | 519,350 | 4 min | 0 |
| `-jumps` | 752,223,515 | 4 min | 0 |
| `-small` | 576,826,880 | 66 s | 0 |
| `-hard`, with the fetched tests | 26,418,065 | 17 s | 0 |
| `-real`, with the fetched list | 105,466,880 | 65 s | 0 |

Two earlier runs that night had stopped at a call that took longer than 30 seconds. Both times the cause was in Regatta. It gave Go's own code a search that takes minutes, and it had 8 goroutines find 16,000 matches each in the form of Regolar that has next to no memory. Such cases are smaller now.

Go's own matchers were run on the tests of other projects as well, 26 million cases in five modes. They agree with each other.

**These runs left out 36 of 2 million patterns,** because Go's own matchers do not agree on them: [a rare bug in Go](../go-surrogate-prefix.md). Every run tries such patterns since. So the runs that had left some out were made again on 2 January with the same seeds, and the others with the same or a new one: 1.4 billion cases. Regolar as written gave Go's answer every time. The four forms that force the DFA gave that of Go's backtracker and NFA in 32,254 cases, all on these patterns, and Go's in all others. Go's own matchers (793 million cases) and CL 848107 (548 million) had no other differences either. [Raw output](data/go-bug-arm64-2027-01-02).

**Regolar's next version,** [b5333d4](https://github.com/jpg/regolar/commit/b5333d4), is the one in `engine/` now. It has [two changes for speed](../explore.md#the-count-that-a-collection-halved). Every kind of run was made on it on 2 January with a new seed: 2.6 billion cases in its five forms, 513 million of them on Regolar as written. No differences, apart from Go's bug in the four forms that force the DFA. All 174 planted mistakes were tried again, 71 of them in this version, and all are found. [Raw output](data/regolar-b5333d4-arm64-2027-01-02).

## Failures are kept

`internal/check/failures.txt` has the nine cases that our own engine once got wrong, and two that show Go's own bug. Every run tries them first, in each mode, alone and far into a long text, in about 3 seconds. A run that finds a new one makes it as small as it can and adds a line, at most ten lines a run. Runs on planted mistakes neither read nor add to the file.

## Runs without being asked

[A workflow for GitHub Actions](../../.github/workflows/check.yml) makes a short run for each push to main and each pull request, and every kind of run each night, on Intel and on ARM. Each begins with the old failures. `scripts/night.sh` does the same on any computer, in about 25 minutes on this one.

## Limits

- **The report names only what it counts.** An engine that works in a new way needs new traits. The one gap of the ten that it cannot name is of that kind.
- **A trait that came up is not one that was tried well.** The report counts how often, and planted mistakes show whether that is enough.
- **Everything here ran on one Mac.**

## To repeat it

```
scripts/get-other-tests.sh && scripts/get-public-patterns.sh
go build -o bin/check ./cmd/check
scripts/night.sh 4
bin/check run -hard -patterns .cache/tests -engines regolar
bin/check run -real -patterns .cache/github-regexp.csv -engines regolar
bin/check reach -for 1m
bin/check faults -dir faults/gaps -engines regolar -cases 10000000 -long 30s
```

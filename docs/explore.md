# Is there something worth sending to Go?

A working log of what was tried for [Regolar](https://github.com/jpg/regolar) on 1 January 2027, with what failed. Nothing here has been sent to Go. "The candidate", further down, is the version that was published first. The last four sections are about what came after it.

The trials were on branches, such as `explore-series`, that are not public. Their names and commit ids are only labels here.

## What "worth submitting" means

- **The same answers as Go,** in Regatta's full runs, on ARM and Intel.
- **Real programs gain.** gitleaks and Coraza are at least 20% faster from start to finish, on ARM, and later on Linux with Intel and AMD.
- **No loss over 5%, or 1 ns if that is more, in Go's own benchmarks.** Few in the others, and each one explained.
- **A fixed memory limit, and reuse when a cache is cleared.** Russ Cox asked for both in 2015.
- **An answer to "too many matchers".** Russ Cox wrote in 2017 that Go may have too many already.
- **Small enough to review.** A first change of about 500 lines without tests, and each part useful alone.

If these cannot be met together, this file should show why.

## Where we start

Regolar's `part-3-groups` is the best full version so far. Trials are on branches called `explore-...`. Short runs decide whether to go on with an idea, and only a version worth keeping gets the full ones.

## Faults to fix first

- **Many large patterns in turn.** A worker drops the pattern it will need next, so every search makes a DFA. 15 to 577 times Go's time in the worst case. Found by the work on large patterns, after part three. **Fixed in the trials:** see the log. Parts one to three still have it.

## Order

1. Size: take out each rule in turn, and try simpler designs.
2. Replacing a matcher: the one-pass matcher, the backtracker or the NFA.
3. One-pass patterns and large lists of words, where CL 848107 is ahead.
4. Word search in plain Go: lists of words, and words in either case. Alone, and with the DFA. SIMD only as a small trial.
5. Small changes that stand by themselves. Some overlap with Bryan Boreham's open changes, and are marked.
6. The losses that are left.

## Log

Trials of 1 January 2027, on the Mac, with 3 rounds each. "Lines" are lines of code without comments and blank lines, in the engine only. Part three starts at 1,384. Percentages are against Go.

| Idea | Lines | Result | |
|---|---|---|---|
| One forward DFA instead of two: the one that finds ends also says whether there is a match | -179 | No benchmark slower by more than the noise | **Keep** |
| Look for the fixed prefix before asking for a DFA | 0 | Short texts without the prefix: +30% becomes -40%. Settles half of the fault with patterns in turn | **Keep** |
| A worker pays for dropping DFAs with bytes that they read | +10 | Patterns in turn without room: from up to 577 times Go's time to at most 1.4 | **Keep**, in the next form |
| When a worker is full, drop all its DFAs between two searches, not one in the middle of a search | -60 | As good, and no order of use to keep. 60 random large patterns in turn: half take 1.03 times Go's time, the worst 2.6 (part three: 68) | **Keep** |
| The sets for making a state belong to the worker, not to each DFA | 0 | A list of 5,000 words fits in 512 KB, and goes from no gain to -99.9% | **Keep** |
| Go backwards at once when a pattern ends in `$` | -50 | 222 patterns in turn: -89% becomes -86%. Go's `Match` benchmarks: -99.8% becomes -85 to -90% | Drop for a first change |
| No warm-up: make a DFA at the first search | -25 | First search of 1,000 bytes: up to +455% | Keep the warm-up |
| Count the warm-up in a small map, not in a table with four places for each pattern | -25 | The same. One place for each pattern is not enough: 222 patterns in turn lose a quarter of the gain | **Keep** |
| No rest after making states too fast | -5 | Patterns with many states: +3% becomes +41% | Keep the rest |
| No rule for close matches with groups | -12 | `ReplaceAll` in 1,000 bytes: 0 becomes +16% | Open |
| No rule for long matches with groups | -14 | A match as long as the text: 0 becomes +48%, measured in part three | Open |
| Only a `sync.Pool` of workers, with no list | -90 | gitleaks the same. **Coraza loses nearly all its gain:** the pool loses workers, and their DFAs are made again | Drop |
| A list of weak pointers beside the pool | -75 | Coraza back, but a simple POST keeps only 11 of 36% | Drop |
| A shorter list with ageing | -60 | All back | **Keep** |
| 4 MB for each worker instead of 16 MB for all | | Coraza's 15 requests lose half their gain or more | Drop |
| **Take out Go's one-pass matcher** | **-406 of Go's** | Its patterns gain 70 to 77%, and compile 40% faster. First search of 1,000 bytes: +134%. All searches the same in 97 million cases. **But `LiteralPrefix` gives another answer** for some patterns that start with `^`, and one of Go's tests fails | Open, and promising |
| The same, seen again | | Not all searches are the same after all: seed 8000, batch 12342 (`^\x{DC04}$` against U+FFFD, Go's fault with surrogates) gives 48 differences in the plain form too. To keep `LiteralPrefix` exactly, one needs most of what decides which patterns are one-pass: about 130 lines, by estimate | An offer for later, not a drop-in |
| A first change that only says whether there is a match | 717 in all | Coraza has all its gain (18 to 63%), gitleaks about half (24 to 57%). Searches with many matches were 10 to 40% slower. Asking the DFA only at the start of a text when the place is wanted takes that away, and letting it rest after a match does not (+13 to 33%). 288 million cases, no differences | **Keep** |
| Go's map for finding states, not a table of our own | -12 | A map that is cleared and filled again can allocate more, and takes about 50 bytes for each state. So the limit would not be exact | Drop |
| For Go alone: the backtracker clears memory only as far as it reads | +15 of Go's | A near match in a text of 1,000 to 10,000 bytes: up to 42% less; a search through the whole text: +7% | Time in Go's benchmarks |
| In a state from which a match can still start anywhere, leave those threads out and add them again when they are needed | +10 | 5,000 words in 4,000 bytes: 435 ms becomes 0.008 ms. Before, each state had a thread for every word | **Keep** |
| A tight loop while the state stays the same | +6 | Long texts without a match: -89% becomes -96%. Patterns that change state at every byte: up to 15% slower in the worst small case, still far ahead of Go | **Keep** |
| The same loop unrolled, or with pointers | +10 to +20 | No better | Drop |
| The NFA's work counts towards the warm-up | +8 | An expensive pattern gets its DFA after fewer bytes | **Keep** |
| Work also earns credit for dropping DFAs | +3 | 60 patterns in turn: up to 25 times Go's time | Drop |
| Halve the counts for the warm-up at each garbage collection | +6 | A new pattern can get the address of a freed one, and its DFA too early. First search of 1,000 bytes with a Unicode pattern: +83 to 119% in some runs becomes 0 | **Keep** |
| **One form of state for both directions and for all changes** | -150 | As fast. Each later change now adds to the first and replaces little of it | **Keep** |
| Keep the rune before a place only in states from which an assertion can follow | +25 | With one form of state gitleaks went from -86 to -79%; this brings it back to -85% | **Keep** |
| The backtracker takes an end, and needs no code of its own for a known match | -16 | Not timed yet | **Keep** |
| Take out the backtracker | -287 of Go's | Short searches, `ReplaceAll` and GoAWK take 35 to 126% longer | Drop |

**The small version** has the kept ideas: 1,099 lines, branch `explore-small`, a0e37be. gitleaks and Coraza are as fast as with part three. In 371 million cases its answers are Go's.

**About `LiteralPrefix`.** For `^abc` Go answers `abc` if the one-pass matcher took the pattern, and nothing otherwise. Its documentation does not say so. Without that matcher the answer would be `abc` for all such patterns. Both answers are true, but a program could see the change: 708 of 12 million cases in each form. Only the Go team can say whether that is acceptable.

## The series

Branch `explore-series` has the best version as four commits. Each passes Go's tests and its own, and gives Go's answers alone: 298 million cases together, no differences.

| Change | Lines | What it does |
|---|---|---|
| 1. Backtracker | +21 | Clears only the memory that a search uses. Helps without a DFA |
| 2. Yes or no | +741 | A DFA says whether there is a match. When the place is wanted, it saves the searches that find nothing |
| 3. Where | +212 | It also finds where the match is, by reading backwards from its end |
| 4. Groups | +50 | The other matchers find the groups inside the match only |

Together 1,024 lines on top of Go's 1,960. Without tests and comments.

## Next to Rust and C

Times are medians on an Apple M-series Mac with Go 1.27.5, from rebar. "Seen" says whether versions were chosen while looking at these tests. **Only the last set gives a fair number for the version in its row.**

| Tests | Seen | Version | Times Rust, middle test | Mean | Times RE2, middle test | Mean |
|---|---|---|---|---|---|---|
| 31 main | no | Go today | 16.8 | 27.3 | 6.34 | 5.68 |
| 31 main | no | series, 3aaea7f | 3.50 | 4.21 | 1.11 | 0.87 |
| 31 main | yes | + words, 466bce7 and before | 1.85 | 2.30 | 0.67 | 0.48 |
| 174 others | no | Go today | 16.2 | 26.0 | 8.13 | 7.24 |
| 174 others | no | + words, 466bce7 | 2.51 | 3.45 | 0.98 | 1.00 |
| 120 of .NET's patterns | no | Go today | 10.8 | 32.0 | 8.87 | 10.3 |
| 120 of .NET's patterns | no | + needed word, end, growth, e5755b2 | **1.22** | **1.89** | **1.00** | **0.66** |

Mean is the geometric mean. The .NET set comes from `rebar/fresh.go`, seed 20270101. Nobody has looked at its single tests, and nobody should. It has 112 tests with Rust, which refuses 7 patterns and finds another number of matches for one, and 119 with RE2. Two patterns were left out because Go takes over 3 seconds. Regolar's single tests over 10 times Rust: 7, 31 and 16 of each set.

The three sets hold different patterns, so a step from one row to another of a different set is not progress. Go's row in the same set says how hard the set is.

### What closed each gap, in plain Go

| Idea | Lines | Before | After | Rust |
|---|---|---|---|---|
| Look for a word's rarest byte, and answer at once if the pattern is one word | part of 283 | Russian name 861 us, English 266 us | 52, 72 | 64, 37 |
| Test four bytes for where a match can start | 136 of the 283, +5 | Five names: English 807 us, Russian 7,620, Chinese 5,470 | 415, 1,090, 301 | 120, 320, 94 |
| Jump to the only byte that leaves a state | 15, +3 | `.*.*=.*` 45 us | 16 | 0.4 |
| Skip text in which no match can start, by a word that every match contains | 135 | `\w+\s+Holmes` 2,430 us, an e-mail address 1,922 | 97, 9 | 47, - |
| Search from the end if matches are only there | 37 | `[ -~]*ABC...Z$` in 600 KB: 515 us | 0.03 | - |
| A DFA grows when more text is left than its table takes | 9 | `[a-q][^u-z]{13}x` in 16 MB: 1,160 ms, as Go | 52 ms | 3.7 |
| Workers off each other's cache lines | 15 with the next two | One pattern on ten cores: +75% over Go | -50% | - |
| Clear little memory at once, and check for room only when the position moves | | Short searches: +19% | +5% | - |

In all about 500 lines on top of the series' 1,028. They are `explore-rust` and `explore-need` on regolar's side.

### Why a needed word gives no wrong place, and no quadratic time

Rust works out the place of a match from a word in it, and had faults there. Here the word only says where not to look.

1. Every way through the pattern goes through the word. No match has begun at i, and the word comes next at p.
2. A match that starts at i or later comes to the word at p or later. If it starts before p, then at p it is still in the part before the word, and that part has read all from its start to p.
3. So no match starts before the last byte that this part cannot read. The search goes on there as if it had read the text up to it, and finds places as it always does.
4. It jumps again only after p. So each byte is read at most once to find the word, once backwards and once by the DFA.
5. If the jumps save less than they cost, by 4 KB in all, they are switched off for that DFA.

The patterns on which Rust was wrong are in the tests and in `check run -jumps`. Seven planted faults are in `faults/engine-5`, and all are found.

### What plain Go can do, and what SIMD adds

Measured with Go 1.27.5 and its experimental SIMD package, in `simd_trial_test.go`:

| Part | Plain Go | SIMD | |
|---|---|---|---|
| Testing four bytes for where a match can start | 3.1 GB/s | 7.5 GB/s | The pass over the English text takes 120 us, as long as Rust's whole search |
| Looking for one byte | 66 GB/s | the same | `bytes.IndexByte` is assembly already |
| The DFA's loop | about 1 GB/s | no gain | Each step waits for the last one |

So SIMD would help lists of words and either case. By calculation, not measured: five English names would go from 3.5 to about 1.6 times Rust's time.

### Losses against Go in its own benchmarks, e5755b2

5 rounds. All benchmarks over +3%:

- Short searches of 24 to 117 ns: `Find`, `FindString`, `FindSubmatch`, `FindStringSubmatch` +5%, `FindAllNoMatches` +10%, `AnchoredShortMatch`, `AnchoredLongMatch`, `OnePassLongPrefix` +5 to 6%. That is 2 to 6 ns.
- `Match/Easy1/32` +9% and `Easy0/32` +3%, both 2 ns or less. Looking for the whole word in short texts caused that, and 6bcf87c takes it back. Not timed again yet.
- Compile and search once: +5 to 9%. `FirstSearch` with an e-mail address +6%, a list of words +4%.
- `DenseMatches/Letter/1000` +15%, `Empty/1000` +9%: a match at every character. Each match fetched and returned the DFAs. Fixed in e599ac8 for Letter, see below. Empty has no DFA; its loss is in Go's own matchers and is not explained.
- GoAWK: `BuiltinSplitRegex` +10%, `BuiltinGsub` +7%, `RegexMatch` +7%.
- `ManyStates/Tail12` +3%.

gitleaks takes 79 to 92% less time. Differences of up to 3 points between variants are noise: with each change switched off in turn, all lie that close together. Coraza takes 17 to 66% less on requests.

### Memory

| | Go | + words | + needed word, end, growth |
|---|---|---|---|
| gitleaks' 221 patterns, 100 goroutines, highest | 9.7 MB | 35 (27 to 78) | 41 (34 to 48) |
| 1,000 patterns, 100 goroutines, highest | 2.5 MB | 27 (21 to 54) | 44 (35 to 64) |
| The gitleaks program, highest of the process | 72 to 78 MB | 82 to 95 | 88 to 100 |

The first two rows are the middle of five runs, with the least and the most; Go's are one run. **Single runs differ up to four times, so an earlier version of this table, from one run each, said 37 and 57 MB and was wrong about the step.** The limit for what is held is 16 MB in all, as before. The rest is garbage: about 770 MB are allocated in 1.2 seconds, three quarters of it for state tables, as the workers keep dropping their DFAs to stay within their shares.

Large patterns in turn: 60 patterns take at most 1.28 times Go's time, and single ones at most 2.5 times.

### Since then

| Trial | Lines | Result | |
|---|---|---|---|
| One worker for all matches of a `FindAll` call. No code of the caller runs in between | 18 | `[a-z]` in 1,000 bytes: from about +2% to -16% against Go. Words -30 to -39%, `\b` -30 to -45% | **Keep**, e599ac8 |
| The backtracker for tiny patterns with matches side by side | 2 | Letter +8 to 12% instead of +2 to 6%, and pairs of matches with gaps lose all that the DFA gains | Drop |
| Workers keep the tables of dropped DFAs for the next ones, in the same limit | 34 | gitleaks with 100 goroutines allocates 490 MB instead of 784, but the highest memory rises from 38 to 50 MB, and no search is faster | Drop |
| The worker is given back around each yield, as `_All` and the others will let the caller's code run there | 19 | Costs 1 to 6 points of the gain by itself | **Keep**, 364b1b2 |
| Keep the loop over matches small enough for Go's compiler to put it into its callers (752 of 800), without a `defer` | 9 with the next | `FindAllNoMatches` +14 to +4%, GoAWK's split +19 to +7%, and faster than holding the worker | **Keep**, 5e6b711 and a3f7049 |
| `find` calls the backtracker directly | | 1 to 3 points on each search without a DFA | **Keep** |
| Mark visited places from the start of the whole text | -2 | 2 points, but it crashed for groups late in a text too long for the backtracker | Drop |
| The backtracker clears all its marks at once, as in Go | | 1 to 4 points on single searches, none in loops | Drop: near matches in long texts would lose |

To tell a real loss from the luck of where code lies in memory, both versions were linked with their functions in eight different orders (`-ldflags=-randlayout=N`). The figures in the table come from that, those below do not.

### Losses against Go, a3f7049, ten rounds

Noise is about 0.5%, from Go's version timed twice over 20 rounds. All over 5%:

| Benchmark | Go | | |
|---|---|---|---|
| `FindSubmatch`, `FindStringSubmatch` | 118, 114 ns | +11% | 12 ns in the backtracker. Not explained |
| `Match/Easy1/32` | 24 ns | +8% | 2 ns |
| `Compile/Literal` | 1.4 us | +6% | Finding the rarest byte of the prefix |
| `CompileAndSearch`: Date, Email, KeyValue, Unicode, WordList | 2.8 to 11 us | +5 to 9% | Looking at the program once when it is compiled |
| `FirstSearch/Email` | 1.2 ms | +6% | |

Twelve more are between 2 and 5%. GoAWK: split +4%, match +2%, gsub and the rest level. It asks for the longest match, so the DFA is never used there. `DenseMatches/Letter/1000` is 8.5% faster than Go, where it was 15% slower.

gitleaks takes 77 to 92% less time. Its wall clock varies most, from -77 to -82% between runs. Coraza takes 18 to 66% less. Growth: 46,767 patterns, none slows down faster than in Go.

### Surrogates, U+FFFD and bytes that are not UTF-8

Each place in 52ad6ff that turns characters of a pattern into bytes. Go writes a surrogate as EF BF BD, like U+FFFD:

| Place | A surrogate in the pattern | U+FFFD in the pattern | Invalid bytes in the text |
|---|---|---|---|
| Prefix (Go's) | Becomes EF BF BD. Only says where to look, and a matcher then finds no match | Ends the prefix | Cannot be in a prefix |
| Pattern that is one word | **Was wrong**: nothing checked the prefix. Left to the matchers now | Never one word | No match |
| Needed word | Becomes EF BF BD. Only says where to look | No needed word goes through it | Not in a word, and allowed before it only where a class allows them |
| First bytes | **Was wrong** where a class starts at one. Left out now. A class that ends at one allows too much, which is harmless | No filter | Match only what has U+FFFD, so no filter |
| Rarest byte | A byte of EF BF BD. Only a faster search for the same word | As above | |
| Leaving byte | ASCII only | ASCII only | Belong to U+FFFD, so the jump is not made if they lead elsewhere |
| Search from the end, and the DFA | A class that no character of a text is in | Same class as invalid bytes | Read as U+FFFD, one byte each, in both directions |

The four-step series has neither fault: it has no filter and no shortcut for words, and both new tests pass on it.

### First use of a pattern

A table of letters and one look for the end make compiling about 1 to 2 points cheaper. Counting cold patterns in an
array took 4 to 6 points off compile and search once, but in that version the first searches of 100 patterns
took 27% (Email) and 50% (Unicode) more time than Go, so it went back. Compile and search once is still 4 to 9% slower than Go.

### Each step timed alone, five rounds, against Go, 238 benchmarks

| With everything up to | Mean | Over +5% | Over +2% | gitleaks, wall clock | Coraza, GET and POST |
|---|---|---|---|---|---|
| Step 1, clear in steps | +0.7% | 36 | 83 | -1% | +3, +2% |
| Step 2, is there a match | -72.9% | 30 | 44 | -27% | -18, -26% |
| Step 3, where it is | -75.5% | 25 | 34 | -65% | -19, -26% |
| Step 4, groups only inside it | -76.8% | 22 | 33 | -74% | -16, -28% |
| The series, with longer rests (3aaea7f) | -76.9% | 25 | 36 | -78% | -19, -25% |
| explore-need, 52ad6ff | -92.9% | 8 | 29 | -79% | -18, -25% |

Step 1 is dropped (53dfe7b, 24 lines fewer). It only paid off for very many matches in one long text, and the DFA covers
most of those now. Without it, each search the backtracker answers is 1 to 5% faster, and the two kinds of
text that lose are still 17 to 25% faster than Go. In the plain timing some benchmarks looked 5 to 15% worse without it. With
the functions in eight other orders none of those was.

In texts under 64 bytes a word is looked for with Go's own search (c6d1f09, 7 lines): `FindSubmatch` +8 to +5%.

## Which changes to send

Each row has everything above it. Lines are without tests and comments, on top of Go's 1,960. The rows were made by
switching ideas off in explore-need c6d1f09, so their line counts are estimates, except the first and the last. Time saved is against Go, from three
or four undisturbed rounds. Rust and RE2: the 120 patterns of `rebar/fresh.go`, totals only, middle test and geometric mean.

| | Lines | gitleaks | Coraza, GET and POST | Times Rust | Times RE2 | Over +5%, of 238 |
|---|---|---|---|---|---|---|
| Go today | 0 | 0 | 0 | 10.8, 32.0 | 8.81, 10.2 | 2 and 8, against itself |
| 1. Words alone (explore-words) | 108 | 0 | 0 | 9.98, 30.9 | 8.88, 9.92 | 5, and the three that were real are repaired since |
| 2. Is there a match | 920 | 23 to 54% | 19, 28% | 4.82, 13.7 | 1.18, 4.45 | 27 |
| 3. Where it is | 1,100 | 57 to 64% | 17, 28% | 2.02, 7.60 | 1.00, 2.50 | 12 |
| 4. Groups only inside it | 1,150 | 76 to 92% | 22, 29% | 2.04, 7.60 | 1.00, 2.50 | 7 |
| 5. Tables that grow | 1,165 | 74 to 92% | 19, 28% | 2.06, 7.60 | 1.00, 2.50 | 5 |
| 6. Patterns that end in `$` | 1,210 | 74 to 92% | 22, 27% | 1.36, 3.05 | 1.00, 1.06 | 8 |
| 7. A word that every match has | 1,350 | 79 to 92% | 20, 25% | 1.22, 2.14 | 1.00, 0.74 | 7 |
| 8. Filter of first bytes | 1,500 | 82 to 92% | 20, 27% | 1.22, 1.88 | 1.00, 0.65 | 8 |
| 9. Jump to a leaving byte | 1,559 | 82 to 92% | 17, 27% | 1.22, 1.87 | 1.00, 0.65 | 9 |

- Row 2 cannot be sent alone: where the place is wanted it searches twice, and dense matches take up to 54% longer.
  A DFA only for `MatchString` would avoid that, but it gives gitleaks and Coraza at most 4%. So rows 2 to 4 are one change, in three commits.
- The DFA without the words (row 4 without row 1) gives gitleaks 74 to 92% and Coraza 18 and 26%, so the two are independent.
- Row 9 brings nothing any more and can go. Row 8 pays off for lists of words and other scripts: without it a list of Chinese names
  takes 15 times as long. Row 6 matters most for `x$` in long texts, row 5 for patterns with many states: up to 400 times.

### The candidate, counted

The candidate is rows 1 to 7 as four changes in seven commits. It is Regolar at [fa4149f](https://github.com/jpg/regolar/commit/fa4149f), where the same code was published:

| Change | Rows | Lines |
|---|---|---|
| Words | 1 | 108 |
| The DFA | 2 to 4 | 746 + 255 + 61 = 1,062 |
| Long texts | 5 and 6 | 7 + 33 = 40 |
| Needed word | 7 | 138 |
| Together | | 1,348 |

Each of the four, and so the whole, was run alone on the Mac with new seeds: 277 to 530 million ordinary cases, 166 to
446 million of `-jumps`, and a minute each of `-long`, `-large` and `-states`. No differences. The 26 mistakes planted in it are all found
(`faults/candidate-1`). Timings of each of the four are in "The four stages, one by one".
The whole has also run RE2's list of small cases (11.6 billion), the real patterns (934 million), the race detector (106 million)
and 1 billion ordinary cases on Intel, with no differences.

### The candidate, timed

Against Go 1.27.5 on an M1 Max, 10 rounds on a quiet machine. Raw data in `docs/reports/data/candidate-1-arm64-2027-01-01`.

| | Go | Candidate | |
|---|---|---|---|
| gitleaks on Go's `src/crypto`, one processor | 5.41 s | 0.66 s | -88% |
| gitleaks on Go's `src/net`, one processor | 2.63 s | 0.22 s | -92% |
| gitleaks on `src/crypto`, all processors | 0.95 s | 0.19 s | -80% |
| Coraza, mean of all 15 kinds of request | | | -53%, from -21 to -66% |
| Coraza, a simple GET | 1.36 ms | 1.08 ms | -21% |
| Coraza, a simple POST | 1.83 ms | 1.36 ms | -25% |
| Coraza, the other 13 kinds | | | -56%, from -42 to -66% |
| 120 unseen patterns, times Rust, middle and geometric mean | 11.0, 32 | 1.2, 2.1 | |
| The same, times RE2 | 8.7, 10 | 1.0, 0.74 | |
| 238 benchmarks, over 5% slower | 1, against itself | 5 | 167 take at least 20% less |

Losses over 5%: `Match/Easy1/32` +8.0% (2 ns), `DenseMatches/Empty/1000` +7.8%, `CompileAndSearch/Date` +6.4% and `Email` +5.3%,
`FindAllNoMatches` +6.2% (3 ns).

**Coraza's figures elsewhere on this page.** "GET and POST" and figures of 17 to 28% are the two simple requests only, which gain least. Part three's
-54% is the mean over all 15 kinds, so compare it with -53% here. One loss since part three is real: the simple POST went from -35 to -25%, and
an API call from -50 to -42%. It came in with the smaller design (`explore-series` has it already). "The count that a collection halved" has the cause.

Repaired since (explore-need after c6d1f09): `FindSubmatch` +5 to +1%, by calling Go's own search for the prefix directly in texts under 64 bytes. `Match/Easy0/32` and
`MatchParallelCopied` in the words alone, +18 and +35% to +2 and +1%: the same, and no larger `Regexp`.
Still real: compile and search once +4 to +7%, `FindAllNoMatches` +4% (2 ns), `Match/Easy1/32` +9% (2 ns), `DenseMatches/Empty/1000` +7%.

### The four stages, one by one

10 rounds in one run on a quiet M1 Max, 2 January 2027, against Go 1.27.5. Raw data in `docs/reports/data/stages-arm64-2027-01-02`, where `c1`
to `c4` are the stages. The last column, `count` there, has the change in the next section too. gitleaks is one scan at a time in ten rounds, and varies by 10 to 20% from one round to the next.

| | Go again | Part three | Stage 1 | 2 | 3 | 4, the candidate | With the next change |
|---|---|---|---|---|---|---|---|
| gitleaks, all processors | -0% | -84% | -2% | -81% | -79% | -78% | -77% |
| Coraza, mean of all 15 | -0% | -54% | 0% | -53% | -53% | -52% | -54% |
| Coraza, a simple POST | +1% | -35% | 0% | -28% | -26% | -27% | -35% |
| Coraza, an API call | -0% | -50% | 0% | -41% | -43% | -38% | -50% |
| 238 benchmarks: over 5% slower | 1 | 21 | 2 | 6 | 5 | 7 | 4 |
| at least 20% faster | 0 | 126 | 30 | 165 | 166 | 166 | 166 |
| Unseen patterns, times Rust: middle | 10.9 | | 9.9 | 2.0 | 1.3 | 1.2 | |
| geometric mean | 31.8 | | 30.7 | 7.5 | 3.0 | 2.1 | |
| Times RE2: middle | 8.8 | | 8.8 | 1.0 | 1.0 | 1.0 | |
| geometric mean | 10.2 | | 9.9 | 2.5 | 1.05 | 0.74 | |

The DFAs (stage 2) give nearly all of the gain in gitleaks and Coraza. Stages 3 and 4 give it in the unseen patterns: 2.5 times less time, then 1.4 times.

**gitleaks was faster in part three.** In a run of its own, 12 rounds, one processor on `src/crypto` took 590 ms (562 to 786) with part three and 729
(633 to 856) with the candidate, and the processor time of a full scan 837 and 1,092 ms. Both are far from Go's 5,417 and 6,741 ms. "gitleaks on one
processor", below, has the cause.

### The count that a collection halved

The simple POST lost its gain because of one thing: after each garbage collection, the counts of what each pattern has read (`w.cold`) were halved. Coraza
collects often, so some patterns got their DFA late or never. The halving was there because a new pattern can get the address of a freed one.

| | Simple POST | API call | One-time patterns (`CompileAndSearch/Unicode`) | DFAs made too early, of 20,000 patterns used once, worst of nine settings |
|---|---|---|---|---|
| The candidate, halving | -28% | -38% | +5% | 849 |
| No halving | -35% | -51% | +24% | 9,953 |
| No halving, a weak pointer in the map | -34% | -50% | not in this run | 0 |
| **No halving, a hash of the weak pointer** | -35% | -50% | +3% | 76 |

The third keeps the weak pointers alive and is exact, but the collector has to follow a map of pointers, and one-time patterns took up to 10% longer. The
fourth is not exact: Go can use the address of a freed weak pointer again. A DFA that comes too early changes no answer. It is 8 lines more, and is in
Regolar since [ade9f0d](https://github.com/jpg/regolar/commit/ade9f0d). The raw data has the first and the last row. Of the other two only gitleaks was kept.

It costs gitleaks nothing that can be told from chance: next section.

Checked: 1.5 billion ordinary cases and 4.9 billion of RE2's small cases, with no differences. The race detector found nothing. Two mistakes planted in
the new part changed no answer in 694 million cases, as they should: a DFA that comes too early costs only time. Regolar's own tests find them.

### gitleaks on one processor

Two questions: does the new count cost time there, and why was part three faster? Raw data in `docs/reports/data/gitleaks-arm64-2027-01-02`, where
`cap` has the new count and `m8` the 8 bytes for each state too.

**The new count costs nothing.** In 24 shuffled rounds on `src/crypto` it took 2.7% more than the candidate (95% interval -5 to +10%). Two copies of one
program differ by as much: 10% in the medians of 8 rounds. What the two do, with goroutines that don't interrupt each other, is the same: 66 or 67 DFAs made,
none dropped or refused, 87 tables cleared, two DFAs that gave up, 16 collections. So the 16 MB for all DFAs play no part.

**`src/crypto`: one pattern.** It has 554 instructions. Its DFA reads about 12 bytes for each state it makes, and under 20 it gave up and rested for 64 searches.
The NFA then reads 0.8 MB for it in about 250 ms, over a third of the scan. How often this happens depends on how the goroutines take turns, hence the unsteady
times. Part three does the same, a little less often: its table holds 1,003 states, and now it holds about 910.

| 8 bytes for each state instead of 20 | |
|---|---|
| `src/crypto`, three runs of 12, 16 and 8 rounds | -12, -24 and -27% (0.58 to 0.59 s) |
| `src/net` | -1 to 0% |
| NFA on that pattern | 250 to 0 ms, and DFAs 303 to 313 ms |
| 238 benchmarks | none changed that the same code timed twice doesn't change as much. `LargeInTurn/../Words` jumps between two times in every version |
| Unseen patterns | 1.00 times as before, none over 5% slower |

Four bytes for each state did as well as eight, and resting for a number of bytes instead of searches gained less (-7%). Eight is in Regolar since
[38592ad](https://github.com/jpg/regolar/commit/38592ad).

**`src/net`: the tight loop.** Part three took 194 ms, and the candidate 217. The DFAs make states in the same time (28 ms), but reading takes 25 ms more. Without
the tight loop for a state that stays the same it is 189 ms (-13%). That loop makes long texts without a match about three times as fast, and was kept for that.
Going into it only after 8 bytes in the same state, or after a look 4 bytes ahead, made it 3% slower, not faster. It stays as it is.

Checked: 485 million cases, with no differences, and nothing from the race detector.

### With both changes, timed

Regolar at [38592ad](https://github.com/jpg/regolar/commit/38592ad), 10 rounds in one run on a quiet M1 Max, 2 January 2027. Raw data in
`docs/reports/data/public-arm64-2027-01-02`, where `c4` is Regolar.

| Against Go 1.27.5 | |
|---|---|
| gitleaks on `src/crypto`, one processor | 5.41 to 0.58 s, -89% |
| `src/net`, one processor | 2.63 to 0.22 s, -92% |
| `src/crypto`, all processors | 0.94 to 0.17 s, -82% (-78 to -82% in different runs) |
| Coraza, mean of 15 | -54%, from -19 to -66%. GET -19, POST -35, API call -51 |
| Unseen patterns, times Rust: middle and geometric mean | 1.2, 2.1 (Go 11, 32) |
| Times RE2 | 1.0, 0.74 (Go 8.8, 10) |
| 238 benchmarks | 2 over 5% slower (Go against itself 3), 166 at least 20% faster |
| Compile and search once | +1 to +4%, a word alone -8% |

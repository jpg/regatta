# Rebar baseline on an Apple M1 Max

31 December 2026. How Go's regexp compares today with Rust, RE2, Grafana's fork
and Coregex, using [rebar](https://github.com/BurntSushi/rebar).

## In short

- **Go takes about 17 times as long as Rust and 7 times as long as RE2** on the middle search test (medians over 203 and 205 tests).
- **Go is quick at compiling patterns.** It takes about a seventh of Rust's time and a quarter of RE2's (23 tests).
- **Grafana's fork is level with Go on the middle test.** It gains 2 to 4 times on letters in either case and on word lists, and 228 times on two tests. Seven tests are more than 5% slower, by 23% at most. It gets two of rebar's letter-case tests wrong, which Go gets right.
- **Coregex is uneven.** It is faster on 88 tests, some by thousands of times, and slower on 111, some by hundreds. It failed 22 more: 9 wrong counts and 13 that did not finish in 30 seconds. Its SIMD code exists only for Intel and AMD, so this ARM result does not show it at its best.
- The gap to Rust and RE2 is a little smaller here than in rebar's own records. Those came from an Intel i9-12900K, so this does not show that Go has improved.

## What ran

| | |
|---|---|
| Machine | Apple M1 Max, 10 cores, 64 GB, macOS 27.3.1, on mains power |
| Load | About 1.3 to 2.1 when each part ended, 3.8 and falling at the start. Nothing else of ours ran |
| Rebar | 463d00f with [extra-engines.patch](../../rebar/extra-engines.patch) |
| go/regexp | Go 1.27.5 |
| go/grafana | grafana/regexp, branch speedup, 92b3ad5, built with Go 1.27.5 |
| go/coregex | v0.12.30, built with Go 1.27.5 |
| rust/regex | 1.12.4, rebar's pinned version. Curated tests only |
| rust/regex-current | 1.13.2, the current release, added by the patch |
| re2 | 2025-11-05, rebar's pinned version. The current release is 2026-12-08 and was not run |
| Compilers | Rust 1.101.0 and CMake 4.5.2 from Homebrew, Apple clang 21, Abseil 20260817 |

```
git clone https://github.com/BurntSushi/rebar && cd rebar
git checkout 463d00f31887e84c38467805b9e3122c314b9521
git apply ../regatta/rebar/extra-engines.patch
cargo build --release
cd ../regatta
rebar/run.sh ../rebar docs/reports/data/rebar-arm64-2026-12-31
rebar/report.py docs/reports/data/rebar-arm64-2026-12-31 ../rebar
```

Raw results are in [data/rebar-arm64-2026-12-31](data/rebar-arm64-2026-12-31).
The run took 55 minutes, one engine at a time, all engines on one test before the next test.

## How to read it

- These are medians, as rebar computes them. The 41 curated tests had rebar's default time, 3 seconds after a 1.5 second warm-up. The other 188 had 1 second after half a second, to fit in an hour, and so are less certain. 33 of Go's own results rest on fewer than five iterations.
- One run on one machine. Differences of a few percent mean little, and a result of a few hundred nanoseconds is near the clock's resolution.
- The tests are rebar's choice. They are mostly long texts with many matches, and only a few ask the plain yes-or-no question that many Go programs ask. A geometric mean over them is not the gain a program would see.
- Tests rebar does not list for Go did not run. Rebar gives the reason with each test, usually that Go's `\w` and `\d` cover ASCII only, or that a repeat is over Go's limit of 1,000. Its "test" group checks answers and was not timed.
- The version of Rust makes little difference: the median is 16.6 with 1.12.4 and 16.7 with 1.13.2 on the curated tests.

## Wrong answers found before timing

Every engine ran every test once first, the untimed ones too.

| Engine | Finding |
|---|---|
| Go | One mismatch, and Go is not at fault. `letters-one` counts Unicode letters, and Go 1.27 uses Unicode 17. Its answer, 1333, is the one rebar already accepts from another engine on Unicode 17 |
| Grafana's fork | The same, and two real faults: `test/unicode/case/ascii-only` and `ascii-with-unicode`. These are the letters whose other case is longer, which the checker also finds |
| Coregex | 10 wrong counts: the 9 listed below and `test/func/non-greedy`. 16 tests passed 10 seconds while other engines ran beside it. 13 of those also passed 30 seconds when run alone |
| Rust 1.12.4 | Two tests of the old wrong shortcut, `opt/reverse-suffix/unsound-*`. Fixed in 1.13.2 |
| Rust 1.13.2 | One mismatch caused by our patch: `letters-alt` accepts 1289 from rust/regex, and the patch did not extend that to rust/regex-current |
| RE2 | None |

## Go against each engine

Time taken by Go divided by time taken by the other: above 1, Go is slower.

| Other engine | Tests | Count | Median | Geometric mean | Lowest | Highest |
|---|---|---|---|---|---|---|
| rust/regex | curated, searching | 31 | 16.6 | 28.5 | 1.2 | 1464 |
| rust/regex-current | curated, searching | 31 | 16.7 | 27.2 | 1.2 | 1106 |
| rust/regex-current | all, searching | 203 | 16.5 | 26 | 0.00632 | 340238 |
| re2 | curated, searching | 31 | 6.65 | 5.7 | 0.169 | 246 |
| re2 | all, searching | 205 | 6.8 | 7.1 | 0.00202 | 340238 |
| go/grafana | curated, searching | 31 | 1 | 1.16 | 0.966 | 3.69 |
| go/grafana | all, searching | 205 | 1 | 1.16 | 0.932 | 228 |
| go/coregex | curated, searching | 30 | 0.598 | 0.619 | 0.0308 | 17.4 |
| go/coregex | all, searching | 184 | 1 | 1.37 | 1.99e-06 | 71893 |
| rust/regex | curated, compiling | 10 | 0.246 | 0.25 | 0.0479 | 0.713 |
| rust/regex-current | curated, compiling | 10 | 0.246 | 0.253 | 0.0476 | 0.659 |
| rust/regex-current | all, compiling | 23 | 0.136 | 0.0815 | 0.000235 | 0.883 |
| re2 | curated, compiling | 10 | 0.364 | 0.378 | 0.125 | 1.19 |
| re2 | all, compiling | 23 | 0.24 | 0.127 | 0.000117 | 1.25 |
| go/grafana | curated, compiling | 10 | 0.999 | 0.988 | 0.933 | 1.02 |
| go/grafana | all, compiling | 23 | 0.998 | 0.971 | 0.814 | 1.02 |
| go/coregex | curated, compiling | 10 | 0.116 | 0.124 | 0.0302 | 0.912 |
| go/coregex | all, compiling | 23 | 0.0723 | 0.0508 | 1.23e-05 | 0.921 |

## Against the older records

The same tests and only those, Go divided by the other. The records were made on an Intel i9-12900K,
with the engine versions of the day, so the columns are not like for like.

| Other engine | Tests | Count | Record, median | Here, median | Record, geometric mean | Here, geometric mean |
|---|---|---|---|---|---|---|
| rust/regex-current | all, December 2023, searching | 201 | 19.2 | 16.7 | 34.1 | 26.5 |
| rust/regex-current | all, December 2023, compiling | 23 | 0.185 | 0.136 | 0.0982 | 0.0815 |
| re2 | all, December 2023, searching | 203 | 8.71 | 7.89 | 8.65 | 7.21 |
| re2 | all, December 2023, compiling | 23 | 0.32 | 0.24 | 0.163 | 0.127 |
| rust/regex-current | curated, December 2025, searching | 31 | 20.7 | 16.7 | 30.9 | 27.2 |
| rust/regex-current | curated, December 2025, compiling | 10 | 0.253 | 0.246 | 0.261 | 0.253 |
| re2 | curated, December 2025, searching | 31 | 8.29 | 6.65 | 7.2 | 5.7 |
| re2 | curated, December 2025, compiling | 10 | 0.404 | 0.364 | 0.427 | 0.378 |

## Where go/grafana is slower than Go

Faster by more than 5% on 24 tests, slower on 7, within 5% on 197.

| Test | Model | Go | go/grafana | Times slower |
|---|---|---|---|---|
| wild/url/compile | compile | 1.53 ms | 1.88 ms | 1.23 |
| unicode/compile/negated-class-matches-codepoint | compile | 250 ns | 292 ns | 1.17 |
| dictionary/compile/english-10 | compile | 73.6 ms | 82.2 ms | 1.12 |
| unicode/codepoints/any-one | count | 111 ms | 119 ms | 1.07 |
| dictionary/compile/english-15 | compile | 5.5 ms | 5.9 ms | 1.07 |
| curated/03-date/compile-ascii | compile | 1.12 ms | 1.2 ms | 1.07 |
| curated/12-dictionary/compile-single | compile | 5.51 ms | 5.89 ms | 1.07 |

## Where go/coregex is slower than Go

Faster by more than 5% on 88 tests, slower on 111, within 5% on 8.

| Test | Model | Go | go/coregex | Times slower |
|---|---|---|---|---|
| reported/i1095-word-repetition/unicode-search | count-spans | 4.29 us | 2.16 s | 503497 |
| reported/i1095-word-repetition/unicode-compile | compile | 9.12 us | 740 ms | 81162 |
| unicode/compile/fifty-letters | compile | 5.58 us | 88.4 ms | 15835 |
| imported/rsc/match-class-unicode | count-spans | 1.71 us | 2.63 ms | 1538 |
| wild/bibleref/short | count-captures | 1.96 us | 1.14 ms | 582 |
| opt/fixed-length/go33484-1 | count | 83 ns | 42.4 us | 511 |
| imported/sherlock/letters-upper | count-spans | 16.4 ms | 6.92 s | 422 |
| unicode/compile/one-letter | compile | 6.92 us | 1.28 ms | 185 |
| wild/rustsec-cargo-audit/both-alternate | count-captures | 629 us | 116 ms | 185 |
| wild/rustsec-cargo-audit/original-unix | count-captures | 601 us | 106 ms | 176 |
| opt/fixed-length/go33484-2 | count | 250 ns | 42.5 us | 170 |
| wild/rustsec-cargo-audit/both-slashes | count-captures | 632 us | 106 ms | 168 |
| wild/rustsec-cargo-audit/original-windows | count-captures | 560 us | 93.9 ms | 168 |
| wild/bibleref/compile | compile | 12.7 us | 780 us | 61.4 |
| opt/prefilter/rust-functions | count-captures | 3.64 ms | 148 ms | 40.6 |
| unicode/compile/negated-class-matches-codepoint | compile | 250 ns | 9.12 us | 36.5 |
| curated/07-unicode-character-data/compile | compile | 11.5 us | 380 us | 33.2 |
| curated/09-aws-keys/full | grep-captures | 403 ms | 13.1 s | 32.5 |
| curated/10-bounded-repeat/context | count | 300 ms | 8.95 s | 29.8 |
| reported/i1095-word-repetition/ascii-compile | compile | 4.42 us | 117 us | 26.5 |
| curated/11-unstructured-to-json/compile | compile | 5.17 us | 124 us | 23.9 |
| unicode/compile/fifty-letters-ascii | compile | 1.25 us | 21.9 us | 17.5 |
| opt/fixed-length/go33484-3 | count | 916 ns | 16 us | 17.4 |
| curated/09-aws-keys/compile-quick | compile | 2.5 us | 43 us | 17.2 |
| curated/10-bounded-repeat/compile-context | compile | 23.4 us | 379 us | 16.2 |
| imported/sherlock/quotes | count-spans | 13.2 ms | 202 ms | 15.3 |
| curated/04-ruff-noqa/tweaked | grep-captures | 58.5 ms | 869 ms | 14.8 |
| imported/sherlock/name-alt1 | count-spans | 105 us | 1.49 ms | 14.3 |
| curated/05-lexer-veryl/single | count-captures | 582 ms | 8.12 s | 14 |
| unicode/compile/match-every-line-ascii | compile | 500 ns | 6.92 us | 13.8 |
| unicode/compile/match-every-line | compile | 500 ns | 6.88 us | 13.8 |
| imported/sherlock/holmes-cochar-watson | count-spans | 13.8 ms | 185 ms | 13.5 |
| curated/10-bounded-repeat/compile-capitals | compile | 15.7 us | 191 us | 12.2 |
| imported/leipzig/quotes-bounded | count | 327 ms | 3.91 s | 11.9 |
| curated/07-unicode-character-data/parse-line | grep-captures | 32.5 ms | 381 ms | 11.7 |
| curated/11-unstructured-to-json/extract | grep-captures | 400 us | 4.6 ms | 11.5 |
| imported/sherlock/no-match-uncommon | count-spans | 10.7 us | 112 us | 10.5 |
| reported/i13-subset-regex/huge-unicode | count | 1.42 s | 14.7 s | 10.3 |
| reported/i13-subset-regex/huge-ascii | count | 1.43 s | 14.5 s | 10.2 |
| opt/onepass/fn-predicate | grep-captures | 27.1 ms | 264 ms | 9.76 |
| curated/14-quadratic/2x | count | 313 us | 3 ms | 9.58 |
| curated/14-quadratic/10x | count | 7.52 ms | 71.5 ms | 9.51 |
| curated/14-quadratic/1x | count | 82.5 us | 784 us | 9.51 |
| slow/quadratic-haystack-1x | count | 82.5 us | 782 us | 9.48 |
| slow/quadratic-haystack-2x | count | 313 us | 2.95 ms | 9.43 |
| imported/leipzig/bounded-strings-ending-z | count-spans | 567 ms | 5.14 s | 9.07 |
| opt/prefilter/literal-russian | count | 193 us | 1.54 ms | 7.99 |
| unicode/codepoints/any-one | count | 111 ms | 744 ms | 6.73 |
| curated/04-ruff-noqa/compile-real | compile | 2.88 us | 19.2 us | 6.68 |
| imported/rsc/easy0-1mb | count-spans | 16.5 us | 106 us | 6.44 |
| folly/literal-never-match-rare | count | 120 us | 761 us | 6.35 |
| captures/contiguous-letters | count-captures | 60.2 ms | 347 ms | 5.77 |
| curated/09-aws-keys/compile-full | compile | 17.3 us | 96.4 us | 5.56 |
| opt/fixed-length/too-small-ascii | count | 41 ns | 208 ns | 5.07 |
| curated/01-literal/sherlock-ru | count | 796 us | 4.02 ms | 5.05 |
| folly/literal-never-match-tricksy | count | 44.2 us | 214 us | 4.84 |
| unicode/overlapping-words/ascii | grep-captures | 13.1 ms | 62.9 ms | 4.79 |
| curated/06-cloud-flare-redos/original | count-spans | 3.67 us | 15.7 us | 4.28 |
| wild/url/compile | compile | 1.53 ms | 6.43 ms | 4.2 |
| imported/rsc/reallyhard0-32 | count-spans | 875 ns | 3.5 us | 4 |
| imported/rsc/easy0-32k | count-spans | 1.12 us | 4.17 us | 3.72 |
| curated/03-date/compile-ascii | compile | 1.12 ms | 4.14 ms | 3.7 |
| imported/lh3lh3-reb/uri-or-email | grep | 2.28 s | 8.39 s | 3.68 |
| opt/reverse-suffix/unsound-leftmost-first | count | 125 ns | 459 ns | 3.67 |
| opt/onepass/first-three-words-english | grep-captures | 5.67 ms | 20.2 ms | 3.56 |
| opt/prefilter/literal-english | count | 30.3 us | 108 us | 3.56 |
| imported/rsc/not-literal | count-spans | 708 ns | 2.38 us | 3.36 |
| curated/01-literal/sherlock-zh | count | 275 us | 905 us | 3.29 |
| imported/rsc/easy0-1k | count-spans | 333 ns | 1 us | 3 |
| opt/fixed-length/too-big-ascii | count | 250 ns | 750 ns | 3 |
| curated/05-lexer-veryl/compile-single | compile | 65.3 us | 183 us | 2.79 |
| reported/i1095-word-repetition/ascii-search | count-spans | 2 us | 5.33 us | 2.67 |
| imported/sherlock/name-sherlock | count-spans | 40.7 us | 108 us | 2.65 |
| imported/leipzig/twain | count | 1.25 ms | 3.12 ms | 2.5 |
| curated/09-aws-keys/quick | grep | 51 ms | 126 ms | 2.48 |
| opt/reverse-inner/no-quadratic-forward | count-spans | 242 us | 588 us | 2.44 |
| reported/i787-keywords/compile | compile | 39.3 us | 87.8 us | 2.24 |
| imported/sherlock/name-sherlock-holmes | count-spans | 51.3 us | 110 us | 2.14 |
| slow/quadratic-regex-1x | count | 1.65 ms | 3.49 ms | 2.12 |
| slow/quadratic-regex-2x | count | 12.9 ms | 27 ms | 2.1 |
| curated/04-ruff-noqa/real | grep-captures | 1.35 s | 2.7 s | 2 |
| opt/backtrack/words-english | grep-captures | 25.3 ms | 50.5 ms | 1.99 |
| imported/sherlock/name-whitespace | count-spans | 56.7 us | 110 us | 1.93 |
| imported/sherlock/holmes-coword-watson | count-spans | 70.3 ms | 132 ms | 1.88 |
| curated/02-literal-alternate/sherlock-casei-en | count | 65.7 ms | 120 ms | 1.83 |
| imported/sherlock/everything-greedy-nl | count-spans | 14.3 ms | 25.7 ms | 1.8 |
| imported/sherlock/everything-greedy | count-spans | 15.7 ms | 27.5 ms | 1.75 |
| imported/rsc/literal | count-spans | 125 ns | 209 ns | 1.67 |
| unicode/word/around-holmes-english | count-spans | 22.6 ms | 37.7 ms | 1.67 |
| imported/sherlock/ing-suffix-limited-space | count-spans | 22.5 ms | 37.4 ms | 1.66 |
| reported/i13-subset-regex/big-unicode | count | 1.32 s | 2.13 s | 1.61 |
| imported/leipzig/ing-whitespace | count | 608 ms | 960 ms | 1.58 |
| reported/i13-subset-regex/big-ascii | count | 1.32 s | 2.08 s | 1.58 |
| curated/08-words/long-english | count-spans | 1.99 ms | 3.06 ms | 1.54 |
| unicode/word/boundary-long-english | count-spans | 15.5 ms | 23.5 ms | 1.52 |
| imported/rsc/one-pass-short | count-spans | 333 ns | 500 ns | 1.5 |
| imported/sherlock/the-upper | count-spans | 119 us | 177 us | 1.49 |
| curated/02-literal-alternate/sherlock-casei-ru | count | 171 ms | 245 ms | 1.43 |
| imported/sherlock/name-holmes | count-spans | 113 us | 152 us | 1.34 |
| imported/leipzig/word-ending-nn | count | 518 ms | 696 ms | 1.34 |
| imported/rsc/one-pass-long-prefix | count-spans | 125 ns | 167 ns | 1.34 |
| opt/reverse-inner/no-quadratic-backward | count-spans | 77.3 us | 102 us | 1.32 |
| imported/sherlock/word-ending-n | count-spans | 20.1 ms | 26 ms | 1.29 |
| curated/03-date/ascii | count-spans | 818 ms | 1.04 s | 1.27 |
| reported/i787-keywords/opt-ascii | count-spans | 8.4 ms | 10.5 ms | 1.25 |
| wild/caddy/caddy | count-captures | 1.12 us | 1.38 us | 1.23 |
| imported/lh3lh3-reb/uri | grep | 1.21 s | 1.44 s | 1.19 |
| imported/rsc/easy0-32 | count-spans | 250 ns | 291 ns | 1.16 |
| curated/12-dictionary/compile-single | compile | 5.51 ms | 6.04 ms | 1.1 |
| dictionary/compile/english-15 | compile | 5.5 ms | 5.99 ms | 1.09 |
| dictionary/compile/english-10 | compile | 73.6 ms | 79.9 ms | 1.09 |

## Where rust/regex-current is slower than Go

Faster by more than 5% on 196 tests, slower on 28, within 5% on 2.

| Test | Model | Go | rust/regex-current | Times slower |
|---|---|---|---|---|
| reported/i1095-word-repetition/unicode-compile | compile | 9.12 us | 38.8 ms | 4258 |
| unicode/compile/fifty-letters | compile | 5.58 us | 7.25 ms | 1299 |
| unicode/compile/negated-class-matches-codepoint | compile | 250 ns | 48.1 us | 192 |
| reported/i1095-word-repetition/unicode-search | count-spans | 4.29 us | 679 us | 158 |
| unicode/compile/match-every-line | compile | 500 ns | 60.1 us | 120 |
| unicode/compile/match-every-line-ascii | compile | 500 ns | 15.5 us | 31.1 |
| wild/bibleref/compile | compile | 12.7 us | 335 us | 26.4 |
| unicode/compile/one-letter | compile | 6.92 us | 154 us | 22.3 |
| curated/04-ruff-noqa/compile-real | compile | 2.88 us | 60.5 us | 21 |
| reported/i787-keywords/compile | compile | 39.3 us | 421 us | 10.7 |
| unicode/compile/fifty-letters-ascii | compile | 1.25 us | 12.5 us | 9.97 |
| reported/i1095-word-repetition/ascii-compile | compile | 4.42 us | 44 us | 9.96 |
| curated/09-aws-keys/compile-quick | compile | 2.5 us | 18.3 us | 7.33 |
| curated/09-aws-keys/compile-full | compile | 17.3 us | 89.2 us | 5.15 |
| curated/05-lexer-veryl/compile-single | compile | 65.3 us | 297 us | 4.54 |
| curated/11-unstructured-to-json/compile | compile | 5.17 us | 21.3 us | 4.12 |
| curated/10-bounded-repeat/compile-capitals | compile | 15.7 us | 62.7 us | 4 |
| curated/07-unicode-character-data/compile | compile | 11.5 us | 33 us | 2.88 |
| wild/url/compile | compile | 1.53 ms | 3.81 ms | 2.49 |
| curated/10-bounded-repeat/compile-context | compile | 23.4 us | 50.3 us | 2.15 |
| imported/rsc/easy0-1mb | count-spans | 16.5 us | 33.2 us | 2.01 |
| folly/literal-never-match-rare | count | 120 us | 236 us | 1.97 |
| imported/sherlock/no-match-uncommon | count-spans | 10.7 us | 19.5 us | 1.83 |
| dictionary/compile/english-15 | compile | 5.5 ms | 9.21 ms | 1.67 |
| curated/12-dictionary/compile-single | compile | 5.51 ms | 9.22 ms | 1.67 |
| curated/03-date/compile-ascii | compile | 1.12 ms | 1.7 ms | 1.52 |
| unicode/overlapping-words/russian | grep-captures | 8.05 ms | 9.86 ms | 1.22 |
| dictionary/compile/english-10 | compile | 73.6 ms | 83.4 ms | 1.13 |

## Where re2 is slower than Go

Faster by more than 5% on 185 tests, slower on 40, within 5% on 3.

| Test | Model | Go | re2 | Times slower |
|---|---|---|---|---|
| reported/i1095-word-repetition/unicode-compile | compile | 9.12 us | 78.1 ms | 8567 |
| unicode/compile/fifty-letters | compile | 5.58 us | 15.9 ms | 2857 |
| reported/i1095-word-repetition/unicode-search | count-spans | 4.29 us | 2.12 ms | 494 |
| unicode/compile/one-letter | compile | 6.92 us | 473 us | 68.3 |
| wild/bibleref/compile | compile | 12.7 us | 458 us | 36.1 |
| reported/i1095-word-repetition/ascii-compile | compile | 4.42 us | 108 us | 24.4 |
| unicode/overlapping-words/russian | grep-captures | 8.05 ms | 98 ms | 12.2 |
| unicode/compile/negated-class-matches-codepoint | compile | 250 ns | 2.58 us | 10.3 |
| opt/prefilter/literal-russian | count | 193 us | 1.76 ms | 9.13 |
| curated/10-bounded-repeat/compile-capitals | compile | 15.7 us | 125 us | 7.97 |
| unicode/compile/fifty-letters-ascii | compile | 1.25 us | 8.54 us | 6.83 |
| unicode/compile/match-every-line | compile | 500 ns | 3.29 us | 6.58 |
| curated/01-literal/sherlock-ru | count | 796 us | 4.72 ms | 5.93 |
| unicode/compile/match-every-line-ascii | compile | 500 ns | 2.46 us | 4.92 |
| curated/09-aws-keys/compile-full | compile | 17.3 us | 72.9 us | 4.21 |
| curated/09-aws-keys/compile-quick | compile | 2.5 us | 10.4 us | 4.17 |
| reported/i13-subset-regex/big-unicode | count | 1.32 s | 5.44 s | 4.12 |
| curated/10-bounded-repeat/letters-ru | count | 8.66 ms | 35.4 ms | 4.08 |
| unicode/overlapping-words/english | grep-captures | 22.5 ms | 89.3 ms | 3.96 |
| curated/10-bounded-repeat/compile-context | compile | 23.4 us | 91.7 us | 3.92 |
| folly/literal-never-match-tricksy | count | 44.2 us | 153 us | 3.47 |
| curated/04-ruff-noqa/compile-real | compile | 2.88 us | 9.58 us | 3.33 |
| curated/01-literal/sherlock-zh | count | 275 us | 850 us | 3.09 |
| wild/bibleref/short | count-captures | 1.96 us | 6.04 us | 3.08 |
| reported/i13-subset-regex/big-ascii | count | 1.32 s | 3.75 s | 2.84 |
| dictionary/compile/english-10 | compile | 73.6 ms | 207 ms | 2.81 |
| curated/11-unstructured-to-json/compile | compile | 5.17 us | 12.1 us | 2.34 |
| curated/05-lexer-veryl/compile-single | compile | 65.3 us | 146 us | 2.23 |
| reported/i787-keywords/compile | compile | 39.3 us | 79.6 us | 2.03 |
| curated/07-unicode-character-data/compile | compile | 11.5 us | 18.9 us | 1.65 |
| wild/url/compile | compile | 1.53 ms | 2.51 ms | 1.64 |
| reported/i13-subset-regex/huge-unicode | count | 1.42 s | 2.23 s | 1.57 |
| reported/i13-subset-regex/huge-unicode-nosuffixlit | count | 1.42 s | 2.16 s | 1.52 |
| imported/rsc/easy0-1mb | count-spans | 16.5 us | 24.7 us | 1.5 |
| folly/literal-never-match-rare | count | 120 us | 173 us | 1.45 |
| imported/sherlock/no-match-uncommon | count-spans | 10.7 us | 15 us | 1.41 |
| reported/i13-subset-regex/huge-ascii | count | 1.43 s | 1.99 s | 1.39 |
| reported/i13-subset-regex/huge-ascii-nosuffixlit | count | 1.43 s | 1.95 s | 1.36 |
| curated/03-date/compile-ascii | compile | 1.12 ms | 1.43 ms | 1.28 |
| wild/dot-star-capture/rust-src-tools | count-captures | 385 ms | 418 ms | 1.09 |

## Where go/grafana gains most over Go

| Test | Model | Go | go/grafana | Times faster |
|---|---|---|---|---|
| imported/rsc/long-needle1 | count-spans | 18.8 ms | 82.5 us | 228 |
| imported/rsc/long-needle2 | count-spans | 18.8 ms | 82.5 us | 228 |
| opt/fixed-length/too-small-ascii | count | 41 ns | 1 ns | 41 |
| opt/prefilter/literal-casei-english | count | 15.8 ms | 3.96 ms | 3.98 |
| imported/sherlock/name-sherlock-casei | count-spans | 15.4 ms | 3.91 ms | 3.94 |
| imported/sherlock/name-sherlock-holmes-casei | count-spans | 15.4 ms | 3.94 ms | 3.91 |
| curated/01-literal/sherlock-casei-en | count | 23.7 ms | 6.43 ms | 3.69 |
| dictionary/search/english-15 | count-spans | 122 ms | 34.6 ms | 3.52 |
| opt/literal-alt/one-pattern | count | 249 us | 71.5 us | 3.48 |
| curated/12-dictionary/single | count | 121 ms | 34.9 ms | 3.48 |
| imported/leipzig/twain-insensitive | count | 301 ms | 107 ms | 2.81 |
| imported/sherlock/name-holmes-casei | count-spans | 10.8 ms | 3.99 ms | 2.71 |
| imported/sherlock/the-casei | count-spans | 11.8 ms | 5.1 ms | 2.31 |
| opt/prefilter/literal-casei-russian | count | 17.9 ms | 9.79 ms | 1.83 |
| curated/01-literal/sherlock-casei-ru | count | 47.4 ms | 26.4 ms | 1.8 |

## Where go/coregex gains most over Go

| Test | Model | Go | go/coregex | Times faster |
|---|---|---|---|---|
| imported/rsc/hard-1mb | count-spans | 27 ms | 375 ns | 71893 |
| opt/reverse-anchored/word-end | count-spans | 14.3 ms | 250 ns | 57160 |
| imported/rsc/medium-1mb | count-spans | 15.6 ms | 292 ns | 53253 |
| imported/rsc/hard-32k | count-spans | 841 us | 292 ns | 2881 |
| imported/rsc/medium-32k | count-spans | 488 us | 292 ns | 1670 |
| imported/rsc/reallyreallyreallyhard0-1mb | count-spans | 32.3 ms | 197 us | 164 |
| imported/rsc/reallyreallyhard0-1mb | count-spans | 32.3 ms | 197 us | 164 |
| imported/rsc/hard-1k | count-spans | 20.2 us | 125 ns | 162 |
| imported/rsc/reallyreallyreallyhard0-32k | count-spans | 1.03 ms | 6.67 us | 154 |
| imported/rsc/reallyreallyhard0-32k | count-spans | 1.01 ms | 6.67 us | 151 |
| imported/sherlock/before-holmes | count-spans | 19.5 ms | 163 us | 120 |
| opt/reverse-suffix/holmes | count-spans | 19.5 ms | 163 us | 120 |
| imported/rsc/long-needle1 | count-spans | 18.8 ms | 176 us | 107 |
| imported/rsc/long-needle2 | count-spans | 18.8 ms | 196 us | 95.9 |
| imported/rsc/medium-1k | count-spans | 10.8 us | 125 ns | 86.6 |

## Failures

Tests an engine ran and got wrong, or did not finish. None is in the ratios above.

| Engine | Test | Model | Error |
|---|---|---|---|
| go/coregex | curated/10-bounded-repeat/letters-ru | count | timeout: exceeded 30s |
| go/coregex | imported/leipzig/tom-river | count | timeout: exceeded 30s |
| go/coregex | imported/leipzig/tom-sawyer-huckle-fin-insensitive | count | count mismatch, expected 4152, got 4032 |
| go/coregex | imported/mariomka/email | count | count mismatch, expected 92, got 94 |
| go/coregex | imported/sherlock/before-after-holmes | count-spans | count mismatch, expected 2593, got 248133 |
| go/coregex | imported/sherlock/letters | count-spans | timeout: exceeded 30s |
| go/coregex | imported/sherlock/letters-lower | count-spans | timeout: exceeded 30s |
| go/coregex | imported/sherlock/name-alt3-casei | count-spans | count mismatch, expected 4593, got 3618 |
| go/coregex | imported/sherlock/name-alt5-casei | count-spans | count mismatch, expected 4104, got 3618 |
| go/coregex | opt/reverse-inner/email | count-spans | count mismatch, expected 47, got 59 |
| go/coregex | opt/reverse-inner/factored-prefix | count-spans | timeout: exceeded 30s |
| go/coregex | opt/reverse-inner/holmes | count-spans | count mismatch, expected 2593, got 248133 |
| go/coregex | reported/i13-subset-regex/huge-ascii-nosuffixlit | count | timeout: exceeded 30s |
| go/coregex | reported/i13-subset-regex/huge-unicode-nosuffixlit | count | timeout: exceeded 30s |
| go/coregex | unicode/codepoints/any-all | count-spans | count mismatch, expected 4382592, got 100 |
| go/coregex | unicode/codepoints/contiguous-greek | count | count mismatch, expected 36, got 34 |
| go/coregex | unicode/codepoints/letters-one | count | timeout: exceeded 30s |
| go/coregex | unicode/overlapping-words/english | grep-captures | timeout: exceeded 30s |
| go/coregex | unicode/overlapping-words/russian | grep-captures | timeout: exceeded 30s |
| go/coregex | wild/bibleref/line | grep-captures | timeout: exceeded 30s |
| go/coregex | wild/bibleref/long | count-captures | timeout: exceeded 30s |
| go/coregex | wild/url/search | count-spans | timeout: exceeded 30s |
| go/grafana | unicode/codepoints/letters-one | count | count mismatch, expected 1244, got 1333 |
| go/regexp | unicode/codepoints/letters-one | count | count mismatch, expected 1244, got 1333 |
| rust/regex-current | unicode/codepoints/letters-alt | count | count mismatch, expected 1244, got 1289 |

## Every result

Median times.

| Test | Model | go/regexp | go/grafana | go/coregex | re2 | rust/regex | rust/regex-current |
|---|---|---|---|---|---|---|---|
| captures/contiguous-letters | count-captures | 60.2 ms | 60.3 ms | 347 ms | 12.7 ms |  | 6.48 ms |
| curated/01-literal/sherlock-casei-en | count | 23.7 ms | 6.43 ms | 2.38 ms | 343 us | 126 us | 126 us |
| curated/01-literal/sherlock-casei-ru | count | 47.4 ms | 26.4 ms | 4.29 ms | 3.6 ms | 268 us | 269 us |
| curated/01-literal/sherlock-en | count | 249 us | 255 us | 248 us | 114 us | 36.9 us | 36.9 us |
| curated/01-literal/sherlock-ru | count | 796 us | 802 us | 4.02 ms | 4.72 ms | 64.1 us | 64 us |
| curated/01-literal/sherlock-zh | count | 275 us | 275 us | 905 us | 850 us | 28.3 us | 28.4 us |
| curated/02-literal-alternate/sherlock-casei-en | count | 65.7 ms | 68 ms | 120 ms | 2.02 ms | 1.16 ms | 1.16 ms |
| curated/02-literal-alternate/sherlock-casei-ru | count | 171 ms | 172 ms | 245 ms | 3.52 ms | 1.16 ms | 1.16 ms |
| curated/02-literal-alternate/sherlock-en | count | 40.1 ms | 40.1 ms | 2.31 ms | 2.02 ms | 117 us | 116 us |
| curated/02-literal-alternate/sherlock-ru | count | 54.5 ms | 55.2 ms | 4.75 ms | 3.51 ms | 318 us | 320 us |
| curated/02-literal-alternate/sherlock-zh | count | 20.3 ms | 20.2 ms | 2.1 ms | 1.79 ms | 94.2 us | 94.2 us |
| curated/03-date/ascii | count-spans | 818 ms | 465 ms | 1.04 s | 3.33 ms | 2.1 ms | 2.1 ms |
| curated/03-date/compile-ascii | compile | 1.12 ms | 1.2 ms | 4.14 ms | 1.43 ms | 1.57 ms | 1.7 ms |
| curated/04-ruff-noqa/compile-real | compile | 2.88 us | 2.83 us | 19.2 us | 9.58 us | 60.1 us | 60.5 us |
| curated/04-ruff-noqa/real | grep-captures | 1.35 s | 1.34 s | 2.7 s | 86.9 ms | 25.3 ms | 25.5 ms |
| curated/04-ruff-noqa/tweaked | grep-captures | 58.5 ms | 36.8 ms | 869 ms | 35.6 ms | 27.1 ms | 27.2 ms |
| curated/05-lexer-veryl/compile-single | compile | 65.3 us | 65.2 us | 183 us | 146 us | 296 us | 297 us |
| curated/05-lexer-veryl/single | count-captures | 582 ms | 545 ms | 8.12 s | 230 ms | 19.3 ms | 19.5 ms |
| curated/06-cloud-flare-redos/original | count-spans | 3.67 us | 3.54 us | 15.7 us | 542 ns | 250 ns | 458 ns |
| curated/06-cloud-flare-redos/simplified-long | count-spans | 304 us | 304 us | 67.9 us | 44.8 us | 208 ns | 458 ns |
| curated/06-cloud-flare-redos/simplified-short | count-spans | 3.25 us | 3.25 us | 1.04 us | 542 ns | 83 ns | 83 ns |
| curated/07-unicode-character-data/compile | compile | 11.5 us | 11.5 us | 380 us | 18.9 us | 33 us | 33 us |
| curated/07-unicode-character-data/parse-line | grep-captures | 32.5 ms | 31.2 ms | 381 ms | 24.5 ms | 6.89 ms | 7.47 ms |
| curated/08-words/all-english | count-spans | 3.89 ms | 3.91 ms | 3.4 ms | 1.13 ms | 767 us | 766 us |
| curated/08-words/long-english | count-spans | 1.99 ms | 2 ms | 3.06 ms | 177 us | 133 us | 132 us |
| curated/09-aws-keys/compile-full | compile | 17.3 us | 17.5 us | 96.4 us | 72.9 us | 89.5 us | 89.2 us |
| curated/09-aws-keys/compile-quick | compile | 2.5 us | 2.54 us | 43 us | 10.4 us | 18.3 us | 18.3 us |
| curated/09-aws-keys/full | grep-captures | 403 ms | 404 ms | 13.1 s | 89.8 ms | 23.3 ms | 23.4 ms |
| curated/09-aws-keys/quick | grep | 51 ms | 33.4 ms | 126 ms | 33.8 ms | 21.8 ms | 21.7 ms |
| curated/10-bounded-repeat/capitals | count | 164 ms | 164 ms | 44.1 ms | 16.1 ms | 12.5 ms | 12.5 ms |
| curated/10-bounded-repeat/compile-capitals | compile | 15.7 us | 15.6 us | 191 us | 125 us | 62.8 us | 62.7 us |
| curated/10-bounded-repeat/compile-context | compile | 23.4 us | 23.1 us | 379 us | 91.7 us | 61.4 us | 50.3 us |
| curated/10-bounded-repeat/context | count | 300 ms | 302 ms | 8.95 s | 108 ms | 84.1 ms | 86.5 ms |
| curated/10-bounded-repeat/letters-en | count | 6.14 ms | 6.08 ms | 3.29 ms | 463 us | 296 us | 294 us |
| curated/10-bounded-repeat/letters-ru | count | 8.66 ms | 8.7 ms | failed | 35.4 ms | 520 us | 518 us |
| curated/11-unstructured-to-json/compile | compile | 5.17 us | 5.12 us | 124 us | 12.1 us | 21.2 us | 21.3 us |
| curated/11-unstructured-to-json/extract | grep-captures | 400 us | 399 us | 4.6 ms | 253 us | 333 us | 333 us |
| curated/12-dictionary/compile-single | compile | 5.51 ms | 5.89 ms | 6.04 ms | 4.63 ms | 9.39 ms | 9.22 ms |
| curated/12-dictionary/single | count | 121 ms | 34.9 ms | 119 ms | 14.1 ms | 110 us | 110 us |
| curated/14-quadratic/10x | count | 7.52 ms | 7.53 ms | 71.5 ms | 1.13 ms | 794 us | 794 us |
| curated/14-quadratic/1x | count | 82.5 us | 82.5 us | 784 us | 14.2 us | 6.67 us | 6.67 us |
| curated/14-quadratic/2x | count | 313 us | 313 us | 3 ms | 51.5 us | 29 us | 29 us |
| dictionary/compile/english-10 | compile | 73.6 ms | 82.2 ms | 79.9 ms | 207 ms |  | 83.4 ms |
| dictionary/compile/english-15 | compile | 5.5 ms | 5.9 ms | 5.99 ms | 4.41 ms |  | 9.21 ms |
| dictionary/search/english-15 | count-spans | 122 ms | 34.6 ms | 119 ms | 14.2 ms |  | 110 us |
| folly/awyer-inn-busted | count | 1.37 ms | 1.35 ms | 141 us | 174 us |  | 533 us |
| folly/literal-never-match-frequent | count | 4.01 ms | 4.04 ms | 3.59 ms | 3.92 ms |  | 243 us |
| folly/literal-never-match-rare | count | 120 us | 120 us | 761 us | 173 us |  | 236 us |
| folly/literal-never-match-tricksy | count | 44.2 us | 44.2 us | 214 us | 153 us |  | 24.8 us |
| grep/every-line | grep | 12 ms | 12 ms | 8.86 ms | 7.63 ms |  | 5.09 ms |
| grep/long-words-ascii | grep | 136 ms | 135 ms | 75.9 ms | 20.3 ms |  | 10.5 ms |
| imported/leipzig/awyer-inn | count | 568 ms | 568 ms | 82.2 ms | 34.9 ms |  | 1.77 ms |
| imported/leipzig/bounded-strings-ending-z | count-spans | 567 ms | 567 ms | 5.14 s | 34.9 ms |  | 27.1 ms |
| imported/leipzig/certain-long-strings-ending-x | count | 1.16 s | 1.15 s | 500 ms | 56.1 ms |  | 3.62 ms |
| imported/leipzig/huck-saw | count | 368 ms | 369 ms | 39.9 ms | 34.9 ms |  | 1.37 ms |
| imported/leipzig/ing | count | 443 ms | 443 ms | 12 ms | 41.3 ms |  | 28.3 ms |
| imported/leipzig/ing-whitespace | count | 608 ms | 609 ms | 960 ms | 39.8 ms |  | 6.94 ms |
| imported/leipzig/math-symbols | count | 357 ms | 356 ms | 81.5 ms | 34.8 ms |  | 27.1 ms |
| imported/leipzig/non-ascii-alternate | count | 233 ms | 232 ms | 39.8 ms | 34.8 ms |  | 1.35 ms |
| imported/leipzig/quotes-bounded | count | 327 ms | 329 ms | 3.91 s | 35.9 ms |  | 5.19 ms |
| imported/leipzig/shing | count | 362 ms | 363 ms | 67.2 ms | 35 ms |  | 883 us |
| imported/leipzig/tom-river | count | 387 ms | 381 ms | failed | 34.8 ms |  | 1.63 ms |
| imported/leipzig/tom-sawyer-huckle-fin-insensitive | count | 1.18 s | 1.2 s | failed | 35.1 ms |  | 29.7 ms |
| imported/leipzig/tom-sawyer-huckle-fin-prefix-long | count | 1.46 s | 1.45 s | 53.7 ms | 35 ms |  | 27.1 ms |
| imported/leipzig/tom-sawyer-huckle-fin-prefix-short | count | 1.18 s | 1.18 s | 84.7 ms | 35 ms |  | 27.1 ms |
| imported/leipzig/tom-sawyer-huckle-finn | count | 705 ms | 701 ms | 40 ms | 35 ms |  | 1.44 ms |
| imported/leipzig/twain | count | 1.25 ms | 1.25 ms | 3.12 ms | 1.09 ms |  | 556 us |
| imported/leipzig/twain-insensitive | count | 301 ms | 107 ms | 41 ms | 5.23 ms |  | 1.79 ms |
| imported/leipzig/word-ending-nn | count | 518 ms | 520 ms | 696 ms | 35.9 ms |  | 26.2 ms |
| imported/lh3lh3-reb/date | grep | 649 ms | 628 ms | 67.6 ms | 106 ms |  | 26.1 ms |
| imported/lh3lh3-reb/email | grep | 1.1 s | 1.09 s | 454 ms | 106 ms |  | 21.1 ms |
| imported/lh3lh3-reb/uri | grep | 1.21 s | 1.2 s | 1.44 s | 105 ms |  | 23.5 ms |
| imported/lh3lh3-reb/uri-or-email | grep | 2.28 s | 2.27 s | 8.39 s | 105 ms |  | 59.6 ms |
| imported/mariomka/email | count | 171 ms | 171 ms | failed | 14.9 ms |  | 173 us |
| imported/mariomka/ip | count | 249 ms | 249 ms | 4.83 ms | 14.9 ms |  | 2.23 ms |
| imported/mariomka/uri | count | 164 ms | 166 ms | 2.84 ms | 15.9 ms |  | 960 us |
| imported/regex-redux/regex-redux | regex-redux | 463 ms | 464 ms | 96.7 ms | 48.7 ms |  | 16.8 ms |
| imported/rsc/anchored-literal-long-match | count-spans | 125 ns | 125 ns | 83 ns | 42 ns |  | 41 ns |
| imported/rsc/anchored-literal-long-non-match | count-spans | 42 ns | 41 ns | 42 ns | 1 ns |  | 41 ns |
| imported/rsc/anchored-literal-short-match | count-spans | 125 ns | 125 ns | 83 ns | 42 ns |  | 41 ns |
| imported/rsc/anchored-literal-short-non-match | count-spans | 42 ns | 41 ns | 42 ns | 1 ns |  | 41 ns |
| imported/rsc/easy0-1k | count-spans | 333 ns | 250 ns | 1 us | 208 ns |  | 42 ns |
| imported/rsc/easy0-1mb | count-spans | 16.5 us | 16.5 us | 106 us | 24.7 us |  | 33.2 us |
| imported/rsc/easy0-32 | count-spans | 250 ns | 250 ns | 291 ns | 167 ns |  | 41 ns |
| imported/rsc/easy0-32k | count-spans | 1.12 us | 1.08 us | 4.17 us | 833 ns |  | 1.04 us |
| imported/rsc/easy1-1k | count-spans | 250 ns | 209 ns | 125 ns | 84 ns |  | 42 ns |
| imported/rsc/easy1-1mb | count-spans | 16.4 us | 16.1 us | 291 ns | 84 ns |  | 42 ns |
| imported/rsc/easy1-32 | count-spans | 209 ns | 208 ns | 84 ns | 84 ns |  | 42 ns |
| imported/rsc/easy1-32k | count-spans | 1.04 us | 1 us | 291 ns | 84 ns |  | 42 ns |
| imported/rsc/hard-1k | count-spans | 20.2 us | 20.3 us | 125 ns | 125 ns |  | 83 ns |
| imported/rsc/hard-1mb | count-spans | 27 ms | 26.9 ms | 375 ns | 167 ns |  | 125 ns |
| imported/rsc/hard-32 | count-spans | 875 ns | 875 ns | 208 ns | 167 ns |  | 125 ns |
| imported/rsc/hard-32k | count-spans | 841 us | 841 us | 292 ns | 125 ns |  | 83 ns |
| imported/rsc/literal | count-spans | 125 ns | 83 ns | 209 ns | 83 ns |  | 41 ns |
| imported/rsc/long-needle1 | count-spans | 18.8 ms | 82.5 us | 176 us | 776 us |  | 3.25 us |
| imported/rsc/long-needle2 | count-spans | 18.8 ms | 82.5 us | 196 us | 776 us |  | 389 us |
| imported/rsc/match-class | count-spans | 960 ns | 960 ns | 458 ns | 250 ns |  | 41 ns |
| imported/rsc/match-class-in-range | count-spans | 917 ns | 917 ns | 458 ns | 250 ns |  | 41 ns |
| imported/rsc/match-class-unicode | count-spans | 1.71 us | 1.71 us | 2.63 ms | 417 ns |  | 292 ns |
| imported/rsc/medium-1k | count-spans | 10.8 us | 10.5 us | 125 ns | 125 ns |  | 83 ns |
| imported/rsc/medium-1mb | count-spans | 15.6 ms | 15.6 ms | 292 ns | 125 ns |  | 83 ns |
| imported/rsc/medium-32 | count-spans | 583 ns | 583 ns | 125 ns | 125 ns |  | 83 ns |
| imported/rsc/medium-32k | count-spans | 488 us | 495 us | 292 ns | 125 ns |  | 83 ns |
| imported/rsc/no-exponential | count-spans | 875 ns | 875 ns | 208 ns | 83 ns |  | 42 ns |
| imported/rsc/not-literal | count-spans | 708 ns | 708 ns | 2.38 us | 167 ns |  | 42 ns |
| imported/rsc/one-pass-long-prefix | count-spans | 125 ns | 83 ns | 167 ns | 42 ns |  | 42 ns |
| imported/rsc/one-pass-long-prefix-not | count-spans | 208 ns | 208 ns | 167 ns | 83 ns |  | 42 ns |
| imported/rsc/one-pass-short | count-spans | 333 ns | 333 ns | 500 ns | 83 ns |  | 41 ns |
| imported/rsc/one-pass-short-not | count-spans | 375 ns | 375 ns | 125 ns | 83 ns |  | 42 ns |
| imported/rsc/reallyhard0-1k | count-spans | 20.2 us | 20 us | 7.62 us | 2.42 us |  | 1.79 us |
| imported/rsc/reallyhard0-1mb | count-spans | 26.9 ms | 26.9 ms | 2.58 ms | 2.28 ms |  | 1.78 ms |
| imported/rsc/reallyhard0-32 | count-spans | 875 ns | 875 ns | 3.5 us | 292 ns |  | 167 ns |
| imported/rsc/reallyhard0-32k | count-spans | 841 us | 842 us | 84.9 us | 71.4 us |  | 55.2 us |
| imported/rsc/reallyreallyhard0-1k | count-spans | 24.7 us | 24.4 us | 458 ns | 2.38 us |  | 125 ns |
| imported/rsc/reallyreallyhard0-1mb | count-spans | 32.3 ms | 32.3 ms | 197 us | 2.28 ms |  | 34 us |
| imported/rsc/reallyreallyhard0-32 | count-spans | 542 ns | 542 ns | 375 ns | 250 ns |  | 167 ns |
| imported/rsc/reallyreallyhard0-32k | count-spans | 1.01 ms | 1.01 ms | 6.67 us | 71.2 us |  | 1.12 us |
| imported/rsc/reallyreallyreallyhard0-1k | count-spans | 24.8 us | 24.5 us | 417 ns | 2.42 us |  | 125 ns |
| imported/rsc/reallyreallyreallyhard0-1mb | count-spans | 32.3 ms | 32.3 ms | 197 us | 2.28 ms |  | 33.4 us |
| imported/rsc/reallyreallyreallyhard0-32 | count-spans | 625 ns | 625 ns | 292 ns | 291 ns |  | 208 ns |
| imported/rsc/reallyreallyreallyhard0-32k | count-spans | 1.03 ms | 1.01 ms | 6.67 us | 71.2 us |  | 1.12 us |
| imported/sherlock/before-after-holmes | count-spans | 19.5 ms | 19.5 ms | failed | 1.31 ms |  | 46.8 us |
| imported/sherlock/before-holmes | count-spans | 19.5 ms | 19.5 ms | 163 us | 1.32 ms |  | 47.9 us |
| imported/sherlock/everything-greedy | count-spans | 15.7 ms | 15.7 ms | 27.5 ms | 3.67 ms |  | 3.05 ms |
| imported/sherlock/everything-greedy-nl | count-spans | 14.3 ms | 14 ms | 25.7 ms | 2.59 ms |  | 2.43 ms |
| imported/sherlock/holmes-cochar-watson | count-spans | 13.8 ms | 13.8 ms | 185 ms | 1.3 ms |  | 95.7 us |
| imported/sherlock/holmes-coword-watson | count-spans | 70.3 ms | 70.3 ms | 132 ms | 1.4 ms |  | 498 us |
| imported/sherlock/ing-suffix | count-spans | 16.4 ms | 16.7 ms | 425 us | 1.52 ms |  | 1.15 ms |
| imported/sherlock/ing-suffix-limited-space | count-spans | 22.5 ms | 22.5 ms | 37.4 ms | 1.48 ms |  | 230 us |
| imported/sherlock/letters | count-spans | 51.1 ms | 51.8 ms | failed | 21.6 ms |  | 11.3 ms |
| imported/sherlock/letters-lower | count-spans | 49 ms | 49.5 ms | failed | 21.5 ms |  | 11.1 ms |
| imported/sherlock/letters-upper | count-spans | 16.4 ms | 16.3 ms | 6.92 s | 2.07 ms |  | 1.48 ms |
| imported/sherlock/line-boundary-sherlock-holmes | count-spans | 13.2 ms | 13.2 ms | 1.48 ms | 1.3 ms |  | 24.2 us |
| imported/sherlock/name-alt1 | count-spans | 105 us | 105 us | 1.49 ms | 36.3 us |  | 30 us |
| imported/sherlock/name-alt2 | count-spans | 13.6 ms | 13.6 ms | 1.49 ms | 1.33 ms |  | 82.1 us |
| imported/sherlock/name-alt3 | count-spans | 45.8 ms | 45.8 ms | 1.5 ms | 1.35 ms |  | 89.4 us |
| imported/sherlock/name-alt3-casei | count-spans | 75.4 ms | 73.4 ms | failed | 1.35 ms |  | 1.86 ms |
| imported/sherlock/name-alt4 | count-spans | 13.6 ms | 13.6 ms | 1.53 ms | 1.33 ms |  | 88.2 us |
| imported/sherlock/name-alt4-casei | count-spans | 24.9 ms | 25.6 ms | 4.74 ms | 1.34 ms |  | 150 us |
| imported/sherlock/name-alt5 | count-spans | 19.8 ms | 19.8 ms | 1.49 ms | 1.34 ms |  | 85 us |
| imported/sherlock/name-alt5-casei | count-spans | 34 ms | 34.7 ms | failed | 1.34 ms |  | 169 us |
| imported/sherlock/name-holmes | count-spans | 113 us | 117 us | 152 us | 55.9 us |  | 27 us |
| imported/sherlock/name-holmes-casei | count-spans | 10.8 ms | 3.99 ms | 1.61 ms | 225 us |  | 93 us |
| imported/sherlock/name-sherlock | count-spans | 40.7 us | 41.2 us | 108 us | 28.7 us |  | 21.3 us |
| imported/sherlock/name-sherlock-casei | count-spans | 15.4 ms | 3.91 ms | 1.56 ms | 200 us |  | 70.7 us |
| imported/sherlock/name-sherlock-holmes | count-spans | 51.3 us | 52.1 us | 110 us | 30.9 us |  | 20.8 us |
| imported/sherlock/name-sherlock-holmes-casei | count-spans | 15.4 ms | 3.94 ms | 1.56 ms | 202 us |  | 72.2 us |
| imported/sherlock/name-whitespace | count-spans | 56.7 us | 57.2 us | 110 us | 31.6 us |  | 25.6 us |
| imported/sherlock/no-match-common | count-spans | 536 us | 536 us | 119 us | 483 us |  | 19.2 us |
| imported/sherlock/no-match-really-common | count-spans | 535 us | 536 us | 129 us | 504 us |  | 27.7 us |
| imported/sherlock/no-match-uncommon | count-spans | 10.7 us | 10.7 us | 112 us | 15 us |  | 19.5 us |
| imported/sherlock/quotes | count-spans | 13.2 ms | 13.2 ms | 202 ms | 1.38 ms |  | 324 us |
| imported/sherlock/repeated-class-negation | count-spans | 42.3 ms | 43.7 ms | 2.79 ms | 2.04 ms |  | 46 us |
| imported/sherlock/the-casei | count-spans | 11.8 ms | 5.1 ms | 1.85 ms | 724 us |  | 364 us |
| imported/sherlock/the-lower | count-spans | 1.59 ms | 1.63 ms | 776 us | 990 us |  | 233 us |
| imported/sherlock/the-upper | count-spans | 119 us | 122 us | 177 us | 66.5 us |  | 31.7 us |
| imported/sherlock/word-ending-n | count-spans | 20.1 ms | 20.1 ms | 26 ms | 1.91 ms |  | 1.42 ms |
| imported/sherlock/words | count-spans | 25.6 ms | 25.6 ms | 2.51 ms | 8.13 ms |  | 6.05 ms |
| opt/backtrack/words-english | grep-captures | 25.3 ms | 25.3 ms | 50.5 ms | 6.78 ms |  | 4.22 ms |
| opt/fixed-length/go33484-1 | count | 83 ns | 83 ns | 42.4 us | 42 ns |  | 41 ns |
| opt/fixed-length/go33484-2 | count | 250 ns | 250 ns | 42.5 us | 42 ns |  | 41 ns |
| opt/fixed-length/go33484-3 | count | 916 ns | 916 ns | 16 us | 583 ns |  | 41 ns |
| opt/fixed-length/too-big-ascii | count | 250 ns | 250 ns | 750 ns | 84 ns |  |  |
| opt/fixed-length/too-small-ascii | count | 41 ns | 1 ns | 208 ns | 42 ns |  |  |
| opt/literal-alt/one-pattern | count | 249 us | 71.5 us | 241 us | 47.9 us |  | 250 ns |
| opt/onepass/first-three-words-english | grep-captures | 5.67 ms | 5.68 ms | 20.2 ms | 1.71 ms |  | 1.64 ms |
| opt/onepass/fn-predicate | grep-captures | 27.1 ms | 26.2 ms | 264 ms | 11.1 ms |  | 9.36 ms |
| opt/prefilter/literal-casei-english | count | 15.8 ms | 3.96 ms | 1.58 ms | 197 us |  | 65.5 us |
| opt/prefilter/literal-casei-russian | count | 17.9 ms | 9.79 ms | 1.61 ms | 1.33 ms |  | 82.2 us |
| opt/prefilter/literal-english | count | 30.3 us | 30.2 us | 108 us | 30.3 us |  | 19.8 us |
| opt/prefilter/literal-russian | count | 193 us | 193 us | 1.54 ms | 1.76 ms |  | 19.8 us |
| opt/prefilter/rust-functions | count-captures | 3.64 ms | 3.64 ms | 148 ms | 2.27 ms |  | 645 us |
| opt/reverse-anchored/word-end | count-spans | 14.3 ms | 14.3 ms | 250 ns | 42 ns |  | 42 ns |
| opt/reverse-inner/email | count-spans | 185 ms | 184 ms | failed | 16.1 ms |  | 98.6 us |
| opt/reverse-inner/factored-prefix | count-spans | 38.4 ms | 38.4 ms | failed | 1.33 ms |  | 1.03 ms |
| opt/reverse-inner/holmes | count-spans | 19.8 ms | 19.5 ms | failed | 1.31 ms |  | 47.3 us |
| opt/reverse-inner/no-quadratic-backward | count-spans | 77.3 us | 74.9 us | 102 us | 17.4 us |  | 13 us |
| opt/reverse-inner/no-quadratic-forward | count-spans | 242 us | 244 us | 588 us | 17.4 us |  | 28 us |
| opt/reverse-suffix/holmes | count-spans | 19.5 ms | 19.5 ms | 163 us | 1.32 ms |  | 47.8 us |
| opt/reverse-suffix/no-quadratic | count-spans | 77.3 us | 74.8 us | 78.5 us | 17.4 us |  | 13 us |
| opt/reverse-suffix/unsound-leftmost-first | count | 125 ns | 125 ns | 459 ns | 83 ns |  | 41 ns |
| opt/reverse-suffix/unsound-start-literal-order-mismatch | count | 125 ns | 125 ns | 125 ns | 83 ns |  | 41 ns |
| reported/i1095-word-repetition/ascii-compile | compile | 4.42 us | 4.46 us | 117 us | 108 us |  | 44 us |
| reported/i1095-word-repetition/ascii-search | count-spans | 2 us | 2 us | 5.33 us | 1.17 us |  | 833 ns |
| reported/i1095-word-repetition/unicode-compile | compile | 9.12 us | 9.12 us | 740 ms | 78.1 ms |  | 38.8 ms |
| reported/i1095-word-repetition/unicode-search | count-spans | 4.29 us | 4.29 us | 2.16 s | 2.12 ms |  | 679 us |
| reported/i13-subset-regex/big-ascii | count | 1.32 s | 1.32 s | 2.08 s | 3.75 s |  | 208 ms |
| reported/i13-subset-regex/big-unicode | count | 1.32 s | 1.33 s | 2.13 s | 5.44 s |  | 1.16 s |
| reported/i13-subset-regex/huge-ascii | count | 1.43 s | 1.43 s | 14.5 s | 1.99 s |  | 1.23 s |
| reported/i13-subset-regex/huge-ascii-nosuffixlit | count | 1.43 s | 1.42 s | failed | 1.95 s |  | 1.23 s |
| reported/i13-subset-regex/huge-unicode | count | 1.42 s | 1.42 s | 14.7 s | 2.23 s |  | 1.24 s |
| reported/i13-subset-regex/huge-unicode-nosuffixlit | count | 1.42 s | 1.43 s | failed | 2.16 s |  | 1.23 s |
| reported/i13-subset-regex/original-ascii | count | 1.16 s | 1.15 s | 483 ms | 56.8 ms |  | 3.65 ms |
| reported/i13-subset-regex/original-unicode | count | 1.15 s | 1.15 s | 483 ms | 59.7 ms |  | 53.6 ms |
| reported/i787-keywords/ascii | count-spans | 134 ms | 134 ms | 115 ms | 390 us |  | 1.13 ms |
| reported/i787-keywords/compile | compile | 39.3 us | 39.4 us | 87.8 us | 79.6 us |  | 421 us |
| reported/i787-keywords/opt-ascii | count-spans | 8.4 ms | 8.39 ms | 10.5 ms | 390 us |  | 409 us |
| slow/quadratic-haystack-1x | count | 82.5 us | 82.6 us | 782 us | 14.2 us |  | 6.67 us |
| slow/quadratic-haystack-2x | count | 313 us | 313 us | 2.95 ms | 49.9 us |  | 29 us |
| slow/quadratic-regex-1x | count | 1.65 ms | 1.65 ms | 3.49 ms | 27.7 us |  | 13.5 us |
| slow/quadratic-regex-2x | count | 12.9 ms | 12.9 ms | 27 ms | 97.6 us |  | 58.5 us |
| unicode/codepoints/any-all | count-spans | 28.3 ms | 28.3 ms | failed | 19.1 ms |  | 14.4 ms |
| unicode/codepoints/any-one | count | 111 ms | 119 ms | 744 ms | 53.9 ms |  | 14.4 ms |
| unicode/codepoints/contiguous-greek | count | 23.4 ms | 23.4 ms | failed | 9.53 ms |  | 7.42 ms |
| unicode/codepoints/letters-one | count | failed | failed | failed | 1.79 s |  | 369 ms |
| unicode/compile/fifty-letters | compile | 5.58 us | 5.58 us | 88.4 ms | 15.9 ms |  | 7.25 ms |
| unicode/compile/fifty-letters-ascii | compile | 1.25 us | 1.29 us | 21.9 us | 8.54 us |  | 12.5 us |
| unicode/compile/match-every-line | compile | 500 ns | 500 ns | 6.88 us | 3.29 us |  | 60.1 us |
| unicode/compile/match-every-line-ascii | compile | 500 ns | 500 ns | 6.92 us | 2.46 us |  | 15.5 us |
| unicode/compile/negated-class-matches-codepoint | compile | 250 ns | 292 ns | 9.12 us | 2.58 us |  | 48.1 us |
| unicode/compile/one-letter | compile | 6.92 us | 6.92 us | 1.28 ms | 473 us |  | 154 us |
| unicode/overlapping-words/ascii | grep-captures | 13.1 ms | 13.1 ms | 62.9 ms | 1.48 ms |  | 1.32 ms |
| unicode/overlapping-words/english | grep-captures | 22.5 ms | 22.2 ms | failed | 89.3 ms |  | 9.24 ms |
| unicode/overlapping-words/russian | grep-captures | 8.05 ms | 8.04 ms | failed | 98 ms |  | 9.86 ms |
| unicode/word/around-holmes-english | count-spans | 22.6 ms | 22.6 ms | 37.7 ms | 1.33 ms |  | 20.2 us |
| unicode/word/boundary-any-english | count-spans | 31.6 ms | 31.9 ms | 28.6 ms | 8.91 ms |  | 6.02 ms |
| unicode/word/boundary-long-english | count-spans | 15.5 ms | 15.4 ms | 23.5 ms | 1.36 ms |  | 1.02 ms |
| wild/bibleref/compile | compile | 12.7 us | 12.5 us | 780 us | 458 us |  | 335 us |
| wild/bibleref/line | grep-captures | 60.7 ms | 60.5 ms | failed | 1.96 ms |  | 1.16 ms |
| wild/bibleref/long | count-captures | 65.2 ms | 65.2 ms | failed | 1.56 ms |  | 1.09 ms |
| wild/bibleref/short | count-captures | 1.96 us | 1.96 us | 1.14 ms | 6.04 us |  | 1.12 us |
| wild/caddy/caddy | count-captures | 1.12 us | 1.08 us | 1.38 us | 960 ns |  | 292 ns |
| wild/dot-star-capture/rust-src-tools | count-captures | 385 ms | 382 ms | 20.7 ms | 418 ms |  | 18.1 ms |
| wild/rustsec-cargo-audit/both-alternate | count-captures | 629 us | 619 us | 116 ms | 441 us |  | 286 us |
| wild/rustsec-cargo-audit/both-slashes | count-captures | 632 us | 631 us | 106 ms | 442 us |  | 285 us |
| wild/rustsec-cargo-audit/original-unix | count-captures | 601 us | 599 us | 106 ms | 434 us |  | 285 us |
| wild/rustsec-cargo-audit/original-windows | count-captures | 560 us | 563 us | 93.9 ms | 389 us |  | 262 us |
| wild/url/compile | compile | 1.53 ms | 1.88 ms | 6.43 ms | 2.51 ms |  | 3.81 ms |
| wild/url/search | count-spans | 2.76 s | 2.43 s | failed | 85.8 ms |  | 90.4 ms |

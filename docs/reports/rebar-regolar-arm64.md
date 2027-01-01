# Regolar next to Rust, RE2 and PCRE2

1 January 2027, Apple M1 Max. The curated search tests of [rebar](https://github.com/BurntSushi/rebar) that Go can run: 31 tests.

## In short

- **Level with RE2.** Regolar takes 1.1 times as long as RE2 on the middle test, and is faster on 13 of 31. Go takes 6.3 times as long.
- **Not level with Rust.** 3.5 times as long on the middle test, where Go takes 16.8 times. 14 of 31 are within twice Rust's time or faster, 7 take over ten times as long.
- **The gaps** are fixed words, several words, text that is not ASCII, and `.*`.
- All answers are right.

## What ran

| Engine | Version |
|---|---|
| go/regexp | Go 1.27.5 |
| go/regolar | 3aaea7f, branch explore-series: the four changes and the longer rest |
| go/regolar-small | a0e37be, branch explore-small |
| go/regolar-no-onepass | ce76594, branch explore-no-onepass |
| rust/regex-current | 1.13.2 |
| re2 | 2025-11-05 |
| pcre2/jit | 10.47, from rebar's own source |

Rebar is at 463d00f with [extra-engines.patch](../../rebar/extra-engines.patch), and [add-regolar.py](../../rebar/add-regolar.py) copies Regolar into it. Default times: 3 seconds for each test after 1.5 seconds of warm-up. One run of 17 minutes, with a load of 2 to 3. Raw results are in [data/rebar-regolar-arm64-2027-01-01](data/rebar-regolar-arm64-2027-01-01), and `rebar/contenders.py` makes the tables.

**PCRE2 backtracks and has no limit on its time.** One test takes it 24 ms and Regolar 45 us. Go, Rust and RE2 always take time in proportion to the text. Two changes to its build are in the patch: the POSIX wrapper is left out, as its header is missing, and the JIT is on, which rebar turns off for Apple chips.

## Answers

Every engine ran every one of these tests once first, and all were right. Regolar also ran all other tests of rebar for Go and answers them as Go does. In `letters-one` both differ from rebar, because Go 1.27 has the letters of Unicode 17.

## Limits

One run on one machine. Differences of a few percent mean little. Most tests are long texts with many matches, so an average over them is not what a program would gain. Some kinds have one to three tests.

## Results

Time taken by the first engine divided by time taken by the second: above 1, the first is slower.

### Times Rust

| Engine | Tests | Median | Geometric mean | Faster | Within 2 | Within 5 | 5 to 10 | Over 10 |
|---|---|---|---|---|---|---|---|---|
| go/regexp | 31 | 16.8 | 27.3 | 0 | 1 | 5 | 4 | 21 |
| go/regolar | 31 | 3.50 | 4.21 | 3 | 11 | 3 | 7 | 7 |
| go/regolar-small | 31 | 4.57 | 5.71 | 0 | 12 | 4 | 6 | 9 |
| go/regolar-no-onepass | 31 | 4.81 | 5.73 | 0 | 12 | 4 | 5 | 10 |

### Times RE2

| Engine | Tests | Median | Geometric mean | Faster | Within 2 | Within 5 | 5 to 10 | Over 10 |
|---|---|---|---|---|---|---|---|---|
| go/regexp | 31 | 6.34 | 5.68 | 3 | 4 | 5 | 7 | 12 |
| go/regolar | 31 | 1.11 | 0.87 | 13 | 10 | 7 | 1 | 0 |
| go/regolar-small | 31 | 1.19 | 1.19 | 12 | 13 | 3 | 3 | 0 |
| go/regolar-no-onepass | 31 | 1.19 | 1.19 | 13 | 12 | 3 | 3 | 0 |

### Times PCRE2

| Engine | Tests | Median | Geometric mean | Faster | Within 2 | Within 5 | 5 to 10 | Over 10 |
|---|---|---|---|---|---|---|---|---|
| go/regexp | 30 | 10.8 | 10.7 | 2 | 2 | 1 | 8 | 17 |
| go/regolar | 30 | 1.49 | 1.93 | 9 | 8 | 3 | 2 | 8 |
| go/regolar-small | 30 | 2.06 | 2.12 | 8 | 7 | 5 | 2 | 8 |
| go/regolar-no-onepass | 30 | 2.05 | 2.12 | 9 | 6 | 5 | 2 | 8 |

### By kind: geometric mean (median)

| Kind | Tests | Go / Rust | Regolar / Rust | Go / RE2 | Regolar / RE2 | Regolar / PCRE2 | Regolar / Go |
|---|---|---|---|---|---|---|---|
| Words in either case | 4 | 129 (160) | 7.20 (7.85) | 34.3 (39.8) | 1.92 (2.14) | 6.18 (8.02) | 0.06 (0.05) |
| One fixed word | 3 | 9.75 (9.82) | 9.81 (9.82) | 0.50 (0.32) | 0.50 (0.32) | 9.09 (10.6) | 1.01 (1.00) |
| Several words | 3 | 231 (212) | 21.0 (23.7) | 15.1 (15.5) | 1.37 (2.17) | 4.19 (4.73) | 0.09 (0.14) |
| No fixed word | 11 | 21.1 (12.7) | 2.44 (1.74) | 6.80 (6.34) | 0.78 (0.99) | 0.65 (0.83) | 0.12 (0.09) |
| Groups | 7 | 6.95 (4.76) | 3.14 (1.67) | 2.62 (1.67) | 1.18 (1.28) | 3.82 (2.66) | 0.45 (0.66) |
| Short texts | 2 | 18.1 (23.4) | 3.46 (4.37) | 6.22 (6.23) | 1.19 (1.19) | 0.21 (0.21) | 0.19 (0.19) |
| Long lists | 1 | 1108 (1108) | 1.44 (1.44) | 8.60 (8.60) | 0.01 (0.01) | - | 0.00 (0.00) |

### Every test

| Test | Kind | Go | Regolar | Rust | RE2 | PCRE2 | Regolar GB/s | × Rust | × RE2 | × PCRE2 | Small / Regolar | No one-pass / Regolar |
|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 06-cloud-flare-redos/simplified-long | No fixed word | 322 us | 45.2 us | 458 ns | 44.8 us | 24.1 ms | 0.22 | 98.8 | 1.01 | 0.00 | 0.93 | 0.93 |
| 02-literal-alternate/sherlock-zh | Several words | 20.6 ms | 5.47 ms | 97.1 us | 1.84 ms | 403 us | 0.15 | 56.3 | 2.97 | 13.6 | 0.98 | 0.98 |
| 01-literal/sherlock-casei-ru | Words in either case | 47.8 ms | 7.19 ms | 268 us | 3.58 ms | 114 us | 0.22 | 26.8 | 2.01 | 63.2 | 0.95 | 0.95 |
| 02-literal-alternate/sherlock-ru | Several words | 54.2 ms | 7.62 ms | 321 us | 3.51 ms | 1.61 ms | 0.21 | 23.7 | 2.17 | 4.73 | 0.85 | 0.84 |
| 05-lexer-veryl/single | Groups | 567 ms | 327 ms | 18.8 ms | 224 ms | 14.8 ms | 0.00 | 17.4 | 1.46 | 22.2 | 1.01 | 1.01 |
| 01-literal/sherlock-ru | One fixed word | 823 us | 861 us | 63.9 us | 4.89 ms | 67.2 us | 1.82 | 13.5 | 0.18 | 12.8 | 0.99 | 0.99 |
| 03-date/ascii | No fixed word | 852 ms | 22 ms | 2.18 ms | 3.43 ms | 14.9 ms | 0.01 | 10.1 | 6.43 | 1.47 | 0.97 | 1.00 |
| 01-literal/sherlock-zh | One fixed word | 282 us | 282 us | 28.8 us | 876 us | 26.6 us | 2.88 | 9.82 | 0.32 | 10.6 | 0.98 | 0.97 |
| 01-literal/sherlock-casei-en | Words in either case | 24 ms | 1.11 ms | 126 us | 353 us | 75.1 us | 0.81 | 8.82 | 3.14 | 14.8 | 1.60 | 1.60 |
| 01-literal/sherlock-en | One fixed word | 273 us | 266 us | 37.3 us | 120 us | 48.2 us | 3.38 | 7.14 | 2.21 | 5.52 | 0.99 | 1.02 |
| 06-cloud-flare-redos/simplified-short | Short texts | 3.17 us | 584 ns | 83 ns | 542 ns | 3.21 us | 0.17 | 7.04 | 1.08 | 0.18 | 1.00 | 1.00 |
| 04-ruff-noqa/real | Groups | 1.31 s | 178 ms | 25.6 ms | 89.6 ms | 67 ms | 0.18 | 6.98 | 1.99 | 2.66 | 0.97 | 0.97 |
| 02-literal-alternate/sherlock-en | Several words | 40.1 ms | 807 us | 116 us | 2.02 ms | 703 us | 1.11 | 6.93 | 0.40 | 1.15 | 2.17 | 2.17 |
| 02-literal-alternate/sherlock-casei-ru | Words in either case | 171 ms | 8.25 ms | 1.2 ms | 3.63 ms | 6.65 ms | 0.19 | 6.88 | 2.27 | 1.24 | 0.81 | 0.80 |
| 07-unicode-character-data/parse-line | Groups | 31.7 ms | 31.5 ms | 6.66 ms | 24.6 ms | 3.56 ms | 0.06 | 4.73 | 1.28 | 8.85 | 0.97 | 1.02 |
| 10-bounded-repeat/context | No fixed word | 299 ms | 302 ms | 86.3 ms | 108 ms | 27.1 ms | 0.02 | 3.50 | 2.80 | 11.1 | 1.00 | 1.00 |
| 10-bounded-repeat/letters-ru | No fixed word | 8.69 ms | 1.58 ms | 518 us | 35.3 ms | 1.05 ms | 0.16 | 3.05 | 0.04 | 1.50 | 1.01 | 1.01 |
| 10-bounded-repeat/letters-en | No fixed word | 6.24 ms | 515 us | 296 us | 464 us | 621 us | 0.29 | 1.74 | 1.11 | 0.83 | 0.87 | 0.87 |
| 08-words/all-english | No fixed word | 3.71 ms | 1.31 ms | 753 us | 1.13 ms | 433 us | 0.06 | 1.74 | 1.16 | 3.02 | 1.03 | 1.03 |
| 14-quadratic/1x | No fixed word | 82.5 us | 11.4 us | 6.67 us | 14.2 us | 14.4 us | 0.01 | 1.71 | 0.80 | 0.79 | 1.43 | 1.44 |
| 06-cloud-flare-redos/original | Short texts | 3.58 us | 708 ns | 417 ns | 542 ns | 2.96 us | 0.15 | 1.70 | 1.31 | 0.24 | 0.94 | 0.94 |
| 04-ruff-noqa/tweaked | Groups | 58.4 ms | 44.8 ms | 26.9 ms | 35 ms | 25.2 ms | 0.73 | 1.67 | 1.28 | 1.78 | 1.04 | 1.03 |
| 02-literal-alternate/sherlock-casei-en | Words in either case | 65.7 ms | 1.92 ms | 1.16 ms | 2.02 ms | 1.52 ms | 0.47 | 1.66 | 0.95 | 1.26 | 0.91 | 0.91 |
| 09-aws-keys/quick | Groups | 51 ms | 33.5 ms | 21.8 ms | 33.8 ms | 39.7 ms | 0.97 | 1.54 | 0.99 | 0.85 | 1.01 | 0.99 |
| 09-aws-keys/full | Groups | 395 ms | 34.5 ms | 23.4 ms | 89.4 ms | 32.8 ms | 0.94 | 1.48 | 0.39 | 1.05 | 1.19 | 1.19 |
| 12-dictionary/single | Long lists | 122 ms | 158 us | 110 us | 14.1 ms | - | 0.39 | 1.44 | 0.01 | - | 771 | 786 |
| 11-unstructured-to-json/extract | Groups | 413 us | 460 us | 333 us | 257 us | 32.3 us | 0.05 | 1.38 | 1.79 | 14.2 | 0.88 | 0.88 |
| 08-words/long-english | No fixed word | 1.93 ms | 170 us | 129 us | 172 us | 345 us | 0.45 | 1.32 | 0.99 | 0.49 | 0.87 | 0.87 |
| 14-quadratic/2x | No fixed word | 316 us | 26.7 us | 29 us | 49.9 us | 53.6 us | 0.01 | 0.92 | 0.54 | 0.50 | 1.83 | 1.83 |
| 10-bounded-repeat/capitals | No fixed word | 164 ms | 8.09 ms | 12.9 ms | 16.1 ms | 6.08 ms | 0.91 | 0.63 | 0.50 | 1.33 | 1.71 | 1.71 |
| 14-quadratic/10x | No fixed word | 7.56 ms | 372 us | 858 us | 1.2 ms | 1.31 ms | 0.00 | 0.43 | 0.31 | 0.28 | 2.79 | 2.85 |

Failed: none

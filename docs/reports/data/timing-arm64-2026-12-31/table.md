Against go. A change is real if it is unlikely to be chance (p < 0.05 after Holm's correction for the number of benchmarks). A benchmark is too noisy if its times vary so much that a slowdown of 5% might not be found.

| Engine | Benchmarks | Really slower | Really faster | No real change | Too noisy to say | Over the limit | Time, geometric mean |
|---|---|---|---|---|---|---|---|
| go-again | 198 | 0 | 0 | 182 | 16 | 0 | +0.1% |
| slow5 | 198 | 191 | 0 | 4 | 3 | 182 | +8.6% |
| grafana | 198 | 26 | 24 | 134 | 14 | 12 | -6.2% |
| go1.28rc1 | 198 | 0 | 2 | 180 | 16 | 0 | -0.2% |

## go-again

| Benchmark | go | go-again | Change | p | |
|---|---|---|---|---|---|
| goown Find | 102 ns | 102 ns | -0.2% | 0.84 |  |
| goown FindAllNoMatches | 51 ns | 51 ns | +0.1% | 0.62 |  |
| goown FindAllTenMatches | 1.53 µs | 1.54 µs | +0.6% | 0.28 |  |
| goown FindString | 102 ns | 102 ns | +0.2% | 0.88 |  |
| goown FindSubmatch | 117 ns | 118 ns | +0.3% | 0.34 |  |
| goown FindStringSubmatch | 114 ns | 114 ns | +0.3% | 0.88 |  |
| goown Literal | 32.7 ns | 32.9 ns | +0.3% | 0.56 |  |
| goown NotLiteral | 627 ns | 626 ns | -0.2% | 0.26 |  |
| goown MatchClass | 914 ns | 914 ns | +0.0% | 0.55 |  |
| goown MatchClass_InRange | 840 ns | 841 ns | +0.2% | 0.14 |  |
| goown ReplaceAll | 548 ns | 551 ns | +0.6% | 0.6 |  |
| goown AnchoredLiteralShortNonMatch | 23 ns | 23 ns | -0.0% | 0.99 |  |
| goown AnchoredLiteralLongNonMatch | 23 ns | 23 ns | +0.0% | 0.93 |  |
| goown AnchoredShortMatch | 46.2 ns | 46.2 ns | -0.0% | 0.86 |  |
| goown AnchoredLongMatch | 46.1 ns | 46.2 ns | +0.2% | 0.21 |  |
| goown OnePassShortA | 230 ns | 230 ns | -0.2% | 0.37 |  |
| goown NotOnePassShortA | 262 ns | 262 ns | +0.0% | 0.9 |  |
| goown OnePassShortB | 175 ns | 175 ns | -0.1% | 0.51 |  |
| goown NotOnePassShortB | 172 ns | 172 ns | +0.0% | 0.82 |  |
| goown OnePassLongPrefix | 40.4 ns | 40.5 ns | +0.1% | 0.46 |  |
| goown OnePassLongNotPrefix | 131 ns | 131 ns | +0.0% | 0.84 |  |
| goown MatchParallelShared | 12.8 ns | 12.6 ns | -1.9% | 0.31 | too noisy |
| goown MatchParallelCopied | 12.9 ns | 12.6 ns | -2.1% | 0.17 | too noisy |
| goown QuoteMetaAll | 29.5 ns | 29.6 ns | +0.2% | 0.7 |  |
| goown QuoteMetaNone | 20.7 ns | 20.7 ns | -0.0% | 0.6 |  |
| goown Compile/Onepass | 1.71 µs | 1.7 µs | -0.3% | 0.76 |  |
| goown Compile/Medium | 3.98 µs | 3.98 µs | +0.1% | 0.72 |  |
| goown Compile/Hard | 36.6 µs | 36.7 µs | +0.2% | 0.58 |  |
| goown Match/Easy0/16 | 2.13 ns | 2.14 ns | +0.1% | 0.55 |  |
| goown Match/Easy0/32 | 25.4 ns | 25.4 ns | +0.0% | 1 |  |
| goown Match/Easy0/1K | 203 ns | 203 ns | +0.0% | 0.41 |  |
| goown Match/Easy0/32K | 3.78 µs | 3.79 µs | +0.2% | 0.38 |  |
| goown Match/Easy0/1M | 213 µs | 213 µs | +0.1% | 0.86 |  |
| goown Match/Easy0/32M | 6.96 ms | 6.96 ms | -0.0% | 0.88 |  |
| goown Match/Easy0i/16 | 2.14 ns | 2.14 ns | +0.1% | 0.3 |  |
| goown Match/Easy0i/32 | 458 ns | 459 ns | +0.0% | 0.8 |  |
| goown Match/Easy0i/1K | 13.3 µs | 13.3 µs | -0.0% | 0.76 |  |
| goown Match/Easy0i/32K | 534 µs | 534 µs | +0.0% | 0.48 |  |
| goown Match/Easy0i/1M | 17.1 ms | 17.1 ms | -0.0% | 0.53 |  |
| goown Match/Easy0i/32M | 549 ms | 550 ms | +0.3% | 0.66 |  |
| goown Match/Easy1/16 | 2.13 ns | 2.14 ns | +0.0% | 0.38 |  |
| goown Match/Easy1/32 | 23.9 ns | 23.9 ns | -0.0% | 0.97 |  |
| goown Match/Easy1/1K | 382 ns | 376 ns | -1.6% | 0.24 |  |
| goown Match/Easy1/32K | 17.4 µs | 17.4 µs | +0.0% | 0.84 |  |
| goown Match/Easy1/1M | 603 µs | 603 µs | -0.1% | 0.93 |  |
| goown Match/Easy1/32M | 19.3 ms | 19.3 ms | +0.0% | 0.46 |  |
| goown Match/Medium/16 | 2.14 ns | 2.14 ns | +0.0% | 0.84 |  |
| goown Match/Medium/32 | 510 ns | 510 ns | +0.1% | 0.56 |  |
| goown Match/Medium/1K | 15.4 µs | 15.3 µs | -0.6% | 0.62 |  |
| goown Match/Medium/32K | 602 µs | 604 µs | +0.4% | 0.3 |  |
| goown Match/Medium/1M | 19.4 ms | 19.4 ms | +0.1% | 0.86 |  |
| goown Match/Medium/32M | 622 ms | 621 ms | -0.2% | 0.86 |  |
| goown Match/Hard/16 | 2.13 ns | 2.13 ns | +0.0% | 0.6 |  |
| goown Match/Hard/32 | 623 ns | 623 ns | -0.1% | 0.62 |  |
| goown Match/Hard/1K | 19.6 µs | 19.6 µs | -0.0% | 1 |  |
| goown Match/Hard/32K | 809 µs | 810 µs | +0.1% | 0.7 |  |
| goown Match/Hard/1M | 25.9 ms | 25.9 ms | -0.1% | 0.29 |  |
| goown Match/Hard/32M | 832 ms | 831 ms | -0.1% | 0.68 |  |
| goown Match/Hard1/16 | 1.74 µs | 1.74 µs | -0.3% | 0.19 |  |
| goown Match/Hard1/32 | 3.38 µs | 3.38 µs | +0.1% | 0.74 |  |
| goown Match/Hard1/1K | 105 µs | 105 µs | +0.1% | 0.99 |  |
| goown Match/Hard1/32K | 3.87 ms | 3.87 ms | -0.0% | 0.38 |  |
| goown Match/Hard1/1M | 124 ms | 124 ms | +0.0% | 0.93 |  |
| goown Match/Hard1/32M | 3.98 s | 3.97 s | -0.2% | 0.7 |  |
| goown Match_onepass_regex/16 | 166 ns | 166 ns | +0.1% | 0.31 |  |
| goown Match_onepass_regex/32 | 299 ns | 299 ns | -0.0% | 0.7 |  |
| goown Match_onepass_regex/1K | 8.58 µs | 8.58 µs | -0.0% | 0.82 |  |
| goown Match_onepass_regex/32K | 274 µs | 273 µs | -0.1% | 0.99 |  |
| goown Match_onepass_regex/1M | 8.75 ms | 8.76 ms | +0.1% | 0.51 |  |
| goown Match_onepass_regex/32M | 281 ms | 280 ms | -0.1% | 0.99 |  |
| syntax EmptyOpContext | 92.1 ns | 92 ns | -0.0% | 0.84 |  |
| syntax IsWordChar | 110 ns | 109 ns | -0.3% | 0.14 |  |
| cases Compile/Literal | 1.43 µs | 1.43 µs | -0.2% | 0.37 | too noisy |
| cases Compile/OnePass | 4.41 µs | 4.43 µs | +0.4% | 0.7 |  |
| cases Compile/Date | 1.96 µs | 1.96 µs | +0.1% | 0.7 | too noisy |
| cases Compile/Email | 1.56 µs | 1.56 µs | -0.4% | 0.8 |  |
| cases Compile/FoldWord | 1.93 µs | 1.93 µs | -0.2% | 0.68 |  |
| cases Compile/KeyValue | 8.85 µs | 8.82 µs | -0.4% | 0.95 |  |
| cases Compile/Unicode | 8.64 µs | 8.59 µs | -0.5% | 0.28 |  |
| cases Compile/WordList | 5.38 µs | 5.38 µs | -0.1% | 0.68 |  |
| cases CompileAndSearch/Literal | 1.61 µs | 1.61 µs | +0.1% | 0.82 |  |
| cases CompileAndSearch/OnePass | 4.52 µs | 4.52 µs | +0.1% | 0.41 |  |
| cases CompileAndSearch/Date | 2.82 µs | 2.83 µs | +0.2% | 0.53 |  |
| cases CompileAndSearch/Email | 2.81 µs | 2.8 µs | -0.3% | 0.88 |  |
| cases CompileAndSearch/FoldWord | 5.17 µs | 5.2 µs | +0.6% | 0.6 |  |
| cases CompileAndSearch/KeyValue | 11.3 µs | 11.4 µs | +0.2% | 0.84 |  |
| cases CompileAndSearch/Unicode | 9.99 µs | 10 µs | +0.4% | 0.6 |  |
| cases CompileAndSearch/WordList | 10.2 µs | 10.2 µs | -0.0% | 0.64 |  |
| cases FirstSearch/Literal | 23.4 µs | 23.4 µs | -0.1% | 0.38 |  |
| cases FirstSearch/OnePass | 9.68 µs | 9.67 µs | -0.2% | 0.99 |  |
| cases FirstSearch/Date | 753 µs | 756 µs | +0.3% | 0.15 |  |
| cases FirstSearch/Email | 1.18 ms | 1.17 ms | -0.2% | 0.44 |  |
| cases FirstSearch/FoldWord | 3.13 ms | 3.13 ms | +0.2% | 0.41 |  |
| cases FirstSearch/KeyValue | 2.88 ms | 2.88 ms | -0.0% | 0.8 |  |
| cases FirstSearch/Unicode | 1.08 ms | 1.09 ms | +0.5% | 0.49 |  |
| cases FirstSearch/WordList | 4.72 ms | 4.72 ms | -0.0% | 0.7 |  |
| cases Search/Literal/100/hit | 160 ns | 159 ns | -0.1% | 0.95 |  |
| cases Search/Literal/100/miss | 46.2 ns | 46.2 ns | +0.1% | 0.7 | too noisy |
| cases Search/Literal/10000/hit | 1 µs | 1.03 µs | +3.4% | 0.2 | too noisy |
| cases Search/Literal/10000/miss | 1.59 µs | 1.56 µs | -1.8% | 0.97 | too noisy |
| cases Search/OnePass/100/hit | 74.8 ns | 74.7 ns | -0.0% | 0.95 |  |
| cases Search/OnePass/100/miss | 74.7 ns | 74.8 ns | +0.1% | 0.35 |  |
| cases Search/OnePass/10000/hit | 74.7 ns | 74.7 ns | -0.0% | 0.95 |  |
| cases Search/OnePass/10000/miss | 74.7 ns | 74.7 ns | +0.0% | 0.64 |  |
| cases Search/Date/100/hit | 908 ns | 911 ns | +0.4% | 0.38 |  |
| cases Search/Date/100/miss | 1.75 µs | 1.76 µs | +0.1% | 0.28 |  |
| cases Search/Date/10000/hit | 86.6 µs | 86.6 µs | +0.1% | 0.82 |  |
| cases Search/Date/10000/miss | 172 µs | 173 µs | +0.3% | 0.74 |  |
| cases Search/Email/100/hit | 1.2 µs | 1.2 µs | +0.0% | 0.76 |  |
| cases Search/Email/100/miss | 2.29 µs | 2.3 µs | +0.3% | 0.72 |  |
| cases Search/Email/10000/hit | 114 µs | 114 µs | -0.2% | 0.55 |  |
| cases Search/Email/10000/miss | 227 µs | 227 µs | +0.1% | 0.23 |  |
| cases Search/FoldWord/100/hit | 3.17 µs | 3.19 µs | +0.5% | 0.21 |  |
| cases Search/FoldWord/100/miss | 3.17 µs | 3.16 µs | -0.4% | 0.22 |  |
| cases Search/FoldWord/10000/hit | 309 µs | 308 µs | -0.2% | 0.9 |  |
| cases Search/FoldWord/10000/miss | 308 µs | 307 µs | -0.3% | 0.41 |  |
| cases Search/KeyValue/100/hit | 2.3 µs | 2.3 µs | +0.2% | 0.74 |  |
| cases Search/KeyValue/100/miss | 5.79 µs | 5.8 µs | +0.2% | 0.99 |  |
| cases Search/KeyValue/10000/hit | 337 µs | 336 µs | -0.1% | 0.72 |  |
| cases Search/KeyValue/10000/miss | 669 µs | 670 µs | +0.1% | 0.3 |  |
| cases Search/Unicode/100/hit | 1.16 µs | 1.16 µs | +0.1% | 0.22 |  |
| cases Search/Unicode/100/miss | 2.09 µs | 2.09 µs | +0.1% | 0.51 |  |
| cases Search/Unicode/10000/hit | 104 µs | 104 µs | +0.0% | 0.58 |  |
| cases Search/Unicode/10000/miss | 208 µs | 208 µs | +0.1% | 0.33 |  |
| cases Search/WordList/100/hit | 4.57 µs | 4.58 µs | +0.2% | 0.6 |  |
| cases Search/WordList/100/miss | 9.72 µs | 9.7 µs | -0.3% | 0.88 |  |
| cases Search/WordList/10000/hit | 618 µs | 618 µs | -0.1% | 0.6 |  |
| cases Search/WordList/10000/miss | 1.23 ms | 1.23 ms | -0.0% | 0.84 |  |
| cases NotASCII/French/Words | 358 µs | 360 µs | +0.6% | 0.76 |  |
| cases NotASCII/French/Dot | 236 µs | 235 µs | -0.0% | 0.93 |  |
| cases NotASCII/French/FoldMiss | 639 µs | 639 µs | -0.1% | 0.84 |  |
| cases NotASCII/French/Class | 110 µs | 110 µs | -0.3% | 0.33 |  |
| cases NotASCII/French/ASCIIMiss | 178 µs | 178 µs | +0.1% | 1 |  |
| cases NotASCII/Russian/Words | 178 µs | 179 µs | +0.3% | 0.23 |  |
| cases NotASCII/Russian/Dot | 183 µs | 183 µs | +0.0% | 0.95 |  |
| cases NotASCII/Russian/FoldMiss | 108 µs | 108 µs | -0.1% | 0.68 |  |
| cases NotASCII/Russian/Class | 139 µs | 139 µs | -0.1% | 0.24 |  |
| cases NotASCII/Russian/ASCIIMiss | 81.3 µs | 81.3 µs | -0.1% | 0.78 |  |
| cases NotASCII/Japanese/Words | 82.2 µs | 82.2 µs | +0.0% | 0.68 |  |
| cases NotASCII/Japanese/Dot | 109 µs | 109 µs | +0.0% | 0.68 |  |
| cases NotASCII/Japanese/FoldMiss | 66 µs | 66.1 µs | +0.1% | 0.41 |  |
| cases NotASCII/Japanese/Class | 106 µs | 106 µs | -0.0% | 0.72 |  |
| cases NotASCII/Japanese/ASCIIMiss | 46 µs | 46 µs | +0.0% | 0.3 |  |
| cases ManyStates/Tail12 | 1.97 ms | 1.97 ms | +0.1% | 0.44 |  |
| cases ManyStates/Tail20 | 2.62 ms | 2.62 ms | +0.0% | 0.28 |  |
| cases ManyStates/Counted | 15.6 ms | 15.6 ms | -0.0% | 0.9 |  |
| cases ManyStates/Words | 11.4 ms | 11.4 ms | +0.1% | 0.33 |  |
| cases DenseMatches/Letter/1000 | 47.7 µs | 47.9 µs | +0.4% | 0.43 |  |
| cases DenseMatches/Word/1000 | 24.4 µs | 24.5 µs | +0.5% | 0.18 |  |
| cases DenseMatches/Space/1000 | 13.3 µs | 13.1 µs | -1.3% | 0.88 | too noisy |
| cases DenseMatches/Empty/1000 | 50.6 µs | 50.6 µs | -0.1% | 0.95 |  |
| cases DenseMatches/Boundary/1000 | 43.3 µs | 43.6 µs | +0.6% | 0.19 |  |
| cases DenseMatches/Pair/1000 | 46.7 µs | 46.9 µs | +0.5% | 0.4 |  |
| cases DenseMatches/Replace/1000 | 28.1 µs | 28.1 µs | -0.1% | 0.72 |  |
| cases DenseMatches/Letter/10000 | 708 µs | 726 µs | +2.6% | 0.41 | too noisy |
| cases DenseMatches/Word/10000 | 299 µs | 300 µs | +0.2% | 0.31 |  |
| cases DenseMatches/Space/10000 | 186 µs | 187 µs | +0.9% | 0.78 | too noisy |
| cases DenseMatches/Empty/10000 | 901 µs | 956 µs | +6.1% | 0.15 | too noisy |
| cases DenseMatches/Boundary/10000 | 667 µs | 673 µs | +0.9% | 0.22 | too noisy |
| cases DenseMatches/Pair/10000 | 659 µs | 664 µs | +0.7% | 0.056 |  |
| cases DenseMatches/Replace/10000 | 403 µs | 404 µs | +0.0% | 0.34 |  |
| cases InTurn/100 | 477 µs | 477 µs | +0.0% | 0.43 |  |
| cases InTurn/1000 | 4.65 ms | 4.63 ms | -0.3% | 0.72 |  |
| cases Cerulean/big-alternation-NFA | 559 µs | 559 µs | +0.0% | 0.88 |  |
| cases Cerulean/phrase-battery-reject | 24.8 µs | 24.9 µs | +0.3% | 0.48 |  |
| cases Cerulean/digit-led | 53.7 µs | 53.7 µs | +0.0% | 0.44 |  |
| cases Cerulean/currency-led | 59.8 µs | 59.8 µs | +0.0% | 0.58 |  |
| cases Cerulean/html-tags | 10.2 µs | 10.2 µs | +0.2% | 0.48 |  |
| cases Cerulean/style-attribute | 73.5 µs | 73.6 µs | +0.3% | 0.38 |  |
| cases Cerulean/letters | 40.7 µs | 41.2 µs | +1.2% | 0.28 |  |
| cases Cerulean/title-word-battery | 977 ns | 977 ns | -0.0% | 0.86 |  |
| cases Cerulean/user-agent-words | 17.5 µs | 17.6 µs | +0.4% | 0.22 |  |
| interp BuiltinMatch | 1.38 µs | 1.38 µs | -0.2% | 0.33 |  |
| interp BuiltinSplitRegex | 40 µs | 40.1 µs | +0.1% | 0.58 |  |
| interp BuiltinGsub | 7.61 µs | 7.58 µs | -0.4% | 0.44 |  |
| interp RegexMatch | 557 ns | 557 ns | +0.1% | 0.86 |  |
| operators CRSPrefilterVsRegex/regex_only/SQLi | 21.1 ms | 21.1 ms | +0.0% | 0.82 |  |
| operators CRSPrefilterVsRegex/regex_only/XSS | 2.24 ms | 2.24 ms | -0.1% | 0.88 |  |
| operators CRSPrefilterVsRegex/regex_only/RCE | 20.6 ms | 20.6 ms | -0.0% | 0.99 |  |
| operators CRSPrefilterVsRegex/regex_only/PHP | 4.04 ms | 4.04 ms | +0.1% | 0.49 |  |
| operators CRSPrefilterVsRegex/regex_only/LFI | 269 µs | 270 µs | +0.3% | 0.86 |  |
| coreruleset CRSSimpleGET | 1.36 ms | 1.36 ms | +0.4% | 0.48 |  |
| coreruleset CRSSimplePOST | 1.83 ms | 1.83 ms | -0.3% | 0.43 |  |
| coreruleset CRSPrefilter/Benign/APICall | 1.56 ms | 1.56 ms | -0.1% | 0.38 |  |
| coreruleset CRSPrefilter/Benign/FormSubmission | 2.96 ms | 2.96 ms | -0.1% | 0.82 | too noisy |
| coreruleset CRSPrefilter/Benign/FileUpload | 1.86 ms | 1.86 ms | +0.0% | 0.41 | too noisy |
| coreruleset CRSPrefilter/Benign/StaticAsset | 1.03 ms | 1.04 ms | +0.2% | 0.99 |  |
| coreruleset CRSPrefilter/Benign/GraphQL | 2.5 ms | 2.49 ms | -0.6% | 0.72 |  |
| coreruleset CRSPrefilter/Attack/SQLi_QueryString | 1.87 ms | 1.87 ms | -0.0% | 0.8 |  |
| coreruleset CRSPrefilter/Attack/SQLi_Body | 2.31 ms | 2.31 ms | +0.2% | 0.76 |  |
| coreruleset CRSPrefilter/Attack/SQLi_Header | 1.74 ms | 1.74 ms | -0.4% | 0.64 |  |
| coreruleset CRSPrefilter/Attack/XSS_QueryString | 1.6 ms | 1.6 ms | -0.2% | 0.97 |  |
| coreruleset CRSPrefilter/Attack/XSS_Body | 1.78 ms | 1.77 ms | -0.1% | 0.97 |  |
| coreruleset CRSPrefilter/Attack/PathTraversal | 1.37 ms | 1.37 ms | +0.1% | 0.97 |  |
| coreruleset CRSPrefilter/Attack/CMDi_Body | 1.83 ms | 1.83 ms | +0.1% | 0.9 |  |
| coreruleset CRSPrefilter/Mixed/90Benign_10Attack | 1.55 ms | 1.55 ms | -0.1% | 0.76 |  |
| gitleaks ScanWall | 955 ms | 967 ms | +1.3% | 0.7 | too noisy |
| gitleaks ScanCPU | 6.82 s | 6.84 s | +0.3% | 0.82 | too noisy |

## slow5

| Benchmark | go | slow5 | Change | p | |
|---|---|---|---|---|---|
| goown Find | 102 ns | 111 ns | +8.8% | 5e-07 | over the limit |
| goown FindAllNoMatches | 51 ns | 56.1 ns | +10.1% | 1.5e-11 | over the limit |
| goown FindAllTenMatches | 1.53 µs | 1.62 µs | +6.1% | 1.7e-07 | over the limit |
| goown FindString | 102 ns | 109 ns | +7.4% | 1.5e-11 | over the limit |
| goown FindSubmatch | 117 ns | 126 ns | +7.6% | 1.5e-11 | over the limit |
| goown FindStringSubmatch | 114 ns | 123 ns | +7.7% | 1.5e-11 | over the limit |
| goown Literal | 32.7 ns | 36.7 ns | +12.1% | 1.5e-11 | over the limit |
| goown NotLiteral | 627 ns | 665 ns | +6.1% | 1.5e-11 | over the limit |
| goown MatchClass | 914 ns | 968 ns | +5.8% | 1.5e-11 | over the limit |
| goown MatchClass_InRange | 840 ns | 891 ns | +6.1% | 7.4e-09 | over the limit |
| goown ReplaceAll | 548 ns | 588 ns | +7.3% | 1.5e-11 | over the limit |
| goown AnchoredLiteralShortNonMatch | 23 ns | 26.3 ns | +14.3% | 1.5e-11 | over the limit |
| goown AnchoredLiteralLongNonMatch | 23 ns | 26.3 ns | +14.4% | 1.5e-11 | over the limit |
| goown AnchoredShortMatch | 46.2 ns | 50 ns | +8.2% | 1.5e-11 | over the limit |
| goown AnchoredLongMatch | 46.1 ns | 50 ns | +8.4% | 1.5e-11 | over the limit |
| goown OnePassShortA | 230 ns | 245 ns | +6.6% | 1.5e-11 | over the limit |
| goown NotOnePassShortA | 262 ns | 279 ns | +6.6% | 1.5e-11 | over the limit |
| goown OnePassShortB | 175 ns | 189 ns | +8.1% | 1.5e-11 | over the limit |
| goown NotOnePassShortB | 172 ns | 184 ns | +7.3% | 7.4e-09 | over the limit |
| goown OnePassLongPrefix | 40.4 ns | 45.7 ns | +13.0% | 1.5e-11 | over the limit |
| goown OnePassLongNotPrefix | 131 ns | 143 ns | +9.3% | 1.5e-11 | over the limit |
| goown MatchParallelShared | 12.8 ns | 20.9 ns | +62.4% | 1.5e-11 | over the limit |
| goown MatchParallelCopied | 12.9 ns | 20.8 ns | +61.6% | 1.5e-11 | over the limit |
| goown QuoteMetaAll | 29.5 ns | 29.4 ns | -0.3% | 0.18 |  |
| goown QuoteMetaNone | 20.7 ns | 20.7 ns | -0.2% | 0.018 |  |
| goown Compile/Onepass | 1.71 µs | 1.81 µs | +6.3% | 1.5e-11 | over the limit |
| goown Compile/Medium | 3.98 µs | 4.21 µs | +5.9% | 5.4e-09 | over the limit |
| goown Compile/Hard | 36.6 µs | 38.3 µs | +4.4% | 2.3e-08 | slower |
| goown Match/Easy0/16 | 2.13 ns | 4.2 ns | +97.0% | 1.5e-11 | over the limit |
| goown Match/Easy0/32 | 25.4 ns | 28.8 ns | +13.5% | 1.5e-11 | over the limit |
| goown Match/Easy0/1K | 203 ns | 223 ns | +9.6% | 2.9e-06 | over the limit |
| goown Match/Easy0/32K | 3.78 µs | 4.01 µs | +5.9% | 1.7e-10 | over the limit |
| goown Match/Easy0/1M | 213 µs | 225 µs | +5.7% | 5.4e-09 | over the limit |
| goown Match/Easy0/32M | 6.96 ms | 7.32 ms | +5.0% | 7.4e-09 | over the limit |
| goown Match/Easy0i/16 | 2.14 ns | 4.2 ns | +96.8% | 1.5e-11 | over the limit |
| goown Match/Easy0i/32 | 458 ns | 487 ns | +6.1% | 1.5e-11 | over the limit |
| goown Match/Easy0i/1K | 13.3 µs | 14.1 µs | +5.5% | 1.5e-11 | over the limit |
| goown Match/Easy0i/32K | 534 µs | 562 µs | +5.2% | 7.4e-09 | over the limit |
| goown Match/Easy0i/1M | 17.1 ms | 18 ms | +5.1% | 7.4e-09 | over the limit |
| goown Match/Easy0i/32M | 549 ms | 578 ms | +5.4% | 1.7e-10 | over the limit |
| goown Match/Easy1/16 | 2.13 ns | 4.21 ns | +97.0% | 1.5e-11 | over the limit |
| goown Match/Easy1/32 | 23.9 ns | 27.3 ns | +14.0% | 1.5e-11 | over the limit |
| goown Match/Easy1/1K | 382 ns | 401 ns | +4.9% | 1.5e-11 | slower |
| goown Match/Easy1/32K | 17.4 µs | 18.3 µs | +5.6% | 1.5e-11 | over the limit |
| goown Match/Easy1/1M | 603 µs | 634 µs | +5.1% | 1.5e-11 | over the limit |
| goown Match/Easy1/32M | 19.3 ms | 20.2 ms | +5.1% | 1.5e-11 | over the limit |
| goown Match/Medium/16 | 2.14 ns | 4.2 ns | +96.8% | 1.5e-11 | over the limit |
| goown Match/Medium/32 | 510 ns | 540 ns | +5.9% | 7.4e-09 | over the limit |
| goown Match/Medium/1K | 15.4 µs | 16.2 µs | +5.4% | 2e-09 | over the limit |
| goown Match/Medium/32K | 602 µs | 636 µs | +5.6% | 9.7e-10 | over the limit |
| goown Match/Medium/1M | 19.4 ms | 20.3 ms | +5.0% | 1.4e-09 | slower |
| goown Match/Medium/32M | 622 ms | 648 ms | +4.2% | 2e-09 | slower |
| goown Match/Hard/16 | 2.13 ns | 4.21 ns | +97.0% | 1.5e-11 | over the limit |
| goown Match/Hard/32 | 623 ns | 660 ns | +5.8% | 1.5e-11 | over the limit |
| goown Match/Hard/1K | 19.6 µs | 20.7 µs | +5.6% | 1.5e-11 | over the limit |
| goown Match/Hard/32K | 809 µs | 851 µs | +5.2% | 1.5e-11 | over the limit |
| goown Match/Hard/1M | 25.9 ms | 27.2 ms | +5.0% | 1.5e-11 | slower |
| goown Match/Hard/32M | 832 ms | 873 ms | +4.9% | 1.5e-11 | slower |
| goown Match/Hard1/16 | 1.74 µs | 1.85 µs | +6.3% | 1.5e-11 | over the limit |
| goown Match/Hard1/32 | 3.38 µs | 3.59 µs | +6.1% | 1.5e-11 | over the limit |
| goown Match/Hard1/1K | 105 µs | 111 µs | +5.8% | 1.5e-11 | over the limit |
| goown Match/Hard1/32K | 3.87 ms | 4.07 ms | +5.1% | 7.4e-09 | over the limit |
| goown Match/Hard1/1M | 124 ms | 130 ms | +5.0% | 5.4e-09 | slower |
| goown Match/Hard1/32M | 3.98 s | 4.17 s | +4.7% | 1.5e-11 | slower |
| goown Match_onepass_regex/16 | 166 ns | 178 ns | +7.6% | 1.5e-11 | over the limit |
| goown Match_onepass_regex/32 | 299 ns | 319 ns | +6.7% | 1.5e-11 | over the limit |
| goown Match_onepass_regex/1K | 8.58 µs | 9.07 µs | +5.7% | 1.5e-11 | over the limit |
| goown Match_onepass_regex/32K | 274 µs | 288 µs | +5.3% | 1.5e-11 | over the limit |
| goown Match_onepass_regex/1M | 8.75 ms | 9.21 ms | +5.3% | 5.4e-09 | over the limit |
| goown Match_onepass_regex/32M | 281 ms | 295 ms | +5.2% | 7.4e-09 | over the limit |
| syntax EmptyOpContext | 92.1 ns | 92 ns | -0.1% | 0.4 |  |
| syntax IsWordChar | 110 ns | 109 ns | -0.4% | 0.043 |  |
| cases Compile/Literal | 1.43 µs | 1.52 µs | +5.8% | 0.00026 | over the limit |
| cases Compile/OnePass | 4.41 µs | 4.67 µs | +5.8% | 2.9e-11 | over the limit |
| cases Compile/Date | 1.96 µs | 2.09 µs | +6.7% | 0.00012 | over the limit |
| cases Compile/Email | 1.56 µs | 1.64 µs | +5.1% | 2e-09 | over the limit |
| cases Compile/FoldWord | 1.93 µs | 2.04 µs | +5.7% | 2.3e-08 | over the limit |
| cases Compile/KeyValue | 8.85 µs | 9.3 µs | +5.0% | 3e-08 | over the limit |
| cases Compile/Unicode | 8.64 µs | 9.08 µs | +5.2% | 1.3e-07 | over the limit |
| cases Compile/WordList | 5.38 µs | 5.67 µs | +5.3% | 1.1e-05 | over the limit |
| cases CompileAndSearch/Literal | 1.61 µs | 1.7 µs | +5.9% | 9.7e-10 | over the limit |
| cases CompileAndSearch/OnePass | 4.52 µs | 4.79 µs | +6.0% | 5.8e-11 | over the limit |
| cases CompileAndSearch/Date | 2.82 µs | 2.98 µs | +5.7% | 1.5e-11 | over the limit |
| cases CompileAndSearch/Email | 2.81 µs | 2.96 µs | +5.6% | 6.5e-10 | over the limit |
| cases CompileAndSearch/FoldWord | 5.17 µs | 5.47 µs | +5.8% | 9.7e-10 | over the limit |
| cases CompileAndSearch/KeyValue | 11.3 µs | 12 µs | +5.9% | 1e-10 | over the limit |
| cases CompileAndSearch/Unicode | 9.99 µs | 10.6 µs | +5.7% | 5.8e-11 | over the limit |
| cases CompileAndSearch/WordList | 10.2 µs | 10.8 µs | +5.1% | 1.4e-09 | over the limit |
| cases FirstSearch/Literal | 23.4 µs | 26.5 µs | +13.3% | 1.5e-11 | over the limit |
| cases FirstSearch/OnePass | 9.68 µs | 12.1 µs | +25.1% | 1.5e-11 | over the limit |
| cases FirstSearch/Date | 753 µs | 799 µs | +6.1% | 6.5e-10 | over the limit |
| cases FirstSearch/Email | 1.18 ms | 1.24 ms | +5.1% | 1.5e-11 | over the limit |
| cases FirstSearch/FoldWord | 3.13 ms | 3.29 ms | +5.3% | 1.5e-11 | over the limit |
| cases FirstSearch/KeyValue | 2.88 ms | 3.03 ms | +5.3% | 1.5e-11 | over the limit |
| cases FirstSearch/Unicode | 1.08 ms | 1.14 ms | +5.6% | 1.5e-11 | over the limit |
| cases FirstSearch/WordList | 4.72 ms | 4.98 ms | +5.4% | 1.5e-11 | over the limit |
| cases Search/Literal/100/hit | 160 ns | 171 ns | +7.4% | 1.5e-11 | over the limit |
| cases Search/Literal/100/miss | 46.2 ns | 51.5 ns | +11.4% | 0.096 | too noisy |
| cases Search/Literal/10000/hit | 1 µs | 1.07 µs | +6.5% | 5e-07 | over the limit |
| cases Search/Literal/10000/miss | 1.59 µs | 1.65 µs | +4.1% | 3.3e-07 | slower |
| cases Search/OnePass/100/hit | 74.8 ns | 80.5 ns | +7.7% | 1.5e-11 | over the limit |
| cases Search/OnePass/100/miss | 74.7 ns | 80.5 ns | +7.8% | 1.5e-11 | over the limit |
| cases Search/OnePass/10000/hit | 74.7 ns | 80.5 ns | +7.8% | 1.5e-11 | over the limit |
| cases Search/OnePass/10000/miss | 74.7 ns | 80.5 ns | +7.8% | 1.5e-11 | over the limit |
| cases Search/Date/100/hit | 908 ns | 964 ns | +6.2% | 1.5e-11 | over the limit |
| cases Search/Date/100/miss | 1.75 µs | 1.85 µs | +5.7% | 1.5e-11 | over the limit |
| cases Search/Date/10000/hit | 86.6 µs | 91.3 µs | +5.5% | 1.5e-11 | over the limit |
| cases Search/Date/10000/miss | 172 µs | 182 µs | +5.8% | 5.4e-09 | over the limit |
| cases Search/Email/100/hit | 1.2 µs | 1.27 µs | +5.8% | 5.4e-09 | over the limit |
| cases Search/Email/100/miss | 2.29 µs | 2.42 µs | +5.6% | 5.4e-09 | over the limit |
| cases Search/Email/10000/hit | 114 µs | 120 µs | +5.1% | 5.4e-09 | over the limit |
| cases Search/Email/10000/miss | 227 µs | 239 µs | +5.2% | 5.4e-09 | over the limit |
| cases Search/FoldWord/100/hit | 3.17 µs | 3.38 µs | +6.5% | 1.7e-10 | over the limit |
| cases Search/FoldWord/100/miss | 3.17 µs | 3.33 µs | +5.3% | 1.1e-07 | over the limit |
| cases Search/FoldWord/10000/hit | 309 µs | 324 µs | +5.1% | 7.4e-09 | over the limit |
| cases Search/FoldWord/10000/miss | 308 µs | 324 µs | +5.2% | 6.5e-10 | over the limit |
| cases Search/KeyValue/100/hit | 2.3 µs | 2.43 µs | +5.6% | 7.4e-09 | over the limit |
| cases Search/KeyValue/100/miss | 5.79 µs | 6.12 µs | +5.8% | 5.4e-09 | over the limit |
| cases Search/KeyValue/10000/hit | 337 µs | 354 µs | +5.0% | 1.5e-11 | over the limit |
| cases Search/KeyValue/10000/miss | 669 µs | 704 µs | +5.2% | 1.5e-11 | over the limit |
| cases Search/Unicode/100/hit | 1.16 µs | 1.23 µs | +6.0% | 1.5e-11 | over the limit |
| cases Search/Unicode/100/miss | 2.09 µs | 2.21 µs | +5.9% | 1.5e-11 | over the limit |
| cases Search/Unicode/10000/hit | 104 µs | 110 µs | +5.3% | 1.5e-11 | over the limit |
| cases Search/Unicode/10000/miss | 208 µs | 219 µs | +5.5% | 1.5e-11 | over the limit |
| cases Search/WordList/100/hit | 4.57 µs | 4.83 µs | +5.7% | 1.5e-11 | over the limit |
| cases Search/WordList/100/miss | 9.72 µs | 10.3 µs | +5.6% | 1.5e-11 | over the limit |
| cases Search/WordList/10000/hit | 618 µs | 650 µs | +5.1% | 1.5e-11 | over the limit |
| cases Search/WordList/10000/miss | 1.23 ms | 1.3 ms | +5.1% | 1.5e-11 | over the limit |
| cases NotASCII/French/Words | 358 µs | 387 µs | +8.2% | 9.9e-09 | over the limit |
| cases NotASCII/French/Dot | 236 µs | 248 µs | +5.1% | 3.9e-08 | over the limit |
| cases NotASCII/French/FoldMiss | 639 µs | 671 µs | +5.1% | 1.5e-11 | over the limit |
| cases NotASCII/French/Class | 110 µs | 116 µs | +5.4% | 1.5e-11 | over the limit |
| cases NotASCII/French/ASCIIMiss | 178 µs | 188 µs | +5.4% | 1.5e-11 | over the limit |
| cases NotASCII/Russian/Words | 178 µs | 192 µs | +8.0% | 1.5e-11 | over the limit |
| cases NotASCII/Russian/Dot | 183 µs | 193 µs | +5.1% | 1.5e-11 | over the limit |
| cases NotASCII/Russian/FoldMiss | 108 µs | 114 µs | +5.2% | 1.5e-11 | over the limit |
| cases NotASCII/Russian/Class | 139 µs | 146 µs | +5.3% | 1.5e-11 | over the limit |
| cases NotASCII/Russian/ASCIIMiss | 81.3 µs | 85.6 µs | +5.3% | 1.5e-11 | over the limit |
| cases NotASCII/Japanese/Words | 82.2 µs | 87.1 µs | +5.9% | 1.5e-11 | over the limit |
| cases NotASCII/Japanese/Dot | 109 µs | 116 µs | +6.7% | 1.5e-11 | over the limit |
| cases NotASCII/Japanese/FoldMiss | 66 µs | 69.9 µs | +5.9% | 1.5e-11 | over the limit |
| cases NotASCII/Japanese/Class | 106 µs | 111 µs | +5.3% | 1.5e-11 | over the limit |
| cases NotASCII/Japanese/ASCIIMiss | 46 µs | 48.6 µs | +5.5% | 1.5e-11 | over the limit |
| cases ManyStates/Tail12 | 1.97 ms | 2.07 ms | +5.2% | 1.5e-11 | over the limit |
| cases ManyStates/Tail20 | 2.62 ms | 2.78 ms | +6.0% | 1.5e-11 | over the limit |
| cases ManyStates/Counted | 15.6 ms | 16.4 ms | +5.1% | 1.5e-11 | over the limit |
| cases ManyStates/Words | 11.4 ms | 11.9 ms | +5.0% | 1.5e-11 | over the limit |
| cases DenseMatches/Letter/1000 | 47.7 µs | 52.6 µs | +10.2% | 1.5e-11 | over the limit |
| cases DenseMatches/Word/1000 | 24.4 µs | 26.4 µs | +8.4% | 1.5e-11 | over the limit |
| cases DenseMatches/Space/1000 | 13.3 µs | 14.4 µs | +8.1% | 3.9e-08 | over the limit |
| cases DenseMatches/Empty/1000 | 50.6 µs | 56 µs | +10.5% | 1.5e-11 | over the limit |
| cases DenseMatches/Boundary/1000 | 43.3 µs | 47.3 µs | +9.4% | 1.5e-11 | over the limit |
| cases DenseMatches/Pair/1000 | 46.7 µs | 50.2 µs | +7.5% | 1.5e-11 | over the limit |
| cases DenseMatches/Replace/1000 | 28.1 µs | 29.8 µs | +6.3% | 1.5e-11 | over the limit |
| cases DenseMatches/Letter/10000 | 708 µs | 790 µs | +11.6% | 0.00037 | over the limit |
| cases DenseMatches/Word/10000 | 299 µs | 322 µs | +7.5% | 1.5e-11 | over the limit |
| cases DenseMatches/Space/10000 | 186 µs | 204 µs | +9.9% | 1.3e-05 | over the limit |
| cases DenseMatches/Empty/10000 | 901 µs | 1.05 ms | +16.6% | 4.5e-05 | over the limit |
| cases DenseMatches/Boundary/10000 | 667 µs | 712 µs | +6.7% | 0.00084 | over the limit |
| cases DenseMatches/Pair/10000 | 659 µs | 706 µs | +7.1% | 1.5e-11 | over the limit |
| cases DenseMatches/Replace/10000 | 403 µs | 431 µs | +6.7% | 1.5e-11 | over the limit |
| cases InTurn/100 | 477 µs | 504 µs | +5.7% | 1.5e-11 | over the limit |
| cases InTurn/1000 | 4.65 ms | 4.89 ms | +5.2% | 1.5e-11 | over the limit |
| cases Cerulean/big-alternation-NFA | 559 µs | 588 µs | +5.3% | 1.5e-11 | over the limit |
| cases Cerulean/phrase-battery-reject | 24.8 µs | 26.1 µs | +5.2% | 1.5e-11 | over the limit |
| cases Cerulean/digit-led | 53.7 µs | 56.5 µs | +5.2% | 1.5e-11 | over the limit |
| cases Cerulean/currency-led | 59.8 µs | 63 µs | +5.4% | 1.5e-11 | over the limit |
| cases Cerulean/html-tags | 10.2 µs | 10.9 µs | +7.1% | 1.5e-11 | over the limit |
| cases Cerulean/style-attribute | 73.5 µs | 77.6 µs | +5.7% | 1.5e-11 | over the limit |
| cases Cerulean/letters | 40.7 µs | 43.7 µs | +7.2% | 1.5e-11 | over the limit |
| cases Cerulean/title-word-battery | 977 ns | 1.03 µs | +5.8% | 1.5e-11 | over the limit |
| cases Cerulean/user-agent-words | 17.5 µs | 18.5 µs | +5.8% | 2.9e-11 | over the limit |
| interp BuiltinMatch | 1.38 µs | 1.49 µs | +7.6% | 1.5e-11 | over the limit |
| interp BuiltinSplitRegex | 40 µs | 44.1 µs | +10.1% | 2.9e-11 | over the limit |
| interp BuiltinGsub | 7.61 µs | 8.25 µs | +8.5% | 1.5e-11 | over the limit |
| interp RegexMatch | 557 ns | 606 ns | +8.8% | 1.5e-11 | over the limit |
| operators CRSPrefilterVsRegex/regex_only/SQLi | 21.1 ms | 22.3 ms | +5.7% | 5e-07 | over the limit |
| operators CRSPrefilterVsRegex/regex_only/XSS | 2.24 ms | 2.37 ms | +6.0% | 1.7e-07 | over the limit |
| operators CRSPrefilterVsRegex/regex_only/RCE | 20.6 ms | 21.7 ms | +5.4% | 2.1e-07 | over the limit |
| operators CRSPrefilterVsRegex/regex_only/PHP | 4.04 ms | 4.27 ms | +5.8% | 4.1e-07 | over the limit |
| operators CRSPrefilterVsRegex/regex_only/LFI | 269 µs | 284 µs | +5.7% | 6.2e-07 | over the limit |
| coreruleset CRSSimpleGET | 1.36 ms | 1.44 ms | +6.4% | 3.3e-07 | over the limit |
| coreruleset CRSSimplePOST | 1.83 ms | 2.1 ms | +14.9% | 2.9e-11 | over the limit |
| coreruleset CRSPrefilter/Benign/APICall | 1.56 ms | 1.68 ms | +7.6% | 4.5e-05 | over the limit |
| coreruleset CRSPrefilter/Benign/FormSubmission | 2.96 ms | 3.15 ms | +6.4% | 2.1e-05 | over the limit |
| coreruleset CRSPrefilter/Benign/FileUpload | 1.86 ms | 1.97 ms | +6.0% | 0.00093 | over the limit |
| coreruleset CRSPrefilter/Benign/StaticAsset | 1.03 ms | 1.1 ms | +5.9% | 5.8e-06 | over the limit |
| coreruleset CRSPrefilter/Benign/GraphQL | 2.5 ms | 2.64 ms | +5.6% | 3.4e-05 | over the limit |
| coreruleset CRSPrefilter/Attack/SQLi_QueryString | 1.87 ms | 1.98 ms | +6.1% | 4.5e-05 | over the limit |
| coreruleset CRSPrefilter/Attack/SQLi_Body | 2.31 ms | 2.44 ms | +5.9% | 1.4e-06 | over the limit |
| coreruleset CRSPrefilter/Attack/SQLi_Header | 1.74 ms | 1.84 ms | +5.8% | 2e-06 | over the limit |
| coreruleset CRSPrefilter/Attack/XSS_QueryString | 1.6 ms | 1.69 ms | +5.7% | 1.1e-06 | over the limit |
| coreruleset CRSPrefilter/Attack/XSS_Body | 1.78 ms | 1.89 ms | +6.3% | 2e-06 | over the limit |
| coreruleset CRSPrefilter/Attack/PathTraversal | 1.37 ms | 1.45 ms | +6.0% | 2e-06 | over the limit |
| coreruleset CRSPrefilter/Attack/CMDi_Body | 1.83 ms | 1.94 ms | +6.0% | 2e-06 | over the limit |
| coreruleset CRSPrefilter/Mixed/90Benign_10Attack | 1.55 ms | 1.66 ms | +6.8% | 1.1e-06 | over the limit |
| gitleaks ScanWall | 955 ms | 979 ms | +2.5% | 0.24 | too noisy |
| gitleaks ScanCPU | 6.82 s | 6.93 s | +1.6% | 0.096 | too noisy |

## grafana

| Benchmark | go | grafana | Change | p | |
|---|---|---|---|---|---|
| goown Find | 102 ns | 103 ns | +1.1% | 0.038 |  |
| goown FindAllNoMatches | 51 ns | 51.6 ns | +1.3% | 0.0067 |  |
| goown FindAllTenMatches | 1.53 µs | 1.53 µs | +0.5% | 0.34 |  |
| goown FindString | 102 ns | 103 ns | +1.3% | 0.0061 |  |
| goown FindSubmatch | 117 ns | 120 ns | +2.0% | 0.0018 |  |
| goown FindStringSubmatch | 114 ns | 114 ns | +0.3% | 0.28 |  |
| goown Literal | 32.7 ns | 34.3 ns | +4.7% | 2e-09 | slower |
| goown NotLiteral | 627 ns | 613 ns | -2.2% | 0.00075 |  |
| goown MatchClass | 914 ns | 890 ns | -2.7% | 0.0029 |  |
| goown MatchClass_InRange | 840 ns | 815 ns | -2.9% | 0.0016 |  |
| goown ReplaceAll | 548 ns | 549 ns | +0.2% | 0.34 |  |
| goown AnchoredLiteralShortNonMatch | 23 ns | 5.9 ns | -74.3% | 1.5e-11 | faster |
| goown AnchoredLiteralLongNonMatch | 23 ns | 5.9 ns | -74.3% | 1.5e-11 | faster |
| goown AnchoredShortMatch | 46.2 ns | 45.3 ns | -1.9% | 0.0016 |  |
| goown AnchoredLongMatch | 46.1 ns | 45.2 ns | -2.0% | 0.0039 |  |
| goown OnePassShortA | 230 ns | 229 ns | -0.5% | 0.0095 |  |
| goown NotOnePassShortA | 262 ns | 263 ns | +0.4% | 0.0056 |  |
| goown OnePassShortB | 175 ns | 176 ns | +0.6% | 0.008 |  |
| goown NotOnePassShortB | 172 ns | 173 ns | +0.8% | 0.00042 |  |
| goown OnePassLongPrefix | 40.4 ns | 39.2 ns | -3.2% | 4.5e-05 | faster |
| goown OnePassLongNotPrefix | 131 ns | 131 ns | +0.3% | 0.12 |  |
| goown MatchParallelShared | 12.8 ns | 12.3 ns | -4.4% | 0.028 | too noisy |
| goown MatchParallelCopied | 12.9 ns | 17.3 ns | +34.4% | 1.4e-09 | over the limit |
| goown QuoteMetaAll | 29.5 ns | 29.6 ns | +0.3% | 1 |  |
| goown QuoteMetaNone | 20.7 ns | 20.6 ns | -0.3% | 0.013 |  |
| goown Compile/Onepass | 1.71 µs | 1.72 µs | +1.0% | 0.028 |  |
| goown Compile/Medium | 3.98 µs | 3.99 µs | +0.4% | 0.18 |  |
| goown Compile/Hard | 36.6 µs | 36.7 µs | +0.2% | 0.41 |  |
| goown Match/Easy0/16 | 2.13 ns | 2.17 ns | +1.9% | 0.00026 | slower |
| goown Match/Easy0/32 | 25.4 ns | 9.32 ns | -63.3% | 1.5e-11 | faster |
| goown Match/Easy0/1K | 203 ns | 167 ns | -17.9% | 1.5e-11 | faster |
| goown Match/Easy0/32K | 3.78 µs | 3.76 µs | -0.6% | 0.015 |  |
| goown Match/Easy0/1M | 213 µs | 214 µs | +0.3% | 0.99 |  |
| goown Match/Easy0/32M | 6.96 ms | 6.96 ms | -0.1% | 0.8 |  |
| goown Match/Easy0i/16 | 2.14 ns | 2.17 ns | +1.8% | 0.00029 | slower |
| goown Match/Easy0i/32 | 458 ns | 32.3 ns | -92.9% | 1.5e-11 | faster |
| goown Match/Easy0i/1K | 13.3 µs | 4.41 µs | -66.8% | 1.5e-11 | faster |
| goown Match/Easy0i/32K | 534 µs | 237 µs | -55.7% | 1.5e-11 | faster |
| goown Match/Easy0i/1M | 17.1 ms | 7.94 ms | -53.6% | 1.5e-11 | faster |
| goown Match/Easy0i/32M | 549 ms | 253 ms | -53.8% | 1.5e-11 | faster |
| goown Match/Easy1/16 | 2.13 ns | 2.17 ns | +1.8% | 0.00026 | slower |
| goown Match/Easy1/32 | 23.9 ns | 7.77 ns | -67.5% | 1.5e-11 | faster |
| goown Match/Easy1/1K | 382 ns | 402 ns | +5.2% | 1e-10 | over the limit |
| goown Match/Easy1/32K | 17.4 µs | 17.4 µs | +0.5% | 0.017 |  |
| goown Match/Easy1/1M | 603 µs | 606 µs | +0.5% | 0.023 |  |
| goown Match/Easy1/32M | 19.3 ms | 19.4 ms | +0.7% | 0.02 |  |
| goown Match/Medium/16 | 2.14 ns | 2.18 ns | +1.9% | 0.0014 |  |
| goown Match/Medium/32 | 510 ns | 506 ns | -0.7% | 0.18 |  |
| goown Match/Medium/1K | 15.4 µs | 14.9 µs | -3.3% | 0.00018 | faster |
| goown Match/Medium/32K | 602 µs | 603 µs | +0.1% | 0.8 |  |
| goown Match/Medium/1M | 19.4 ms | 19.4 ms | +0.1% | 0.84 |  |
| goown Match/Medium/32M | 622 ms | 621 ms | -0.1% | 0.49 |  |
| goown Match/Hard/16 | 2.13 ns | 2.17 ns | +1.9% | 0.0013 |  |
| goown Match/Hard/32 | 623 ns | 614 ns | -1.4% | 0.0016 |  |
| goown Match/Hard/1K | 19.6 µs | 19.3 µs | -1.5% | 0.0024 |  |
| goown Match/Hard/32K | 809 µs | 809 µs | +0.0% | 0.99 |  |
| goown Match/Hard/1M | 25.9 ms | 25.9 ms | -0.1% | 0.72 |  |
| goown Match/Hard/32M | 832 ms | 829 ms | -0.3% | 0.53 |  |
| goown Match/Hard1/16 | 1.74 µs | 1.75 µs | +0.6% | 0.035 |  |
| goown Match/Hard1/32 | 3.38 µs | 3.38 µs | +0.1% | 0.35 |  |
| goown Match/Hard1/1K | 105 µs | 106 µs | +0.5% | 0.0073 |  |
| goown Match/Hard1/32K | 3.87 ms | 3.87 ms | -0.0% | 0.88 |  |
| goown Match/Hard1/1M | 124 ms | 124 ms | +0.0% | 0.46 |  |
| goown Match/Hard1/32M | 3.98 s | 3.98 s | -0.0% | 0.4 |  |
| goown Match_onepass_regex/16 | 166 ns | 165 ns | -0.5% | 0.033 |  |
| goown Match_onepass_regex/32 | 299 ns | 298 ns | -0.3% | 0.028 |  |
| goown Match_onepass_regex/1K | 8.58 µs | 8.59 µs | +0.1% | 0.82 |  |
| goown Match_onepass_regex/32K | 274 µs | 274 µs | +0.0% | 0.41 |  |
| goown Match_onepass_regex/1M | 8.75 ms | 8.77 ms | +0.2% | 0.37 |  |
| goown Match_onepass_regex/32M | 281 ms | 281 ms | +0.0% | 0.64 |  |
| syntax EmptyOpContext | 92.1 ns | 92 ns | -0.0% | 0.48 |  |
| syntax IsWordChar | 110 ns | 109 ns | -0.3% | 0.072 |  |
| cases Compile/Literal | 1.43 µs | 1.44 µs | +0.8% | 0.38 | too noisy |
| cases Compile/OnePass | 4.41 µs | 4.44 µs | +0.6% | 0.48 |  |
| cases Compile/Date | 1.96 µs | 1.97 µs | +0.8% | 0.12 | too noisy |
| cases Compile/Email | 1.56 µs | 1.56 µs | -0.0% | 0.72 |  |
| cases Compile/FoldWord | 1.93 µs | 1.97 µs | +1.7% | 0.0043 |  |
| cases Compile/KeyValue | 8.85 µs | 8.89 µs | +0.4% | 0.035 |  |
| cases Compile/Unicode | 8.64 µs | 8.64 µs | +0.1% | 0.95 |  |
| cases Compile/WordList | 5.38 µs | 6.35 µs | +18.0% | 1.5e-11 | over the limit |
| cases CompileAndSearch/Literal | 1.61 µs | 1.63 µs | +1.3% | 0.1 |  |
| cases CompileAndSearch/OnePass | 4.52 µs | 4.56 µs | +1.0% | 0.096 |  |
| cases CompileAndSearch/Date | 2.82 µs | 2.8 µs | -0.6% | 0.28 |  |
| cases CompileAndSearch/Email | 2.81 µs | 2.82 µs | +0.5% | 0.19 |  |
| cases CompileAndSearch/FoldWord | 5.17 µs | 5.18 µs | +0.2% | 0.68 |  |
| cases CompileAndSearch/KeyValue | 11.3 µs | 11.4 µs | +0.6% | 0.068 |  |
| cases CompileAndSearch/Unicode | 9.99 µs | 10.2 µs | +1.9% | 0.011 |  |
| cases CompileAndSearch/WordList | 10.2 µs | 10.1 µs | -1.5% | 0.0047 |  |
| cases FirstSearch/Literal | 23.4 µs | 24.1 µs | +2.9% | 1.5e-11 | slower |
| cases FirstSearch/OnePass | 9.68 µs | 9.93 µs | +2.5% | 0.0061 |  |
| cases FirstSearch/Date | 753 µs | 745 µs | -1.1% | 0.00084 |  |
| cases FirstSearch/Email | 1.18 ms | 1.17 ms | -0.1% | 0.8 |  |
| cases FirstSearch/FoldWord | 3.13 ms | 3.08 ms | -1.3% | 0.0016 |  |
| cases FirstSearch/KeyValue | 2.88 ms | 2.86 ms | -0.8% | 0.0061 |  |
| cases FirstSearch/Unicode | 1.08 ms | 1.2 ms | +10.7% | 1.5e-11 | over the limit |
| cases FirstSearch/WordList | 4.72 ms | 3.55 ms | -24.9% | 1.5e-11 | faster |
| cases Search/Literal/100/hit | 160 ns | 163 ns | +2.2% | 4.5e-05 | slower |
| cases Search/Literal/100/miss | 46.2 ns | 20.6 ns | -55.5% | 1.5e-11 | faster |
| cases Search/Literal/10000/hit | 1 µs | 1.05 µs | +4.6% | 0.0016 | too noisy |
| cases Search/Literal/10000/miss | 1.59 µs | 1.4 µs | -11.7% | 1.5e-11 | faster |
| cases Search/OnePass/100/hit | 74.8 ns | 77 ns | +3.0% | 4.5e-05 | slower |
| cases Search/OnePass/100/miss | 74.7 ns | 77 ns | +3.2% | 4.9e-06 | slower |
| cases Search/OnePass/10000/hit | 74.7 ns | 77.1 ns | +3.1% | 2e-06 | slower |
| cases Search/OnePass/10000/miss | 74.7 ns | 77 ns | +3.0% | 1.1e-06 | slower |
| cases Search/Date/100/hit | 908 ns | 915 ns | +0.8% | 0.18 |  |
| cases Search/Date/100/miss | 1.75 µs | 1.75 µs | -0.4% | 0.03 |  |
| cases Search/Date/10000/hit | 86.6 µs | 86.3 µs | -0.3% | 0.076 |  |
| cases Search/Date/10000/miss | 172 µs | 172 µs | -0.2% | 0.21 |  |
| cases Search/Email/100/hit | 1.2 µs | 1.22 µs | +1.3% | 0.01 |  |
| cases Search/Email/100/miss | 2.29 µs | 2.33 µs | +1.4% | 0.0022 |  |
| cases Search/Email/10000/hit | 114 µs | 115 µs | +1.3% | 0.0056 |  |
| cases Search/Email/10000/miss | 227 µs | 231 µs | +1.5% | 0.0022 |  |
| cases Search/FoldWord/100/hit | 3.17 µs | 3.18 µs | +0.1% | 0.7 |  |
| cases Search/FoldWord/100/miss | 3.17 µs | 3.16 µs | -0.4% | 0.17 |  |
| cases Search/FoldWord/10000/hit | 309 µs | 309 µs | +0.1% | 0.21 |  |
| cases Search/FoldWord/10000/miss | 308 µs | 310 µs | +0.5% | 0.19 |  |
| cases Search/KeyValue/100/hit | 2.3 µs | 2.35 µs | +2.2% | 0.0022 |  |
| cases Search/KeyValue/100/miss | 5.79 µs | 5.78 µs | -0.1% | 0.056 |  |
| cases Search/KeyValue/10000/hit | 337 µs | 335 µs | -0.7% | 0.033 |  |
| cases Search/KeyValue/10000/miss | 669 µs | 666 µs | -0.5% | 0.0043 |  |
| cases Search/Unicode/100/hit | 1.16 µs | 1.3 µs | +12.4% | 1.5e-11 | over the limit |
| cases Search/Unicode/100/miss | 2.09 µs | 2.37 µs | +13.4% | 1.5e-11 | over the limit |
| cases Search/Unicode/10000/hit | 104 µs | 117 µs | +12.4% | 1.5e-11 | over the limit |
| cases Search/Unicode/10000/miss | 208 µs | 234 µs | +12.3% | 1.5e-11 | over the limit |
| cases Search/WordList/100/hit | 4.57 µs | 3.49 µs | -23.8% | 1.5e-11 | faster |
| cases Search/WordList/100/miss | 9.72 µs | 7.34 µs | -24.5% | 1.5e-11 | faster |
| cases Search/WordList/10000/hit | 618 µs | 470 µs | -23.9% | 1.5e-11 | faster |
| cases Search/WordList/10000/miss | 1.23 ms | 939 µs | -23.9% | 1.5e-11 | faster |
| cases NotASCII/French/Words | 358 µs | 381 µs | +6.4% | 2.4e-06 | over the limit |
| cases NotASCII/French/Dot | 236 µs | 234 µs | -0.6% | 0.0073 |  |
| cases NotASCII/French/FoldMiss | 639 µs | 639 µs | -0.1% | 0.3 |  |
| cases NotASCII/French/Class | 110 µs | 109 µs | -1.5% | 0.0024 |  |
| cases NotASCII/French/ASCIIMiss | 178 µs | 177 µs | -0.6% | 0.038 |  |
| cases NotASCII/Russian/Words | 178 µs | 191 µs | +7.0% | 1.5e-11 | over the limit |
| cases NotASCII/Russian/Dot | 183 µs | 184 µs | +0.2% | 0.13 |  |
| cases NotASCII/Russian/FoldMiss | 108 µs | 108 µs | -0.8% | 0.0024 |  |
| cases NotASCII/Russian/Class | 139 µs | 139 µs | -0.0% | 0.72 |  |
| cases NotASCII/Russian/ASCIIMiss | 81.3 µs | 81.3 µs | -0.1% | 0.17 |  |
| cases NotASCII/Japanese/Words | 82.2 µs | 80.1 µs | -2.6% | 0.0006 |  |
| cases NotASCII/Japanese/Dot | 109 µs | 108 µs | -0.8% | 0.0087 |  |
| cases NotASCII/Japanese/FoldMiss | 66 µs | 65.2 µs | -1.3% | 0.0024 |  |
| cases NotASCII/Japanese/Class | 106 µs | 105 µs | -1.0% | 0.0024 |  |
| cases NotASCII/Japanese/ASCIIMiss | 46 µs | 45 µs | -2.2% | 0.0024 |  |
| cases ManyStates/Tail12 | 1.97 ms | 1.97 ms | -0.1% | 0.21 |  |
| cases ManyStates/Tail20 | 2.62 ms | 2.64 ms | +0.6% | 0.1 |  |
| cases ManyStates/Counted | 15.6 ms | 15.6 ms | +0.0% | 0.29 |  |
| cases ManyStates/Words | 11.4 ms | 11.4 ms | +0.0% | 0.76 |  |
| cases DenseMatches/Letter/1000 | 47.7 µs | 48.3 µs | +1.3% | 0.0047 |  |
| cases DenseMatches/Word/1000 | 24.4 µs | 25.6 µs | +4.9% | 1.7e-06 | slower |
| cases DenseMatches/Space/1000 | 13.3 µs | 13.3 µs | +0.1% | 0.46 | too noisy |
| cases DenseMatches/Empty/1000 | 50.6 µs | 50.7 µs | +0.2% | 0.72 |  |
| cases DenseMatches/Boundary/1000 | 43.3 µs | 44.8 µs | +3.4% | 9.1e-05 | slower |
| cases DenseMatches/Pair/1000 | 46.7 µs | 47.1 µs | +0.9% | 0.028 |  |
| cases DenseMatches/Replace/1000 | 28.1 µs | 28.2 µs | +0.3% | 0.11 |  |
| cases DenseMatches/Letter/10000 | 708 µs | 722 µs | +2.1% | 0.35 | too noisy |
| cases DenseMatches/Word/10000 | 299 µs | 305 µs | +1.9% | 0.0056 |  |
| cases DenseMatches/Space/10000 | 186 µs | 187 µs | +1.0% | 0.096 | too noisy |
| cases DenseMatches/Empty/10000 | 901 µs | 919 µs | +2.0% | 0.49 | too noisy |
| cases DenseMatches/Boundary/10000 | 667 µs | 668 µs | +0.1% | 0.84 | too noisy |
| cases DenseMatches/Pair/10000 | 659 µs | 667 µs | +1.2% | 0.03 |  |
| cases DenseMatches/Replace/10000 | 403 µs | 405 µs | +0.3% | 0.29 |  |
| cases InTurn/100 | 477 µs | 464 µs | -2.8% | 0.00016 | faster |
| cases InTurn/1000 | 4.65 ms | 4.5 ms | -3.2% | 0.00014 | faster |
| cases Cerulean/big-alternation-NFA | 559 µs | 565 µs | +1.1% | 0.00026 | slower |
| cases Cerulean/phrase-battery-reject | 24.8 µs | 24.8 µs | -0.1% | 0.93 |  |
| cases Cerulean/digit-led | 53.7 µs | 53.3 µs | -0.7% | 0.0061 |  |
| cases Cerulean/currency-led | 59.8 µs | 67.2 µs | +12.3% | 1.5e-11 | over the limit |
| cases Cerulean/html-tags | 10.2 µs | 10.5 µs | +3.1% | 3e-08 | slower |
| cases Cerulean/style-attribute | 73.5 µs | 73.6 µs | +0.2% | 0.049 |  |
| cases Cerulean/letters | 40.7 µs | 45.8 µs | +12.5% | 1.5e-11 | over the limit |
| cases Cerulean/title-word-battery | 977 ns | 847 ns | -13.3% | 1.5e-11 | faster |
| cases Cerulean/user-agent-words | 17.5 µs | 9.3 µs | -46.8% | 1.5e-11 | faster |
| interp BuiltinMatch | 1.38 µs | 1.39 µs | +0.6% | 0.081 |  |
| interp BuiltinSplitRegex | 40 µs | 39.9 µs | -0.3% | 0.88 |  |
| interp BuiltinGsub | 7.61 µs | 7.37 µs | -3.1% | 4.5e-05 | faster |
| interp RegexMatch | 557 ns | 566 ns | +1.7% | 0.0024 |  |
| operators CRSPrefilterVsRegex/regex_only/SQLi | 21.1 ms | 20.8 ms | -1.2% | 0.0029 |  |
| operators CRSPrefilterVsRegex/regex_only/XSS | 2.24 ms | 2.2 ms | -1.8% | 0.0029 |  |
| operators CRSPrefilterVsRegex/regex_only/RCE | 20.6 ms | 20.4 ms | -1.0% | 0.0032 |  |
| operators CRSPrefilterVsRegex/regex_only/PHP | 4.04 ms | 3.96 ms | -1.9% | 0.0032 |  |
| operators CRSPrefilterVsRegex/regex_only/LFI | 269 µs | 269 µs | -0.1% | 0.14 |  |
| coreruleset CRSSimpleGET | 1.36 ms | 1.34 ms | -1.1% | 0.25 |  |
| coreruleset CRSSimplePOST | 1.83 ms | 1.82 ms | -0.8% | 0.015 |  |
| coreruleset CRSPrefilter/Benign/APICall | 1.56 ms | 1.55 ms | -0.8% | 0.038 | too noisy |
| coreruleset CRSPrefilter/Benign/FormSubmission | 2.96 ms | 2.93 ms | -0.9% | 0.028 | too noisy |
| coreruleset CRSPrefilter/Benign/FileUpload | 1.86 ms | 1.84 ms | -1.2% | 0.008 | too noisy |
| coreruleset CRSPrefilter/Benign/StaticAsset | 1.03 ms | 1.02 ms | -1.1% | 0.012 |  |
| coreruleset CRSPrefilter/Benign/GraphQL | 2.5 ms | 2.46 ms | -1.5% | 0.023 |  |
| coreruleset CRSPrefilter/Attack/SQLi_QueryString | 1.87 ms | 1.85 ms | -0.9% | 0.03 |  |
| coreruleset CRSPrefilter/Attack/SQLi_Body | 2.31 ms | 2.28 ms | -1.0% | 0.0073 |  |
| coreruleset CRSPrefilter/Attack/SQLi_Header | 1.74 ms | 1.72 ms | -1.1% | 0.026 |  |
| coreruleset CRSPrefilter/Attack/XSS_QueryString | 1.6 ms | 1.58 ms | -1.2% | 0.012 |  |
| coreruleset CRSPrefilter/Attack/XSS_Body | 1.78 ms | 1.76 ms | -1.0% | 0.017 |  |
| coreruleset CRSPrefilter/Attack/PathTraversal | 1.37 ms | 1.36 ms | -0.8% | 0.017 |  |
| coreruleset CRSPrefilter/Attack/CMDi_Body | 1.83 ms | 1.81 ms | -0.7% | 0.017 |  |
| coreruleset CRSPrefilter/Mixed/90Benign_10Attack | 1.55 ms | 1.54 ms | -0.8% | 0.013 |  |
| gitleaks ScanWall | 955 ms | 967 ms | +1.3% | 0.3 | too noisy |
| gitleaks ScanCPU | 6.82 s | 6.92 s | +1.5% | 0.15 | too noisy |

## go1.28rc1

| Benchmark | go | go1.28rc1 | Change | p | |
|---|---|---|---|---|---|
| goown Find | 102 ns | 102 ns | -0.1% | 0.7 |  |
| goown FindAllNoMatches | 51 ns | 51 ns | +0.0% | 0.8 |  |
| goown FindAllTenMatches | 1.53 µs | 1.38 µs | -9.7% | 2.9e-11 | faster |
| goown FindString | 102 ns | 102 ns | -0.1% | 0.8 |  |
| goown FindSubmatch | 117 ns | 118 ns | +0.2% | 0.84 |  |
| goown FindStringSubmatch | 114 ns | 114 ns | +0.0% | 0.99 |  |
| goown Literal | 32.7 ns | 32.8 ns | +0.2% | 0.37 |  |
| goown NotLiteral | 627 ns | 626 ns | -0.2% | 0.74 |  |
| goown MatchClass | 914 ns | 914 ns | -0.0% | 0.8 |  |
| goown MatchClass_InRange | 840 ns | 840 ns | +0.0% | 0.78 |  |
| goown ReplaceAll | 548 ns | 542 ns | -1.1% | 0.0026 |  |
| goown AnchoredLiteralShortNonMatch | 23 ns | 23 ns | +0.1% | 0.43 |  |
| goown AnchoredLiteralLongNonMatch | 23 ns | 23 ns | -0.0% | 0.74 |  |
| goown AnchoredShortMatch | 46.2 ns | 46.3 ns | +0.2% | 0.88 |  |
| goown AnchoredLongMatch | 46.1 ns | 46.2 ns | +0.1% | 0.46 |  |
| goown OnePassShortA | 230 ns | 229 ns | -0.3% | 0.17 |  |
| goown NotOnePassShortA | 262 ns | 262 ns | +0.0% | 0.93 |  |
| goown OnePassShortB | 175 ns | 175 ns | +0.0% | 0.8 |  |
| goown NotOnePassShortB | 172 ns | 172 ns | +0.0% | 0.66 |  |
| goown OnePassLongPrefix | 40.4 ns | 40.5 ns | +0.0% | 0.74 |  |
| goown OnePassLongNotPrefix | 131 ns | 131 ns | -0.2% | 0.22 |  |
| goown MatchParallelShared | 12.8 ns | 12.7 ns | -1.1% | 0.49 | too noisy |
| goown MatchParallelCopied | 12.9 ns | 12.7 ns | -1.6% | 0.29 | too noisy |
| goown QuoteMetaAll | 29.5 ns | 29.7 ns | +0.6% | 0.16 |  |
| goown QuoteMetaNone | 20.7 ns | 20.6 ns | -0.3% | 0.0024 |  |
| goown Compile/Onepass | 1.71 µs | 1.71 µs | +0.1% | 0.9 |  |
| goown Compile/Medium | 3.98 µs | 3.98 µs | +0.0% | 0.84 |  |
| goown Compile/Hard | 36.6 µs | 36.5 µs | -0.4% | 1 |  |
| goown Match/Easy0/16 | 2.13 ns | 2.13 ns | +0.0% | 0.62 |  |
| goown Match/Easy0/32 | 25.4 ns | 25.4 ns | -0.0% | 0.68 |  |
| goown Match/Easy0/1K | 203 ns | 203 ns | -0.1% | 0.49 |  |
| goown Match/Easy0/32K | 3.78 µs | 3.78 µs | -0.1% | 0.78 |  |
| goown Match/Easy0/1M | 213 µs | 212 µs | -0.2% | 0.25 |  |
| goown Match/Easy0/32M | 6.96 ms | 6.97 ms | +0.0% | 0.8 |  |
| goown Match/Easy0i/16 | 2.14 ns | 2.14 ns | +0.0% | 1 |  |
| goown Match/Easy0i/32 | 458 ns | 459 ns | +0.1% | 0.76 |  |
| goown Match/Easy0i/1K | 13.3 µs | 13.3 µs | +0.0% | 0.64 |  |
| goown Match/Easy0i/32K | 534 µs | 534 µs | +0.0% | 0.48 |  |
| goown Match/Easy0i/1M | 17.1 ms | 17.1 ms | +0.0% | 0.95 |  |
| goown Match/Easy0i/32M | 549 ms | 550 ms | +0.2% | 0.93 |  |
| goown Match/Easy1/16 | 2.13 ns | 2.14 ns | +0.1% | 0.18 |  |
| goown Match/Easy1/32 | 23.9 ns | 23.9 ns | -0.1% | 0.44 |  |
| goown Match/Easy1/1K | 382 ns | 380 ns | -0.5% | 0.7 |  |
| goown Match/Easy1/32K | 17.4 µs | 17.4 µs | +0.2% | 0.46 |  |
| goown Match/Easy1/1M | 603 µs | 604 µs | +0.1% | 0.99 |  |
| goown Match/Easy1/32M | 19.3 ms | 19.3 ms | +0.2% | 0.6 |  |
| goown Match/Medium/16 | 2.14 ns | 2.14 ns | +0.0% | 0.78 |  |
| goown Match/Medium/32 | 510 ns | 510 ns | +0.0% | 0.88 |  |
| goown Match/Medium/1K | 15.4 µs | 15.2 µs | -1.0% | 0.38 |  |
| goown Match/Medium/32K | 602 µs | 601 µs | -0.2% | 0.34 |  |
| goown Match/Medium/1M | 19.4 ms | 19.3 ms | -0.5% | 0.26 |  |
| goown Match/Medium/32M | 622 ms | 617 ms | -0.8% | 0.22 |  |
| goown Match/Hard/16 | 2.13 ns | 2.13 ns | +0.0% | 0.68 |  |
| goown Match/Hard/32 | 623 ns | 624 ns | +0.0% | 0.95 |  |
| goown Match/Hard/1K | 19.6 µs | 19.6 µs | -0.0% | 0.97 |  |
| goown Match/Hard/32K | 809 µs | 809 µs | +0.0% | 1 |  |
| goown Match/Hard/1M | 25.9 ms | 25.9 ms | -0.0% | 0.33 |  |
| goown Match/Hard/32M | 832 ms | 829 ms | -0.4% | 0.16 |  |
| goown Match/Hard1/16 | 1.74 µs | 1.75 µs | +0.3% | 0.49 |  |
| goown Match/Hard1/32 | 3.38 µs | 3.38 µs | -0.1% | 1 |  |
| goown Match/Hard1/1K | 105 µs | 105 µs | +0.3% | 0.056 |  |
| goown Match/Hard1/32K | 3.87 ms | 3.87 ms | +0.0% | 0.82 |  |
| goown Match/Hard1/1M | 124 ms | 124 ms | +0.0% | 0.72 |  |
| goown Match/Hard1/32M | 3.98 s | 3.98 s | -0.1% | 0.99 |  |
| goown Match_onepass_regex/16 | 166 ns | 165 ns | -0.2% | 0.3 |  |
| goown Match_onepass_regex/32 | 299 ns | 299 ns | -0.0% | 0.78 |  |
| goown Match_onepass_regex/1K | 8.58 µs | 8.57 µs | -0.1% | 0.23 |  |
| goown Match_onepass_regex/32K | 274 µs | 274 µs | +0.0% | 0.76 |  |
| goown Match_onepass_regex/1M | 8.75 ms | 8.77 ms | +0.2% | 0.68 |  |
| goown Match_onepass_regex/32M | 281 ms | 280 ms | -0.1% | 0.99 |  |
| syntax EmptyOpContext | 92.1 ns | 92 ns | -0.0% | 0.29 |  |
| syntax IsWordChar | 110 ns | 109 ns | -0.3% | 0.29 |  |
| cases Compile/Literal | 1.43 µs | 1.42 µs | -0.7% | 0.17 | too noisy |
| cases Compile/OnePass | 4.41 µs | 4.4 µs | -0.1% | 0.23 |  |
| cases Compile/Date | 1.96 µs | 1.96 µs | +0.0% | 0.4 | too noisy |
| cases Compile/Email | 1.56 µs | 1.55 µs | -0.6% | 0.6 |  |
| cases Compile/FoldWord | 1.93 µs | 1.93 µs | +0.0% | 0.7 |  |
| cases Compile/KeyValue | 8.85 µs | 8.77 µs | -0.9% | 0.19 |  |
| cases Compile/Unicode | 8.64 µs | 8.56 µs | -0.8% | 0.008 |  |
| cases Compile/WordList | 5.38 µs | 5.38 µs | -0.1% | 0.33 |  |
| cases CompileAndSearch/Literal | 1.61 µs | 1.6 µs | -0.6% | 0.13 |  |
| cases CompileAndSearch/OnePass | 4.52 µs | 4.49 µs | -0.6% | 0.53 |  |
| cases CompileAndSearch/Date | 2.82 µs | 2.82 µs | -0.1% | 0.7 |  |
| cases CompileAndSearch/Email | 2.81 µs | 2.79 µs | -0.7% | 0.13 |  |
| cases CompileAndSearch/FoldWord | 5.17 µs | 5.2 µs | +0.5% | 0.49 |  |
| cases CompileAndSearch/KeyValue | 11.3 µs | 11.3 µs | -0.2% | 0.62 |  |
| cases CompileAndSearch/Unicode | 9.99 µs | 9.99 µs | +0.0% | 0.53 |  |
| cases CompileAndSearch/WordList | 10.2 µs | 10.1 µs | -1.2% | 0.021 |  |
| cases FirstSearch/Literal | 23.4 µs | 23.4 µs | +0.1% | 0.3 |  |
| cases FirstSearch/OnePass | 9.68 µs | 9.66 µs | -0.2% | 0.55 |  |
| cases FirstSearch/Date | 753 µs | 754 µs | +0.1% | 0.43 |  |
| cases FirstSearch/Email | 1.18 ms | 1.17 ms | -0.2% | 0.35 |  |
| cases FirstSearch/FoldWord | 3.13 ms | 3.12 ms | -0.1% | 0.49 |  |
| cases FirstSearch/KeyValue | 2.88 ms | 2.88 ms | +0.0% | 0.64 |  |
| cases FirstSearch/Unicode | 1.08 ms | 1.08 ms | -0.0% | 0.88 |  |
| cases FirstSearch/WordList | 4.72 ms | 4.73 ms | +0.1% | 0.18 |  |
| cases Search/Literal/100/hit | 160 ns | 159 ns | -0.3% | 0.6 |  |
| cases Search/Literal/100/miss | 46.2 ns | 45.5 ns | -1.5% | 0.21 | too noisy |
| cases Search/Literal/10000/hit | 1 µs | 1 µs | +0.2% | 0.33 | too noisy |
| cases Search/Literal/10000/miss | 1.59 µs | 1.56 µs | -1.8% | 0.97 | too noisy |
| cases Search/OnePass/100/hit | 74.8 ns | 74.7 ns | -0.1% | 0.38 |  |
| cases Search/OnePass/100/miss | 74.7 ns | 74.7 ns | +0.0% | 0.99 |  |
| cases Search/OnePass/10000/hit | 74.7 ns | 74.7 ns | +0.0% | 0.74 |  |
| cases Search/OnePass/10000/miss | 74.7 ns | 74.7 ns | -0.1% | 0.14 |  |
| cases Search/Date/100/hit | 908 ns | 908 ns | +0.1% | 0.86 |  |
| cases Search/Date/100/miss | 1.75 µs | 1.76 µs | +0.2% | 0.056 |  |
| cases Search/Date/10000/hit | 86.6 µs | 86.6 µs | +0.0% | 0.46 |  |
| cases Search/Date/10000/miss | 172 µs | 172 µs | +0.0% | 0.76 |  |
| cases Search/Email/100/hit | 1.2 µs | 1.2 µs | -0.2% | 0.37 |  |
| cases Search/Email/100/miss | 2.29 µs | 2.3 µs | +0.1% | 0.88 |  |
| cases Search/Email/10000/hit | 114 µs | 114 µs | -0.2% | 0.93 |  |
| cases Search/Email/10000/miss | 227 µs | 227 µs | +0.1% | 0.43 |  |
| cases Search/FoldWord/100/hit | 3.17 µs | 3.19 µs | +0.6% | 0.48 |  |
| cases Search/FoldWord/100/miss | 3.17 µs | 3.16 µs | -0.3% | 0.33 |  |
| cases Search/FoldWord/10000/hit | 309 µs | 308 µs | -0.3% | 0.16 |  |
| cases Search/FoldWord/10000/miss | 308 µs | 308 µs | +0.0% | 0.7 |  |
| cases Search/KeyValue/100/hit | 2.3 µs | 2.3 µs | +0.3% | 0.34 |  |
| cases Search/KeyValue/100/miss | 5.79 µs | 5.79 µs | +0.1% | 0.95 |  |
| cases Search/KeyValue/10000/hit | 337 µs | 336 µs | -0.2% | 0.34 |  |
| cases Search/KeyValue/10000/miss | 669 µs | 669 µs | -0.0% | 0.86 |  |
| cases Search/Unicode/100/hit | 1.16 µs | 1.16 µs | +0.3% | 0.2 |  |
| cases Search/Unicode/100/miss | 2.09 µs | 2.09 µs | +0.1% | 0.33 |  |
| cases Search/Unicode/10000/hit | 104 µs | 104 µs | -0.1% | 0.99 |  |
| cases Search/Unicode/10000/miss | 208 µs | 208 µs | +0.1% | 0.68 |  |
| cases Search/WordList/100/hit | 4.57 µs | 4.58 µs | +0.2% | 0.43 |  |
| cases Search/WordList/100/miss | 9.72 µs | 9.7 µs | -0.3% | 0.9 |  |
| cases Search/WordList/10000/hit | 618 µs | 617 µs | -0.1% | 0.38 |  |
| cases Search/WordList/10000/miss | 1.23 ms | 1.23 ms | +0.0% | 0.82 |  |
| cases NotASCII/French/Words | 358 µs | 356 µs | -0.6% | 0.29 |  |
| cases NotASCII/French/Dot | 236 µs | 236 µs | +0.0% | 0.8 |  |
| cases NotASCII/French/FoldMiss | 639 µs | 638 µs | -0.2% | 0.33 |  |
| cases NotASCII/French/Class | 110 µs | 111 µs | +0.1% | 0.68 |  |
| cases NotASCII/French/ASCIIMiss | 178 µs | 178 µs | -0.2% | 0.74 |  |
| cases NotASCII/Russian/Words | 178 µs | 178 µs | -0.3% | 0.58 |  |
| cases NotASCII/Russian/Dot | 183 µs | 183 µs | -0.2% | 0.28 |  |
| cases NotASCII/Russian/FoldMiss | 108 µs | 108 µs | -0.1% | 0.8 |  |
| cases NotASCII/Russian/Class | 139 µs | 139 µs | -0.0% | 0.66 |  |
| cases NotASCII/Russian/ASCIIMiss | 81.3 µs | 81.3 µs | -0.0% | 0.84 |  |
| cases NotASCII/Japanese/Words | 82.2 µs | 82 µs | -0.3% | 0.028 |  |
| cases NotASCII/Japanese/Dot | 109 µs | 109 µs | +0.0% | 0.88 |  |
| cases NotASCII/Japanese/FoldMiss | 66 µs | 66.1 µs | +0.1% | 0.4 |  |
| cases NotASCII/Japanese/Class | 106 µs | 106 µs | -0.0% | 0.23 |  |
| cases NotASCII/Japanese/ASCIIMiss | 46 µs | 46.1 µs | +0.1% | 0.18 |  |
| cases ManyStates/Tail12 | 1.97 ms | 1.97 ms | +0.0% | 0.74 |  |
| cases ManyStates/Tail20 | 2.62 ms | 2.62 ms | +0.1% | 0.28 |  |
| cases ManyStates/Counted | 15.6 ms | 15.6 ms | -0.1% | 0.28 |  |
| cases ManyStates/Words | 11.4 ms | 11.4 ms | +0.0% | 0.53 |  |
| cases DenseMatches/Letter/1000 | 47.7 µs | 47.6 µs | -0.2% | 0.6 |  |
| cases DenseMatches/Word/1000 | 24.4 µs | 24.3 µs | -0.5% | 0.58 |  |
| cases DenseMatches/Space/1000 | 13.3 µs | 13.6 µs | +1.9% | 0.7 | too noisy |
| cases DenseMatches/Empty/1000 | 50.6 µs | 50.5 µs | -0.4% | 0.068 |  |
| cases DenseMatches/Boundary/1000 | 43.3 µs | 43.2 µs | -0.2% | 0.35 |  |
| cases DenseMatches/Pair/1000 | 46.7 µs | 46.1 µs | -1.2% | 0.0024 |  |
| cases DenseMatches/Replace/1000 | 28.1 µs | 28.1 µs | -0.1% | 0.95 |  |
| cases DenseMatches/Letter/10000 | 708 µs | 738 µs | +4.3% | 0.43 | too noisy |
| cases DenseMatches/Word/10000 | 299 µs | 299 µs | +0.1% | 0.49 |  |
| cases DenseMatches/Space/10000 | 186 µs | 179 µs | -3.6% | 0.28 | too noisy |
| cases DenseMatches/Empty/10000 | 901 µs | 901 µs | +0.0% | 0.82 | too noisy |
| cases DenseMatches/Boundary/10000 | 667 µs | 666 µs | -0.1% | 0.74 | too noisy |
| cases DenseMatches/Pair/10000 | 659 µs | 658 µs | -0.2% | 0.22 |  |
| cases DenseMatches/Replace/10000 | 403 µs | 404 µs | +0.1% | 0.56 |  |
| cases InTurn/100 | 477 µs | 477 µs | -0.0% | 0.72 |  |
| cases InTurn/1000 | 4.65 ms | 4.64 ms | -0.3% | 0.86 |  |
| cases Cerulean/big-alternation-NFA | 559 µs | 558 µs | -0.0% | 0.53 |  |
| cases Cerulean/phrase-battery-reject | 24.8 µs | 24.8 µs | -0.1% | 0.9 |  |
| cases Cerulean/digit-led | 53.7 µs | 53.7 µs | -0.0% | 0.8 |  |
| cases Cerulean/currency-led | 59.8 µs | 59.8 µs | -0.0% | 0.62 |  |
| cases Cerulean/html-tags | 10.2 µs | 10.2 µs | +0.6% | 0.086 |  |
| cases Cerulean/style-attribute | 73.5 µs | 73.4 µs | -0.1% | 0.62 |  |
| cases Cerulean/letters | 40.7 µs | 40.5 µs | -0.5% | 0.081 |  |
| cases Cerulean/title-word-battery | 977 ns | 975 ns | -0.2% | 0.64 |  |
| cases Cerulean/user-agent-words | 17.5 µs | 17.5 µs | +0.1% | 0.38 |  |
| interp BuiltinMatch | 1.38 µs | 1.36 µs | -1.9% | 0.0035 |  |
| interp BuiltinSplitRegex | 40 µs | 38.4 µs | -4.0% | 2.1e-05 | faster |
| interp BuiltinGsub | 7.61 µs | 7.62 µs | +0.1% | 0.37 |  |
| interp RegexMatch | 557 ns | 554 ns | -0.6% | 0.013 |  |
| operators CRSPrefilterVsRegex/regex_only/SQLi | 21.1 ms | 20.9 ms | -0.8% | 0.0029 |  |
| operators CRSPrefilterVsRegex/regex_only/XSS | 2.24 ms | 2.23 ms | -0.5% | 0.03 |  |
| operators CRSPrefilterVsRegex/regex_only/RCE | 20.6 ms | 20.5 ms | -0.5% | 0.0061 |  |
| operators CRSPrefilterVsRegex/regex_only/PHP | 4.04 ms | 4 ms | -0.9% | 0.0032 |  |
| operators CRSPrefilterVsRegex/regex_only/LFI | 269 µs | 269 µs | -0.1% | 0.28 |  |
| coreruleset CRSSimpleGET | 1.36 ms | 1.35 ms | -0.1% | 0.97 |  |
| coreruleset CRSSimplePOST | 1.83 ms | 1.85 ms | +1.1% | 0.38 |  |
| coreruleset CRSPrefilter/Benign/APICall | 1.56 ms | 1.56 ms | +0.2% | 0.84 |  |
| coreruleset CRSPrefilter/Benign/FormSubmission | 2.96 ms | 2.96 ms | +0.0% | 0.9 | too noisy |
| coreruleset CRSPrefilter/Benign/FileUpload | 1.86 ms | 1.86 ms | -0.1% | 0.46 | too noisy |
| coreruleset CRSPrefilter/Benign/StaticAsset | 1.03 ms | 1.04 ms | +0.4% | 0.24 |  |
| coreruleset CRSPrefilter/Benign/GraphQL | 2.5 ms | 2.52 ms | +0.6% | 0.88 |  |
| coreruleset CRSPrefilter/Attack/SQLi_QueryString | 1.87 ms | 1.87 ms | +0.2% | 0.48 |  |
| coreruleset CRSPrefilter/Attack/SQLi_Body | 2.31 ms | 2.31 ms | +0.4% | 0.4 |  |
| coreruleset CRSPrefilter/Attack/SQLi_Header | 1.74 ms | 1.74 ms | -0.0% | 0.64 |  |
| coreruleset CRSPrefilter/Attack/XSS_QueryString | 1.6 ms | 1.6 ms | -0.1% | 0.62 |  |
| coreruleset CRSPrefilter/Attack/XSS_Body | 1.78 ms | 1.78 ms | +0.3% | 0.38 |  |
| coreruleset CRSPrefilter/Attack/PathTraversal | 1.37 ms | 1.37 ms | +0.4% | 0.068 |  |
| coreruleset CRSPrefilter/Attack/CMDi_Body | 1.83 ms | 1.84 ms | +0.5% | 0.13 |  |
| coreruleset CRSPrefilter/Mixed/90Benign_10Attack | 1.55 ms | 1.55 ms | +0.3% | 0.31 |  |
| gitleaks ScanWall | 955 ms | 959 ms | +0.4% | 0.95 | too noisy |
| gitleaks ScanCPU | 6.82 s | 6.88 s | +1.0% | 0.88 | too noisy |

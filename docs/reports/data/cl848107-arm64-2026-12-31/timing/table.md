Against base. A change is real if it is unlikely to be chance (p < 0.05 after Holm's correction for the number of benchmarks). A benchmark is too noisy if its times vary so much that a slowdown of 5% might not be found.

| Engine | Benchmarks | Really slower | Really faster | No real change | Too noisy to say | Over the limit | Time, geometric mean |
|---|---|---|---|---|---|---|---|
| base-again | 200 | 0 | 0 | 192 | 8 | 0 | +0.0% |
| cl848107 | 200 | 46 | 115 | 32 | 7 | 18 | -59.8% |

## base-again

| Benchmark | base | base-again | Change | p | |
|---|---|---|---|---|---|
| goown Find | 101 ns | 102 ns | +0.2% | 0.2 |  |
| goown FindAllNoMatches | 167 ns | 167 ns | +0.1% | 0.95 |  |
| goown FindAllTenMatches | 1.47 µs | 1.47 µs | -0.1% | 0.35 |  |
| goown FindString | 101 ns | 101 ns | -0.0% | 0.72 |  |
| goown FindSubmatch | 117 ns | 117 ns | -0.1% | 0.49 |  |
| goown FindStringSubmatch | 114 ns | 113 ns | -0.1% | 0.76 |  |
| goown Literal | 32.7 ns | 32.7 ns | -0.1% | 0.076 |  |
| goown NotLiteral | 626 ns | 626 ns | +0.0% | 0.66 |  |
| goown MatchClass | 914 ns | 914 ns | +0.0% | 0.41 |  |
| goown MatchClass_InRange | 840 ns | 840 ns | +0.1% | 0.64 |  |
| goown ReplaceAll | 540 ns | 541 ns | +0.2% | 0.84 |  |
| goown AnchoredLiteralShortNonMatch | 23 ns | 23 ns | +0.0% | 0.34 |  |
| goown AnchoredLiteralLongNonMatch | 23 ns | 23 ns | +0.0% | 0.99 |  |
| goown AnchoredShortMatch | 46.1 ns | 46.2 ns | +0.1% | 0.38 |  |
| goown AnchoredLongMatch | 46 ns | 46.1 ns | +0.2% | 0.035 |  |
| goown OnePassShortA | 229 ns | 229 ns | +0.1% | 0.13 |  |
| goown NotOnePassShortA | 262 ns | 262 ns | +0.0% | 0.43 |  |
| goown OnePassShortB | 175 ns | 175 ns | -0.1% | 0.34 |  |
| goown NotOnePassShortB | 171 ns | 172 ns | +0.1% | 0.41 |  |
| goown OnePassLongPrefix | 40.3 ns | 40.5 ns | +0.3% | 0.04 |  |
| goown OnePassLongNotPrefix | 130 ns | 130 ns | +0.1% | 0.6 |  |
| goown MatchParallelShared | 12.1 ns | 12.2 ns | +0.8% | 0.62 | too noisy |
| goown MatchParallelCopied | 12.2 ns | 12.2 ns | -0.1% | 0.62 | too noisy |
| goown QuoteMetaAll | 29.5 ns | 29.5 ns | -0.1% | 0.25 |  |
| goown QuoteMetaNone | 20.7 ns | 20.7 ns | +0.0% | 0.46 |  |
| goown Compile/Onepass | 1.69 µs | 1.7 µs | +0.3% | 0.43 |  |
| goown Compile/Medium | 3.94 µs | 3.95 µs | +0.4% | 0.1 |  |
| goown Compile/Hard | 36.4 µs | 36.5 µs | +0.4% | 0.76 |  |
| goown Match/Easy0/16 | 2.13 ns | 2.13 ns | +0.0% | 0.48 |  |
| goown Match/Easy0/32 | 25.4 ns | 25.4 ns | +0.0% | 0.6 |  |
| goown Match/Easy0/1K | 203 ns | 203 ns | +0.0% | 0.64 |  |
| goown Match/Easy0/32K | 3.78 µs | 3.78 µs | +0.1% | 0.033 |  |
| goown Match/Easy0/1M | 213 µs | 212 µs | -0.4% | 0.03 |  |
| goown Match/Easy0/32M | 6.95 ms | 6.96 ms | +0.1% | 0.22 |  |
| goown Match/Easy0i/16 | 2.13 ns | 2.13 ns | +0.0% | 0.38 |  |
| goown Match/Easy0i/32 | 458 ns | 458 ns | +0.1% | 0.076 |  |
| goown Match/Easy0i/1K | 13.3 µs | 13.3 µs | +0.1% | 0.02 |  |
| goown Match/Easy0i/32K | 534 µs | 534 µs | -0.0% | 0.56 |  |
| goown Match/Easy0i/1M | 17.1 ms | 17.1 ms | -0.0% | 0.31 |  |
| goown Match/Easy0i/32M | 547 ms | 547 ms | -0.0% | 0.023 |  |
| goown Match/Easy1/16 | 2.13 ns | 2.13 ns | -0.0% | 0.58 |  |
| goown Match/Easy1/32 | 23.9 ns | 23.9 ns | +0.0% | 0.43 |  |
| goown Match/Easy1/1K | 377 ns | 377 ns | -0.0% | 0.95 |  |
| goown Match/Easy1/32K | 17.4 µs | 17.4 µs | +0.1% | 0.7 |  |
| goown Match/Easy1/1M | 602 µs | 603 µs | +0.1% | 0.21 |  |
| goown Match/Easy1/32M | 19.2 ms | 19.2 ms | +0.1% | 0.55 |  |
| goown Match/Medium/16 | 2.13 ns | 2.14 ns | +0.0% | 0.46 |  |
| goown Match/Medium/32 | 508 ns | 508 ns | +0.1% | 0.82 |  |
| goown Match/Medium/1K | 15.2 µs | 15.3 µs | +0.6% | 0.76 |  |
| goown Match/Medium/32K | 599 µs | 599 µs | -0.0% | 0.8 |  |
| goown Match/Medium/1M | 19.2 ms | 19.2 ms | -0.2% | 0.68 |  |
| goown Match/Medium/32M | 617 ms | 616 ms | -0.2% | 0.34 |  |
| goown Match/Hard/16 | 2.13 ns | 2.13 ns | +0.0% | 0.2 |  |
| goown Match/Hard/32 | 623 ns | 623 ns | -0.0% | 0.4 |  |
| goown Match/Hard/1K | 19.6 µs | 19.6 µs | +0.0% | 0.34 |  |
| goown Match/Hard/32K | 809 µs | 809 µs | +0.0% | 0.41 |  |
| goown Match/Hard/1M | 25.9 ms | 25.9 ms | +0.0% | 0.17 |  |
| goown Match/Hard/32M | 828 ms | 828 ms | -0.0% | 0.56 |  |
| goown Match/Hard1/16 | 1.75 µs | 1.74 µs | -0.3% | 0.26 |  |
| goown Match/Hard1/32 | 3.37 µs | 3.38 µs | +0.3% | 0.04 |  |
| goown Match/Hard1/1K | 106 µs | 105 µs | -0.6% | 0.35 |  |
| goown Match/Hard1/32K | 3.87 ms | 3.87 ms | +0.0% | 0.93 |  |
| goown Match/Hard1/1M | 124 ms | 124 ms | -0.0% | 0.51 |  |
| goown Match/Hard1/32M | 3.97 s | 3.97 s | +0.0% | 0.84 |  |
| goown Match_onepass_regex/16 | 165 ns | 165 ns | +0.0% | 0.99 |  |
| goown Match_onepass_regex/32 | 298 ns | 298 ns | +0.0% | 0.9 |  |
| goown Match_onepass_regex/1K | 8.57 µs | 8.56 µs | -0.0% | 0.78 |  |
| goown Match_onepass_regex/32K | 273 µs | 273 µs | +0.0% | 0.26 |  |
| goown Match_onepass_regex/1M | 8.75 ms | 8.75 ms | -0.1% | 0.51 |  |
| goown Match_onepass_regex/32M | 280 ms | 280 ms | +0.0% | 0.56 |  |
| syntax EmptyOpContext | 92 ns | 92 ns | -0.0% | 0.68 |  |
| syntax IsWordChar | 109 ns | 109 ns | +0.0% | 0.84 |  |
| cases Compile/Literal | 1.42 µs | 1.41 µs | -0.3% | 0.15 |  |
| cases Compile/OnePass | 4.38 µs | 4.36 µs | -0.5% | 0.14 |  |
| cases Compile/Date | 1.96 µs | 1.95 µs | -0.2% | 0.97 |  |
| cases Compile/Email | 1.54 µs | 1.55 µs | +0.3% | 0.49 |  |
| cases Compile/FoldWord | 1.92 µs | 1.92 µs | +0.1% | 0.95 |  |
| cases Compile/KeyValue | 8.75 µs | 8.75 µs | -0.1% | 0.99 |  |
| cases Compile/Unicode | 8.58 µs | 8.59 µs | +0.1% | 0.95 |  |
| cases Compile/WordList | 5.35 µs | 5.36 µs | +0.1% | 0.37 |  |
| cases CompileAndSearch/Literal | 1.6 µs | 1.6 µs | -0.1% | 0.44 |  |
| cases CompileAndSearch/OnePass | 4.51 µs | 4.49 µs | -0.3% | 0.23 |  |
| cases CompileAndSearch/Date | 2.82 µs | 2.81 µs | -0.2% | 0.15 |  |
| cases CompileAndSearch/Email | 2.78 µs | 2.79 µs | +0.4% | 0.15 |  |
| cases CompileAndSearch/FoldWord | 5.17 µs | 5.16 µs | -0.3% | 0.86 |  |
| cases CompileAndSearch/KeyValue | 11.4 µs | 11.3 µs | -0.2% | 0.56 |  |
| cases CompileAndSearch/Unicode | 9.98 µs | 9.98 µs | -0.1% | 0.97 |  |
| cases CompileAndSearch/WordList | 10.2 µs | 10.1 µs | -0.3% | 0.41 |  |
| cases FirstSearch/Literal | 23.4 µs | 23.3 µs | -0.2% | 0.12 |  |
| cases FirstSearch/OnePass | 9.64 µs | 9.64 µs | -0.0% | 0.55 |  |
| cases FirstSearch/Date | 753 µs | 753 µs | +0.0% | 0.9 |  |
| cases FirstSearch/Email | 1.17 ms | 1.17 ms | +0.0% | 0.58 |  |
| cases FirstSearch/FoldWord | 3.12 ms | 3.11 ms | -0.3% | 0.51 |  |
| cases FirstSearch/KeyValue | 2.87 ms | 2.88 ms | +0.0% | 0.4 |  |
| cases FirstSearch/Unicode | 1.08 ms | 1.08 ms | +0.2% | 0.1 |  |
| cases FirstSearch/WordList | 4.72 ms | 4.72 ms | +0.0% | 0.41 |  |
| cases Search/Literal/100/hit | 159 ns | 159 ns | -0.2% | 0.14 |  |
| cases Search/Literal/100/miss | 45.5 ns | 45.5 ns | +0.1% | 0.56 | too noisy |
| cases Search/Literal/10000/hit | 1 µs | 1e+03 ns | -0.1% | 1 |  |
| cases Search/Literal/10000/miss | 1.56 µs | 1.55 µs | -0.1% | 0.38 |  |
| cases Search/OnePass/100/hit | 74.7 ns | 74.7 ns | -0.0% | 0.41 |  |
| cases Search/OnePass/100/miss | 74.7 ns | 74.7 ns | -0.0% | 0.38 |  |
| cases Search/OnePass/10000/hit | 74.7 ns | 74.7 ns | +0.0% | 0.97 |  |
| cases Search/OnePass/10000/miss | 74.7 ns | 74.7 ns | -0.0% | 0.38 |  |
| cases Search/Date/100/hit | 908 ns | 909 ns | +0.1% | 0.68 |  |
| cases Search/Date/100/miss | 1.76 µs | 1.76 µs | +0.2% | 0.33 |  |
| cases Search/Date/10000/hit | 86.6 µs | 86.5 µs | -0.1% | 0.43 |  |
| cases Search/Date/10000/miss | 172 µs | 172 µs | -0.2% | 0.44 |  |
| cases Search/Email/100/hit | 1.2 µs | 1.2 µs | +0.1% | 0.8 |  |
| cases Search/Email/100/miss | 2.29 µs | 2.3 µs | +0.2% | 0.25 |  |
| cases Search/Email/10000/hit | 114 µs | 114 µs | +0.1% | 0.93 |  |
| cases Search/Email/10000/miss | 227 µs | 227 µs | -0.1% | 0.64 |  |
| cases Search/FoldWord/100/hit | 3.18 µs | 3.17 µs | -0.1% | 0.43 |  |
| cases Search/FoldWord/100/miss | 3.15 µs | 3.15 µs | -0.0% | 1 |  |
| cases Search/FoldWord/10000/hit | 308 µs | 307 µs | -0.2% | 0.086 |  |
| cases Search/FoldWord/10000/miss | 308 µs | 308 µs | -0.2% | 0.4 |  |
| cases Search/KeyValue/100/hit | 2.3 µs | 2.3 µs | -0.1% | 0.55 |  |
| cases Search/KeyValue/100/miss | 5.79 µs | 5.79 µs | +0.0% | 0.46 |  |
| cases Search/KeyValue/10000/hit | 336 µs | 336 µs | +0.0% | 0.55 |  |
| cases Search/KeyValue/10000/miss | 669 µs | 669 µs | +0.0% | 0.33 |  |
| cases Search/Unicode/100/hit | 1.16 µs | 1.16 µs | +0.2% | 0.28 |  |
| cases Search/Unicode/100/miss | 2.09 µs | 2.09 µs | +0.0% | 0.9 |  |
| cases Search/Unicode/10000/hit | 104 µs | 104 µs | -0.0% | 0.64 |  |
| cases Search/Unicode/10000/miss | 208 µs | 208 µs | +0.2% | 0.62 |  |
| cases Search/WordList/100/hit | 4.58 µs | 4.58 µs | -0.0% | 0.62 |  |
| cases Search/WordList/100/miss | 9.69 µs | 9.68 µs | -0.1% | 0.55 |  |
| cases Search/WordList/10000/hit | 617 µs | 618 µs | +0.1% | 0.28 |  |
| cases Search/WordList/10000/miss | 1.23 ms | 1.23 ms | -0.0% | 0.49 |  |
| cases NotASCII/French/Words | 363 µs | 370 µs | +2.0% | 0.11 |  |
| cases NotASCII/French/Dot | 235 µs | 236 µs | +0.1% | 0.62 |  |
| cases NotASCII/French/FoldMiss | 638 µs | 638 µs | -0.0% | 0.97 |  |
| cases NotASCII/French/Class | 110 µs | 110 µs | +0.1% | 1 |  |
| cases NotASCII/French/ASCIIMiss | 177 µs | 178 µs | +0.1% | 0.6 |  |
| cases NotASCII/Russian/Words | 179 µs | 180 µs | +0.5% | 0.17 |  |
| cases NotASCII/Russian/Dot | 183 µs | 183 µs | +0.1% | 0.64 |  |
| cases NotASCII/Russian/FoldMiss | 108 µs | 108 µs | +0.1% | 0.18 |  |
| cases NotASCII/Russian/Class | 139 µs | 139 µs | -0.0% | 0.64 |  |
| cases NotASCII/Russian/ASCIIMiss | 81.5 µs | 81.4 µs | -0.1% | 0.18 |  |
| cases NotASCII/Japanese/Words | 82.3 µs | 82.3 µs | +0.0% | 0.62 |  |
| cases NotASCII/Japanese/Dot | 109 µs | 109 µs | +0.0% | 0.99 |  |
| cases NotASCII/Japanese/FoldMiss | 66.2 µs | 66.1 µs | -0.1% | 0.43 |  |
| cases NotASCII/Japanese/Class | 106 µs | 106 µs | -0.0% | 0.6 |  |
| cases NotASCII/Japanese/ASCIIMiss | 46.2 µs | 46.2 µs | -0.1% | 0.19 |  |
| cases ManyStates/Tail12 | 1.97 ms | 1.97 ms | -0.1% | 0.076 |  |
| cases ManyStates/Tail20 | 2.62 ms | 2.62 ms | -0.0% | 0.84 |  |
| cases ManyStates/Counted | 15.6 ms | 15.6 ms | -0.1% | 0.22 |  |
| cases ManyStates/Words | 11.4 ms | 11.4 ms | +0.0% | 0.62 |  |
| cases DenseMatches/Letter/1000 | 49.7 µs | 49.8 µs | +0.2% | 0.17 |  |
| cases DenseMatches/Word/1000 | 25 µs | 25.1 µs | +0.2% | 0.18 |  |
| cases DenseMatches/Space/1000 | 14.3 µs | 14.1 µs | -1.1% | 0.53 | too noisy |
| cases DenseMatches/Empty/1000 | 53.5 µs | 53.3 µs | -0.2% | 0.76 |  |
| cases DenseMatches/Boundary/1000 | 44.5 µs | 44.7 µs | +0.4% | 0.35 |  |
| cases DenseMatches/Pair/1000 | 47.4 µs | 47.5 µs | +0.2% | 0.2 |  |
| cases DenseMatches/Replace/1000 | 28 µs | 27.9 µs | -0.3% | 0.4 |  |
| cases DenseMatches/Letter/10000 | 718 µs | 733 µs | +2.1% | 0.16 | too noisy |
| cases DenseMatches/Word/10000 | 303 µs | 303 µs | -0.1% | 0.34 |  |
| cases DenseMatches/Space/10000 | 182 µs | 180 µs | -0.9% | 0.62 | too noisy |
| cases DenseMatches/Empty/10000 | 908 µs | 884 µs | -2.6% | 0.11 | too noisy |
| cases DenseMatches/Boundary/10000 | 637 µs | 660 µs | +3.5% | 0.4 | too noisy |
| cases DenseMatches/Pair/10000 | 662 µs | 663 µs | +0.1% | 0.56 |  |
| cases DenseMatches/Replace/10000 | 404 µs | 404 µs | -0.0% | 0.8 |  |
| cases InTurn/100 | 477 µs | 477 µs | +0.0% | 0.55 |  |
| cases InTurn/1000 | 4.63 ms | 4.62 ms | -0.2% | 0.11 |  |
| cases Cerulean/big-alternation-NFA | 558 µs | 558 µs | -0.0% | 1 |  |
| cases Cerulean/phrase-battery-reject | 25 µs | 25 µs | -0.1% | 0.29 |  |
| cases Cerulean/digit-led | 53.8 µs | 53.8 µs | +0.0% | 1 |  |
| cases Cerulean/currency-led | 59.6 µs | 59.6 µs | +0.1% | 0.46 |  |
| cases Cerulean/html-tags | 10.1 µs | 10.1 µs | -0.2% | 0.24 |  |
| cases Cerulean/style-attribute | 73.3 µs | 73.3 µs | +0.0% | 0.93 |  |
| cases Cerulean/letters | 41.3 µs | 41.2 µs | -0.3% | 0.9 |  |
| cases Cerulean/title-word-battery | 975 ns | 976 ns | +0.0% | 1 |  |
| cases Cerulean/user-agent-words | 17.4 µs | 17.5 µs | +0.1% | 0.48 |  |
| interp BuiltinMatch | 1.38 µs | 1.38 µs | -0.0% | 0.97 |  |
| interp BuiltinSplitRegex | 40.8 µs | 40.6 µs | -0.5% | 0.11 |  |
| interp BuiltinGsub | 7.58 µs | 7.56 µs | -0.2% | 0.51 |  |
| interp RegexMatch | 553 ns | 553 ns | +0.0% | 0.43 |  |
| operators CRSPrefilterVsRegex/regex_only/SQLi | 20.9 ms | 20.9 ms | -0.1% | 0.16 |  |
| operators CRSPrefilterVsRegex/regex_only/XSS | 2.23 ms | 2.22 ms | -0.0% | 0.51 |  |
| operators CRSPrefilterVsRegex/regex_only/RCE | 20.4 ms | 20.4 ms | -0.1% | 0.23 |  |
| operators CRSPrefilterVsRegex/regex_only/PHP | 4 ms | 4 ms | -0.0% | 0.74 |  |
| operators CRSPrefilterVsRegex/regex_only/LFI | 269 µs | 269 µs | -0.1% | 0.35 |  |
| coreruleset CRSSimpleGET | 1.32 ms | 1.34 ms | +0.9% | 0.29 |  |
| coreruleset CRSSimplePOST | 1.83 ms | 1.82 ms | -0.1% | 0.62 |  |
| coreruleset CRSPrefilter/Benign/APICall | 1.56 ms | 1.56 ms | -0.0% | 0.86 |  |
| coreruleset CRSPrefilter/Benign/FormSubmission | 2.95 ms | 2.95 ms | -0.1% | 0.22 |  |
| coreruleset CRSPrefilter/Benign/FileUpload | 1.86 ms | 1.86 ms | +0.0% | 0.64 |  |
| coreruleset CRSPrefilter/Benign/StaticAsset | 1.03 ms | 1.03 ms | -0.2% | 0.23 |  |
| coreruleset CRSPrefilter/Benign/GraphQL | 2.47 ms | 2.48 ms | +0.3% | 0.95 |  |
| coreruleset CRSPrefilter/Attack/SQLi_QueryString | 1.86 ms | 1.87 ms | +0.2% | 0.35 |  |
| coreruleset CRSPrefilter/Attack/SQLi_Body | 2.3 ms | 2.3 ms | +0.3% | 0.23 |  |
| coreruleset CRSPrefilter/Attack/SQLi_Header | 1.73 ms | 1.73 ms | +0.3% | 0.056 |  |
| coreruleset CRSPrefilter/Attack/XSS_QueryString | 1.59 ms | 1.59 ms | +0.2% | 0.28 |  |
| coreruleset CRSPrefilter/Attack/XSS_Body | 1.77 ms | 1.77 ms | +0.0% | 0.76 |  |
| coreruleset CRSPrefilter/Attack/PathTraversal | 1.37 ms | 1.37 ms | -0.2% | 0.51 |  |
| coreruleset CRSPrefilter/Attack/CMDi_Body | 1.82 ms | 1.82 ms | +0.1% | 1 |  |
| coreruleset CRSPrefilter/Mixed/90Benign_10Attack | 1.55 ms | 1.55 ms | +0.0% | 0.64 |  |
| gitleaks OneProcessor/crypto | 5.39 s | 5.4 s | +0.0% | 0.93 |  |
| gitleaks OneProcessor/net | 2.62 s | 2.63 s | +0.1% | 0.84 |  |
| gitleaks ScanWall | 940 ms | 934 ms | -0.6% | 0.66 |  |
| gitleaks ScanCPU | 6.63 s | 6.68 s | +0.9% | 0.68 |  |

## cl848107

| Benchmark | base | cl848107 | Change | p | |
|---|---|---|---|---|---|
| goown Find | 101 ns | 107 ns | +5.6% | 1.5e-11 | over the limit |
| goown FindAllNoMatches | 167 ns | 168 ns | +0.6% | 0.068 |  |
| goown FindAllTenMatches | 1.47 µs | 1.52 µs | +3.3% | 1.5e-11 | slower |
| goown FindString | 101 ns | 106 ns | +4.7% | 1.5e-11 | slower |
| goown FindSubmatch | 117 ns | 121 ns | +3.4% | 1.5e-11 | slower |
| goown FindStringSubmatch | 114 ns | 118 ns | +4.2% | 1.5e-11 | slower |
| goown Literal | 32.7 ns | 32.4 ns | -1.1% | 3.9e-08 | faster |
| goown NotLiteral | 626 ns | 126 ns | -79.9% | 1.5e-11 | faster |
| goown MatchClass | 914 ns | 176 ns | -80.8% | 1.5e-11 | faster |
| goown MatchClass_InRange | 840 ns | 176 ns | -79.1% | 1.5e-11 | faster |
| goown ReplaceAll | 540 ns | 448 ns | -17.0% | 1.5e-11 | faster |
| goown AnchoredLiteralShortNonMatch | 23 ns | 23.9 ns | +4.1% | 1.5e-11 | slower |
| goown AnchoredLiteralLongNonMatch | 23 ns | 23.9 ns | +4.1% | 1.5e-11 | slower |
| goown AnchoredShortMatch | 46.1 ns | 47.6 ns | +3.4% | 1.5e-11 | slower |
| goown AnchoredLongMatch | 46 ns | 47.5 ns | +3.3% | 1.5e-11 | slower |
| goown OnePassShortA | 229 ns | 69.7 ns | -69.6% | 1.5e-11 | faster |
| goown NotOnePassShortA | 262 ns | 69.7 ns | -73.4% | 1.5e-11 | faster |
| goown OnePassShortB | 175 ns | 69.7 ns | -60.2% | 1.5e-11 | faster |
| goown NotOnePassShortB | 171 ns | 69.7 ns | -59.3% | 1.5e-11 | faster |
| goown OnePassLongPrefix | 40.3 ns | 41.3 ns | +2.4% | 1.5e-11 | slower |
| goown OnePassLongNotPrefix | 130 ns | 88.6 ns | -31.9% | 1.5e-11 | faster |
| goown MatchParallelShared | 12.1 ns | 12.1 ns | -0.1% | 0.12 | too noisy |
| goown MatchParallelCopied | 12.2 ns | 12.1 ns | -1.0% | 0.01 | too noisy |
| goown QuoteMetaAll | 29.5 ns | 29.5 ns | +0.1% | 0.95 |  |
| goown QuoteMetaNone | 20.7 ns | 20.6 ns | -0.4% | 3.9e-08 | faster |
| goown Compile/Onepass | 1.69 µs | 1.7 µs | +0.2% | 0.8 |  |
| goown Compile/Medium | 3.94 µs | 3.96 µs | +0.7% | 0.0024 |  |
| goown Compile/Hard | 36.4 µs | 36.6 µs | +0.5% | 0.13 |  |
| goown Match/Easy0/16 | 2.13 ns | 2.41 ns | +12.7% | 1.5e-11 | slower |
| goown Match/Easy0/32 | 25.4 ns | 25.2 ns | -0.7% | 2.9e-06 | faster |
| goown Match/Easy0/1K | 203 ns | 206 ns | +1.5% | 4.1e-07 | slower |
| goown Match/Easy0/32K | 3.78 µs | 3.8 µs | +0.4% | 1.5e-11 | slower |
| goown Match/Easy0/1M | 213 µs | 213 µs | -0.0% | 0.78 |  |
| goown Match/Easy0/32M | 6.95 ms | 6.95 ms | -0.0% | 0.72 |  |
| goown Match/Easy0i/16 | 2.13 ns | 2.41 ns | +12.7% | 1.5e-11 | slower |
| goown Match/Easy0i/32 | 458 ns | 97.6 ns | -78.7% | 1.5e-11 | faster |
| goown Match/Easy0i/1K | 13.3 µs | 1.83 µs | -86.3% | 1.5e-11 | faster |
| goown Match/Easy0i/32K | 534 µs | 55 µs | -89.7% | 1.5e-11 | faster |
| goown Match/Easy0i/1M | 17.1 ms | 1.76 ms | -89.7% | 1.5e-11 | faster |
| goown Match/Easy0i/32M | 547 ms | 56.5 ms | -89.7% | 1.5e-11 | faster |
| goown Match/Easy1/16 | 2.13 ns | 2.41 ns | +12.7% | 1.5e-11 | slower |
| goown Match/Easy1/32 | 23.9 ns | 23.9 ns | +0.0% | 0.29 |  |
| goown Match/Easy1/1K | 377 ns | 256 ns | -32.0% | 1.5e-11 | faster |
| goown Match/Easy1/32K | 17.4 µs | 5.3 µs | -69.5% | 1.5e-11 | faster |
| goown Match/Easy1/1M | 602 µs | 298 µs | -50.5% | 1.5e-11 | faster |
| goown Match/Easy1/32M | 19.2 ms | 9.81 ms | -48.9% | 1.5e-11 | faster |
| goown Match/Medium/16 | 2.13 ns | 2.41 ns | +12.7% | 1.5e-11 | slower |
| goown Match/Medium/32 | 508 ns | 97.5 ns | -80.8% | 1.5e-11 | faster |
| goown Match/Medium/1K | 15.2 µs | 1.84 µs | -87.9% | 1.5e-11 | faster |
| goown Match/Medium/32K | 599 µs | 56.9 µs | -90.5% | 1.5e-11 | faster |
| goown Match/Medium/1M | 19.2 ms | 1.83 ms | -90.5% | 1.5e-11 | faster |
| goown Match/Medium/32M | 617 ms | 58.6 ms | -90.5% | 1.5e-11 | faster |
| goown Match/Hard/16 | 2.13 ns | 2.41 ns | +12.8% | 1.5e-11 | slower |
| goown Match/Hard/32 | 623 ns | 97.7 ns | -84.3% | 1.5e-11 | faster |
| goown Match/Hard/1K | 19.6 µs | 1.87 µs | -90.4% | 1.5e-11 | faster |
| goown Match/Hard/32K | 809 µs | 57.9 µs | -92.8% | 1.5e-11 | faster |
| goown Match/Hard/1M | 25.9 ms | 1.85 ms | -92.8% | 1.5e-11 | faster |
| goown Match/Hard/32M | 828 ms | 59.2 ms | -92.8% | 1.5e-11 | faster |
| goown Match/Hard1/16 | 1.75 µs | 69 ns | -96.1% | 1.5e-11 | faster |
| goown Match/Hard1/32 | 3.37 µs | 104 ns | -96.9% | 1.5e-11 | faster |
| goown Match/Hard1/1K | 106 µs | 2.38 µs | -97.8% | 1.5e-11 | faster |
| goown Match/Hard1/32K | 3.87 ms | 75.4 µs | -98.1% | 1.5e-11 | faster |
| goown Match/Hard1/1M | 124 ms | 2.42 ms | -98.0% | 1.5e-11 | faster |
| goown Match/Hard1/32M | 3.97 s | 77.6 ms | -98.0% | 1.5e-11 | faster |
| goown Match_onepass_regex/16 | 165 ns | 68.6 ns | -58.4% | 1.5e-11 | faster |
| goown Match_onepass_regex/32 | 298 ns | 97.7 ns | -67.3% | 1.5e-11 | faster |
| goown Match_onepass_regex/1K | 8.57 µs | 1.66 µs | -80.6% | 1.5e-11 | faster |
| goown Match_onepass_regex/32K | 273 µs | 50.9 µs | -81.3% | 1.5e-11 | faster |
| goown Match_onepass_regex/1M | 8.75 ms | 1.63 ms | -81.4% | 1.5e-11 | faster |
| goown Match_onepass_regex/32M | 280 ms | 52.2 ms | -81.4% | 1.5e-11 | faster |
| syntax EmptyOpContext | 92 ns | 92 ns | -0.0% | 0.43 |  |
| syntax IsWordChar | 109 ns | 109 ns | +0.0% | 0.95 |  |
| cases Compile/Literal | 1.42 µs | 1.43 µs | +0.7% | 0.22 |  |
| cases Compile/OnePass | 4.38 µs | 4.4 µs | +0.4% | 0.096 |  |
| cases Compile/Date | 1.96 µs | 1.97 µs | +0.5% | 0.3 |  |
| cases Compile/Email | 1.54 µs | 1.55 µs | +0.1% | 0.9 |  |
| cases Compile/FoldWord | 1.92 µs | 1.91 µs | -0.5% | 0.026 |  |
| cases Compile/KeyValue | 8.75 µs | 8.74 µs | -0.1% | 0.78 |  |
| cases Compile/Unicode | 8.58 µs | 8.57 µs | -0.2% | 0.72 |  |
| cases Compile/WordList | 5.35 µs | 5.34 µs | -0.2% | 0.49 |  |
| cases CompileAndSearch/Literal | 1.6 µs | 1.59 µs | -0.3% | 0.17 |  |
| cases CompileAndSearch/OnePass | 4.51 µs | 11.8 µs | +162.4% | 1.5e-11 | over the limit |
| cases CompileAndSearch/Date | 2.82 µs | 15.3 µs | +443.3% | 1.5e-11 | over the limit |
| cases CompileAndSearch/Email | 2.78 µs | 11 µs | +294.9% | 1.5e-11 | over the limit |
| cases CompileAndSearch/FoldWord | 5.17 µs | 12.7 µs | +145.5% | 1.5e-11 | over the limit |
| cases CompileAndSearch/KeyValue | 11.4 µs | 46.5 µs | +309.9% | 1.5e-11 | over the limit |
| cases CompileAndSearch/Unicode | 9.98 µs | 25.5 µs | +155.0% | 1.5e-11 | over the limit |
| cases CompileAndSearch/WordList | 10.2 µs | 31 µs | +204.7% | 1.5e-11 | over the limit |
| cases FirstSearch/Literal | 23.4 µs | 23.3 µs | -0.3% | 0.033 |  |
| cases FirstSearch/OnePass | 9.64 µs | 715 µs | +7315.4% | 1.5e-11 | over the limit |
| cases FirstSearch/Date | 753 µs | 1.45 ms | +92.5% | 1.5e-11 | over the limit |
| cases FirstSearch/Email | 1.17 ms | 1.15 ms | -2.0% | 6.5e-10 | faster |
| cases FirstSearch/FoldWord | 3.12 ms | 995 µs | -68.1% | 1.5e-11 | faster |
| cases FirstSearch/KeyValue | 2.87 ms | 4.31 ms | +50.0% | 1.5e-11 | over the limit |
| cases FirstSearch/Unicode | 1.08 ms | 1.64 ms | +52.8% | 1.5e-11 | over the limit |
| cases FirstSearch/WordList | 4.72 ms | 3.03 ms | -35.7% | 1.5e-11 | faster |
| cases Search/Literal/100/hit | 159 ns | 165 ns | +3.5% | 5.1e-08 | slower |
| cases Search/Literal/100/miss | 45.5 ns | 45.2 ns | -0.5% | 0.38 | too noisy |
| cases Search/Literal/10000/hit | 1 µs | 1.01 µs | +0.6% | 0.29 |  |
| cases Search/Literal/10000/miss | 1.56 µs | 1.58 µs | +1.4% | 0.072 |  |
| cases Search/OnePass/100/hit | 74.7 ns | 75.7 ns | +1.3% | 2e-06 | slower |
| cases Search/OnePass/100/miss | 74.7 ns | 75.7 ns | +1.3% | 1.6e-05 | slower |
| cases Search/OnePass/10000/hit | 74.7 ns | 75.7 ns | +1.3% | 2e-06 | slower |
| cases Search/OnePass/10000/miss | 74.7 ns | 75.7 ns | +1.3% | 2e-06 | slower |
| cases Search/Date/100/hit | 908 ns | 910 ns | +0.2% | 0.13 |  |
| cases Search/Date/100/miss | 1.76 µs | 1.76 µs | +0.1% | 0.9 |  |
| cases Search/Date/10000/hit | 86.6 µs | 86.9 µs | +0.3% | 0.049 |  |
| cases Search/Date/10000/miss | 172 µs | 172 µs | -0.0% | 0.64 |  |
| cases Search/Email/100/hit | 1.2 µs | 279 ns | -76.7% | 1.5e-11 | faster |
| cases Search/Email/100/miss | 2.29 µs | 293 ns | -87.2% | 1.5e-11 | faster |
| cases Search/Email/10000/hit | 114 µs | 15.5 µs | -86.4% | 1.5e-11 | faster |
| cases Search/Email/10000/miss | 227 µs | 31.4 µs | -86.2% | 1.5e-11 | faster |
| cases Search/FoldWord/100/hit | 3.18 µs | 219 ns | -93.1% | 1.5e-11 | faster |
| cases Search/FoldWord/100/miss | 3.15 µs | 203 ns | -93.6% | 1.5e-11 | faster |
| cases Search/FoldWord/10000/hit | 308 µs | 16.3 µs | -94.7% | 1.5e-11 | faster |
| cases Search/FoldWord/10000/miss | 308 µs | 16.3 µs | -94.7% | 1.5e-11 | faster |
| cases Search/KeyValue/100/hit | 2.3 µs | 2.3 µs | +0.0% | 0.48 |  |
| cases Search/KeyValue/100/miss | 5.79 µs | 5.79 µs | +0.1% | 0.072 |  |
| cases Search/KeyValue/10000/hit | 336 µs | 14.6 µs | -95.6% | 1.5e-11 | faster |
| cases Search/KeyValue/10000/miss | 669 µs | 23.9 µs | -96.4% | 1.5e-11 | faster |
| cases Search/Unicode/100/hit | 1.16 µs | 200 ns | -82.7% | 1.5e-11 | faster |
| cases Search/Unicode/100/miss | 2.09 µs | 203 ns | -90.3% | 1.5e-11 | faster |
| cases Search/Unicode/10000/hit | 104 µs | 7.91 µs | -92.4% | 1.5e-11 | faster |
| cases Search/Unicode/10000/miss | 208 µs | 15.6 µs | -92.5% | 1.5e-11 | faster |
| cases Search/WordList/100/hit | 4.58 µs | 247 ns | -94.6% | 1.5e-11 | faster |
| cases Search/WordList/100/miss | 9.69 µs | 350 ns | -96.4% | 1.5e-11 | faster |
| cases Search/WordList/10000/hit | 617 µs | 16.4 µs | -97.3% | 1.5e-11 | faster |
| cases Search/WordList/10000/miss | 1.23 ms | 32.4 µs | -97.4% | 1.5e-11 | faster |
| cases NotASCII/French/Words | 363 µs | 217 µs | -40.1% | 1.5e-11 | faster |
| cases NotASCII/French/Dot | 235 µs | 25.4 µs | -89.2% | 1.5e-11 | faster |
| cases NotASCII/French/FoldMiss | 638 µs | 25.1 µs | -96.1% | 1.5e-11 | faster |
| cases NotASCII/French/Class | 110 µs | 25.9 µs | -76.5% | 1.5e-11 | faster |
| cases NotASCII/French/ASCIIMiss | 177 µs | 27.5 µs | -84.5% | 1.5e-11 | faster |
| cases NotASCII/Russian/Words | 179 µs | 223 µs | +24.8% | 1.5e-11 | over the limit |
| cases NotASCII/Russian/Dot | 183 µs | 84.1 µs | -54.1% | 1.5e-11 | faster |
| cases NotASCII/Russian/FoldMiss | 108 µs | 83.7 µs | -22.8% | 1.5e-11 | faster |
| cases NotASCII/Russian/Class | 139 µs | 74.9 µs | -46.2% | 1.5e-11 | faster |
| cases NotASCII/Russian/ASCIIMiss | 81.5 µs | 84.1 µs | +3.2% | 2.3e-08 | slower |
| cases NotASCII/Japanese/Words | 82.3 µs | 138 µs | +67.7% | 1.5e-11 | over the limit |
| cases NotASCII/Japanese/Dot | 109 µs | 62.6 µs | -42.7% | 1.5e-11 | faster |
| cases NotASCII/Japanese/FoldMiss | 66.2 µs | 63.5 µs | -4.0% | 1.5e-11 | faster |
| cases NotASCII/Japanese/Class | 106 µs | 62.4 µs | -40.9% | 1.5e-11 | faster |
| cases NotASCII/Japanese/ASCIIMiss | 46.2 µs | 63.6 µs | +37.5% | 1.5e-11 | over the limit |
| cases ManyStates/Tail12 | 1.97 ms | 1.99 ms | +1.3% | 3e-08 | slower |
| cases ManyStates/Tail20 | 2.62 ms | 2.7 ms | +3.0% | 2.8e-10 | slower |
| cases ManyStates/Counted | 15.6 ms | 16.9 ms | +8.4% | 1.5e-11 | over the limit |
| cases ManyStates/Words | 11.4 ms | 31.2 µs | -99.7% | 1.5e-11 | faster |
| cases DenseMatches/Letter/1000 | 49.7 µs | 64.7 µs | +30.2% | 1.5e-11 | over the limit |
| cases DenseMatches/Word/1000 | 25 µs | 20.8 µs | -17.0% | 1.5e-11 | faster |
| cases DenseMatches/Space/1000 | 14.3 µs | 14.6 µs | +2.1% | 0.46 | too noisy |
| cases DenseMatches/Empty/1000 | 53.5 µs | 53.6 µs | +0.2% | 0.24 |  |
| cases DenseMatches/Boundary/1000 | 44.5 µs | 46.2 µs | +3.8% | 5.8e-11 | slower |
| cases DenseMatches/Pair/1000 | 47.4 µs | 44.1 µs | -7.0% | 2.9e-11 | faster |
| cases DenseMatches/Replace/1000 | 28 µs | 28.3 µs | +1.2% | 1.3e-08 | slower |
| cases DenseMatches/Letter/10000 | 718 µs | 641 µs | -10.8% | 2.9e-11 | faster |
| cases DenseMatches/Word/10000 | 303 µs | 199 µs | -34.4% | 1.5e-11 | faster |
| cases DenseMatches/Space/10000 | 182 µs | 179 µs | -1.6% | 0.14 | too noisy |
| cases DenseMatches/Empty/10000 | 908 µs | 885 µs | -2.5% | 0.063 | too noisy |
| cases DenseMatches/Boundary/10000 | 637 µs | 455 µs | -28.7% | 1.5e-11 | faster |
| cases DenseMatches/Pair/10000 | 662 µs | 435 µs | -34.3% | 1.5e-11 | faster |
| cases DenseMatches/Replace/10000 | 404 µs | 406 µs | +0.6% | 9.6e-06 | slower |
| cases InTurn/100 | 477 µs | 75.8 µs | -84.1% | 1.5e-11 | faster |
| cases InTurn/1000 | 4.63 ms | 461 µs | -90.0% | 1.5e-11 | faster |
| cases Cerulean/big-alternation-NFA | 558 µs | 5.42 µs | -99.0% | 1.5e-11 | faster |
| cases Cerulean/phrase-battery-reject | 25 µs | 834 ns | -96.7% | 1.5e-11 | faster |
| cases Cerulean/digit-led | 53.8 µs | 5.27 µs | -90.2% | 1.5e-11 | faster |
| cases Cerulean/currency-led | 59.6 µs | 5.69 µs | -90.5% | 1.5e-11 | faster |
| cases Cerulean/html-tags | 10.1 µs | 18.1 µs | +78.9% | 1.5e-11 | over the limit |
| cases Cerulean/style-attribute | 73.3 µs | 15.8 µs | -78.4% | 1.5e-11 | faster |
| cases Cerulean/letters | 41.3 µs | 25.3 µs | -38.8% | 1.5e-11 | faster |
| cases Cerulean/title-word-battery | 975 ns | 102 ns | -89.5% | 1.5e-11 | faster |
| cases Cerulean/user-agent-words | 17.4 µs | 419 ns | -97.6% | 1.5e-11 | faster |
| interp BuiltinMatch | 1.38 µs | 1.39 µs | +0.6% | 7.6e-07 | slower |
| interp BuiltinSplitRegex | 40.8 µs | 40.6 µs | -0.5% | 0.19 |  |
| interp BuiltinGsub | 7.58 µs | 7.59 µs | +0.3% | 0.44 |  |
| interp RegexMatch | 553 ns | 554 ns | +0.2% | 0.43 |  |
| operators CRSPrefilterVsRegex/regex_only/SQLi | 20.9 ms | 916 µs | -95.6% | 1.5e-11 | faster |
| operators CRSPrefilterVsRegex/regex_only/XSS | 2.23 ms | 255 µs | -88.6% | 1.5e-11 | faster |
| operators CRSPrefilterVsRegex/regex_only/RCE | 20.4 ms | 605 µs | -97.0% | 1.5e-11 | faster |
| operators CRSPrefilterVsRegex/regex_only/PHP | 4 ms | 250 µs | -93.8% | 1.5e-11 | faster |
| operators CRSPrefilterVsRegex/regex_only/LFI | 269 µs | 24 µs | -91.1% | 1.5e-11 | faster |
| coreruleset CRSSimpleGET | 1.32 ms | 1.29 ms | -2.5% | 0.0061 | too noisy |
| coreruleset CRSSimplePOST | 1.83 ms | 941 µs | -48.4% | 1.5e-11 | faster |
| coreruleset CRSPrefilter/Benign/APICall | 1.56 ms | 816 µs | -47.7% | 1.5e-11 | faster |
| coreruleset CRSPrefilter/Benign/FormSubmission | 2.95 ms | 1.32 ms | -55.2% | 1.5e-11 | faster |
| coreruleset CRSPrefilter/Benign/FileUpload | 1.86 ms | 943 µs | -49.2% | 1.5e-11 | faster |
| coreruleset CRSPrefilter/Benign/StaticAsset | 1.03 ms | 524 µs | -49.3% | 1.5e-11 | faster |
| coreruleset CRSPrefilter/Benign/GraphQL | 2.47 ms | 967 µs | -60.9% | 1.5e-11 | faster |
| coreruleset CRSPrefilter/Attack/SQLi_QueryString | 1.86 ms | 865 µs | -53.5% | 1.5e-11 | faster |
| coreruleset CRSPrefilter/Attack/SQLi_Body | 2.3 ms | 997 µs | -56.6% | 1.5e-11 | faster |
| coreruleset CRSPrefilter/Attack/SQLi_Header | 1.73 ms | 788 µs | -54.4% | 1.5e-11 | faster |
| coreruleset CRSPrefilter/Attack/XSS_QueryString | 1.59 ms | 791 µs | -50.2% | 1.5e-11 | faster |
| coreruleset CRSPrefilter/Attack/XSS_Body | 1.77 ms | 840 µs | -52.4% | 1.5e-11 | faster |
| coreruleset CRSPrefilter/Attack/PathTraversal | 1.37 ms | 694 µs | -49.3% | 1.5e-11 | faster |
| coreruleset CRSPrefilter/Attack/CMDi_Body | 1.82 ms | 797 µs | -56.3% | 1.5e-11 | faster |
| coreruleset CRSPrefilter/Mixed/90Benign_10Attack | 1.55 ms | 840 µs | -45.7% | 1.5e-11 | faster |
| gitleaks OneProcessor/crypto | 5.39 s | 2.21 s | -59.0% | 1.5e-11 | faster |
| gitleaks OneProcessor/net | 2.62 s | 592 ms | -77.5% | 1.5e-11 | faster |
| gitleaks ScanWall | 940 ms | 369 ms | -60.8% | 1.5e-11 | faster |
| gitleaks ScanCPU | 6.63 s | 2.38 s | -64.1% | 1.5e-11 | faster |

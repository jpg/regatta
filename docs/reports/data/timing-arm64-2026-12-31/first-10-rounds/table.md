Against go. A change is real if it is unlikely to be chance (p < 0.05 after Holm's correction for the number of benchmarks). A benchmark is too noisy if its times vary so much that a slowdown of 5% might not be found.

| Engine | Benchmarks | Really slower | Really faster | No real change | Too noisy to say | Over the limit | Time, geometric mean |
|---|---|---|---|---|---|---|---|
| go-again | 191 | 0 | 0 | 143 | 48 | 0 | -0.0% |
| slow5 | 191 | 180 | 1 | 3 | 7 | 169 | +8.9% |

## go-again

| Benchmark | go | go-again | Change | p | |
|---|---|---|---|---|---|
| goown Find | 102 ns | 102 ns | +0.1% | 1 |  |
| goown FindAllNoMatches | 51.3 ns | 51.5 ns | +0.4% | 0.58 |  |
| goown FindAllTenMatches | 1.52 µs | 1.51 µs | -1.1% | 0.17 |  |
| goown FindString | 102 ns | 102 ns | +0.0% | 0.8 |  |
| goown FindSubmatch | 117 ns | 117 ns | -0.1% | 0.8 |  |
| goown FindStringSubmatch | 114 ns | 114 ns | -0.1% | 0.31 | too noisy |
| goown Literal | 33.1 ns | 32.8 ns | -0.9% | 0.17 |  |
| goown NotLiteral | 626 ns | 628 ns | +0.3% | 0.97 |  |
| goown MatchClass | 914 ns | 914 ns | +0.0% | 1 |  |
| goown MatchClass_InRange | 840 ns | 840 ns | -0.0% | 0.31 |  |
| goown ReplaceAll | 549 ns | 547 ns | -0.3% | 0.22 |  |
| goown AnchoredLiteralShortNonMatch | 23 ns | 23 ns | +0.0% | 0.44 |  |
| goown AnchoredLiteralLongNonMatch | 23 ns | 23 ns | -0.0% | 0.91 | too noisy |
| goown AnchoredShortMatch | 46 ns | 46.1 ns | +0.1% | 0.74 |  |
| goown AnchoredLongMatch | 46.1 ns | 46.1 ns | -0.0% | 0.91 | too noisy |
| goown OnePassShortA | 230 ns | 230 ns | -0.0% | 0.74 |  |
| goown NotOnePassShortA | 262 ns | 262 ns | -0.0% | 0.35 |  |
| goown OnePassShortB | 175 ns | 175 ns | +0.0% | 0.74 |  |
| goown NotOnePassShortB | 171 ns | 172 ns | +0.4% | 0.28 |  |
| goown OnePassLongPrefix | 40.3 ns | 40.4 ns | +0.1% | 0.97 |  |
| goown OnePassLongNotPrefix | 131 ns | 131 ns | -0.1% | 0.31 |  |
| goown MatchParallelShared | 13 ns | 12.6 ns | -3.5% | 0.63 | too noisy |
| goown MatchParallelCopied | 12.7 ns | 12.4 ns | -2.4% | 0.17 | too noisy |
| goown QuoteMetaAll | 29.4 ns | 29.4 ns | -0.1% | 1 |  |
| goown QuoteMetaNone | 20.7 ns | 20.7 ns | +0.0% | 0.53 |  |
| goown Compile/Onepass | 1.71 µs | 1.7 µs | -0.2% | 0.44 |  |
| goown Compile/Medium | 3.98 µs | 3.97 µs | -0.2% | 0.25 |  |
| goown Compile/Hard | 36.5 µs | 36.5 µs | +0.1% | 0.85 |  |
| goown Match/Easy0/16 | 2.13 ns | 2.13 ns | +0.0% | 0.53 |  |
| goown Match/Easy0/32 | 25.4 ns | 25.4 ns | +0.0% | 0.53 |  |
| goown Match/Easy0/1K | 205 ns | 204 ns | -0.5% | 0.8 | too noisy |
| goown Match/Easy0/32K | 3.78 µs | 3.78 µs | +0.0% | 0.74 |  |
| goown Match/Easy0/1M | 212 µs | 212 µs | +0.2% | 0.48 |  |
| goown Match/Easy0/32M | 6.96 ms | 6.95 ms | -0.0% | 0.97 |  |
| goown Match/Easy0i/16 | 2.13 ns | 2.13 ns | +0.0% | 0.85 |  |
| goown Match/Easy0i/32 | 458 ns | 458 ns | +0.0% | 0.91 |  |
| goown Match/Easy0i/1K | 13.3 µs | 13.3 µs | -0.0% | 0.8 |  |
| goown Match/Easy0i/32K | 534 µs | 535 µs | +0.2% | 0.11 |  |
| goown Match/Easy0i/1M | 17.1 ms | 17.1 ms | -0.1% | 0.35 |  |
| goown Match/Easy0i/32M | 550 ms | 547 ms | -0.4% | 0.39 |  |
| goown Match/Easy1/16 | 2.14 ns | 2.14 ns | +0.0% | 0.8 |  |
| goown Match/Easy1/32 | 23.9 ns | 23.9 ns | +0.0% | 0.97 |  |
| goown Match/Easy1/1K | 377 ns | 374 ns | -0.8% | 0.17 |  |
| goown Match/Easy1/32K | 17.4 µs | 17.4 µs | +0.2% | 0.39 |  |
| goown Match/Easy1/1M | 602 µs | 602 µs | +0.0% | 0.8 |  |
| goown Match/Easy1/32M | 19.2 ms | 19.2 ms | +0.0% | 0.68 |  |
| goown Match/Medium/16 | 2.13 ns | 2.13 ns | +0.0% | 0.28 |  |
| goown Match/Medium/32 | 508 ns | 506 ns | -0.3% | 0.075 |  |
| goown Match/Medium/1K | 15.2 µs | 15.2 µs | -0.1% | 0.63 |  |
| goown Match/Medium/32K | 603 µs | 599 µs | -0.6% | 0.31 |  |
| goown Match/Medium/1M | 19.3 ms | 19.2 ms | -0.2% | 0.58 |  |
| goown Match/Medium/32M | 620 ms | 619 ms | -0.1% | 0.48 |  |
| goown Match/Hard/16 | 2.13 ns | 2.14 ns | +0.0% | 0.11 |  |
| goown Match/Hard/32 | 622 ns | 623 ns | +0.1% | 0.25 |  |
| goown Match/Hard/1K | 19.6 µs | 19.6 µs | +0.1% | 0.63 |  |
| goown Match/Hard/32K | 808 µs | 809 µs | +0.1% | 0.019 |  |
| goown Match/Hard/1M | 25.9 ms | 26 ms | +0.4% | 0.14 |  |
| goown Match/Hard/32M | 830 ms | 837 ms | +0.8% | 0.44 |  |
| goown Match/Hard1/16 | 1.75 µs | 1.75 µs | -0.1% | 0.8 |  |
| goown Match/Hard1/32 | 3.37 µs | 3.38 µs | +0.3% | 0.53 |  |
| goown Match/Hard1/1K | 105 µs | 105 µs | -0.0% | 0.63 |  |
| goown Match/Hard1/32K | 3.87 ms | 3.87 ms | -0.0% | 0.44 |  |
| goown Match/Hard1/1M | 124 ms | 124 ms | +0.1% | 0.25 |  |
| goown Match/Hard1/32M | 3.97 s | 3.98 s | +0.0% | 0.68 |  |
| goown Match_onepass_regex/16 | 166 ns | 166 ns | -0.1% | 0.91 |  |
| goown Match_onepass_regex/32 | 299 ns | 299 ns | +0.1% | 0.28 |  |
| goown Match_onepass_regex/1K | 8.58 µs | 8.58 µs | +0.1% | 0.8 |  |
| goown Match_onepass_regex/32K | 273 µs | 274 µs | +0.2% | 0.39 |  |
| goown Match_onepass_regex/1M | 8.74 ms | 8.76 ms | +0.2% | 0.58 |  |
| goown Match_onepass_regex/32M | 280 ms | 280 ms | +0.0% | 0.91 |  |
| syntax EmptyOpContext | 91.9 ns | 91.8 ns | -0.1% | 0.19 |  |
| syntax IsWordChar | 109 ns | 109 ns | +0.0% | 0.85 |  |
| cases Compile/Literal | 1.42 µs | 1.42 µs | +0.5% | 0.22 | too noisy |
| cases Compile/OnePass | 4.38 µs | 4.37 µs | -0.2% | 0.48 | too noisy |
| cases Compile/Date | 1.96 µs | 1.96 µs | +0.2% | 0.97 | too noisy |
| cases Compile/Email | 1.55 µs | 1.56 µs | +0.3% | 0.53 | too noisy |
| cases Compile/FoldWord | 1.92 µs | 1.93 µs | +0.2% | 0.31 | too noisy |
| cases Compile/KeyValue | 8.73 µs | 8.78 µs | +0.6% | 0.089 | too noisy |
| cases Compile/Unicode | 8.59 µs | 8.59 µs | -0.0% | 0.58 | too noisy |
| cases Compile/WordList | 5.36 µs | 5.39 µs | +0.7% | 0.19 | too noisy |
| cases CompileAndSearch/Literal | 1.6 µs | 1.6 µs | -0.2% | 0.97 | too noisy |
| cases CompileAndSearch/OnePass | 4.51 µs | 4.5 µs | -0.2% | 0.97 | too noisy |
| cases CompileAndSearch/Date | 2.82 µs | 2.82 µs | +0.1% | 0.74 | too noisy |
| cases CompileAndSearch/Email | 2.79 µs | 2.79 µs | -0.1% | 0.91 |  |
| cases CompileAndSearch/FoldWord | 5.15 µs | 5.16 µs | +0.2% | 0.31 |  |
| cases CompileAndSearch/KeyValue | 11.4 µs | 11.4 µs | +0.3% | 0.019 | too noisy |
| cases CompileAndSearch/Unicode | 9.97 µs | 10 µs | +0.6% | 0.31 | too noisy |
| cases CompileAndSearch/WordList | 10.1 µs | 10.2 µs | +0.4% | 0.043 |  |
| cases FirstSearch/Literal | 23.4 µs | 23.4 µs | +0.0% | 0.91 |  |
| cases FirstSearch/OnePass | 9.65 µs | 9.65 µs | +0.0% | 0.68 |  |
| cases FirstSearch/Date | 752 µs | 752 µs | +0.1% | 0.97 |  |
| cases FirstSearch/Email | 1.17 ms | 1.17 ms | -0.1% | 0.8 |  |
| cases FirstSearch/FoldWord | 3.12 ms | 3.12 ms | -0.0% | 0.85 |  |
| cases FirstSearch/KeyValue | 2.88 ms | 2.87 ms | -0.1% | 0.12 |  |
| cases FirstSearch/Unicode | 1.08 ms | 1.08 ms | -0.0% | 0.39 |  |
| cases FirstSearch/WordList | 4.72 ms | 4.72 ms | -0.1% | 0.28 |  |
| cases Search/Literal/100/hit | 159 ns | 159 ns | -0.2% | 0.17 |  |
| cases Search/Literal/100/miss | 45.5 ns | 45.5 ns | +0.1% | 0.28 | too noisy |
| cases Search/Literal/10000/hit | 1 µs | 1.06 µs | +5.5% | 0.12 | too noisy |
| cases Search/Literal/10000/miss | 1.59 µs | 1.66 µs | +4.0% | 0.48 | too noisy |
| cases Search/OnePass/100/hit | 74.7 ns | 74.7 ns | +0.0% | 0.17 |  |
| cases Search/OnePass/100/miss | 74.7 ns | 74.7 ns | +0.0% | 0.58 |  |
| cases Search/OnePass/10000/hit | 74.7 ns | 74.7 ns | +0.0% | 0.74 |  |
| cases Search/OnePass/10000/miss | 74.7 ns | 74.7 ns | -0.1% | 0.17 |  |
| cases Search/Date/100/hit | 905 ns | 907 ns | +0.2% | 0.35 |  |
| cases Search/Date/100/miss | 1.76 µs | 1.76 µs | -0.0% | 0.58 |  |
| cases Search/Date/10000/hit | 86.6 µs | 86.5 µs | -0.1% | 0.44 |  |
| cases Search/Date/10000/miss | 173 µs | 172 µs | -0.3% | 0.74 |  |
| cases Search/Email/100/hit | 1.2 µs | 1.2 µs | +0.3% | 0.44 |  |
| cases Search/Email/100/miss | 2.29 µs | 2.29 µs | -0.0% | 0.74 |  |
| cases Search/Email/10000/hit | 114 µs | 114 µs | -0.1% | 0.63 |  |
| cases Search/Email/10000/miss | 227 µs | 227 µs | +0.1% | 0.85 |  |
| cases Search/FoldWord/100/hit | 3.15 µs | 3.16 µs | +0.3% | 0.53 |  |
| cases Search/FoldWord/100/miss | 3.15 µs | 3.15 µs | -0.0% | 0.35 |  |
| cases Search/FoldWord/10000/hit | 308 µs | 307 µs | -0.2% | 0.11 | too noisy |
| cases Search/FoldWord/10000/miss | 308 µs | 308 µs | +0.3% | 0.53 |  |
| cases Search/KeyValue/100/hit | 2.3 µs | 2.3 µs | -0.0% | 0.97 |  |
| cases Search/KeyValue/100/miss | 5.79 µs | 5.79 µs | -0.1% | 0.25 |  |
| cases Search/KeyValue/10000/hit | 336 µs | 336 µs | +0.0% | 0.97 |  |
| cases Search/KeyValue/10000/miss | 669 µs | 669 µs | +0.0% | 0.91 |  |
| cases Search/Unicode/100/hit | 1.16 µs | 1.16 µs | +0.0% | 0.97 |  |
| cases Search/Unicode/100/miss | 2.09 µs | 2.09 µs | -0.1% | 0.28 |  |
| cases Search/Unicode/10000/hit | 104 µs | 104 µs | -0.0% | 0.97 |  |
| cases Search/Unicode/10000/miss | 208 µs | 208 µs | +0.0% | 0.85 |  |
| cases Search/WordList/100/hit | 4.57 µs | 4.57 µs | -0.0% | 0.85 |  |
| cases Search/WordList/100/miss | 9.68 µs | 9.68 µs | -0.0% | 0.58 |  |
| cases Search/WordList/10000/hit | 617 µs | 617 µs | +0.0% | 0.39 |  |
| cases Search/WordList/10000/miss | 1.23 ms | 1.23 ms | -0.0% | 0.91 |  |
| cases NotASCII/French/Words | 358 µs | 356 µs | -0.4% | 0.31 |  |
| cases NotASCII/French/Dot | 235 µs | 235 µs | -0.1% | 1 |  |
| cases NotASCII/French/FoldMiss | 637 µs | 637 µs | +0.0% | 1 |  |
| cases NotASCII/French/Class | 110 µs | 110 µs | -0.2% | 0.19 |  |
| cases NotASCII/French/ASCIIMiss | 177 µs | 178 µs | +0.1% | 0.35 |  |
| cases NotASCII/Russian/Words | 177 µs | 178 µs | +0.9% | 0.14 |  |
| cases NotASCII/Russian/Dot | 183 µs | 183 µs | -0.2% | 0.22 |  |
| cases NotASCII/Russian/FoldMiss | 108 µs | 108 µs | -0.1% | 0.31 |  |
| cases NotASCII/Russian/Class | 139 µs | 139 µs | +0.1% | 0.17 |  |
| cases NotASCII/Russian/ASCIIMiss | 81.3 µs | 81.2 µs | -0.0% | 0.74 |  |
| cases NotASCII/Japanese/Words | 81.8 µs | 81.9 µs | +0.0% | 0.8 |  |
| cases NotASCII/Japanese/Dot | 109 µs | 109 µs | -0.0% | 0.53 |  |
| cases NotASCII/Japanese/FoldMiss | 66.1 µs | 66 µs | -0.1% | 0.17 |  |
| cases NotASCII/Japanese/Class | 106 µs | 106 µs | +0.0% | 0.91 |  |
| cases NotASCII/Japanese/ASCIIMiss | 46 µs | 46 µs | -0.0% | 0.8 |  |
| cases ManyStates/Tail12 | 1.97 ms | 1.97 ms | -0.1% | 0.63 |  |
| cases ManyStates/Tail20 | 2.62 ms | 2.62 ms | +0.0% | 0.35 |  |
| cases ManyStates/Counted | 15.6 ms | 15.6 ms | -0.0% | 0.8 |  |
| cases ManyStates/Words | 11.4 ms | 11.4 ms | -0.0% | 0.85 |  |
| cases DenseMatches/Letter | 1.21 ms | 1.21 ms | +0.6% | 0.85 | too noisy |
| cases DenseMatches/Word | 329 µs | 315 µs | -4.4% | 0.17 | too noisy |
| cases DenseMatches/Space | 247 µs | 202 µs | -18.2% | 0.48 | too noisy |
| cases DenseMatches/Empty | 980 µs | 1.05 ms | +7.1% | 0.25 | too noisy |
| cases DenseMatches/Boundary | 704 µs | 736 µs | +4.5% | 0.8 | too noisy |
| cases DenseMatches/Pair | 659 µs | 673 µs | +2.1% | 0.12 | too noisy |
| cases DenseMatches/Replace | 404 µs | 403 µs | -0.2% | 0.63 |  |
| cases InTurn/100 | 477 µs | 477 µs | +0.0% | 0.8 |  |
| cases InTurn/1000 | 4.63 ms | 4.64 ms | +0.2% | 0.25 |  |
| cases Cerulean/big-alternation-NFA | 539 µs | 539 µs | -0.0% | 0.85 |  |
| cases Cerulean/phrase-battery-reject | 24.8 µs | 24.8 µs | -0.1% | 0.91 |  |
| cases Cerulean/digit-led | 53.6 µs | 53.6 µs | -0.1% | 0.035 |  |
| cases Cerulean/currency-led | 59.7 µs | 59.7 µs | +0.1% | 0.8 |  |
| cases Cerulean/html-tags | 10.2 µs | 10.1 µs | -0.7% | 0.74 |  |
| cases Cerulean/style-attribute | 73.3 µs | 73.2 µs | -0.0% | 0.74 |  |
| cases Cerulean/letters | 40.6 µs | 40.6 µs | +0.1% | 0.68 |  |
| cases Cerulean/title-word-battery | 974 ns | 974 ns | -0.0% | 0.63 |  |
| cases Cerulean/user-agent-words | 17.5 µs | 17.5 µs | +0.2% | 0.11 |  |
| interp BuiltinMatch | 1.38 µs | 1.38 µs | -0.1% | 0.35 |  |
| interp BuiltinSplitRegex | 40.1 µs | 40 µs | -0.5% | 0.31 | too noisy |
| interp BuiltinGsub | 7.61 µs | 7.53 µs | -1.0% | 0.35 | too noisy |
| interp RegexMatch | 558 ns | 556 ns | -0.3% | 0.48 |  |
| operators CRSPrefilterVsRegex/regex_only/SQLi | 21 ms | 21 ms | -0.0% | 0.91 | too noisy |
| operators CRSPrefilterVsRegex/regex_only/XSS | 2.23 ms | 2.23 ms | -0.0% | 0.74 | too noisy |
| operators CRSPrefilterVsRegex/regex_only/RCE | 20.5 ms | 20.5 ms | -0.1% | 0.44 | too noisy |
| operators CRSPrefilterVsRegex/regex_only/PHP | 4.03 ms | 4.03 ms | +0.0% | 0.39 | too noisy |
| operators CRSPrefilterVsRegex/regex_only/LFI | 269 µs | 269 µs | +0.1% | 0.63 |  |
| coreruleset CRSSimpleGET | 1.32 ms | 1.33 ms | +0.7% | 0.28 | too noisy |
| coreruleset CRSSimplePOST | 1.83 ms | 1.83 ms | +0.0% | 0.85 | too noisy |
| coreruleset CRSPrefilter/Benign/APICall | 1.58 ms | 1.59 ms | +0.0% | 0.74 | too noisy |
| coreruleset CRSPrefilter/Benign/FormSubmission | 3 ms | 3.02 ms | +0.9% | 0.11 | too noisy |
| coreruleset CRSPrefilter/Benign/FileUpload | 1.83 ms | 1.86 ms | +1.6% | 0.39 | too noisy |
| coreruleset CRSPrefilter/Benign/StaticAsset | 1.03 ms | 1.03 ms | +0.1% | 0.8 | too noisy |
| coreruleset CRSPrefilter/Benign/GraphQL | 2.47 ms | 2.46 ms | -0.3% | 0.8 | too noisy |
| coreruleset CRSPrefilter/Attack/SQLi_QueryString | 1.87 ms | 1.87 ms | +0.3% | 0.28 |  |
| coreruleset CRSPrefilter/Attack/SQLi_Body | 2.3 ms | 2.31 ms | +0.4% | 0.17 | too noisy |
| coreruleset CRSPrefilter/Attack/SQLi_Header | 1.74 ms | 1.75 ms | +0.6% | 0.11 |  |
| coreruleset CRSPrefilter/Attack/XSS_QueryString | 1.6 ms | 1.61 ms | +0.3% | 0.97 | too noisy |
| coreruleset CRSPrefilter/Attack/XSS_Body | 1.8 ms | 1.8 ms | +0.2% | 0.63 |  |
| coreruleset CRSPrefilter/Attack/PathTraversal | 1.37 ms | 1.37 ms | +0.0% | 0.85 | too noisy |
| coreruleset CRSPrefilter/Attack/CMDi_Body | 1.83 ms | 1.83 ms | +0.1% | 0.68 | too noisy |
| coreruleset CRSPrefilter/Mixed/90Benign_10Attack | 1.56 ms | 1.56 ms | -0.2% | 0.74 |  |
| gitleaks ScanWall | 951 ms | 941 ms | -1.0% | 0.74 | too noisy |
| gitleaks ScanCPU | 6.71 s | 6.72 s | +0.0% | 0.85 | too noisy |

## slow5

| Benchmark | go | slow5 | Change | p | |
|---|---|---|---|---|---|
| goown Find | 102 ns | 111 ns | +9.0% | 1.1e-05 | over the limit |
| goown FindAllNoMatches | 51.3 ns | 56.3 ns | +9.8% | 1.1e-05 | over the limit |
| goown FindAllTenMatches | 1.52 µs | 1.61 µs | +5.6% | 1.1e-05 | over the limit |
| goown FindString | 102 ns | 110 ns | +7.8% | 1.1e-05 | over the limit |
| goown FindSubmatch | 117 ns | 126 ns | +7.8% | 1.1e-05 | over the limit |
| goown FindStringSubmatch | 114 ns | 123 ns | +7.8% | 1.1e-05 | over the limit |
| goown Literal | 33.1 ns | 37.1 ns | +12.1% | 1.1e-05 | over the limit |
| goown NotLiteral | 626 ns | 668 ns | +6.7% | 1.1e-05 | over the limit |
| goown MatchClass | 914 ns | 968 ns | +6.0% | 1.1e-05 | over the limit |
| goown MatchClass_InRange | 840 ns | 891 ns | +6.1% | 1.1e-05 | over the limit |
| goown ReplaceAll | 549 ns | 588 ns | +7.2% | 1.1e-05 | over the limit |
| goown AnchoredLiteralShortNonMatch | 23 ns | 26.3 ns | +14.4% | 1.1e-05 | over the limit |
| goown AnchoredLiteralLongNonMatch | 23 ns | 26.3 ns | +14.6% | 1.1e-05 | over the limit |
| goown AnchoredShortMatch | 46 ns | 50 ns | +8.7% | 1.1e-05 | over the limit |
| goown AnchoredLongMatch | 46.1 ns | 50 ns | +8.3% | 1.1e-05 | over the limit |
| goown OnePassShortA | 230 ns | 245 ns | +6.7% | 1.1e-05 | over the limit |
| goown NotOnePassShortA | 262 ns | 279 ns | +6.5% | 1.1e-05 | over the limit |
| goown OnePassShortB | 175 ns | 189 ns | +8.3% | 1.1e-05 | over the limit |
| goown NotOnePassShortB | 171 ns | 185 ns | +7.8% | 1.1e-05 | over the limit |
| goown OnePassLongPrefix | 40.3 ns | 45.7 ns | +13.4% | 1.1e-05 | over the limit |
| goown OnePassLongNotPrefix | 131 ns | 144 ns | +9.7% | 1.1e-05 | over the limit |
| goown MatchParallelShared | 13 ns | 21.1 ns | +62.5% | 1.1e-05 | over the limit |
| goown MatchParallelCopied | 12.7 ns | 20.7 ns | +63.3% | 1.1e-05 | over the limit |
| goown QuoteMetaAll | 29.4 ns | 29.4 ns | -0.2% | 0.48 |  |
| goown QuoteMetaNone | 20.7 ns | 20.7 ns | -0.2% | 0.0011 | faster |
| goown Compile/Onepass | 1.71 µs | 1.8 µs | +5.7% | 4.3e-05 | over the limit |
| goown Compile/Medium | 3.98 µs | 4.19 µs | +5.3% | 2.2e-05 | over the limit |
| goown Compile/Hard | 36.5 µs | 38.3 µs | +5.0% | 0.00013 | slower |
| goown Match/Easy0/16 | 2.13 ns | 4.19 ns | +96.4% | 1.1e-05 | over the limit |
| goown Match/Easy0/32 | 25.4 ns | 28.9 ns | +13.7% | 1.1e-05 | over the limit |
| goown Match/Easy0/1K | 205 ns | 223 ns | +8.7% | 1.1e-05 | over the limit |
| goown Match/Easy0/32K | 3.78 µs | 4.01 µs | +6.0% | 1.1e-05 | over the limit |
| goown Match/Easy0/1M | 212 µs | 223 µs | +5.2% | 1.1e-05 | over the limit |
| goown Match/Easy0/32M | 6.96 ms | 7.31 ms | +5.1% | 1.1e-05 | over the limit |
| goown Match/Easy0i/16 | 2.13 ns | 4.21 ns | +97.3% | 1.1e-05 | over the limit |
| goown Match/Easy0i/32 | 458 ns | 486 ns | +6.0% | 1.1e-05 | over the limit |
| goown Match/Easy0i/1K | 13.3 µs | 14 µs | +5.5% | 1.1e-05 | over the limit |
| goown Match/Easy0i/32K | 534 µs | 561 µs | +5.2% | 1.1e-05 | over the limit |
| goown Match/Easy0i/1M | 17.1 ms | 18 ms | +5.3% | 1.1e-05 | over the limit |
| goown Match/Easy0i/32M | 550 ms | 578 ms | +5.1% | 1.1e-05 | over the limit |
| goown Match/Easy1/16 | 2.14 ns | 4.22 ns | +97.6% | 1.1e-05 | over the limit |
| goown Match/Easy1/32 | 23.9 ns | 27.3 ns | +14.0% | 1.1e-05 | over the limit |
| goown Match/Easy1/1K | 377 ns | 398 ns | +5.7% | 1.1e-05 | over the limit |
| goown Match/Easy1/32K | 17.4 µs | 18.4 µs | +5.8% | 1.1e-05 | over the limit |
| goown Match/Easy1/1M | 602 µs | 633 µs | +5.2% | 1.1e-05 | over the limit |
| goown Match/Easy1/32M | 19.2 ms | 20.2 ms | +5.2% | 1.1e-05 | over the limit |
| goown Match/Medium/16 | 2.13 ns | 4.21 ns | +97.2% | 1.1e-05 | over the limit |
| goown Match/Medium/32 | 508 ns | 537 ns | +5.7% | 1.1e-05 | over the limit |
| goown Match/Medium/1K | 15.2 µs | 15.9 µs | +4.6% | 1.1e-05 | slower |
| goown Match/Medium/32K | 603 µs | 630 µs | +4.5% | 1.1e-05 | slower |
| goown Match/Medium/1M | 19.3 ms | 20.3 ms | +5.4% | 1.1e-05 | over the limit |
| goown Match/Medium/32M | 620 ms | 652 ms | +5.2% | 1.1e-05 | over the limit |
| goown Match/Hard/16 | 2.13 ns | 4.22 ns | +97.7% | 1.1e-05 | over the limit |
| goown Match/Hard/32 | 622 ns | 662 ns | +6.3% | 1.1e-05 | over the limit |
| goown Match/Hard/1K | 19.6 µs | 20.6 µs | +5.6% | 1.1e-05 | over the limit |
| goown Match/Hard/32K | 808 µs | 850 µs | +5.2% | 1.1e-05 | over the limit |
| goown Match/Hard/1M | 25.9 ms | 27.2 ms | +5.0% | 1.1e-05 | over the limit |
| goown Match/Hard/32M | 830 ms | 875 ms | +5.4% | 1.1e-05 | over the limit |
| goown Match/Hard1/16 | 1.75 µs | 1.85 µs | +6.0% | 1.1e-05 | over the limit |
| goown Match/Hard1/32 | 3.37 µs | 3.59 µs | +6.7% | 1.1e-05 | over the limit |
| goown Match/Hard1/1K | 105 µs | 112 µs | +5.9% | 1.1e-05 | over the limit |
| goown Match/Hard1/32K | 3.87 ms | 4.07 ms | +5.1% | 1.1e-05 | over the limit |
| goown Match/Hard1/1M | 124 ms | 130 ms | +5.1% | 1.1e-05 | over the limit |
| goown Match/Hard1/32M | 3.97 s | 4.18 s | +5.2% | 1.1e-05 | over the limit |
| goown Match_onepass_regex/16 | 166 ns | 178 ns | +7.3% | 1.1e-05 | over the limit |
| goown Match_onepass_regex/32 | 299 ns | 318 ns | +6.6% | 1.1e-05 | over the limit |
| goown Match_onepass_regex/1K | 8.58 µs | 9.04 µs | +5.4% | 1.1e-05 | over the limit |
| goown Match_onepass_regex/32K | 273 µs | 287 µs | +5.1% | 1.1e-05 | over the limit |
| goown Match_onepass_regex/1M | 8.74 ms | 9.18 ms | +5.0% | 1.1e-05 | over the limit |
| goown Match_onepass_regex/32M | 280 ms | 295 ms | +5.2% | 1.1e-05 | over the limit |
| syntax EmptyOpContext | 91.9 ns | 91.9 ns | -0.0% | 0.39 |  |
| syntax IsWordChar | 109 ns | 109 ns | +0.0% | 0.85 |  |
| cases Compile/Literal | 1.42 µs | 1.5 µs | +5.6% | 1.1e-05 | over the limit |
| cases Compile/OnePass | 4.38 µs | 4.6 µs | +5.0% | 4.3e-05 | over the limit |
| cases Compile/Date | 1.96 µs | 2.08 µs | +6.1% | 0.00032 | over the limit |
| cases Compile/Email | 1.55 µs | 1.64 µs | +5.6% | 4.3e-05 | over the limit |
| cases Compile/FoldWord | 1.92 µs | 2.04 µs | +6.1% | 4.3e-05 | over the limit |
| cases Compile/KeyValue | 8.73 µs | 9.25 µs | +5.9% | 1.1e-05 | over the limit |
| cases Compile/Unicode | 8.59 µs | 9.06 µs | +5.4% | 1.1e-05 | over the limit |
| cases Compile/WordList | 5.36 µs | 5.63 µs | +5.2% | 1.1e-05 | over the limit |
| cases CompileAndSearch/Literal | 1.6 µs | 1.69 µs | +5.0% | 1.1e-05 | over the limit |
| cases CompileAndSearch/OnePass | 4.51 µs | 4.75 µs | +5.4% | 1.1e-05 | over the limit |
| cases CompileAndSearch/Date | 2.82 µs | 2.98 µs | +5.6% | 1.1e-05 | over the limit |
| cases CompileAndSearch/Email | 2.79 µs | 2.94 µs | +5.5% | 1.1e-05 | over the limit |
| cases CompileAndSearch/FoldWord | 5.15 µs | 5.46 µs | +6.0% | 1.1e-05 | over the limit |
| cases CompileAndSearch/KeyValue | 11.4 µs | 11.9 µs | +4.7% | 1.1e-05 | slower |
| cases CompileAndSearch/Unicode | 9.97 µs | 10.5 µs | +5.8% | 1.1e-05 | over the limit |
| cases CompileAndSearch/WordList | 10.1 µs | 10.7 µs | +6.0% | 1.1e-05 | over the limit |
| cases FirstSearch/Literal | 23.4 µs | 26.5 µs | +13.4% | 1.1e-05 | over the limit |
| cases FirstSearch/OnePass | 9.65 µs | 12.1 µs | +25.3% | 1.1e-05 | over the limit |
| cases FirstSearch/Date | 752 µs | 794 µs | +5.6% | 1.1e-05 | over the limit |
| cases FirstSearch/Email | 1.17 ms | 1.23 ms | +5.1% | 1.1e-05 | over the limit |
| cases FirstSearch/FoldWord | 3.12 ms | 3.29 ms | +5.4% | 1.1e-05 | over the limit |
| cases FirstSearch/KeyValue | 2.88 ms | 3.03 ms | +5.2% | 1.1e-05 | over the limit |
| cases FirstSearch/Unicode | 1.08 ms | 1.14 ms | +5.4% | 1.1e-05 | over the limit |
| cases FirstSearch/WordList | 4.72 ms | 4.98 ms | +5.4% | 1.1e-05 | over the limit |
| cases Search/Literal/100/hit | 159 ns | 170 ns | +6.9% | 1.1e-05 | over the limit |
| cases Search/Literal/100/miss | 45.5 ns | 74.9 ns | +64.7% | 0.00032 | over the limit |
| cases Search/Literal/10000/hit | 1 µs | 1.13 µs | +13.1% | 0.00032 | over the limit |
| cases Search/Literal/10000/miss | 1.59 µs | 1.74 µs | +8.9% | 0.015 | too noisy |
| cases Search/OnePass/100/hit | 74.7 ns | 80.5 ns | +7.8% | 1.1e-05 | over the limit |
| cases Search/OnePass/100/miss | 74.7 ns | 80.5 ns | +7.8% | 1.1e-05 | over the limit |
| cases Search/OnePass/10000/hit | 74.7 ns | 80.5 ns | +7.8% | 1.1e-05 | over the limit |
| cases Search/OnePass/10000/miss | 74.7 ns | 80.5 ns | +7.7% | 1.1e-05 | over the limit |
| cases Search/Date/100/hit | 905 ns | 966 ns | +6.7% | 1.1e-05 | over the limit |
| cases Search/Date/100/miss | 1.76 µs | 1.85 µs | +5.6% | 1.1e-05 | over the limit |
| cases Search/Date/10000/hit | 86.6 µs | 91.1 µs | +5.1% | 1.1e-05 | over the limit |
| cases Search/Date/10000/miss | 173 µs | 181 µs | +5.0% | 1.1e-05 | slower |
| cases Search/Email/100/hit | 1.2 µs | 1.27 µs | +5.9% | 1.1e-05 | over the limit |
| cases Search/Email/100/miss | 2.29 µs | 2.42 µs | +5.6% | 1.1e-05 | over the limit |
| cases Search/Email/10000/hit | 114 µs | 120 µs | +5.2% | 1.1e-05 | over the limit |
| cases Search/Email/10000/miss | 227 µs | 239 µs | +5.3% | 1.1e-05 | over the limit |
| cases Search/FoldWord/100/hit | 3.15 µs | 3.35 µs | +6.5% | 1.1e-05 | over the limit |
| cases Search/FoldWord/100/miss | 3.15 µs | 3.33 µs | +5.7% | 1.1e-05 | over the limit |
| cases Search/FoldWord/10000/hit | 308 µs | 324 µs | +5.3% | 1.1e-05 | over the limit |
| cases Search/FoldWord/10000/miss | 308 µs | 323 µs | +4.9% | 1.1e-05 | slower |
| cases Search/KeyValue/100/hit | 2.3 µs | 2.42 µs | +5.6% | 1.1e-05 | over the limit |
| cases Search/KeyValue/100/miss | 5.79 µs | 6.12 µs | +5.7% | 1.1e-05 | over the limit |
| cases Search/KeyValue/10000/hit | 336 µs | 354 µs | +5.2% | 1.1e-05 | over the limit |
| cases Search/KeyValue/10000/miss | 669 µs | 704 µs | +5.2% | 1.1e-05 | over the limit |
| cases Search/Unicode/100/hit | 1.16 µs | 1.23 µs | +6.1% | 1.1e-05 | over the limit |
| cases Search/Unicode/100/miss | 2.09 µs | 2.21 µs | +6.0% | 1.1e-05 | over the limit |
| cases Search/Unicode/10000/hit | 104 µs | 109 µs | +5.3% | 1.1e-05 | over the limit |
| cases Search/Unicode/10000/miss | 208 µs | 219 µs | +5.3% | 1.1e-05 | over the limit |
| cases Search/WordList/100/hit | 4.57 µs | 4.84 µs | +5.9% | 1.1e-05 | over the limit |
| cases Search/WordList/100/miss | 9.68 µs | 10.3 µs | +6.0% | 1.1e-05 | over the limit |
| cases Search/WordList/10000/hit | 617 µs | 649 µs | +5.2% | 1.1e-05 | over the limit |
| cases Search/WordList/10000/miss | 1.23 ms | 1.3 ms | +5.1% | 1.1e-05 | over the limit |
| cases NotASCII/French/Words | 358 µs | 391 µs | +9.4% | 1.1e-05 | over the limit |
| cases NotASCII/French/Dot | 235 µs | 248 µs | +5.3% | 1.1e-05 | over the limit |
| cases NotASCII/French/FoldMiss | 637 µs | 671 µs | +5.3% | 1.1e-05 | over the limit |
| cases NotASCII/French/Class | 110 µs | 116 µs | +5.0% | 1.1e-05 | slower |
| cases NotASCII/French/ASCIIMiss | 177 µs | 187 µs | +5.3% | 1.1e-05 | over the limit |
| cases NotASCII/Russian/Words | 177 µs | 194 µs | +9.7% | 1.1e-05 | over the limit |
| cases NotASCII/Russian/Dot | 183 µs | 192 µs | +4.9% | 1.1e-05 | slower |
| cases NotASCII/Russian/FoldMiss | 108 µs | 114 µs | +5.2% | 1.1e-05 | over the limit |
| cases NotASCII/Russian/Class | 139 µs | 146 µs | +5.2% | 1.1e-05 | over the limit |
| cases NotASCII/Russian/ASCIIMiss | 81.3 µs | 85.6 µs | +5.4% | 1.1e-05 | over the limit |
| cases NotASCII/Japanese/Words | 81.8 µs | 87.1 µs | +6.4% | 1.1e-05 | over the limit |
| cases NotASCII/Japanese/Dot | 109 µs | 116 µs | +6.2% | 1.1e-05 | over the limit |
| cases NotASCII/Japanese/FoldMiss | 66.1 µs | 69.6 µs | +5.3% | 1.1e-05 | over the limit |
| cases NotASCII/Japanese/Class | 106 µs | 111 µs | +5.2% | 1.1e-05 | over the limit |
| cases NotASCII/Japanese/ASCIIMiss | 46 µs | 48.5 µs | +5.3% | 1.1e-05 | over the limit |
| cases ManyStates/Tail12 | 1.97 ms | 2.06 ms | +4.8% | 1.1e-05 | slower |
| cases ManyStates/Tail20 | 2.62 ms | 2.76 ms | +5.4% | 1.1e-05 | over the limit |
| cases ManyStates/Counted | 15.6 ms | 16.4 ms | +5.2% | 1.1e-05 | over the limit |
| cases ManyStates/Words | 11.4 ms | 11.9 ms | +5.0% | 1.1e-05 | slower |
| cases DenseMatches/Letter | 1.21 ms | 1.22 ms | +1.2% | 0.74 | too noisy |
| cases DenseMatches/Word | 329 µs | 353 µs | +7.1% | 0.0039 | over the limit |
| cases DenseMatches/Space | 247 µs | 271 µs | +9.6% | 0.12 | too noisy |
| cases DenseMatches/Empty | 980 µs | 1.4 ms | +43.0% | 0.011 | too noisy |
| cases DenseMatches/Boundary | 704 µs | 798 µs | +13.4% | 0.17 | too noisy |
| cases DenseMatches/Pair | 659 µs | 716 µs | +8.6% | 4.3e-05 | over the limit |
| cases DenseMatches/Replace | 404 µs | 430 µs | +6.5% | 1.1e-05 | over the limit |
| cases InTurn/100 | 477 µs | 504 µs | +5.7% | 1.1e-05 | over the limit |
| cases InTurn/1000 | 4.63 ms | 4.89 ms | +5.6% | 1.1e-05 | over the limit |
| cases Cerulean/big-alternation-NFA | 539 µs | 560 µs | +4.0% | 1.1e-05 | slower |
| cases Cerulean/phrase-battery-reject | 24.8 µs | 26.1 µs | +5.4% | 1.1e-05 | over the limit |
| cases Cerulean/digit-led | 53.6 µs | 56.4 µs | +5.2% | 1.1e-05 | over the limit |
| cases Cerulean/currency-led | 59.7 µs | 62.9 µs | +5.4% | 1.1e-05 | over the limit |
| cases Cerulean/html-tags | 10.2 µs | 10.7 µs | +5.3% | 1.1e-05 | over the limit |
| cases Cerulean/style-attribute | 73.3 µs | 77.4 µs | +5.7% | 1.1e-05 | over the limit |
| cases Cerulean/letters | 40.6 µs | 43.7 µs | +7.6% | 1.1e-05 | over the limit |
| cases Cerulean/title-word-battery | 974 ns | 1.03 µs | +6.0% | 1.1e-05 | over the limit |
| cases Cerulean/user-agent-words | 17.5 µs | 18.4 µs | +5.4% | 1.1e-05 | over the limit |
| interp BuiltinMatch | 1.38 µs | 1.49 µs | +7.8% | 1.1e-05 | over the limit |
| interp BuiltinSplitRegex | 40.1 µs | 43.7 µs | +8.8% | 2.2e-05 | over the limit |
| interp BuiltinGsub | 7.61 µs | 8.21 µs | +7.9% | 2.2e-05 | over the limit |
| interp RegexMatch | 558 ns | 605 ns | +8.5% | 1.1e-05 | over the limit |
| operators CRSPrefilterVsRegex/regex_only/SQLi | 21 ms | 22.2 ms | +5.6% | 0.0011 | over the limit |
| operators CRSPrefilterVsRegex/regex_only/XSS | 2.23 ms | 2.36 ms | +5.9% | 0.00073 | over the limit |
| operators CRSPrefilterVsRegex/regex_only/RCE | 20.5 ms | 21.7 ms | +5.4% | 0.00032 | over the limit |
| operators CRSPrefilterVsRegex/regex_only/PHP | 4.03 ms | 4.27 ms | +5.9% | 1.1e-05 | over the limit |
| operators CRSPrefilterVsRegex/regex_only/LFI | 269 µs | 285 µs | +5.9% | 1.1e-05 | over the limit |
| coreruleset CRSSimpleGET | 1.32 ms | 1.4 ms | +5.9% | 1.1e-05 | over the limit |
| coreruleset CRSSimplePOST | 1.83 ms | 1.97 ms | +7.9% | 1.1e-05 | over the limit |
| coreruleset CRSPrefilter/Benign/APICall | 1.58 ms | 1.68 ms | +6.3% | 1.1e-05 | over the limit |
| coreruleset CRSPrefilter/Benign/FormSubmission | 3 ms | 3.2 ms | +6.8% | 1.1e-05 | over the limit |
| coreruleset CRSPrefilter/Benign/FileUpload | 1.83 ms | 1.93 ms | +5.4% | 1.1e-05 | over the limit |
| coreruleset CRSPrefilter/Benign/StaticAsset | 1.03 ms | 1.09 ms | +5.9% | 1.1e-05 | over the limit |
| coreruleset CRSPrefilter/Benign/GraphQL | 2.47 ms | 2.6 ms | +5.0% | 1.1e-05 | over the limit |
| coreruleset CRSPrefilter/Attack/SQLi_QueryString | 1.87 ms | 1.98 ms | +5.8% | 1.1e-05 | over the limit |
| coreruleset CRSPrefilter/Attack/SQLi_Body | 2.3 ms | 2.44 ms | +5.9% | 1.1e-05 | over the limit |
| coreruleset CRSPrefilter/Attack/SQLi_Header | 1.74 ms | 1.85 ms | +6.2% | 1.1e-05 | over the limit |
| coreruleset CRSPrefilter/Attack/XSS_QueryString | 1.6 ms | 1.7 ms | +5.9% | 2.2e-05 | over the limit |
| coreruleset CRSPrefilter/Attack/XSS_Body | 1.8 ms | 1.89 ms | +5.0% | 1.1e-05 | over the limit |
| coreruleset CRSPrefilter/Attack/PathTraversal | 1.37 ms | 1.46 ms | +6.1% | 0.0011 | over the limit |
| coreruleset CRSPrefilter/Attack/CMDi_Body | 1.83 ms | 1.94 ms | +5.9% | 1.1e-05 | over the limit |
| coreruleset CRSPrefilter/Mixed/90Benign_10Attack | 1.56 ms | 1.65 ms | +5.3% | 0.00013 | over the limit |
| gitleaks ScanWall | 951 ms | 971 ms | +2.2% | 0.17 | too noisy |
| gitleaks ScanCPU | 6.71 s | 6.87 s | +2.4% | 0.28 | too noisy |

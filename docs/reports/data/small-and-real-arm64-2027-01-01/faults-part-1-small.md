| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 522706640 | 107.9 |
| 01-word-context | yes | 513077000 | 105.9 | own-all | one call | FindAllStringIndex(-1) | `"\\b"` | `"_"` | `"[[0 0 ] [1 1 ] ]"` | `"[[0 0 ] ]"` |
| 02-state-context-flag | yes | 443249660 | 89.4 | own-all | one call | MatchString | `"(?:(?:$)(?:^))"` | `""` | `"true"` | `"false"` |
| 03-state-equality | yes | 443455780 | 93.2 | own-all | one call | FindAllIndex(-1) | `"(?:($)\|(^))"` | `"bb"` | `"[[0 0 ] [2 2 ] ]"` | `"[[0 0 ] [1 1 ] [2 2 ] ]"` |
| 04-clear-full-table | yes | 304454780 | 60.2 | own-tiny | one call | FindStringSubmatchIndex | `"(?:(?:a{2}){4})"` | `"aaaaaaaa"` | `"[0 8 ]"` | `"nil"` |
| 05-resume-after-giving-up | no | 522706640 | 120.5 |
| 06-reuse-after-eviction | yes | 58290 | 0.0 | own-evict | not repeated | Copy | `"\\A(?:^(?:(?:a\|(?:aa))))\\z"` | `"cca"` | `"falsenil nil nil falsenil nil nil falsenil nil nil falsenil nil nil"` | `"true[2 3 ] [2 3 ] [2 3 ] true[2 3 ] [2 3 ] [2 3 ] falsenil nil nil true[2 3 ...` |
| 07-fold-orbit | no | 522706640 | 107.5 |
| 08-ascii-edge | no | 522706640 | 104.1 |
| 09-repeated-class | yes | 498444600 | 100.3 | own-all | one call | FindAllIndex(-1) | `"(?:.[^b])"` | `"bb"` | `"nil"` | `"[[0 2 ] ]"` |
| 10-replacement-rune | yes | 510460250 | 106.1 | own-all | one call | MatchString | `"\\A(?:.)\\z"` | `"\ufffd"` | `"true"` | `"false"` |
| 11-prefix-start | yes | 904820 | 0.1 | own-all | one call | MatchString | `"(?:a(?:b\|c))"` | `"aab"` | `"true"` | `"false"` |
| 12-dead-state | no | 522706640 | 104.2 |
| 13-end-of-text | yes | 443249660 | 102.6 | own-all | one call | MatchString | `"(?:(?:$)(?:^))"` | `""` | `"true"` | `"false"` |
| 14-find-from-middle | yes | 45225 | 0.0 | own-all | one call | FindAllSubmatch(-1) | `"^(?:(?:(?)))"` | `"a"` | `"[[0: ] ]"` | `"[[0: ] [0: ] ]"` |

| Published fault | Engine | Its example | Found by itself | Cases | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|
| A letter whose other case is longer (k) | grafana | wrong: `"nil"` | no | 104541328 |
| The same, with the long s | grafana | wrong: `"nil"` | no | 104541328 |
| Wrong choice in a long list | grafana | wrong: `"[0 2 ]"` | no | 104541328 |
| A word in a list is missed | coregex | wrong: `"false"` | no | 104541328 |

14 patches, 8 not found or in error

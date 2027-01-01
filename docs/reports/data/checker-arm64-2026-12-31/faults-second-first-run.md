| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 60029965 | 23.9 |
| 51-lost-match-onepass-touching-ranges | yes | 2225 | 0.0 | auto | one call |  | `"^(?:(?:(?:a{3,}){1,}))$"` | `""` | `"String=23:^(?:(?:(?:a{3,}){1,}))$ NumSubexp=0 SubexpNames=[0: ] SubexpIndex=...` | `"String=23:^(?:(?:(?:a{3,}){1,}))$ NumSubexp=0 SubexpNames=[0: ] SubexpIndex=...` |
| 52-lost-match-dot-or-class-newline | yes | 1182140 | 0.5 | auto | one call | FindAllIndex(1) | `"(?:(.\|[^a]))"` | `"\n"` | `"[[0 1 ] ]"` | `"nil"` |
| 53-position-simplify-nested-repeat | yes | 159950 | 0.1 | auto | one call |  | `"((?:(\u00e9){3,5}){2})"` | `""` | `"String=18:((?:(\u00e9){3,5}){2}) NumSubexp=2 SubexpNames=[0: 0: 0: ] SubexpI...` | `"String=18:((?:(\u00e9){3,5}){2}) NumSubexp=2 SubexpNames=[0: 0: 0: ] SubexpI...` |
| 54-position-compile-keeps-last-empty | yes | 1414470 | 0.6 | auto | one call |  | `"(?:(((()()))){0}\|(){0})"` | `""` | `"String=23:(?:(((()()))){0}\|(){0}) NumSubexp=6 SubexpNames=[0: 0: 0: 0: 0: 0:...` | `"String=23:(?:(((()()))){0}\|(){0}) NumSubexp=6 SubexpNames=[0: 0: 0: 0: 0: 0:...` |
| 55-capture-replace-one-digit-group | yes | 5503850 | 2.4 | auto | one call | ReplaceAllString($0a$10 ) | `"(()()())(()())(()(.))"` | `"b"` | `"2:b"` | `"1:"` |
| 56-capture-simplify-drops-early-captures | yes | 33160 | 0.0 | auto | one call | FindAllStringSubmatch(1) | `"(?:((?:a\|(([^}])))(()))){2}"` | `"\x1ba"` | `"[[2:\x1ba 1:a 1:\x1b 1:\x1b 0: 0: ] ]"` | `"[[2:\x1ba 1:a 0: 0: 0: 0: ] ]"` |
| 57-empty-replace-step-old-width | yes | 686105 | 0.3 | auto | one call | ReplaceAll(x) | `"(?m)(?:($){2}){2}"` | `"\u00e9\n"` | `"5:\u00e9x\nx"` | `"4:\u00e9x"` |
| 58-empty-star-drops-empty-branch | yes | 2046370 | 0.9 | auto | one call | FindAllIndex(1) | `"(?:\|a)*"` | `"a"` | `"[[0 0 ] ]"` | `"[[0 1 ] ]"` |
| 59-utf8-string-two-byte-fast-path | yes | 2225 | 0.0 | auto | one call | FindAllStringIndex(-1) | `"[0-f]."` | `"1\xce\xce"` | `"[[0 2 ] ]"` | `"[[0 3 ] ]"` |
| 60-utf8-class-min-length | yes | 1155215 | 0.5 | auto | one call | Find | `"(?:a?([^\\0-\\x7F]b)(B\|_))"` | `"\x98b_"` | `"3:\x98b_"` | `"nil"` |
| 61-case-factor-ignores-fold-flag | yes | 5022585 | 2.2 | auto | one call | FindAllStringSubmatchIndex(2) | `"0A\|0[aA]"` | `"0a"` | `"[[0 2 ] ]"` | `"nil"` |
| 62-case-backtrack-three-form-fold | no | 60029965 | 22.4 |
| 63-boundary-word-table-truncates | yes | 514195 | 0.2 | auto | one call | FindAllSubmatchIndex(-1) | `"\\B(?:\\p{L})"` | `"\U00016e42"` | `"[[0 4 ] ]"` | `"nil"` |
| 64-boundary-find-all-cuts-context | yes | 34265 | 0.0 | auto | one call | FindAllString(-1) | `"(n\|\\bb)"` | `"bb"` | `"[1:b ]"` | `"[1:b 1:b ]"` |
| 65-longest-drop-lazy-tail | yes | 149010 | 0.1 | auto | one call |  | `"b()*?"` | `""` | `"String=5:b()*? NumSubexp=1 SubexpNames=[0: 0: ] SubexpIndex=-1 -1 -1 Literal...` | `"String=5:b()*? NumSubexp=1 SubexpNames=[0: 0: ] SubexpIndex=-1 -1 -1 Literal...` |
| 66-longest-nfa-moves-end-only | yes | 3890 | 0.0 | nfa | one call | FindAllStringSubmatch(-1) | `"(((?:\\x{FFFD})\|((((()))))))"` | `"\xbf"` | `"[[1:\xbf 1:\xbf 1:\xbf 0: 0: 0: 0: 0: ] ]"` | `"[[1:\xbf 0: 0: 0: 0: 0: 0: 0: ] ]"` |
| 67-state-backtrack-jobs-left | yes | 2780 | 0.0 | auto | after 1 calls | FindAllStringIndex(-1) | `"(((){1}))"` | `"_"` | `"[[0 0 ] [1 1 ] ]"` | `"panic: runtime error: index out of range [3] with length 2"` |
| 68-state-ascii-flag-kept | yes | 19915 | 0.0 | auto | after 1 calls | Expand($1a) | `"(\u00e9)"` | `"\u00e9"` | `"1:^ nil"` | `""` |
| 69-shared-replace-buffer-in-regexp | yes | 23250 | 0.0 | nfa | 8 goroutines | ReplaceAllString($1\|${2}$name$$) | `"^(?:^\\b)"` | `"the quick brown fox, the quick brown fox, the quick brown fox, the quick bro...` | `"289:\|$the quick brown fox, the quick brown fox, the quick brown fox, the qui...` | `"289:a$the quick brown fox, the quick brown fox, the quick brown fox, the qui...` |
| 70-shared-nfa-flag-in-regexp | yes | 19915 | 0.0 | nfa | 8 goroutines | FindAllStringSubmatchIndex(-1) | `"^(?:^\\b)"` | `"_aa"` | `"[[0 0 ] ]"` | `"nil"` |

20 patches, 1 not found or in error

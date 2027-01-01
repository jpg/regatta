| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 65458345 | 216.5 |
| 51-lost-match-onepass-touching-ranges | yes | 2225 | 0.0 | auto | one call |  | `"^(?:(?:(?:a{3,}){1,}))$"` | `""` | `"String=23:^(?:(?:(?:a{3,}){1,}))$ NumSubexp=0 SubexpNames=[0: ] SubexpIndex=...` | `"String=23:^(?:(?:(?:a{3,}){1,}))$ NumSubexp=0 SubexpNames=[0: ] SubexpIndex=...` |
| 52-lost-match-dot-or-class-newline | yes | 1168285 | 0.8 | auto | one call | FindAllIndex(1) | `"(?:(.\|[^a]))"` | `"\n"` | `"[[0 1 ] ]"` | `"nil"` |
| 53-position-simplify-nested-repeat | yes | 159355 | 0.1 | auto | one call |  | `"(((?:c{4,5}){2}))"` | `""` | `"String=17:(((?:c{4,5}){2})) NumSubexp=2 SubexpNames=[0: 0: 0: ] SubexpIndex=...` | `"String=17:(((?:c{4,5}){2})) NumSubexp=2 SubexpNames=[0: 0: 0: ] SubexpIndex=...` |
| 54-position-compile-keeps-last-empty | yes | 129045 | 0.1 | auto | one call |  | `"(?:(){0}\|(?:(()){0}))"` | `""` | `"String=21:(?:(){0}\|(?:(()){0})) NumSubexp=3 SubexpNames=[0: 0: 0: 0: ] Subex...` | `"String=21:(?:(){0}\|(?:(()){0})) NumSubexp=3 SubexpNames=[0: 0: 0: 0: ] Subex...` |
| 55-capture-replace-one-digit-group | yes | 10031555 | 6.5 | auto | one call | ReplaceAllString($11}$12_$1}) | `"(?i)()()()(())(\\S)()(())([a])([s])"` | `"AAS"` | `"3:S}}"` | `"2:}}"` |
| 56-capture-simplify-drops-early-captures | yes | 98860 | 0.1 | auto | one call | FindAllStringSubmatch(-1) | `"((.)\|){2}"` | `" "` | `"[[1:  0: 1:  ] ]"` | `"[[1:  0: 0: ] ]"` |
| 57-empty-replace-step-old-width | yes | 396220 | 0.3 | auto | one call | ReplaceAll($1\|${2}$name$$) | `"((?m:^)\|(.(())){2})"` | `"\x96\u4e16\n_\x96\x96"` | `"15:\|$\x96\u4e16\n\|$_\x96\x96\|\x96$"` | `"12:\|$\x96\u4e16\n\|$_\x96\x96"` |
| 58-empty-star-drops-empty-branch | yes | 4150985 | 2.6 | auto | one call | FindAllIndex(1) | `"(?:(?:\|(a)))*[[:alpha:]](())"` | `"aE"` | `"[[0 1 ] ]"` | `"[[0 2 ] ]"` |
| 59-utf8-string-two-byte-fast-path | yes | 3335 | 0.0 | auto | one call | FindAllStringIndex(1) | `"(?i:b{0}(?:\\W\u00e5){3})"` | `"\xc2\u00e5\x12\u00c5\xb4\u00c5"` | `"[[0 9 ] ]"` | `"nil"` |
| 60-utf8-class-min-length | yes | 130125 | 0.1 | auto | one call | FindAll(-1) | `"[\\x{E9}-\\x{1A9F9}]"` | `"\xe9"` | `"[1:\xe9 ]"` | `"nil"` |
| 61-case-factor-ignores-fold-flag | yes | 5037885 | 3.1 | auto | one call |  | `"0A\|0[aA]"` | `""` | `"String=8:0A\|0[aA] NumSubexp=0 SubexpNames=[0: ] SubexpIndex=-1 -1 -1 Literal...` | `"String=8:0A\|0[aA] NumSubexp=0 SubexpNames=[0: ] SubexpIndex=-1 -1 -1 Literal...` |
| 62-case-backtrack-three-form-fold | yes | 1769225 | 1.1 | auto | one call | FindAllSubmatch(-1) | `"(?i)()(\u0399)([a])"` | `"\u03b9A"` | `"[[3:\u03b9A 0: 2:\u03b9 1:A ] ]"` | `"nil"` |
| 63-boundary-word-table-truncates | yes | 83445 | 0.0 | auto | one call | FindAllIndex(3) | `"\\b"` | `"\U0001d454"` | `"nil"` | `"[[0 0 ] [4 4 ] ]"` |
| 64-boundary-find-all-cuts-context | yes | 109245 | 0.1 | auto | one call | FindAllIndex(-1) | `"(?:\\B\|.)"` | `"b "` | `"[[0 1 ] [1 2 ] ]"` | `"[[0 1 ] [2 2 ] ]"` |
| 65-longest-drop-lazy-tail | yes | 221010 | 0.1 | auto | one call |  | `"(){1,3}?"` | `""` | `"String=8:(){1,3}? NumSubexp=1 SubexpNames=[0: 0: ] SubexpIndex=-1 -1 -1 Lite...` | `"String=8:(){1,3}? NumSubexp=1 SubexpNames=[0: 0: ] SubexpIndex=-1 -1 -1 Lite...` |
| 66-longest-nfa-moves-end-only | yes | 11040 | 0.0 | auto | one call | FindReaderSubmatchIndex | `".*[a]()f[i]"` | `"afiafi"` | `"[0 6 4 4 ]"` | `"[0 6 1 1 ]"` |
| 67-state-backtrack-jobs-left | yes | 3335 | 0.0 | auto | after 1 calls | Expand($0٣) | `"^((?:(a{3,}){1}))"` | `"aa_"` | `""` | `"1:^ nil"` |
| 68-state-ascii-flag-kept | yes | 16035 | 0.0 | auto | after 1 calls | Expand($11}) | `"[\u65e5]"` | `"\u65e5"` | `"2:^} 1:}"` | `""` |
| 69-shared-replace-buffer-in-regexp | yes | 31615 | 0.0 | auto | 8 goroutines | ReplaceAllString(<$0>) | `"(?m)[^\\x{6C}-\\x{7FB70}]"` | `"kj_\x00\n\x00\U0010ffff\U0010fffek"` | `"33:<k><j><_><\x00><\n><\x00><\U0010ffff><\U0010fffe><k>"` | `"33:xx><j><_><\x00><\n><\x00><\U0010ffff><\U0010fffe><k>"` |
| 70-shared-nfa-flag-in-regexp | yes | 43185 | 0.0 | nfa | 8 goroutines | FindStringSubmatchIndex | `"(?s)(\\A)((?:\|a))(\u043c\u0438\u0440)(a)(0)?()?(\u2126)\|(k)(^)?([\\x{6FF}-\\...` | `"\u0438_\U0008642b\U0008642ce\u2126aaWk_X0\u043c\xdb\U0008642c\u0438ka\xffak]...` | `"nil"` | `"[73 74 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 73 74 -1 -1 -1 -1 74 74 74 ...` |

20 patches, 0 not found or in error

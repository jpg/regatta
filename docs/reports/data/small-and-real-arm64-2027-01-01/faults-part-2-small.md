| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 522706640 | 137.6 |
| 01-order-without-roots | no | 522706640 | 124.7 |
| 02-no-cut-after-rooted-match | no | 522706640 | 134.5 |
| 03-root-dropped | yes | 241752300 | 46.3 | own-all | one call | FindAllStringIndex(-1) | `"\\A(?:(?:(?:a{0,})*?))\\z"` | `""` | `"[[0 0 ] ]"` | `"nil"` |
| 04-hit-by-binary-search | yes | 241370700 | 51.5 | own-all | one call | FindAllStringIndex(-1) | `"(?:(?:(?:a{0,}){0,2}))$"` | `""` | `"[[0 0 ] ]"` | `"nil"` |
| 05-from-moved-in-first-state | yes | 404010 | 0.1 | own-all | one call | FindAllStringIndex(-1) | `"(?:(a)*)"` | `"a"` | `"[[0 1 ] ]"` | `"[[1 1 ] ]"` |
| 06-context-only-for-words | yes | 448942320 | 122.6 | own-all | one call | FindAllStringIndex(-1) | `"(?:((?:$)+^))"` | `""` | `"[[0 0 ] ]"` | `"nil"` |
| 07-text-cut-at-from | no | 522706640 | 149.3 |
| 08-replacement-rune-width | yes | 510448620 | 183.6 | own-all | one call | FindAllStringIndex(-1) | `"."` | `"\ufffd"` | `"[[0 3 ] ]"` | `"[[2 3 ] ]"` |
| 09-empty-match-at-from | yes | 436731560 | 156.3 | own-all | one call | FindAllStringIndex(-1) | `"((^)\|($))"` | `"aa"` | `"[[0 0 ] [2 2 ] ]"` | `"[[0 0 ] [1 2 ] ]"` |
| 10-at-end-one-way | yes | 436701260 | 124.3 | own-all | one call | FindAllStringIndex(-1) | `"(?:()\|($))"` | `"a"` | `"[[0 0 ] [1 1 ] ]"` | `"[[1 1 ] ]"` |
| 11-prefix-is-start | yes | 918890 | 0.2 | own-all | one call | FindAllStringIndex(-1) | `"(?:a(?:b\|c))"` | `"aab"` | `"[[1 3 ] ]"` | `"[[0 3 ] ]"` |
| 12-clear-backwards | yes | 304165350 | 71.9 | own-tiny | one call | FindAllStringIndex(-1) | `"(?:(a{0,2}){4})"` | `"aaaaaaaa"` | `"[[0 8 ] ]"` | `"[[2 8 ] ]"` |
| 13-start-so-far | no | 522706640 | 116.2 |
| 14-recent-short-runes | no | 522706640 | 146.8 |

14 patches, 5 not found or in error

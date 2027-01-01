| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 105580285 | 123.0 |
| 01-order-without-roots | no | 105580285 | 119.1 |
| 02-no-cut-after-rooted-match | yes | 59565 | 0.1 | own | after 5 calls | Find | `"(?is)[A-z-[dDfFiIoOqQuUwWzZ]]\\d[A-z-[dDfFiIoOqQuU]] *\\d[A-z-[dDfFiIoOqQuU]...` | `"F]1-]4-]6-]7-]  "` | `"9:F]1-]4-]6"` | `"9:-]4-]6-]7"` |
| 03-root-dropped | yes | 2740920 | 1.6 | own | after 1 calls | FindAllIndex(1) | `"((([^\"]*\\\\\\\")*)\|([^\"]*))[^\"]*(\\\"\|$)"` | `"\f<\x01!\" \U0010ffff\"\\\"\x1d\n\x1c"` | `"[[0 5 ] ]"` | `"nil"` |
| 04-hit-by-binary-search | yes | 41400 | 0.0 | own-all | one call | FindAllIndex(2) | `"(?m)^"` | `"b\n"` | `"[[0 0 ] [2 2 ] ]"` | `"[[0 0 ] ]"` |
| 05-from-moved-in-first-state | yes | 25915 | 0.0 | own-all | one call | FindAllIndex(1) | `"(?<E>[9]*)"` | `"9"` | `"[[0 1 ] ]"` | `"[[1 1 ] ]"` |
| 06-context-only-for-words | yes | 20030280 | 16.1 | own-all | one call | FindAllString(-1) | `"\\b(((s))\|(?<g>^m))"` | `"m"` | `"[1:m ]"` | `"nil"` |
| 07-text-cut-at-from | yes | 958255 | 0.5 | own-all | one call | FindAll(-1) | `"(?im)^\\s*GO"` | `"go\nGO"` | `"[2:go 2:GO ]"` | `"[2:go 3:\nGO ]"` |
| 08-replacement-rune-width | yes | 296965 | 0.2 | own-all | one call | ReplaceAll(<$0>) | `"\\W"` | `"\ufffd"` | `"5:<\ufffd>"` | `"5:\xef\xbf<\xbd>"` |
| 09-empty-match-at-from | yes | 42515 | 0.0 | own-all | one call | FindAllIndex(2) | `"(?m)^"` | `"b\n"` | `"[[0 0 ] [2 2 ] ]"` | `"[[0 0 ] [1 2 ] ]"` |
| 10-at-end-one-way | yes | 671290 | 0.4 | own-all | one call | FindAllStringSubmatch(-1) | `" * *\|\\*$"` | `"\n"` | `"[[0: ] [0: ] ]"` | `"[[0: ] ]"` |
| 11-prefix-is-start | yes | 104640 | 0.1 | own-all | one call | FindAll(-1) | `" (?<e>\\d)"` | `"  9"` | `"[2: 9 ]"` | `"[3:  9 ]"` |
| 12-clear-backwards | yes | 11660 | 0.0 | own-tiny | after 0 calls | FindAllIndex(1) | `"(?<P>\\D)var\\(s*(?<B>\\D)\\)(())}"` | `":var(\xf4)}"` | `"[[0 8 ] ]"` | `"nil"` |
| 13-start-so-far | yes | 2715745 | 1.6 | own-evict | after 1168 calls | Find | `"(?is)\\b(?<timeOfDay>((((dans\\s+(l[ea])?\\s+)?((?<early>d[e\u00e9]but(\\s+\|...` | `"DaNS  \t\nt\u00d4t-lA\n\nNUit\u017f \ndanS\n\n\nLa\r\t\u017foIr"` | `"21:DaNS  \t\nt\u00d4t-lA\n\nNUit"` | `"13:t\u00d4t-lA\n\nNUit"` |
| 14-recent-short-runes | no | 105570580 | 127.3 |

14 patches, 2 not found or in error

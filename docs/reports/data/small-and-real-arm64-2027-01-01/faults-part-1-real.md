| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 105487605 | 142.3 |
| 01-word-context | yes | 2716825 | 2.2 | own-all | one call | FindAll(1) | `"(\\s())\\b"` | `"\r_"` | `"[1:\r ]"` | `"nil"` |
| 02-state-context-flag | yes | 41460070 | 37.6 | own | after 2 calls | MatchString | `"(?m)^\\s*$\\s+([^;]+);\\s*$^\\s*$"` | `"\n\fR;\n\f\n\t\xf3\xa1;\t\t\n\n\t"` | `"true"` | `"false"` |
| 03-state-equality | yes | 675065 | 0.6 | own-all | one call | MatchString | `"(?i)\\b(n)"` | `"iN"` | `"false"` | `"true"` |
| 04-clear-full-table | yes | 11660 | 0.0 | own-tiny | one call | Expand(01}9}$10}) | `"{s*(\\D):var\\((?<B>\\D)\\)()"` | `"{\x16:var(\U0010ffff)"` | `"7:^01}9}} 6:01}9}}"` | `""` |
| 05-resume-after-giving-up | yes | 1205710 | 1.0 | own-evict | its batch | FindStringSubmatchIndex | `"(?im)(android\|bb\\d+\|meego).+mobile\|avantgo\|bada\\/\|blackberry\|blazer\|compal...` | `"TVO5\nxDA"` | `"[5 8 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 ]"` | `"nil"` |
| 06-reuse-after-eviction | yes | 24240 | 0.0 | own-evict | not repeated | FindAllIndex(-1) | `"^(?<flag>--\|-\|/)(?<name>[^:=]+)((?<sep>[:=])(?<value>.*))?$"` | `"-;\v\x15=\x00"` | `"[[0 6 ] ]"` | `"nil"` |
| 07-fold-orbit | yes | 294140 | 0.3 | own | after 11 calls | ReplaceAllString(x) | `"(?i){assemblyfoldersfromconfig:(?<ASSEMBLYFOLDERCONFIGFILE>[^,]*),(?<TARGETR...` | `"{A\u017fSemblyFoldErsFrOMConFig:\x00\x02,}"` | `"1:x"` | `"32:{A\u017fSemblyFoldErsFrOMConFig:\x00\x02,}"` |
| 08-ascii-edge | yes | 43070 | 0.0 | own-all | one call | FindAll(-1) | `"\\p{c}"` | `"\u009f"` | `"[2:\u009f ]"` | `"nil"` |
| 09-repeated-class | yes | 119545 | 0.1 | own-all | one call | Find | `"(\\)([.])([^.]))?(?<t>.)"` | `"\n"` | `"nil"` | `"1:"` |
| 10-replacement-rune | yes | 28637840 | 25.8 | own | after 6 calls | MatchString | `"^(?:[\\p{L}\\p{N}][\\p{L}\\p{N}-_]*.)+[\\p{L}\\p{N}]{2,}$"` | `"\U0001d53e\x9f\u0824\ufffd\u10a5-\U00011071\u0f47\U000115d8"` | `"true"` | `"false"` |
| 11-prefix-start | yes | 267750 | 0.3 | own-all | one call | FindAllSubmatch(1) | `"(?i)\\?([a-z])"` | `"??L"` | `"[[2:?L 1:L ] ]"` | `"nil"` |
| 12-dead-state | yes | 116765 | 0.1 | own-all | one call | Expand | `"(?m)^#([^>])"` | `"\x1f\n#C"` | `"6:^#C,C, 1:,"` | `""` |
| 13-end-of-text | yes | 436855 | 0.4 | own-all | one call | FindAllStringSubmatchIndex(1) | `"(1\|9)\\b"` | `"9"` | `"[[0 1 0 1 ] ]"` | `"nil"` |
| 14-find-from-middle | yes | 39180 | 0.0 | own-all | one call | FindAllIndex(3) | `"(?i)^s*(?<N>(?<E>.):(?<N>(?<N>[9]*))):( e\| warning)(.)"` | `"::: WarNINg:::: Er"` | `"[[0 12 ] ]"` | `"[[0 12 ] [12 18 ] ]"` |

| Published fault | Engine | Its example | Found by itself | Cases | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|
| A letter whose other case is longer (k) | grafana | wrong: `"nil"` | yes, one call | 316753 | FindAllIndex(3) | `"(?i)K"` | `"\u212a"` | `"[[0 3 ] ]"` | `"nil"` |
| The same, with the long s | grafana | wrong: `"nil"` | yes, one call | 130958 | FindAllIndex(2) | `"(?i)s(?<h>)"` | `"\u017f"` | `"[[0 2 ] ]"` | `"nil"` |
| Wrong choice in a long list | grafana | wrong: `"[0 2 ]"` | no | 20873632 |
| A word in a list is missed | coregex | wrong: `"false"` | yes, after 1 calls | 912348 | MatchString | `"(?s)\\b(((lo\|l[ae]\|gli)\\s+)?scors[oaei])\\b"` | `"a!scorsa"` | `"true"` | `"false"` |

14 patches, 1 not found or in error

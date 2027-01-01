| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 66217164 | 237.0 |
| 100-reverse-fixed-width | yes | 49500 | 0.0 | dfa | one call | FindAllIndex(2) | `"(?i)\u00df"` | `"\u1e9e"` | `"[[0 3 ] ]"` | `"[[1 3 ] ]"` |
| 101-utf8-two-byte-runes | yes | 4000 | 0.0 | dfa | one call | FindAllIndex(1) | `"(?i:b{0}(?:\\W\u00e5){3})"` | `"\xc2\u00e5\x12\u00c5\xb4\u00c5"` | `"[[0 9 ] ]"` | `"nil"` |
| 102-pool-shared-machines | yes | 76376 | 0.6 | dfa-all | its batch | Match | `"a.c"` | `"a_cb\n\na\ncaac"` | `"true"` | `"false"` |
| 91-reset-reuse-states | yes | 1336 | 0.0 | dfa-tiny | after 2 calls | FindAllStringIndex(1) | `"SAME"` | `"SAME"` | `"[[0 4 ] ]"` | `"nil"` |
| 92-clear-during-search | yes, long texts | 60131528 | 64.2 | dfa-tiny | one call | FindStringSubmatchIndex | `"(?:[}-\\x{DBEC}](?<x>k)(\\pL\|())c)+"` | `"    aaaba a  aa baba    a  a ba b bababbbbbbabba  b a aaa bbbaba  bb b     b...` | `"[4088 4094 4091 4092 4092 4093 -1 -1 ]"` | `"[4096 4103 4098 4099 4099 4102 -1 -1 ]"` |
| 93-reset-insts-arena | yes | 2668 | 0.0 | dfa-tiny | after 3 calls | FindAllIndex(2) | `"(?s)(c\|b)?a.{8}\u00e9"` | `"a\u00e9cadbbac\u00e9"` | `"[[0 12 ] ]"` | `"nil"` |
| 94-key-thread-set | yes | 187376 | 0.3 | dfa | after 1 calls | FindAll(-1) | `"(c\|b)?[ac](a\|b){9}"` | `"bcabbaabbbab"` | `"[11:bcabbaabbba ]"` | `"[11:cabbaabbbab ]"` |
| 95-key-earliest | yes | 5332 | 0.0 | dfa | after 1 calls | FindAll(-1) | `"(?:[a-c](?:\u4e16\|b)(?:a\u00df\ua64a\|a\u00df1)K(a*)\|[a-c](?:\\S){3,5})"` | `"a\v\a\b\x1e"` | `"[5:a\v\a\b\x1e ]"` | `"[4:a\v\a\b ]"` |
| 96-fallback-resume-start | yes | 18620 | 0.0 | dfa-tiny | after 2 calls | FindAllSubmatch(1) | `"(?i)(?:stra\u00dfe)?"` | `"StRa\u00dfe"` | `"[[7:StRa\u00dfe ] ]"` | `"[[0: ] ]"` |
| 97-groups-short-text | yes | 698504 | 0.9 | dfa | one call | FindStringSubmatchIndex | `"(?m)\\b(?i:(?U:(?s:(?:(?i:(\u212a)))??)))"` | `"the quick brown fox, the quick brown fox, the quick brown fox, the quick bro...` | `"[0 0 -1 -1 ]"` | `"nil"` |
| 98-start-shared-context | yes | 151212 | 0.1 | dfa-all | one call | ReplaceAllString(<$0>) | `"(?:(\\b)\|(())])"` | `"z"` | `"5:<>z<>"` | `"3:<>z"` |
| 99-context-when-needed | yes | 48612 | 0.1 | dfa | one call | regexp.Match | `"(?<e>((?:(?<x>\\bk)){2}))"` | `"kk"` | `"falsetrue"` | `"truetrue"` |

12 patches, 0 not found or in error

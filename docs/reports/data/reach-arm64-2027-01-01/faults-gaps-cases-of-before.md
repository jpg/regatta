| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 10397760 | 46.0 |
| 02-too-many-bytes-are-a-character | yes | 462505 | 0.6 | own-all | one call | Copy | `"(\\pL)"` | `"\xe0\x95\xb9"` | `"falsenil nil nil falsenil nil nil falsenil nil nil falsenil nil nil"` | `"truenil nil nil truenil nil nil falsenil nil nil truenil nil nil"` |
| 03-must-compile-quotes-otherwise | no | 10394265 | 46.2 |
| 04-match-loses-the-error | no | 10433775 | 46.3 |
| 05-unmarshal-clears-the-old | no | 10461325 | 42.9 |
| 06-long-prefix-cut | no | 10455815 | 45.5 |
| 07-start-at-most-64-KB-back | yes, long texts | 10066920 | 14.3 | own | one call | FindAllStringSubmatchIndex(1) | `"^(?:^(?:(?:a(?:b\|c)))$)$(.a\|.b).*\|.*(.a\|.b)"` | `"baaaab'baaaab'baaaab'baaaab'baaaab'baaaab'baaaab'baaaab'baaaab'baaaab'baaaab...` | `"[[0 65536 -1 -1 65534 65536 ] ]"` | `"[[1 65536 -1 -1 65534 65536 ] ]"` |
| 08-nested-100-deep | yes | 1541125 | 2.0 | own-all | one call | MustCompile | `"(?:(?:(?:(?:(?:(?:(?:\\x{FFFD})??){3,5}){2}){3,5}){0,2}))"` | `"\xbd"` | `"[0 0 ]"` | `"[0 1 ]"` |
| 09-all-matches-within-32-KB | no | 10431990 | 44.9 |
| 10-match-kept-in-the-worker | yes | 30635 | 0.0 | own | 8 goroutines | FindAllIndex(3) | `"(?i)((?:(\\x{FFFD})a(a*)\|(\\x{FFFD})(?:(?:Bthe\|Bb??)S\|(?:Bthe\|Bb??)[a-c])))"` | `"SHSAbBBaB_CT\xff@c\xff\nTBSBTBEbabSBA\xff\xffSHSAbBBaB_CT\xff@c\xff\nTBSBTBE...` | `"[[113 121 ] ]"` | `"[[17 21 ] ]"` |
| 11-results-share-an-array | no | 10457710 | 42.7 |
| 12-too-many-patterns | no | 10455815 | 45.4 |

| Published fault | Engine | Its example | Found by itself | Cases | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|
| A letter whose other case is longer (k) | grafana | wrong: `"nil"` | yes, one call | 556 | Find | `"(?i:kb{0}(){3})"` | `"\u212a"` | `"3:\u212a"` | `"nil"` |
| The same, with the long s | grafana | wrong: `"nil"` | yes, one call | 11931 | Find | `"(?i)\u00df"` | `"\u1e9e"` | `"3:\u1e9e"` | `"nil"` |
| Wrong choice in a long list | grafana | wrong: `"[0 2 ]"` | yes, one call | 738760 | FindAll(-1) | `"c\|ks\|s\|ma\|s\|kk\|kk\|k\|cb\|k\|dk\|s\|fa\|bs\|b\|bd\|d\|bb\|f\|kb\|kc\|n"` | `"kc"` | `"[1:k 1:c ]"` | `"[2:kc ]"` |
| A word in a list is missed | coregex | wrong: `"false"` | yes, after 1 calls | 279785 | MatchString | `"\\bbar\\b((..)\|(.))((..)\|(.))"` | `"bar b"` | `"true"` | `"false"` |

11 patches, 7 not found or in error

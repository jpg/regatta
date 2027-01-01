| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 124005 | 65.6 |
| 01-recent-class-in-a-byte | yes | 510 | 0.9 | own | after 1 calls | FindAll(1) | `"id=(\u4e6a\u4eb9\u4e4e\u4f0f\u4e7f\u4e98\|\u4e6a\u4eb9\u4e4e\u4f0f\u4e7f\u4e9...` | `"\xe4\xad\xe4id=\u4f1did\xbb\x86\u4e53"` | `"nil"` | `"[6:id=\u4f1d ]"` |
| 02-classes-not-numbered-again | yes | 680 | 0.9 | own | after 0 calls | Find | `"[\\x{4E03}}-\\x{491B}][\\x{59}-\\x{60}][\\x{44}-\\}][\\x{1F398}-\\x{1F3A7}]+...` | `"\x9f\x8e\x97\U0001f49b\U0001f3a2\U0001f398;\U0001f3a2\u520e\U0001f49b_\U0001...` | `"1173:\u041a^H\U0001f3a7\U0001f3a6\U0001f39f\u0411\u0410\u0411\u04b8\u042d\u4...` | `"nil"` |
| 03-first-64-threads | yes | 9225 | 7.3 | own-all | one call | ReplaceAllString(<$0>) | `"(?:(\u5808)\|(\u532b\u5304\u5469\u5320\u5036\u4eb4)\|(\u57c0\u5727\u56b2)\|(\u5...` | `"\u5218\u5865\u549d\u4fe3\u512d4"` | `"18:<\u5218\u5865\u549d\u4fe3\u512d>4"` | `"16:\u5218\u5865\u549d\u4fe3\u512d4"` |
| 04-names-in-16-bits | yes | 850 | 1.0 | own | after 0 calls | FindAllString(1) | `"(?m)[\\x{5353}-\\x{5359}]+[\\x{FA}-\\x{FA}][\\x{51}-\\x{5C}][\\x{49A}-\\x{4A...` | `"\x8d\x99\u5355\u00faU\u01bb\u558c\u04a1\u049e\u049f\U0001f4eb\U0001f4ec\U000...` | `"nil"` | `"panic: runtime error: index out of range [4294967295] with length 79"` |
| 05-at-most-1000-threads | yes | 510 | 0.9 | own | after 1 calls | FindAll(1) | `"id=(\u4e6a\u4eb9\u4e4e\u4f0f\u4e7f\u4e98\|\u4e6a\u4eb9\u4e4e\u4f0f\u4e7f\u4e9...` | `"\xbc\xe4id=\xa1\xb0id=id=\u4e7f"` | `"[6:id=\u4e7f ]"` | `"nil"` |
| 06-ends-in-16-bits | yes | 1615 | 1.8 | own-all | one call | Longest(used) | `"(?i)(?:ddacbccbdb\|baa\|baabcbcaaab\|accab\|cabda\|dbcbcdda\|aabd\|dbcbcddacbccbdbb...` | `"DADCCDACDCADCDCDADADBDDCDAADBAABCACABDDCCDADCACDDBCDCCBCAAADAAADDDDCCADBAADC...` | `"falsenil nil nil falsenil nil nil"` | `"panic: runtime error: slice bounds out of range [65459:390]"` |
| 07-hash-stops-growing | no | 124005 | 65.6 |

| Published fault | Engine | Its example | Found by itself | Cases | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|
| A letter whose other case is longer (k) | grafana | wrong: `"nil"` | no | 126520 |
| The same, with the long s | grafana | wrong: `"nil"` | no | 126974 |
| Wrong choice in a long list | grafana | wrong: `"[0 2 ]"` | yes, one call | 3848 | FindAllStringSubmatchIndex(-1) | `"(a\|ab\|a\|aa\|a\|ba\|bb\|b\|bb\|a\|aa\|a\|ab\|a\|aa\|a\|bb\|aa\|a\|ba\|b\|bb\|ba)"` | `"bb"` | `"[[0 2 0 2 ] ]"` | `"[[0 1 0 1 ] [1 2 1 2 ] ]"` |
[stopped: it held 12 GB]

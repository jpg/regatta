## check faults -dir faults/candidate-1 -engines regolar -long 30s -parallel 5 -workers 2

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 60448815 | 118.3 |
| 101-word-at-end | yes | 205695 | 0.1 | own | one call | FindAll(1) | `"\u017f"` | `"a_\n a_a_\n a_a_\n a_a_\n a_a_\n a_a_\n a_a_\n a_a_\n a_a_\n a_a_\n a_a_\u017f"` | `"[2:\u017f ]"` | `"nil"` |
| 102-word-after-misses | yes | 799475 | 1.1 | own | one call | FindAllStringSubmatch(-1) | `"a\\(b"` | `"aa(_ba(_bbb_\na _ \n _b_aa(_bbb_\na(_b _b_aa(_bb_b_aa(_bbb_b aa a(b"` | `"[[3:a(b ] ]"` | `"[[3: a( ] ]"` |
| 103-a-surrogate-is-a-word | yes | 1099260 | 1.2 | own | one call | Find | `"\\x{DFFF}"` | `"\ufffd"` | `"nil"` | `"3:\ufffd"` |
| 201-order-of-threads | yes | 555 | 0.0 | own-all | one call | FindAllIndex(1) | `"(?:((()))).*"` | `"a"` | `"[[0 1 ] ]"` | `"[[0 0 ] ]"` |
| 202-assertion-not-asked | yes | 3295 | 0.0 | own | after 7 calls | ReplaceAllFunc(changing) | `"(?m)([^\\x{7055}-\\x{830C}])(\\A)?((?m:^))(\u00df)(b{2})(\u00e9)(\\x{D7FF})?...` | `"\n\n\u00dfbb\u00e9\ud7ffA"` | `"12:\n___________"` | `"12:\n\n\u00dfbb\u00e9\ud7ffA"` |
| 203-short-runes | yes | 109245 | 0.1 | own | after 9 calls | FindAll(kept) | `"(?:.\|(?:(a\|ab)(?<x>((?:\\x{FFFD}\|in)[\\x{976F6}-\\x{E5F6B}]))){1,3}?)"` | `"ai\xc0\x80n\xf2\x97\x85bb \U000e5f6bba\ufffd\U000bc330"` | `"true[0 1 ] [0 1 ] [0 1 -1 -1 -1 -1 -1 -1 ] [0 1 -1 -1 -1 -1 -1 -1 ] [[0 1 ] ...` | `"true[0 1 ] [0 1 ] [0 1 -1 -1 -1 -1 -1 -1 ] [0 1 -1 -1 -1 -1 -1 -1 ] [[0 1 ] ...` |
| 204-surrogates | yes | 126245 | 0.1 | own-all | one call | FindAllStringSubmatchIndex(3) | `"[\\x{FFFD}]"` | `"\xed\xa8\x97"` | `"[[0 1 ] [1 2 ] [2 3 ] ]"` | `"nil"` |
| 205-cleared-and-not-searching | yes | 1110 | 0.0 | own-tiny | after 1 calls | Expand(9�${name ${120a) | `"\\b{start}"` | `"\n b{start}"` | `"16:^9\xff${name ${120a 15:9\xff${name ${120a"` | `""` |
| 206-limit-reached-is-no-match | yes | 19225 | 0.0 | own-evict | not repeated | Expand($$01_${2�) | `"^(?:((?:(ab))a(?:Y\|N))).*"` | `"abaN_aYabaNaXabaNXZ"` | `"9:^$01_${2\xff 8:$01_${2\xff"` | `""` |
| 211-reads-on-after-a-match | yes | 1110 | 0.0 | own-all | one call | FindStringSubmatchIndex | `""` | `"}"` | `"[0 0 ]"` | `"[1 1 ]"` |
| 212-run-ends-late | yes | 1122900 | 1.2 | own | after 13 calls | Split(-1) | `"(S?i)(a+\|b){1,}\\B"` | `"iSSiaaiaaaaaaaaa"` | `"[2:iS 0: 1:a ]"` | `"[2:iS 10:iaaaaaaaaa ]"` |
| 213-run-starts-early | yes | 488505 | 0.4 | own | after 1 calls | FindAll(kept) | `"(?s)(?i:(?:(?:(\\B)\|(?:(?:.(?m:^)\|.a\u4e16)B\|(?:.(?m:^)\|.a\u4e16)\u043c\u043...` | `"\u0420B\u4e16 Aaa"` | `"true[3 5 ] [3 5 ] [3 5 4 4 ] [8 10 9 9 ] [[8 10 ] ] [[8 10 9 9 ] ]"` | `"true[3 5 ] [3 5 ] [3 5 4 4 ] [8 10 9 9 ] [[7 10 ] ] [[8 10 9 9 ] ]"` |
| 215-edge-of-the-search | yes | 25935 | 0.0 | own-all | one call | FindAll(kept) | `"(?i)\\b(baz\|\u6771)"` | `"bAz\u6771"` | `"falsenil nil nil [0 3 0 3 ] [[0 3 ] [3 6 ] ] [[0 3 0 3 ] [3 6 3 6 ] ]"` | `"falsenil nil nil [0 3 0 3 ] [[0 3 ] ] [[0 3 0 3 ] ]"` |
| 216-worker-given-back-too-early | crash | 0 | 0.0 | | fatal error: concurrent map read and map write |
| 217-gave-up-is-no-match | yes | 1110 | 0.0 | own | one call | FindAll(kept) | `"\\b"` | `"start} }a{start}"` | `"true[0 0 ] [0 0 ] [0 0 ] [0 0 ] [[0 0 ] [5 5 ] [8 8 ] [9 9 ] [10 10 ] [15 15...` | `"true[0 0 ] [0 0 ] [0 0 ] [0 0 ] nil nil"` |
| 221-groups-from-the-start-of-the-text | yes | 1110 | 0.0 | own | one call | FindAllIndex(-1) | `"\\b{s"` | `"b{start"` | `"[[1 3 ] ]"` | `"panic: runtime error: index out of range [1] with length 1"` |
| 222-not-all-cleared | yes | 1110 | 0.0 | own | one call | FindAll(kept) | `"\\b"` | `"t"` | `"true[0 0 ] [0 0 ] [0 0 ] [0 0 ] [[0 0 ] [1 1 ] ] [[0 0 ] [1 1 ] ]"` | `"falsenil nil nil [0 0 ] [[1 1 ] ] nil"` |
| 224-next-place-passed-by | yes | 2740 | 0.0 | own | one call | FindAllSubmatch(-1) | `"(?:b(?))*"` | `"\xb9\xa0\U0001f600b\u1e60 \U0001f600a"` | `"[[0: ] [0: ] [0: ] [1:b ] [0: ] [0: ] [0: ] [0: ] ]"` | `"[[0: ] [0: ] [0: ] [0: ] [0: ] [0: ] ]"` |
| 301-growing-forgets-the-state | yes, long texts | 60016050 | 83.8 | own-evict | after 0 calls | FindStringSubmatchIndex | `"(?m)([ab])([ab])([ab])([ab])([ab])([ab])([ab])([ab])([ab])([ab])([ab])([ab])...` | `"bbbbbbbabbababababbabaabbbabbbaabbbbbabbbaaabbabbbbbaababaabaabbbaababaabbba...` | `"[0 83 0 1 1 2 2 3 3 4 4 5 5 6 6 7 7 8 8 9 9 10 10 11 11 12 12 13 13 14 14 15...` | `"[8998 9081 8998 8999 8999 9000 9000 9001 9001 9002 9002 9003 9003 9004 9004 ...` |
| 302-end-of-line | yes | 108120 | 0.1 | own | one call | FindAllStringIndex(-1) | `"((?m:$))"` | `"0\n100\na  \n08\n:00\n 90\n100\na  \n0:\n9__:aa09:00\n899/ 90\n100\na  \n08\...` | `"[[1 1 ] [5 5 ] [9 9 ] [12 12 ] [16 16 ] [20 20 ] [24 24 ] [28 28 ] [31 31 ] ...` | `"[[1 1 ] [5 5 ] [9 9 ] [12 12 ] [16 16 ] [20 20 ] [24 24 ] [28 28 ] [31 31 ] ...` |
| 303-one-way-to-the-end | yes | 7145 | 0.0 | own-all | one call | Expand(${0}12) | `"((($))\|((s)\\pL))"` | `"s\U000108ees"` | `"8:^s\U000108ee12 7:s\U000108ee12"` | `"3:^12 2:12"` |
| 401-word-not-needed | yes | 34720 | 0.1 | own | after 5 calls | FindAllIndex(3) | `"(?s)(pass)([ab])((?m:^))(bar)(s)\|(A)(1)(b)?(error)?(\\B)"` | `"bsA1bp"` | `"[[2 5 ] ]"` | `"nil"` |
| 402-before-the-word-ascii | yes | 7700 | 0.0 | own | after 1 calls | FindAllIndex(-1) | `"(\\S+) (\\S+)"` | `"\r\x00\x1e\v\r\x1f\x00\n\x8f\xbf\x87\x8f \xf4\x8f\xbf"` | `"[[8 16 ] ]"` | `"nil"` |
| 403-start-at-the-word | yes | 7700 | 0.0 | own | after 1 calls | FindAllIndex(-1) | `"(\\S+) (\\S+)"` | `"\f\x00\x1e  \x1e\v\" \x1e\x01\n\x1e\x0f\a\""` | `"[[5 11 ] ]"` | `"[[6 11 ] ]"` |
| 404-replacement-rune | yes | 94225 | 0.1 | own | after 1 calls | FindAllString(1) | `"(\\x{FFFD}-c])(?:a*?)pass"` | `"b] _\xff-c]aaapass\n"` | `"[11:\xff-c]aaapass ]"` | `"nil"` |
| 405-until-the-word | yes | 33610 | 0.0 | own-all | one call | Expand | `"(?:([}-\\x{FFFF}]))((\u00df)){1}"` | `"\n\U00106b7c\xc3\u00df"` | `"7:^\xc3\u00df,\xc3, 3:\u00df,"` | `""` |

26 patches, 0 not found or in error

## check faults -dir faults/candidate-1 -engines regolar -states -long 200s -only 301 -parallel 5 -workers 2

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 363940 | 201.5 |
| 301-growing-forgets-the-state | yes | 4920 | 1.6 | own-evict | its batch | FindStringSubmatchIndex | `"(?s)(c\|b)?a.{16}"` | `"abbbaaaababaabbbbabbbbbbbbabbababaabbbbabbbbaabbabaabbbbbababbaabaaaabbbabba...` | `"[0 17 -1 -1 ]"` | `"[16 34 16 17 ]"` |

1 patches, 0 not found or in error

## check faults -dir faults/engine-4 -engines regolar -jumps -long 45s -parallel 5 -workers 2

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 72298955 | 45.0 |
| 01-word-at-end | yes | 52495 | 0.0 | own | one call | FindAllStringIndex(-1) | `"="` | `"---------------------------------------------------------------="` | `"[[63 64 ] ]"` | `"nil"` |
| 02-word-after-misses | yes | 700385 | 0.6 | own | one call | FindAllStringIndex(-1) | `"\u0425\u043e"` | `"x\u0425x\u0425x\u0425x\u0425x\u0425x\u0425x\u0425x\u0425x\u0425x\u0425x\u042...` | `"[[53 57 ] ]"` | `"[[52 56 ] ]"` |
| 15-short-runes | yes | 820615 | 0.7 | own | after 29 calls | FindAllStringIndex(-1) | `"(?s)(?:\ufffd\|sk[^\u00e9]*)"` | `"\xc0\x80\xc0\x80\xc0\x80\x80\xc0\x80\xc0\x80\xc0K\ufffd"` | `"[[0 1 ] [1 2 ] [2 3 ] [3 4 ] [4 5 ] [5 6 ] [6 7 ] [7 8 ] [8 9 ] [9 10 ] [10 ...` | `"[[6 7 ] [11 12 ] [13 16 ] ]"` |
| 16-surrogates | yes | 2510 | 0.0 | own-all | one call | Expand(9$01_) | `"(\u00e9\|\ufffd)"` | `"\xed\xa0\x8f"` | `"2:^9 1:9"` | `""` |
| 17-backward-run | yes | 573360 | 0.5 | own | after 22 calls | FindAllStringIndex(-1) | `"\\B.+"` | `"\n\n\n\n\n\n\n\n\n\nherlock\n"` | `"[[11 17 ] ]"` | `"[[10 17 ] ]"` |

5 patches, 0 not found or in error

## check faults -dir faults/engine-5 -engines regolar -jumps -long 45s -parallel 5 -workers 2

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 71825635 | 45.0 |
| 01-word-not-needed | yes | 5020 | 0.0 | own | after 8 calls | FindAllStringIndex(-1) | `"(?m)(?:\u590f\u6d1b\u514b\|qux[^s-u]*)"` | `"ssssssssssssssssssssssssssssssssssssssssssssssqux"` | `"[[46 49 ] ]"` | `"nil"` |
| 02-before-the-word-ascii | yes | 435470 | 0.3 | own | after 4 calls | FindAllStringIndex(-1) | `"[\u0400-\u04ff]\u0428\u0435\u0440\u043b\u043e\u043a"` | `"\xbe\u043b\u044f\u0428\u0435\u0440\u043b\u043e\u043a"` | `"[[3 17 ] ]"` | `"nil"` |
| 03-start-at-the-word | yes | 123830 | 0.1 | own | after 16 calls | FindAllStringIndex(-1) | `".*ab"` | `"xxxxx\nxxxxxxxxxxABab"` | `"[[6 20 ] ]"` | `"[[10 20 ] ]"` |
| 04-replacement-rune | yes | 312575 | 0.2 | own-all | one call | FindAllStringIndex(-1) | `"\ufffd"` | `"s\xe9"` | `"[[1 2 ] ]"` | `"nil"` |
| 05-until-the-word | yes | 461050 | 0.3 | own-all | one call | FindAllStringIndex(-1) | `"[}\\x{FFFD}]x"` | `"\u00e9\u00e9\xbdx"` | `"[[4 6 ] ]"` | `"nil"` |
| 06-end-of-line | yes | 9030 | 0.0 | own | after 17 calls | FindAllStringIndex(-1) | `"(?m)(?:qux\|\u00e9\|\u017fs)$"` | `"\xed\xa0\xa0\xa0\xed\xed\xa0\x80\xed\xa0\x80qux\nqx"` | `"[[11 14 ] ]"` | `"nil"` |
| 07-one-way-to-the-end | yes | 705905 | 0.5 | own-all | one call | Longest(used) | `"$\|"` | `"s"` | `"true[0 0 ] [0 0 ] [0 0 ] true[0 0 ] [0 0 ] [0 0 ]"` | `"true[1 1 ] [1 1 ] [1 1 ] true[0 0 ] [0 0 ] [0 0 ]"` |

7 patches, 0 not found or in error

## check faults -dir faults/engine-6 -engines regolar -long 60s -parallel 5 -workers 2

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 60960405 | 142.4 |
| 01-worker-given-back-too-early | yes | 44060 | 0.0 | own-evict | not repeated | FindAllIndex(2) | `"(?i)(a\|b)*(a)(?:a\|b\|ba){7}$"` | `"aba@bBAaBaAaBABBba"` | `"[[4 18 ] ]"` | `"panic: runtime error: index out of range [37] with length 8"` |
| 02-no-search-from-here | yes | 2185 | 0.0 | own | one call | FindAllIndex(3) | `"(())*"` | `"a\U0001f600b\u1e60\U0001f600b\xe1\xb9"` | `"[[0 0 ] [1 1 ] [5 5 ] ]"` | `"[[0 0 ] [2 2 ] [4 4 ] ]"` |
| 03-gave-up-is-no-match | yes | 1110 | 0.0 | own | one call | FindAll(kept) | `"\\b"` | `"start} }a{start}"` | `"true[0 0 ] [0 0 ] [0 0 ] [0 0 ] [[0 0 ] [5 5 ] [8 8 ] [9 9 ] [10 10 ] [15 15...` | `"true[0 0 ] [0 0 ] [0 0 ] [0 0 ] nil nil"` |
| 04-growing-forgets-the-state | yes, long texts | 60016050 | 83.6 | own-evict | after 0 calls | FindStringSubmatchIndex | `"(?m)([ab])([ab])([ab])([ab])([ab])([ab])([ab])([ab])([ab])([ab])([ab])([ab])...` | `"c'bbbbbbbbbbbabbababababbabaabbbabbbaabbbbbabbbaaabbabbbbbaababaabaabbbaabab...` | `"[2 85 2 3 3 4 4 5 5 6 6 7 7 8 8 9 9 10 10 11 11 12 12 13 13 14 14 15 15 16 1...` | `"[8968 9051 8968 8969 8969 8970 8970 8971 8971 8972 8972 8973 8973 8974 8974 ...` |
| 05-growing-moves-the-place | yes, long texts | 60016050 | 82.7 | own-evict | after 0 calls | FindStringSubmatchIndex | `"(?m)([ab])([ab])([ab])([ab])([ab])([ab])([ab])([ab])([ab])([ab])([ab])([ab])...` | `"''bbbbabbbbabbabaababbabaabbbbaaabbaaabaabbbbaababababbabbbbbbbbbac_cba'bbab...` | `"[4816 4899 4816 4817 4817 4818 4818 4819 4819 4820 4820 4821 4821 4822 4822 ...` | `"[4817 4900 4817 4818 4818 4819 4819 4820 4820 4821 4821 4822 4822 4823 4823 ...` |
| 06-limit-reached-is-no-match | yes | 87090 | 0.1 | own-evict | not repeated | UnmarshalText(used) | `"(?s)(\\z)?(sky)(kelvin)(a{0,1})(\\x{DFFF})(b)(\u212a)(\u212a)(\u03a0)\|(key)\|"` | `"skykelvin\ufffdb\u212a\u212a\u03a0kykey"` | `"[0 0 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 ]"` | `"nil"` |
| 07-worker-taken-back-from-another | yes | 3137940 | 4.3 | own-tiny | 8 goroutines | FindAllStringIndex(-1) | `"(?:(?i:ABB)[ab]\|ABB(?P<name>(?:(?P<name>\U0001f600)(?:\U0001f600\|\\.)\|(?P<na...` | `"BsbABBbeAABB\U0001f600.ABB\U0001f600abcabcasecrets"` | `"[[3 7 ] [9 17 ] [17 38 ] ]"` | `"[[9 17 ] ]"` |
| 09-not-all-cleared | yes | 1110 | 0.0 | own | one call | FindAll(kept) | `"\\b"` | `"t"` | `"true[0 0 ] [0 0 ] [0 0 ] [0 0 ] [[0 0 ] [1 1 ] ] [[0 0 ] [1 1 ] ]"` | `"falsenil nil nil [0 0 ] [[1 1 ] ] nil"` |
| 10-groups-from-the-start-of-the-text | yes | 1630 | 0.0 | own | one call | FindAllIndex(-1) | `"\\b{s"` | `"b{start"` | `"[[1 3 ] ]"` | `"panic: runtime error: index out of range [1] with length 1"` |
| 12-a-surrogate-is-a-word | yes | 1099260 | 1.1 | own | one call | Find | `"\\x{DFFF}"` | `"\ufffd"` | `"nil"` | `"3:\ufffd"` |

10 patches, 0 not found or in error

## check faults -dir faults/engine-6 -engines regolar -jumps -long 30s -only 1 -parallel 5 -workers 2

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 48312035 | 30.0 |
| 01-worker-given-back-too-early | yes | 150530 | 0.1 | own-evict | 8 goroutines | FindAllString(1) | `"(?s)qux"` | `"ssssssssssssssssssssssssssssssssssssssssssssssssssssssssssssssssssssssssssss...` | `"[3:qux ]"` | `"[2:ux ]"` |
| 10-groups-from-the-start-of-the-text | yes | 2510 | 0.0 | own | one call | FindAllStringIndex(-1) | `"(\|])"` | `"\xed\xa0\x80\u0436\u044f"` | `"[[0 0 ] [1 1 ] [2 2 ] [3 3 ] [5 5 ] [7 7 ] ]"` | `"panic: runtime error: index out of range [1] with length 1"` |
| 12-a-surrogate-is-a-word | yes | 151035 | 0.1 | own | one call | FindAllStringIndex(-1) | `"\\x{D935}"` | `"\ufffd"` | `"nil"` | `"[[0 3 ] ]"` |

3 patches, 0 not found or in error

## check faults -dir faults/engine-6 -engines regolar -states -long 200s -only growing -parallel 5 -workers 2

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 363940 | 201.7 |
| 04-growing-forgets-the-state | yes | 4920 | 1.6 | own-evict | after 0 calls | FindAll(kept) | `"(?s)(c\|b)?a.{16}"` | `"bbbabbbababbbabbaabababababbabbbaababbbaaabbababbbbaaaaababaababababaaabaaaa...` | `"true[1 19 ] [1 19 ] [1 19 1 2 ] [2 20 2 3 ] [[2 20 ] [20 38 ] [38 56 ] [56 7...` | `"true[1 19 ] [1 19 ] [1 19 1 2 ] [2 20 2 3 ] [[2 20 ] [20 38 ] [38 56 ] [56 7...` |
| 05-growing-moves-the-place | yes | 4920 | 1.6 | own-evict | after 0 calls | FindAll(kept) | `"(?s)(c\|b)?a.{16}"` | `"abababbbbabaaaabbaaabbbbbbaababaaaaaabaaaabaaabbaaabababbabbabbbbaaabbabaaaa...` | `"true[0 17 ] [0 17 ] [0 17 -1 -1 ] [0 17 -1 -1 ] [[0 17 ] [17 34 ] [34 51 ] [...` | `"true[0 17 ] [0 17 ] [0 17 -1 -1 ] [0 17 -1 -1 ] [[0 17 ] [17 34 ] [34 51 ] [...` |

2 patches, 0 not found or in error

## check faults -dir faults/gaps -engines regolar -cases 10000000 -long 30s -parallel 5 -workers 2

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 10448825 | 46.7 |
| 02-too-many-bytes-are-a-character | yes | 102110 | 0.1 | own-all | one call | Expand | `"(?:.(((()))))"` | `"\xe0\x81\xa9"` | `"4:^\xe0,, 1:,"` | `"4:^\xa9,, 1:,"` |
| 03-must-compile-quotes-otherwise | yes | 22605 | 0.0 | own | one call | Copy | `")"` | `""` | `"panic: regexp: Compile(')'): error parsing regexp: unexpected ): ')'"` | `"panic: regexp: Compile(\")\"): error parsing regexp: unexpected ): ')'"` |
| 04-match-loses-the-error | yes | 22605 | 0.0 | own | one call | regexp.Match | `")"` | `""` | `"false39:error parsing regexp: unexpected ): ')'"` | `"false"` |
| 05-unmarshal-clears-the-old | yes | 22605 | 0.0 | own | one call | UnmarshalText(used) | `")"` | `""` | `"error parsing regexp: unexpected ): ')'14:(a\|ab)(c\|bcd)* [1 5 1 2 2 5 ]"` | `"panic: runtime error: invalid memory address or nil pointer dereference"` |
| 06-long-prefix-cut | yes | 6698880 | 10.0 | own | one call |  | `"w\\[KDD<EjmhUZ\\?\\.akp2dF>qmj;2}YWFdYx\\.Ap]hjCPTP\\(n28k\\+3;o&WXqs/gOXdr\...` | `""` | `"String=270:w\\[KDD<EjmhUZ\\?\\.akp2dF>qmj;2}YWFdYx\\.Ap]hjCPTP\\(n28k\\+3;o&...` | `"String=270:w\\[KDD<EjmhUZ\\?\\.akp2dF>qmj;2}YWFdYx\\.Ap]hjCPTP\\(n28k\\+3;o&...` |
| 07-start-at-most-64-KB-back | yes, long texts | 10027720 | 16.9 | own | one call | FindStringSubmatchIndex | `"(?s)[a-c]{2,}a\u4e16$"` | `"abacbcbabbcbbbaccccbccabcbcccccbaaaccacabccaccbaacabcabcccccabbaabbacabcacba...` | `"[0 65542 ]"` | `"[1 65542 ]"` |
| 08-nested-100-deep | yes | 604390 | 0.7 | own | after 1 calls | FindAllStringIndex(-1) | `"(?s)(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:...` | `"a"` | `"[[0 1 ] ]"` | `"[[0 0 ] [1 1 ] ]"` |
| 09-all-matches-within-32-KB | yes, long texts | 10026720 | 14.5 | own | one call | FindAllStringSubmatchIndex(-1) | `"(?m)(?:(?:(_)b\|(_)($)the)){0,2}"` | `"b a a bb  aaa bbabaa  b abb b baa  bbbbbbb  ba a  a aaa  a aabbaa b aa     b...` | `"[[0 0 -1 -1 -1 -1 -1 -1 ] [1 1 -1 -1 -1 -1 -1 -1 ] [2 2 -1 -1 -1 -1 -1 -1 ] ...` | `"[[0 0 -1 -1 -1 -1 -1 -1 ] [1 1 -1 -1 -1 -1 -1 -1 ] [2 2 -1 -1 -1 -1 -1 -1 ] ...` |
| 10-match-kept-in-the-worker | yes | 46935 | 0.0 | own-tiny | 8 goroutines | FindAllSubmatch(-1) | `"(?s)foo(k\|s)"` | `"otr\nofook_afoosrjfook"` | `"[[4:fook 1:k ] [4:foos 1:s ] [4:fook 1:k ] ]"` | `"panic: runtime error: slice bounds out of range [::186] with capacity 24"` |
| 11-results-share-an-array | yes | 2740 | 0.0 | own | one call | FindAll(kept) | `""` | `"\x9f\xbfA"` | `"true[0 0 ] [0 0 ] [0 0 ] [0 0 ] [[0 0 ] [1 1 ] [2 2 ] [3 3 ] ] [[0 0 ] [1 1 ...` | `"true[0 0 ] [0 0 ] [0 0 ] [0 0 ] [[0 0 ] [1 1 ] [2 2 ] [-7 -7 ] ] [[0 0 ] [1 ...` |
| 12-too-many-patterns | yes | 8429025 | 14.6 | own | its batch | ReplaceAllString(x) | `"(?:(?i:a))(?:[a-c])"` | `"the quick brown fox, the quick brown bbaaabb"` | `"42:the quick brown fox, the quick brown bbxxb"` | `"panic: assignment to entry in nil map"` |

11 patches, 0 not found or in error

## check faults -dir faults/large -engines regolar -large -long 60s -parallel 5 -workers 2

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 50620 | 87.7 |
| 01-recent-class-in-a-byte | yes | 850 | 0.5 | own | after 0 calls | FindStringIndex | `"(?m)[\\x{2E}-\\x30}][\\x{1F45}-\\x{1F4A9}]*[\\x{1F36}-\\x{1F347}]+[\\x{CB}-\...` | `"Q\u00ee0\U0001f4a9\U0001f347\U0001f347\U0001f346\u00ce\u0177\u0179\u015f\u01...` | `"[3 619 ]"` | `"nil"` |
| 02-classes-not-numbered-again | yes | 255 | 0.1 | own | after 1 calls | FindString | `"(a)(?:a\|ab){1,257}(?:a\|b\|ba){256}\\b"` | `"aababaabbabbbbbababaabbbabbabbbbaabbaabbaaabbbababaabbbababbbababababbabbaba...` | `"258:aababaabbabbbbbababaabbbabbabbbbaabbaabbaaabbbababaabbbababbbababababbab...` | `"0:"` |
| 03-first-64-threads | yes | 10255 | 6.8 | own | its batch | FindStringSubmatchIndex | `"^(?:.*\u4e18\u4e10\u4e6a\u4f0a\u4e43\u4ed7\u4e75\u4ee1\|[^b]+\u4e1e\u4e15\u4e...` | `"H\t\u4eb4\u4ef6\u00b5\u00ab\u4ed1\u4e22\u4ef7\u4e75\u4ef5\u4ec3\u4e66"` | `"[0 33 ]"` | `"nil"` |
| 04-names-in-16-bits | yes | 49235 | 87.1 | own-all | after 0 calls | FindStringIndex | `"[\\x{1F308}-\\x{1F313}][\\x{112}-\\x{121}][\\x{47}-\\x{4A}][\\x{1F582}-\\x{1...` | `"\U0001f30b\u011bJ\U0001f586\u0116\u0117\u5560\u5511\u0169\u0169\u016a\U0001f...` | `"[0 5018 ]"` | `"nil"` |
| 05-at-most-1000-threads | yes | 1530 | 3.1 | own-tiny | one call | FindAllSubmatch(1) | `"(?s)[ac](?:[ab]c?){999,}?(?:\\b\|a){999,}\\b"` | `"bbacacbcbaacbcbabbacbbbcbcaabcbbcbcabcaacabcabbcbcbcacbacacacabcbcbacacabcaa...` | `"[[1179:cacbcbaacbcbabbacbbbcbcaabcbbcbcabcaacabcabbcbcbcacbacacacabcbcbacaca...` | `"nil"` |
| 06-ends-in-16-bits | no | 50620 | 88.4 |
| 07-hash-stops-growing | hang | 0 | 0.0 | | own-all ran for more than 20s: FindStringSubmatchIndex of "id=(abbaabbbbbbaaaabaabaabbabaabbabbbabaaaabbaabaaaabbaabbbabaaabbabbbbabaaabababbbbabbabbbabbbabbabbbaaaaababaabbabbbaabaababbbaabbbabbaaaaaabbbbbbaaaaaaabababbbababaaaaaabbbbbabbabbbbbabbbbbabbbababaabaaaaaabaabbabbbaababaababbbbbabbaaaaabbaaaaabababababbaababbbababbaabababaaaaabbbbbababbbaabbbaba"... (8180 bytes), perl, on "d\nbid=abbaabbbbbbaaaabaabaabbabaabbabbbabaaaabbaabaaaabbaabbbabaaabbabbbbabaaabababbbbabbabbbabbbabbabbbaaaaababaabbabbbaabaababbbaabbbabbaaaaaabbbbbbaaaaaaabababbbababaaaaaabbbbbabbabbbbbabbbbbabbbababaabaaaaaabaabbabbbaababaababbbbbabbaaaaabbaaaaabababababbaababbxbababbaabababaaaaabbbbbababbbaabbb"... (24539 bytes): check run -large -engines own-all -seed 1 -first 1 -batches 1 -workers 1 |

7 patches, 1 not found or in error

## check faults -dir faults/large -engines regolar -long 60s -only 06 -parallel 5 -workers 2

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 60931900 | 140.7 |
| 06-ends-in-16-bits | yes, long texts | 60343970 | 103.8 | own | one call | regexp.MatchString | `"(?s)(c\|b)?[ac][ab]{66}(c\|\u00e9)"` | `"baaababaaabaaaaaababaabaaaabaabaaabbaaaaabaabaaaabaaaaaaaabaaaabaabbabbaabaa...` | `"true"` | `"false"` |

1 patches, 0 not found or in error

## check faults -dir faults/large -engines regolar -states -long 60s -only hash -parallel 5 -workers 2

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 115405 | 64.8 |
| 07-hash-stops-growing | hang | 0 | 0.0 | | own ran for more than 20s: FindAllIndex(1) of "[ac].{18}c", perl, on "abababbbaaaaababbbaaaaaabbabaabbabbbaabaabbaaaaaabbbbabbaabaaaabbabababbababbaaaabababbbbaababbbabaababaaaabbbaaaaabababbabababaabbaaabbbbbbbaabababaaaabbbaabbaabbaaaaaabbbbbaabaabbaaabbbbabbbaaabbabaaabbabbababbaababababbbababaabbbbbabbbabbababbbababaabbbabbabbabbbabababbabaaaabbbbbaaaabbbaababbbab"... (4194307 bytes): check run -states -engines own -seed 1 -first 39 -batches 1 -workers 1 |

1 patches, 0 not found or in error

## check faults -dir faults/large/cost -cost -long 3m -parallel 5 -workers 2

| Mistake | Found | Cases | What showed it |
|---|---|---|---|
| 01-threads-not-counted | yes | 660 | case 547: 10.2095ms in Go, 11.060075ms with own, 1.1 times as long; 894134 and 11774518 bytes allocated |
| 02-places-for-bytes | yes | 660 | case 526: 748.811µs in Go, 10.288257ms with own, 13.7 times as long; 1176435 and 4229902 bytes allocated |
| 03-state-by-search | yes | 660 | case 526: 783.854µs in Go, 12.21ms with own, 15.6 times as long; 1186755 and 2519896 bytes allocated |
| 04-ranges-from-the-first | yes | 260 | case 27: 503.782µs in Go, 27.958646ms with own, 55.5 times as long; 1225714 and 2295240 bytes allocated |
| 05-never-gives-up | yes | 260 | case 138: 9.612µs in Go, 947.939µs with own, 98.6 times as long; 32 and 32 bytes allocated |

Without a mistake 5 of 660 cases are over the line.

5 patches, 0 not found or in error

## check faults -dir faults/dfa -engines cl848107 -parallel 5 -workers 2

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 62007596 | 283.2 |
| 100-reverse-fixed-width | yes | 116888 | 0.2 | dfa-all | one call | FindAllStringSubmatchIndex(-1) | `"((?i:K))"` | `"\u212a"` | `"[[0 3 0 3 ] ]"` | `"nil"` |
| 101-utf8-two-byte-runes | yes | 29996 | 0.0 | dfa | one call | ReplaceAll(x) | `"(((?:(\|()))){2}a)"` | `"\xc3a"` | `"2:\xc3x"` | `"2:\xc3a"` |
| 102-pool-shared-machines | yes | 65072 | 0.4 | dfa | not repeated | FindAllStringSubmatch(-1) | `"(?:(?:(?:(?:a*)\|a))$)$"` | `"a\xe2a"` | `"[[1:a ] ]"` | `"nil"` |
| 91-reset-reuse-states | yes | 888 | 0.0 | dfa-tiny | after 2 calls | FindIndex | `"^(?:((?:(ab))a(?:Y\|N))).*"` | `"abaNa\x80"` | `"[0 6 ]"` | `"[0 5 ]"` |
| 92-clear-during-search | yes | 19822968 | 38.5 | dfa-tiny | after 1 calls | FindStringSubmatchIndex | `"((ab)+?)((ab)*)\\B\\B"` | `"rown fox, the quick brown fox, the quick brown fox, the quick brown fox, the...` | `"[4089 4095 4089 4091 4089 4091 4091 4095 4093 4095 ]"` | `"[4096 4098 4096 4098 4096 4098 4098 4098 -1 -1 ]"` |
| 93-reset-insts-arena | yes | 6160 | 0.0 | dfa-tiny | its batch | FindAllStringSubmatch(-1) | `"(\\S+) (\\S+)"` | `"\b\x02 \x05"` | `"[[4:\b\x02 \x05 2:\b\x02 1:\x05 ] ]"` | `"nil"` |
| 94-key-thread-set | yes | 280720 | 0.6 | dfa | one call | FindAllIndex(3) | `"(c)?[ac](a)"` | `"caaaaa"` | `"[[0 3 ] [3 5 ] ]"` | `"[[0 3 ] [4 6 ] ]"` |
| 95-key-earliest | yes | 6160 | 0.0 | dfa | after 1 calls | FindAllString(1) | `"(\\S+) (\\S+)"` | `"\x01 \x06\x0f"` | `"[4:\x01 \x06\x0f ]"` | `"[3:\x01 \x06 ]"` |
| 96-fallback-resume-start | yes | 2192 | 0.0 | dfa-tiny | after 3 calls | FindAllIndex(-1) | `"(?m)(?:\U0001f600b(?U:\u1e60))*"` | `"\xa0\U0001f600b\u1e60\n"` | `"[[0 0 ] [1 9 ] [10 10 ] ]"` | `"[[0 0 ] [9 9 ] [10 10 ] ]"` |
| 97-groups-short-text | yes | 5103484 | 12.0 | dfa | one call | FindStringSubmatchIndex | `"((?:(?:baz){2,}a\|(?:baz){2,}(?i:(?:\\B){1,3}?)))"` | `" b b b b b b b b b b b b b b b b b b b b b b b b b b b b b b b b b b b b b b...` | `"[10435 10450 10435 10450 ]"` | `"[10435 10447 10435 10447 ]"` |
| 98-start-shared-context | yes | 65072 | 0.1 | dfa | one call | ReplaceAllString(x) | `"(((\|())\\b){1})"` | `"a"` | `"3:xax"` | `"2:xa"` |
| 99-context-when-needed | yes | 2192 | 0.0 | dfa | one call | ReplaceAllFunc(changing) | `"()([^0])((?m:^)\u00df)(b{2})"` | `"\n\u00dfbb"` | `"5:_____"` | `"5:\n\u00dfbb"` |

12 patches, 0 not found or in error

## check faults  -parallel 5 -workers 2

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 61555235 | 275.0 |
| 01-lost-match-alternate-min-sentinel | yes | 7145 | 0.0 | auto | one call | FindAllStringSubmatchIndex(-1) | `"()((())\|(A))"` | `""` | `"[[0 0 0 0 0 0 0 0 0 0 -1 -1 ] ]"` | `"nil"` |
| 02-lost-match-backtrack-skip-prefix | yes | 395830 | 0.5 | auto | one call | Expand | `"(((?:a{2})(?:B\|\u212a[k-s])){2})"` | `"aaaaaBaa\u212am"` | `"21:^aaBaa\u212am,aaBaa\u212am, 7:aa\u212am,"` | `""` |
| 03-lost-match-rune-class-last-range | yes | 4405 | 0.0 | auto | one call | FindAll(-1) | `"((($))\|(\\pL))"` | `"I"` | `"[1:I ]"` | `"[0: ]"` |
| 04-lost-match-nfa-prefix-search-from-next | yes | 5515 | 0.0 | nfa | one call | FindAllIndex(1) | `"(?:c()\|c())"` | `"c"` | `"[[0 1 ] ]"` | `"nil"` |
| 05-lost-match-onepass-multiline-end | yes | 4852760 | 7.5 | auto | one call |  | `"(?m)\\A(?:n)$"` | `""` | `"String=12:(?m)\\A(?:n)$ NumSubexp=0 SubexpNames=[0: ] SubexpIndex=-1 -1 -1 L...` | `"String=12:(?m)\\A(?:n)$ NumSubexp=0 SubexpNames=[0: ] SubexpIndex=-1 -1 -1 L...` |
| 06-position-factor-variable-repeat | yes | 494085 | 0.5 | auto | one call |  | `"(?:b{1,3}?(())\|b{1,3}?)"` | `""` | `"String=23:(?:b{1,3}?(())\|b{1,3}?) NumSubexp=2 SubexpNames=[0: 0: 0: ] Subexp...` | `"String=23:(?:b{1,3}?(())\|b{1,3}?) NumSubexp=2 SubexpNames=[0: 0: 0: ] Subexp...` |
| 07-position-start-before-prefix-skip | yes | 5515 | 0.0 | auto | one call | Find | `"(?:c()\|c())"` | `"\xdfc"` | `"1:c"` | `"2:\xdfc"` |
| 08-position-alternate-nullable | yes | 624405 | 0.7 | auto | one call | FindAllSubmatch(-1) | `"(((([)]))\|)*)"` | `""` | `"[[0: 0: 0: nil nil ] ]"` | `"[[0: 0: nil nil nil ] ]"` |
| 09-position-simplify-mixed-greedy | yes | 757415 | 0.8 | auto | one call | FindStringSubmatchIndex | `"(?:(?:(?:((?:((()))){1})){0,1}){1})??"` | `""` | `"[0 0 -1 -1 -1 -1 -1 -1 -1 -1 ]"` | `"[0 0 0 0 0 0 0 0 0 0 ]"` |
| 10-position-repeat-inner-greedy | yes | 7145 | 0.0 | auto | one call | FindAllString(-1) | `"(?i:\u00e9){1,3}?"` | `"\u00c9\u00c9"` | `"[2:\u00c9 2:\u00c9 ]"` | `"[4:\u00c9\u00c9 ]"` |
| 11-capture-nfa-reuse-thread-in-capture | yes | 1110 | 0.0 | auto | one call | FindReaderSubmatchIndex | `"(?:(((b)\|N)))"` | `"N"` | `"[0 1 0 1 0 1 -1 -1 ]"` | `"[0 1 0 -1 0 -1 -1 -1 ]"` |
| 12-capture-backtrack-no-restore-unset | yes | 2185 | 0.0 | auto | one call | FindAllStringSubmatch(1) | `"(A)\|"` | `""` | `"[[0: 0: ] ]"` | `"panic: runtime error: slice bounds out of range [:-1]"` |
| 13-capture-expand-leading-zero | yes | 20890 | 0.0 | auto | one call | ReplaceAll(${01}) | `"(?:((?<x>([^a]){2})))"` | `"\x98\x80"` | `"nil"` | `"2:\x98\x80"` |
| 14-capture-onepass-prefix-skips-capture | yes | 10995 | 0.0 | auto | one call |  | `"(?:^())"` | `""` | `"String=7:(?:^()) NumSubexp=1 SubexpNames=[0: 0: ] SubexpIndex=-1 -1 -1 Liter...` | `"String=7:(?:^()) NumSubexp=1 SubexpNames=[0: 0: ] SubexpIndex=-1 -1 -1 Liter...` |
| 15-capture-expand-first-name-only | yes | 1151815 | 1.3 | auto | one call | Expand | `"(?:(((?<x>)\|(?<x>b))))"` | `"b"` | `"5:^b,b, 3:b,b"` | `"5:^b,b, 2:b,"` |
| 16-empty-replace-empty-at-start | yes | 2185 | 0.0 | auto | one call | ReplaceAllStringFunc(panicking) | `"()()(())(())"` | `"b"` | `"at the second match: true[0 0 ] [0 0 ] [0 0 0 0 0 0 0 0 0 0 0 0 0 0 ]"` | `"1:b <nil>true[0 0 ] [0 0 ] [0 0 0 0 0 0 0 0 0 0 0 0 0 0 ]"` |
| 17-empty-nfa-stop-at-end | yes | 3850 | 0.0 | auto | one call | FindReaderIndex(broken) | `"((($))\|(A))"` | `"V"` | `"[1 1 ]"` | `"nil"` |
| 18-empty-limit-counts-rejected | yes | 4960 | 0.0 | auto | one call | FindAllIndex(3) | `"(?:\U0001f600)*"` | `"a\U0001f600b"` | `"[[0 0 ] [1 5 ] [6 6 ] ]"` | `"[[0 0 ] [1 5 ] ]"` |
| 19-empty-submatch-empty-is-nil | yes | 2185 | 0.0 | auto | one call | FindSubmatch | `""` | `""` | `"[0: ]"` | `"[nil ]"` |
| 20-empty-split-one-fewer-match | yes | 2185 | 0.0 | auto | one call | Split(2) | `"(())"` | `"\xbfA"` | `"[1:\xbf 1:A ]"` | `"[2:\xbfA ]"` |
| 21-utf8-bytes-empty-match-width | yes | 1630 | 0.0 | auto | one call | FindAllSubmatch(-1) | `"(())"` | `"\x80"` | `"[[0: 0: 0: ] [0: 0: 0: ] ]"` | `"[[0: 0: 0: ] ]"` |
| 22-utf8-reader-width-from-rune | yes | 1110 | 0.0 | auto | one call | FindReaderSubmatchIndex | `"(?:((())))."` | `"\x80"` | `"[0 1 0 0 0 0 0 0 ]"` | `"[0 3 0 0 0 0 0 0 ]"` |
| 23-utf8-onepass-prefix-replacement-char | yes | 836970 | 1.1 | auto | one call |  | `"\\A\\x{FFFD}"` | `""` | `"String=10:\\A\\x{FFFD} NumSubexp=0 SubexpNames=[0: ] SubexpIndex=-1 -1 -1 Li...` | `"String=10:\\A\\x{FFFD} NumSubexp=0 SubexpNames=[0: ] SubexpIndex=-1 -1 -1 Li...` |
| 24-utf8-extract-ascii-name | yes | 3295 | 0.0 | auto | one call | ReplaceAll(0é$1٣9}) | `""` | `""` | `"4:0\u00e9}"` | `"7:0\u00e9\u06639}"` |
| 25-utf8-backtrack-step-one-byte | yes | 133365 | 0.1 | auto | one call | FindAllString(1) | `"(}\|[\\x{A0D}-\\x{3A7C3}].((((())))){0})"` | `"\u00df\x9f"` | `"nil"` | `"[2:\x9f\x9f ]"` |
| 26-case-min-fold-to-upper | yes | 373270 | 0.3 | auto | one call | ReplaceAllStringFunc(searching) | `"(?i)(?:(,}\|(\u212a){1}))"` | `"K"` | `"true[0 1 ] [0 1 ] [0 1 0 1 0 1 ] [[0 1 ] ] true3:<K>"` | `"1:K"` |
| 27-case-onepass-single-fold | yes | 1897710 | 3.3 | auto | one call | Expand | `"(?i)^(\u03b9(\u03c2)?)$"` | `"\u1fbe"` | `"9:^\u1fbe,\u1fbe, 1:,"` | `""` |
| 28-case-range-has-both-cases | yes | 456260 | 0.5 | auto | one call | FindAllStringSubmatchIndex(2) | `"(?i)[\\x{F}-\\x{1E6}]{0,}"` | `"\u0288"` | `"[[0 2 ] ]"` | `"[[0 0 ] [2 2 ] ]"` |
| 29-case-ascii-fold-by-bit | yes | 23160 | 0.0 | auto | one call | FindAll(kept) | `"(?i)(s)"` | `"\u017f"` | `"falsenil nil nil [0 2 0 2 ] [[0 2 ] ] [[0 2 0 2 ] ]"` | `"falsenil nil nil nil nil nil"` |
| 30-case-fold-flag-from-upper-lower | yes | 23160 | 0.0 | auto | one call | FindAllIndex(-1) | `"(?i)(\u00df)"` | `"\u1e9e"` | `"[[0 3 ] ]"` | `"nil"` |
| 31-boundary-simplify-repeated-assertion | yes | 209560 | 0.2 | auto | one call |  | `"^b(?:^)*$"` | `""` | `"String=9:^b(?:^)*$ NumSubexp=0 SubexpNames=[0: ] SubexpIndex=-1 -1 -1 Litera...` | `"String=9:^b(?:^)*$ NumSubexp=0 SubexpNames=[0: ] SubexpIndex=-1 -1 -1 Litera...` |
| 32-boundary-nfa-multiline-anchored | yes | 9365 | 0.0 | nfa | one call | Find | `"(?m:^(\\S))"` | `"\n-"` | `"1:-"` | `"nil"` |
| 33-boundary-lazy-flag-sign-extension | yes | 2185 | 0.0 | auto | one call | FindAllStringSubmatchIndex(3) | `"(A)\|(\\A)"` | `"b"` | `"[[0 0 -1 -1 0 0 ] ]"` | `"[[0 0 -1 -1 0 0 ] [1 1 -1 -1 1 1 ] ]"` |
| 34-boundary-onepass-flag-from-prefix-rune | yes | 1140290 | 1.2 | auto | one call | FindAll(kept) | `"^xx\U0001f600\\B\u03c2"` | `"xx\U0001f600\u03c2"` | `"falsenil nil nil [0 8 ] [[0 8 ] ] [[0 8 ] ]"` | `"falsenil nil nil nil nil nil"` |
| 35-boundary-nfa-flag-at-later-start | yes | 1665 | 0.0 | nfa | one call | FindAllStringSubmatchIndex(3) | `"(A)\|(\\A)"` | `"b"` | `"[[0 0 -1 -1 0 0 ] ]"` | `"[[0 0 -1 -1 0 0 ] [1 1 -1 -1 1 1 ] ]"` |
| 36-longest-nfa-drop-same-start | yes | 6070 | 0.0 | auto | one call | FindReaderIndex(broken) | `"(?:c(?:\\x{7FF})\|(){0})"` | `"c\u07ff"` | `"[0 3 ]"` | `"[0 0 ]"` |
| 37-longest-nfa-keep-later-start | yes | 3295 | 0.0 | auto | one call | FindReaderIndex(searching) | `"[^F]"` | `"\xbf\xbf"` | `"[0 1 ]"` | `"[1 2 ]"` |
| 38-longest-backtrack-empty-at-zero | yes | 45170 | 0.0 | auto | one call | FindAllStringIndex(-1) | `"(?:((())))"` | `"b"` | `"[[0 0 ] [1 1 ] ]"` | `"[[1 1 ] ]"` |
| 39-longest-backtrack-prune-behind-match | yes | 13215 | 0.0 | auto | one call | FindAllIndex(2) | `"(=(\\x{27}[^}]\\x{27}\|[^>]*))"` | `"='\x14'3"` | `"[[0 5 ] ]"` | `"[[0 4 ] ]"` |
| 40-longest-must-compile-posix-helper | yes | 414590 | 0.5 | auto | one call | MustCompilePOSIX | `"((\|b))"` | `"b"` | `"[0 1 0 1 0 1 ]"` | `"[0 0 0 0 0 0 ]"` |
| 41-state-backtrack-stale-captures | yes | 2185 | 0.0 | auto | after 0 calls | FindAllStringSubmatchIndex(3) | `"(($))\|(\\A)"` | `"b"` | `"[[0 0 -1 -1 -1 -1 0 0 ] [1 1 1 1 1 1 -1 -1 ] ]"` | `"[[0 0 -1 -1 -1 -1 0 0 ] [1 1 1 1 1 1 0 0 ] ]"` |
| 42-state-visited-not-cleared-on-exit | yes | 1110 | 0.0 | auto | its batch | FindAllIndex(3) | `"^(?:((?:(ab))a(?:Y\|N))).*"` | `"abaNabaYOOXM"` | `"[[0 12 ] ]"` | `"nil"` |
| 43-state-reader-position-kept | yes | 1110 | 0.0 | auto | after 1 calls | FindReaderIndex | `"}"` | `"}"` | `"[0 1 ]"` | `"nil"` |
| 44-state-nfa-queue-left-after-match | yes | 1110 | 0.0 | nfa | after 1 calls | FindStringSubmatchIndex | `"((()))"` | `""` | `"[0 0 0 0 0 0 0 0 ]"` | `"panic: runtime error: index out of range [11] with length 9"` |
| 45-state-nfa-stale-longest | yes | 42395 | 0.1 | nfa | its batch | FindString | `"((?:(?:(?:\\t\|(?:(?:\u1fbe\\n){0}\|a+)))??){2}a)"` | `"a\taa"` | `"1:a"` | `"3:a\ta"` |
| 46-shared-onepass-captures-in-regexp | yes | 103665 | 0.1 | tiny | 8 goroutines | FindSubmatch | `"^(?:(?:(?:$)\|\\n))$"` | `"\n"` | `"[1:\n ]"` | `"[nil ]"` |
| 47-shared-visited-global | yes | 1665 | 0.0 | auto | not repeated | FindAllStringSubmatchIndex(2) | `"^(?:((?:(ab))a(?:Y\|N))).*"` | `"abaNabaYOOXM"` | `"[[0 12 0 4 0 2 ] ]"` | `"nil"` |
| 48-shared-find-buffer-in-regexp | yes | 200075 | 0.2 | auto | 8 goroutines | FindString | `"(?im)^((?:[\\x{97}-\\x{50F}])?)$"` | `""` | `"0:"` | `"panic: runtime error: slice bounds out of range [:60] with length 0"` |
| 49-shared-last-rune-cache-in-inst | yes | 206820 | 0.2 | auto | 8 goroutines | FindAllStringSubmatch(-1) | `"(?im)^((?:[\\x{97}-\\x{50F}])?)$"` | `"S\nS\n\u2c66"` | `"[[1:S 1:S ] [1:S 1:S ] [3:\u2c66 3:\u2c66 ] ]"` | `"[[1:S 1:S ] [3:\u2c66 3:\u2c66 ] ]"` |
| 50-shared-sparse-set-in-regexp | yes | 2314550 | 3.8 | nfa | 8 goroutines | FindAllSubmatch(-1) | `"X(.?){1,8}Y"` | `"X___YXa\n"` | `"[[5:X___Y 0: ] ]"` | `"panic: runtime error: slice bounds out of range [:129] with capacity 128"` |
| known-rust-reverse-suffix | yes | 110840 | 0.1 | nfa | one call | FindAllIndex(-1) | `"\na{2}\|a"` | `"\naa"` | `"[[0 3 ] ]"` | `"[[1 2 ] [2 3 ] ]"` |

| Published fault | Engine | Its example | Found by itself | Cases | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|
| A letter whose other case is longer (k) | grafana | wrong: `"nil"` | yes, one call | 31232 | FindAll(-1) | `"(?i:(K))"` | `"\u212a"` | `"[3:\u212a ]"` | `"nil"` |
| The same, with the long s | grafana | wrong: `"nil"` | yes, one call | 28483 | FindAllStringIndex(1) | `"(?i)S"` | `"\u017f"` | `"[[0 2 ] ]"` | `"nil"` |
| Wrong choice in a long list | grafana | wrong: `"[0 2 ]"` | yes, one call | 2860445 | FindAllStringSubmatchIndex(-1) | `"d\|ad\|c\|kk\|k\|dk\|f\|bk\|s\|ks\|k\|kk\|s\|ld\|c\|ds\|s\|sc\|bd\|cs\|b\|ke\|ba"` | `"bk"` | `"[[0 2 ] ]"` | `"[[0 1 ] [1 2 ] ]"` |
| A word in a list is missed | coregex | wrong: `"false"` | yes, after 1 calls | 15151334 | MatchString | `"\\b(?:mask\|baz\|panic\|ab)\\b"` | `"c baz"` | `"true"` | `"false"` |

51 patches, 0 not found or in error

## check faults -dir faults/second -parallel 5 -workers 2

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 61558500 | 269.2 |
| 51-lost-match-onepass-touching-ranges | yes | 5468775 | 9.8 | auto | one call | FindAllIndex(3) | `"^((((()\|(2[8]))-((0[1-9])))\|((3())\|((2\|30)(()))))-((20[0-9][0-9])))$"` | `"28-03-2035"` | `"[[0 10 ] ]"` | `"nil"` |
| 52-lost-match-dot-or-class-newline | yes | 3814765 | 6.5 | auto | one call | FindAllString(-1) | `"(?:()(?:((?:[^}]\|.))){0,})"` | `"\n"` | `"[1:\n ]"` | `"[0: 0: ]"` |
| 53-position-simplify-nested-repeat | yes | 759635 | 1.0 | auto | one call | FindAll(-1) | `"(?:(?:b{3}){0,2}(?:((()))))"` | `"b"` | `"[0: 0: ]"` | `"[1:b ]"` |
| 54-position-compile-keeps-last-empty | yes | 2119740 | 3.1 | auto | one call | FindAllIndex(3) | `"(?i)a\|ab\|a"` | `"AB"` | `"[[0 1 ] ]"` | `"[[0 2 ] ]"` |
| 55-capture-replace-one-digit-group | yes | 4612545 | 7.5 | auto | one call | ReplaceAllString($12 $999999999}$10}) | `"([b])()([b])([a])([b])([b])([b])([a])([b])([b])"` | `"bbabbbabb"` | `"4: }b}"` | `"3: }}"` |
| 56-capture-simplify-drops-early-captures | yes | 90830 | 0.1 | auto | one call | FindAllStringSubmatchIndex(2) | `"(()d\|){2}"` | `"d"` | `"[[0 1 1 1 0 0 ] ]"` | `"[[0 1 1 1 -1 -1 ] ]"` |
| 57-empty-replace-step-old-width | yes | 393610 | 0.5 | auto | one call | ReplaceAll(x) | `"(?m:$)"` | `"\u00e9\n"` | `"5:\u00e9x\nx"` | `"4:\u00e9x"` |
| 58-empty-star-drops-empty-branch | yes | 607265 | 0.8 | auto | one call | FindAllIndex(1) | `"(?:(?i:\u03a6)(?:(?:(?:\|a))*))"` | `"\u03d5a"` | `"[[0 2 ] ]"` | `"[[0 3 ] ]"` |
| 59-utf8-string-two-byte-fast-path | yes | 3850 | 0.0 | auto | one call | ReplaceAllString($999999999 $$1) | `"[^F]"` | `"\xc2\xf0"` | `"6: $1 $1"` | `"3: $1"` |
| 60-utf8-class-min-length | yes | 4960 | 0.0 | auto | one call | ReplaceAllStringFunc(searching) | `"[^\\0-\\x7F]"` | `"\xf0"` | `"true[0 1 ] [0 1 ] [0 1 ] [[0 1 ] ] true3:<\xf0>"` | `"1:\xf0"` |
| 61-case-factor-ignores-fold-flag | yes | 337525 | 0.4 | auto | one call |  | `"(?:A\|(?i:A(((())))))"` | `""` | `"String=20:(?:A\|(?i:A(((()))))) NumSubexp=4 SubexpNames=[0: 0: 0: 0: 0: ] Sub...` | `"String=20:(?:A\|(?i:A(((()))))) NumSubexp=4 SubexpNames=[0: 0: 0: 0: 0: ] Sub...` |
| 62-case-backtrack-three-form-fold | yes | 1831350 | 3.5 | auto | one call | FindAll(1) | `"(?i)((\u1c85()))"` | `"\u1c84"` | `"[3:\u1c84 ]"` | `"nil"` |
| 63-boundary-word-table-truncates | yes | 25935 | 0.0 | auto | one call | FindAll(1) | `"(?i)\\b(baz)\\b"` | `"\u6771BAZ"` | `"[3:BAZ ]"` | `"nil"` |
| 64-boundary-find-all-cuts-context | yes | 2185 | 0.0 | auto | one call | FindAllStringSubmatchIndex(3) | `"(A)\|(\\A)"` | `"b"` | `"[[0 0 -1 -1 0 0 ] ]"` | `"[[0 0 -1 -1 0 0 ] [1 1 -1 -1 1 1 ] ]"` |
| 65-longest-drop-lazy-tail | yes | 372715 | 0.4 | auto | one call |  | `"(?:(){1,3}?)"` | `""` | `"String=12:(?:(){1,3}?) NumSubexp=1 SubexpNames=[0: 0: ] SubexpIndex=-1 -1 -1...` | `"String=12:(?:(){1,3}?) NumSubexp=1 SubexpNames=[0: 0: ] SubexpIndex=-1 -1 -1...` |
| 66-longest-nfa-moves-end-only | yes | 13215 | 0.0 | nfa | one call | FindAllStringSubmatch(-1) | `"/?(\\w)(())\|"` | `"Q"` | `"[[1:Q 1:Q 0: 0: ] ]"` | `"[[1:Q 0: 0: 0: ] ]"` |
| 67-state-backtrack-jobs-left | yes | 1110 | 0.0 | auto | after 1 calls | FindStringSubmatchIndex | `"(?:((Y\|N)))"` | `"\xa1"` | `"nil"` | `"panic: runtime error: index out of range [11] with length 7"` |
| 68-state-ascii-flag-kept | yes | 3295 | 0.0 | auto | after 1 calls | ReplaceAll(<$0>) | `"(?:\U0001f600)"` | `"\U0001f600"` | `"6:<\U0001f600>"` | `"4:\U0001f600"` |
| 69-shared-replace-buffer-in-regexp | yes | 19225 | 0.0 | nfa | 8 goroutines | ReplaceAllString() | `"(?:\\bc){2,}\\x{DFFF}a{2,}"` | `"c\nccccc\ufffdaaa\naccccc\ufffdaaaaa_cc\ufffdaaa_"` | `"38:c\nccccc\ufffdaaa\naccccc\ufffdaaaaa_cc\ufffdaaa_"` | `"38:accc\ufffdaaaccc\ufffdaaaaaccccc\ufffdaaaa\xbdaaa_"` |
| 70-shared-nfa-flag-in-regexp | yes | 4960 | 0.0 | nfa | one call | FindReaderIndex(searching) | `"(?:((?:$))\|(\\\|))"` | `"7Y"` | `"[2 2 ]"` | `"[1 1 ]"` |

20 patches, 0 not found or in error

## check faults -dir faults/third -parallel 5 -workers 2

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 61527825 | 293.4 |
| 71-lost-match-common-prefix-fallback | yes | 2882120 | 6.6 | backtrack | one call | FindAllStringIndex(-1) | `"a[ab]bba[b]"` | `"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa...` | `"[[1024 1030 ] ]"` | `"nil"` |
| 72-lost-match-first-byte-set-ends-only | yes | 254145 | 0.2 | auto | one call | FindAllStringSubmatchIndex(1) | `"[}-\\x{B60}]A\\x{FFFD}"` | `"\u0373A\xef"` | `"[[0 4 ] ]"` | `"nil"` |
| 73-position-nfa-first-window | yes | 6898190 | 14.5 | auto | one call | ReplaceAllFunc(changing) | `"(?im)(\u00df)([a-c])\|(\u212b)((?m:$))?(bar)(\\b)(b??)(b??)(S)\|(a{1,3}?)\|"` | `"Cbbbd BbABCBBaS\u00dfA'Cbbbd BbABCBBaS\u00dfA'Cbbbd BbABCBBaS\u00dfA'Cbbbd B...` | `"5826:Cbbbd Bb_BCBB_S___'Cbbbd Bb_BCBB_S___'Cbbbd Bb_BCBB_S___'Cbbbd Bb_BCBB_...` | `"5826:Cbbbd Bb_BCBB_S___'Cbbbd Bb_BCBB_S___'Cbbbd Bb_BCBB_S___'Cbbbd Bb_BCBB_...` |
| 74-position-submatch-index-arena | yes | 1961680 | 5.8 | auto | one call | FindAllStringSubmatchIndex(-1) | `"()((((((((((((((((((((((((((((((((((((((((((((((((((((((((((((((((((((((((((...` | `"AAaBbbaAAAaAAaAAaaAAA"` | `"[[0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 ...` | `"[[21 21 21 21 21 21 21 21 21 21 21 21 21 21 21 21 21 21 21 21 21 21 21 21 21...` |
| 75-capture-groups-in-second-pass | yes, long texts | 60122310 | 108.2 | auto | one call | FindStringSubmatchIndex | `"($)\|()?()?()(eor)(b4F0}-FF}])(1,3}?)?()?()?(sky)\|()\|"` | `"\tb\n\taarK\na\ua4efasr1bba .\ufffdb_bK\ua4f0rb \ufffdr_\nao.\ud7fe\ua4efrar...` | `"[0 0 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 0 0 ]"` | `"[0 0 0 0 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 ]"` |
| 76-capture-onepass-group-set-once | yes | 121740 | 0.1 | auto | one call | FindStringSubmatchIndex | `"^\"((?:[^\"])\|b)*\\z"` | `"\"\xf0\x80"` | `"[0 3 2 3 ]"` | `"[0 3 1 2 ]"` |
| 77-empty-empty-text-shortcut | yes | 72555 | 0.1 | auto | one call | ReplaceAllStringFunc(searching) | `"((\\b){1})"` | `""` | `"0:"` | `"true[0 0 ] [0 0 ] nil [[0 0 ] ] true2:<>"` |
| 78-empty-replace-nil-means-unchanged | yes | 3295 | 0.0 | auto | one call | ReplaceAllStringFunc(panicking) | `"[-]"` | `"-"` | `"0: <nil>true[0 1 ] [0 1 ] [0 1 ]"` | `"1:- <nil>true[0 1 ] [0 1 ] [0 1 ]"` |
| 79-utf8-prefix-blocks-overlap-runes | yes, long texts | 60554390 | 174.7 | auto | one call | Expand($9 $9 ${0�${9٣) | `"(?:ab)(a\u4e16)\\d"` | `"n th set foobar token pass error key kelvin mask ab \U0001f600b baz is is st...` | `"12:^  ${0\xff${9\u0663 11:  ${0\xff${9\u0663"` | `""` |
| 80-utf8-reader-invalid-is-end | yes | 555 | 0.0 | auto | one call | FindReaderSubmatchIndex | `"(?:((())))."` | `"\x80"` | `"[0 1 0 0 0 0 0 0 ]"` | `"nil"` |
| 81-case-tail-length-ignores-fold | yes | 18290120 | 36.2 | auto | one call | Expand(12é) | `"(?i)ss$"` | `"s\u017f"` | `"5:^12\u00e9 4:12\u00e9"` | `""` |
| 82-case-concat-caseless-literal | yes | 1495180 | 2.1 | auto | one call |  | `"(?i: )r"` | `""` | `"String=7:(?i: )r NumSubexp=0 SubexpNames=[0: ] SubexpIndex=-1 -1 -1 LiteralP...` | `"String=7:(?i: )r NumSubexp=0 SubexpNames=[0: ] SubexpIndex=-1 -1 -1 LiteralP...` |
| 83-boundary-nfa-skips-long-lines | yes | 23994370 | 49.8 | nfa | one call | FindStringSubmatch | `"(?m)^a"` | `"\nabc\x000d\x00pqr\x000xyz\x0000ABdbpqr\x00e quick brown fox, the quick brow...` | `"[1:a ]"` | `"nil"` |
| 84-boundary-prefix-behind-assertion | yes | 1075 | 0.0 | nfa | one call | Expand(${9٣$$1�$$12}) | `"\\b{"` | `"d}{"` | `""` | `"13:^${9\u0663$1\xff$12} 12:${9\u0663$1\xff$12}"` |
| 85-longest-job-stack-drops-oldest | yes | 4303735 | 7.9 | auto | one call | FindAllIndex(-1) | `"(?:((?:.)*)\u00df\|(()))"` | `"x, the quick brown fox, the quick brown fox, the quick brown fox, the quick ...` | `"[[0 0 ] [1 1 ] [2 2 ] [3 3 ] [4 4 ] [5 5 ] [6 6 ] [7 7 ] [8 8 ] [9 9 ] [10 1...` | `"[[1 1 ] [2 2 ] [3 3 ] [4 4 ] [5 5 ] [6 6 ] [7 7 ] [8 8 ] [9 9 ] [10 10 ] [11...` |
| 86-longest-unmarshal-keeps-mode | yes | 23715 | 0.0 | auto | one call | UnmarshalText(used) | `"(?:(a)+?)"` | `"aa"` | `"[0 1 0 1 ]"` | `"[0 2 1 2 ]"` |
| 87-state-visited-dirty-mark | yes | 155465 | 0.1 | auto | not repeated | FindStringSubmatchIndex | `"(?s)(a\|set\|b\|\u043c\u0438\u0440\|\u6771\u4eac\|mask\|stra\u00dfe)"` | `"the quick brown fox, the quick brown fox, the quick brown fox, the quick bro...` | `"[10 11 10 11 ]"` | `"[1711 1712 1711 1712 ]"` |
| 88-state-last-find-survives-longest | yes | 33610 | 0.0 | auto | one call | Copy | `"(?i)a+?"` | `"Aa"` | `"true[0 1 ] [0 1 ] [0 1 ] true[0 1 ] [0 1 ] [0 1 ] true[0 2 ] [0 2 ] [0 2 ] t...` | `"true[0 1 ] [0 1 ] [0 1 ] true[0 1 ] [0 1 ] [0 1 ] true[0 1 ] [0 2 ] [0 2 ] t...` |
| 89-shared-match-turns-longest-off | yes | 391980 | 0.5 | auto | 8 goroutines | FindAllIndex(-1) | `"(?m)(?:(?U:b(?:(?:)\|pass))\|\\t)"` | `"ssbbpass_b"` | `"[[2 3 ] [3 8 ] [9 10 ] ]"` | `"[[2 3 ] [3 4 ] [9 10 ] ]"` |
| 90-shared-group-count-in-regexp | yes | 153785 | 0.1 | tiny | 8 goroutines | ReplaceAllString($1\|${2}$name$$) | `"(?m)((?i:\\nK)(?:(\u1c83c)){2})"` | `"caK  \nk\u1c83c\u1c83c\n\u212a\u1c83c\u1c83c\nK\u1c83c\u1c83caK\u1c83"` | `"60:caK  \nk\u1c83c\u1c83c\|\u1c83c$\n\u212a\u1c83c\u1c83c\|\u1c83c$\nK\u1c83c\...` | `"46:caK  \nk\u1c83c\u1c83c\|\u1c83c$\n\u212a\u1c83c\u1c83c\|\u1c83c$\|$aK\u1c83"` |

20 patches, 0 not found or in error

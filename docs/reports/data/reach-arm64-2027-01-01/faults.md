Planted mistakes, set by set, with the cases of 2 January 2027. The texts of -long
changed once more after the first part, so the mistakes that need them are tried
again in the second part, with other seeds, and mostly with only 200,000 usual cases
before the long texts. Seed 3 missed two then. The last part has these two with the
usual number of cases, and both are found.

## Regolar's four changes

    bin/check faults -dir faults/candidate-1 -engines regolar -long 30s

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 60420640 | 128.2 |
| 101-word-at-end | yes | 199555 | 0.2 | own | one call | FindAll(1) | `"\u017f"` | `"a_\n a_a_\n a_a_\n a_a_\n a_a_\n a_a_\n a_a_\n a_a_\n a_a_\n a_a_\n a_a_\u017f"` | `"[2:\u017f ]"` | `"nil"` |
| 102-word-after-misses | yes | 799475 | 0.7 | own | one call | FindAllStringSubmatch(-1) | `"a\\(b"` | `"aa(_ba(_bbb_\na _ \n _b_aa(_bbb_\na(_b _b_aa(_bb_b_aa(_bbb_b aa a(b"` | `"[[3:a(b ] ]"` | `"[[3: a( ] ]"` |
| 103-a-surrogate-is-a-word | yes | 1099260 | 1.0 | own | one call | Find | `"\\x{DFFF}"` | `"\ufffd"` | `"nil"` | `"3:\ufffd"` |
| 201-order-of-threads | yes | 1110 | 0.0 | own-all | one call | FindAllIndex(1) | `"(?:((()))).*"` | `"a"` | `"[[0 1 ] ]"` | `"[[0 0 ] ]"` |
| 202-assertion-not-asked | yes | 3295 | 0.0 | own | after 8 calls | ReplaceAllFunc(changing) | `"(?m)([^\\x{7055}-\\x{830C}])(\\A)?((?m:^))(\u00df)(b{2})(\u00e9)(\\x{D7FF})?...` | `"\b\n\u00dfbb\u00e9A"` | `"9:\b________"` | `"9:\b\n\u00dfbb\u00e9A"` |
| 203-short-runes | yes | 109245 | 0.1 | own | after 11 calls | FindAll(kept) | `"(?:.\|(?:(a\|ab)(?<x>((?:\\x{FFFD}\|in)[\\x{976F6}-\\x{E5F6B}]))){1,3}?)"` | `"ai\xc0\x80n\xf2\x9c\x85b \xbd\xabba\ufffd\xf2\xbc\xb0"` | `"true[0 1 ] [0 1 ] [0 1 -1 -1 -1 -1 -1 -1 ] [0 1 -1 -1 -1 -1 -1 -1 ] [[0 1 ] ...` | `"true[0 1 ] [0 1 ] [0 1 -1 -1 -1 -1 -1 -1 ] [0 1 -1 -1 -1 -1 -1 -1 ] [[0 1 ] ...` |
| 204-surrogates | yes | 120630 | 0.2 | own-all | one call | FindAllStringSubmatchIndex(3) | `"[\\x{FFFD}]"` | `"\xed\xa8\x97"` | `"[[0 1 ] [1 2 ] [2 3 ] ]"` | `"nil"` |
| 205-cleared-and-not-searching | yes | 1110 | 0.0 | own-tiny | after 1 calls | Expand(9�${name ${120a) | `"\\b{start}"` | `"\n b{start}"` | `"16:^9\xff${name ${120a 15:9\xff${name ${120a"` | `""` |
| 206-limit-reached-is-no-match | yes | 23160 | 0.0 | own-evict | not repeated | FindStringSubmatchIndex | `"(?i)(?:(a)stra\u00dfe\|a)"` | `"b\u00dfEAasTRa\u00df\xc3"` | `"[4 5 -1 -1 ]"` | `"nil"` |
| 211-reads-on-after-a-match | yes | 1110 | 0.0 | own-all | one call | FindStringSubmatchIndex | `""` | `"}"` | `"[0 0 ]"` | `"[1 1 ]"` |
| 212-run-ends-late | yes | 1134005 | 1.8 | own | after 6 calls | Split(-1) | `"(S?i)(a+\|b){1,}\\B"` | `"bbSiaaaaaaaaaaaa"` | `"[2:bb 1:a ]"` | `"[16:bbSiaaaaaaaaaaaa ]"` |
| 213-run-starts-early | yes | 489060 | 0.7 | own | after 1 calls | FindAll(kept) | `"(?s)(?i:(?:(?:(\\B)\|(?:(?:.(?m:^)\|.a\u4e16)B\|(?:.(?m:^)\|.a\u4e16)\u043c\u043...` | `"\u0420B\u4e16 Aaa"` | `"true[3 5 ] [3 5 ] [3 5 4 4 ] [8 10 9 9 ] [[8 10 ] ] [[8 10 9 9 ] ]"` | `"true[3 5 ] [3 5 ] [3 5 4 4 ] [8 10 9 9 ] [[7 10 ] ] [[8 10 9 9 ] ]"` |
| 215-edge-of-the-search | yes | 34165 | 0.1 | own-all | one call | FindAll(kept) | `"(?i)\\b(baz\|\u6771)"` | `"bAz\u6771"` | `"falsenil nil nil [0 3 0 3 ] [[0 3 ] [3 6 ] ] [[0 3 0 3 ] [3 6 3 6 ] ]"` | `"falsenil nil nil [0 3 0 3 ] [[0 3 ] ] [[0 3 0 3 ] ]"` |
| 216-worker-given-back-too-early | crash | 0 | 0.0 | | fatal error: concurrent map writes |
| 217-gave-up-is-no-match | yes | 1110 | 0.0 | own | one call | FindAll(kept) | `"\\b"` | `"start} }a{start}"` | `"true[0 0 ] [0 0 ] [0 0 ] [0 0 ] [[0 0 ] [5 5 ] [8 8 ] [9 9 ] [10 10 ] [15 15...` | `"true[0 0 ] [0 0 ] [0 0 ] [0 0 ] nil nil"` |
| 221-groups-from-the-start-of-the-text | yes | 1110 | 0.0 | own | one call | FindAllIndex(-1) | `"\\b{s"` | `"b{start"` | `"[[1 3 ] ]"` | `"panic: runtime error: index out of range [1] with length 1"` |
| 222-not-all-cleared | yes | 1110 | 0.0 | own | one call | FindAll(kept) | `"\\b"` | `"t"` | `"true[0 0 ] [0 0 ] [0 0 ] [0 0 ] [[0 0 ] [1 1 ] ] [[0 0 ] [1 1 ] ]"` | `"falsenil nil nil [0 0 ] [[1 1 ] ] nil"` |
| 224-next-place-passed-by | yes | 1630 | 0.0 | own | one call | FindAllIndex(3) | `"(())*"` | `"a\U0001f600b\u1e60\U0001f600b\xe1\xb9"` | `"[[0 0 ] [1 1 ] [5 5 ] ]"` | `"[[0 0 ] [2 2 ] [4 4 ] ]"` |
| 301-growing-forgets-the-state | yes, long texts | 60030395 | 99.5 | own-all | not repeated | FindStringSubmatchIndex | `"(?m)(c\|b)?[ac].{85}c"` | `"ccacccaaccbccca cccaacacccaacacaccaacaaccbacacccccaaaacacccbc 'aaaaadbcccaac...` | `"[117 205 117 118 ]"` | `"[226 314 226 227 ]"` |
| 302-end-of-line | yes | 99875 | 0.1 | own | after 0 calls | FindAllStringIndex(-1) | `"\\d(?:.)(?:(?m:$))"` | `" 90\n100\n0:\n90/_a09:00\n8900\na /__:aa000\n899\n100\na  \n08\n90/__::00\n8...` | `"[[1 3 ] [5 7 ] [8 10 ] [19 21 ] [24 26 ] [36 38 ] [40 42 ] [44 46 ] [51 53 ]...` | `"[[1 3 ] [5 7 ] [8 10 ] [19 21 ] [24 26 ] [36 38 ] [40 42 ] [44 46 ] [51 53 ]...` |
| 303-one-way-to-the-end | yes | 7145 | 0.0 | own-all | one call | Expand(${0}12) | `"((($))\|((s)\\pL))"` | `"s\U000108ees"` | `"8:^s\U000108ee12 7:s\U000108ee12"` | `"3:^12 2:12"` |
| 401-word-not-needed | yes | 34720 | 0.1 | own | after 5 calls | FindAllIndex(3) | `"(?s)(pass)([ab])((?m:^))(bar)(s)\|(A)(1)(b)?(error)?(\\B)"` | `"rsA1as"` | `"[[2 4 ] ]"` | `"nil"` |
| 402-before-the-word-ascii | yes | 8220 | 0.0 | own | after 1 calls | FindAllIndex(-1) | `"(\\S+) (\\S+)"` | `"\v\v\x01\f \v \x01\xf4\xbf\xbf\n\xbf_ \b"` | `"[[5 11 ] [12 16 ] ]"` | `"[[5 11 ] [13 16 ] ]"` |
| 403-start-at-the-word | yes | 10440 | 0.0 | own | after 1 calls | FindAllIndex(-1) | `"(\\S+) (\\S+)"` | `"\v\r\x00\t\f\f\v \r\x1f\a\" \x1e\x01\n"` | `"[[9 15 ] ]"` | `"[[10 15 ] ]"` |
| 404-replacement-rune | yes | 88215 | 0.1 | own | after 1 calls | FindAllString(1) | `"(\\x{FFFD}-c])(?:a*?)pass"` | `"b] _\xff-c]aaapass\n"` | `"[11:\xff-c]aaapass ]"` | `"nil"` |
| 405-until-the-word | yes | 32500 | 0.0 | own-all | one call | Expand | `"(?:([}-\\x{FFFF}]))((\u00df)){1}"` | `"\n\U00106b7c\xc3\u00df"` | `"7:^\xc3\u00df,\xc3, 3:\u00df,"` | `""` |

| Published fault | Engine | Its example | Found by itself | Cases | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|
| A letter whose other case is longer (k) | grafana | wrong: `"nil"` | yes, one call | 34650 | FindAll(-1) | `"(?i:(K))"` | `"\u212a"` | `"[3:\u212a ]"` | `"nil"` |
| The same, with the long s | grafana | wrong: `"nil"` | yes, one call | 27475 | FindAllStringIndex(1) | `"(?i)S"` | `"\u017f"` | `"[[0 2 ] ]"` | `"nil"` |
| Wrong choice in a long list | grafana | wrong: `"[0 2 ]"` | yes, one call | 2862574 | FindAllStringSubmatchIndex(-1) | `"d\|ad\|c\|kk\|k\|dk\|f\|bk\|s\|ks\|k\|kk\|s\|ld\|c\|ds\|s\|sc\|bd\|cs\|b\|ke\|ba"` | `"bk"` | `"[[0 2 ] ]"` | `"[[0 1 ] [1 2 ] ]"` |
| A word in a list is missed | coregex | wrong: `"false"` | no | 11458603 |

26 patches, 1 not found or in error

## 301, which needs patterns with many states

    bin/check faults -dir faults/candidate-1 -engines regolar -states -long 200s -only 301

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 255560 | 201.9 |
| 301-growing-forgets-the-state | yes | 16325 | 21.9 | own-tiny | one call | FindAllIndex(3) | `"(?m)(a\|b)*a(a\|b){14}c"` | `"ababbaaababbaabbbbaabbbabababbbabaababbaaaabbbbbbbbaaaababbaabaaabaabaababbb...` | `"[[0 549156 ] ]"` | `"nil"` |

1 patches, 0 not found or in error

## Searches for words

    bin/check faults -dir faults/engine-4 -engines regolar -jumps -long 45s

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 71397435 | 45.0 |
| 01-word-at-end | yes | 52495 | 0.0 | own | one call | FindAllStringIndex(-1) | `"="` | `"---------------------------------------------------------------="` | `"[[63 64 ] ]"` | `"nil"` |
| 02-word-after-misses | yes | 708410 | 0.6 | own | one call | FindAllStringIndex(-1) | `"\u0425\u043e"` | `"x\u0425x\u0425x\u0425x\u0425x\u0425x\u0425x\u0425x\u0425x\u0425x\u0425x\u042...` | `"[[53 57 ] ]"` | `"[[52 56 ] ]"` |
| 15-short-runes | yes | 828140 | 0.7 | own | after 3 calls | FindAllStringIndex(-1) | `"(?s)(?:\ufffd\|sk[^\u00e9]*)"` | `"\xc0\xc0\x80\xc0\x80\xc0\x80\xc0\x80\xc0\x80\xc0K\ufffd"` | `"[[0 1 ] [1 2 ] [2 3 ] [3 4 ] [4 5 ] [5 6 ] [6 7 ] [7 8 ] [8 9 ] [9 10 ] [10 ...` | `"[[0 1 ] [1 2 ] [2 3 ] [3 4 ] [4 5 ] [5 6 ] [6 7 ] [11 12 ] [13 16 ] ]"` |
| 16-surrogates | yes | 2510 | 0.0 | own-all | one call | Expand(9$01_) | `"(\u00e9\|\ufffd)"` | `"\xed\xa0\x8f"` | `"2:^9 1:9"` | `""` |
| 17-backward-run | yes | 563320 | 0.5 | own | after 29 calls | FindAllStringIndex(-1) | `"\\B.+"` | `"\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\nherloc"` | `"[[36 41 ] ]"` | `"[[35 41 ] ]"` |

5 patches, 0 not found or in error

## Jumps

    bin/check faults -dir faults/engine-5 -engines regolar -jumps -long 45s

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 70856135 | 45.0 |
| 01-word-not-needed | yes | 7025 | 0.0 | own | after 9 calls | FindAllStringIndex(-1) | `"(?m)(?:\u590f\u6d1b\u514b\|qux[^s-u]*)"` | `"ssssssssssssssssssssssssssssssssssssssssssssqux"` | `"[[44 47 ] ]"` | `"nil"` |
| 02-before-the-word-ascii | yes | 433465 | 0.3 | own | after 3 calls | FindAllStringIndex(-1) | `"[\u0400-\u04ff]\u0428\u0435\u0440\u043b\u043e\u043a"` | `"\xbb\u043e\u043a\u0428\u0435\u0440\u043b\u043e\u043a\u0428\u0435\u0440\u0428...` | `"[[3 17 ] [21 35 ] [42 56 ] [66 80 ] [97 111 ] ]"` | `"[[3 17 ] [21 35 ] [42 56 ] [66 80 ] ]"` |
| 03-start-at-the-word | yes | 124835 | 0.1 | own | after 16 calls | FindAllStringIndex(-1) | `".*ab"` | `"xxx\nx\nxxxxxxxABab"` | `"[[6 17 ] ]"` | `"[[7 17 ] ]"` |
| 04-replacement-rune | yes | 312575 | 0.2 | own-all | one call | FindAllStringIndex(-1) | `"\ufffd"` | `"s\xe9"` | `"[[1 2 ] ]"` | `"nil"` |
| 05-until-the-word | yes | 458040 | 0.3 | own-all | one call | FindAllStringIndex(-1) | `"[}\\x{FFFD}]x"` | `"\u00e9\u00e9\xbdx"` | `"[[4 6 ] ]"` | `"nil"` |
| 06-end-of-line | yes | 9030 | 0.0 | own | after 29 calls | FindAllStringIndex(-1) | `"(?m)(?:qux\|\u00e9\|\u017fs)$"` | `"\xed\xa0\x80\xed\xed\xa0\xed\xa0\x80\xed\xa0\x80\x80\xed\xa0\xa0\x80\xed\xa0...` | `"[[23 26 ] ]"` | `"nil"` |
| 07-one-way-to-the-end | yes | 701895 | 0.5 | own-all | one call | Longest(used) | `"$\|"` | `"s"` | `"true[0 0 ] [0 0 ] [0 0 ] true[0 0 ] [0 0 ] [0 0 ]"` | `"true[1 1 ] [1 1 ] [1 1 ] true[0 0 ] [0 0 ] [0 0 ]"` |

7 patches, 0 not found or in error

## The DFAs it keeps

    bin/check faults -dir faults/engine-6 -engines regolar -long 60s

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 60821605 | 152.6 |
| 01-worker-given-back-too-early | yes | 359785 | 0.4 | own-tiny | 8 goroutines | FindAllStringSubmatchIndex(2) | `"(?:Akey\|(?i:A)[^\\x{FFFD}](?-s:(?P<name>\\.(?:(\u00df)\|(?:sky\|(?m:^))))))"` | `"Akey_sA\x12.sky\ufffb\ufffc\u00df"` | `"[[0 4 -1 -1 -1 -1 ] [6 12 8 12 -1 -1 ] ]"` | `"panic: runtime error: index out of range [9] with length 6"` |
| 02-no-search-from-here | yes | 1665 | 0.0 | own | one call | FindAllIndex(3) | `"()()()(())()(F})?()(())\|()?"` | `"\u00e9\ud7ffAa"` | `"[[0 0 ] [2 2 ] [5 5 ] ]"` | `"[[0 0 ] [3 3 ] [5 5 ] ]"` |
| 03-gave-up-is-no-match | yes | 1110 | 0.0 | own | one call | FindAll(kept) | `"\\b"` | `"start} }a{start}"` | `"true[0 0 ] [0 0 ] [0 0 ] [0 0 ] [[0 0 ] [5 5 ] [8 8 ] [9 9 ] [10 10 ] [15 15...` | `"true[0 0 ] [0 0 ] [0 0 ] [0 0 ] nil nil"` |
| 04-growing-forgets-the-state | yes, long texts | 60059330 | 97.4 | own-evict | its batch | ReplaceAll($$10-999999999-$9 ) | `"(?m)ab?.ba?.b.b?b?[ab]b?.aba?.aab.a?a?abba?aab?baa?aaa.b?[ab]a[ab]a.b[ab]bba...` | `"babc aaababacaaba'bbabc aaababacaaba'bbabc aaababacaaba'bbabc aaababacaaba'b...` | `"65313:babc aaababacaaba'bbabc aaababacaaba'bbabc aaababacaaba'bbabc aaababac...` | `"65536:babc aaababacaaba'bbabc aaababacaaba'bbabc aaababacaaba'bbabc aaababac...` |
| 05-growing-moves-the-place | yes, long texts | 60030395 | 92.9 | own-all | its batch | FindStringSubmatchIndex | `"(?m)(c\|b)?[ac].{85}c"` | `"ccacccaaccbccca cccaacacccaacacaccaacaaccbacacccccaaaacacccbc 'aaaaadbcccaac...` | `"[117 205 117 118 ]"` | `"nil"` |
| 06-limit-reached-is-no-match | yes | 26490 | 0.1 | own-evict | not repeated | Copy | `"b{0}(?:foobar){2,}bar"` | `"foobarfoobaRfoobarfoobarbar _foobarfoobarfoobarfoobarfoobarbar"` | `"true[12 27 ] [12 27 ] [12 27 ] true[12 27 ] [12 27 ] [12 27 ] true[12 27 ] [...` | `"false[12 27 ] [12 27 ] [12 27 ] true[12 27 ] [12 27 ] [12 27 ] true[12 27 ] ...` |
| 07-worker-taken-back-from-another | yes | 279040 | 0.3 | own-evict | 8 goroutines | ReplaceAllString(<$0>) | `"(?s)[\\x{64}-\\x{B60}]A\\x{FFFD}"` | `"the quick brown fox, the quick brown fox, the quick br\u0373A\ufffd\ufffd\nl...` | `"17724:the quick brown fox, the quick brown fox, the quick br<\u0373A\ufffd>\...` | `"panic: runtime error: index out of range [4] with length 4"` |
| 09-not-all-cleared | yes | 1110 | 0.0 | own | one call | FindAll(kept) | `"\\b"` | `"t"` | `"true[0 0 ] [0 0 ] [0 0 ] [0 0 ] [[0 0 ] [1 1 ] ] [[0 0 ] [1 1 ] ]"` | `"falsenil nil nil [0 0 ] [[1 1 ] ] nil"` |
| 10-groups-from-the-start-of-the-text | yes | 1630 | 0.0 | own | one call | FindAllIndex(-1) | `"\\b{s"` | `"b{start"` | `"[[1 3 ] ]"` | `"panic: runtime error: index out of range [1] with length 1"` |
| 12-a-surrogate-is-a-word | yes | 1099260 | 1.1 | own | one call | Find | `"\\x{DFFF}"` | `"\ufffd"` | `"nil"` | `"3:\ufffd"` |

10 patches, 0 not found or in error

## 01, 10 and 12 again, with patterns for jumps

    bin/check faults -dir faults/engine-6 -engines regolar -jumps -long 30s -only 1

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 46633395 | 30.0 |
| 01-worker-given-back-too-early | yes | 191485 | 0.2 | own-all | 8 goroutines | FindAllStringIndex(-1) | `"[^\\w]*.*=.*"` | `"\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n...` | `"nil"` | `"panic: runtime error: index out of range [2] with length 2"` |
| 10-groups-from-the-start-of-the-text | yes | 2510 | 0.0 | own | one call | FindAllStringIndex(-1) | `"(\|])"` | `"\xed\xa0\x80\u0436\u044f"` | `"[[0 0 ] [1 1 ] [2 2 ] [3 3 ] [5 5 ] [7 7 ] ]"` | `"panic: runtime error: index out of range [1] with length 1"` |
| 12-a-surrogate-is-a-word | yes | 152040 | 0.1 | own | one call | FindAllStringIndex(-1) | `"\\x{D935}"` | `"\ufffd"` | `"nil"` | `"[[0 3 ] ]"` |

3 patches, 0 not found or in error

## Two that need a table that grows

    bin/check faults -dir faults/engine-6 -engines regolar -states -long 200s -only growing

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 263350 | 218.5 |
| 04-growing-forgets-the-state | yes | 16325 | 22.6 | own-tiny | one call | FindAllIndex(3) | `"(?m)(a\|b)*a(a\|b){14}c"` | `"ababbaaababbaabbbbaabbbabababbbabaababbaaaabbbbbbbbaaaababbaabaaabaabaababbb...` | `"[[0 549156 ] ]"` | `"nil"` |
| 05-growing-moves-the-place | yes | 16325 | 22.5 | own-tiny | one call | FindStringSubmatchIndex | `"(?m)(a\|b)*a(a\|b){14}c"` | `"abaabbabaaabbaaaabaaaababaaabaaabaaaabaabaaaaabaaaaabbabaaaaababaaaababaaaaa...` | `"[934 1048 1031 1032 1046 1047 ]"` | `"nil"` |

2 patches, 0 not found or in error

## 07 with ten seeds

    bin/check faults -dir faults/engine-6 -engines regolar -only 07 -cases 20000000 -long 0s -seed 1, and so on to 10

| 07-worker-taken-back-from-another | yes | 72505 | 0.1 | own-evict | not repeated | UnmarshalText | `"(?<x>S\\s)"` | `"\xf0\x80\x81\x93\tS\n\r S\t"` | `"[5 7 5 7 ]"` | `"nil"` |
| 07-worker-taken-back-from-another | yes | 4455 | 0.0 | own-all | not repeated | FindAllSubmatch(-1) | `"(?:(?:(?s:.)\|for)\|(?<x>k(?:\|a)))"` | `"24:00"` | `"[[1:2 nil ] [1:4 nil ] [1:: nil ] [1:0 nil ] [1:0 nil ] ]"` | `"panic: runtime error: index out of range [15] with length 15"` |
| 07-worker-taken-back-from-another | yes | 1408045 | 1.5 | own-tiny | 8 goroutines | Split(3) | `"(((((((((a)))))))))"` | `"b\xf0\x80\x81\xa1aa a"` | `"[5:b\xf0\x80\x81\xa1 0: 2: a ]"` | `"panic: runtime error: index out of range [49] with length 22"` |
| 07-worker-taken-back-from-another | yes | 305375 | 0.8 | own-evict | 8 goroutines | FindAllString(-1) | `"(?im)([ab])([ab])([ab])([ab])([ab])([ab])([ab])([ab])([ab])([ab])([ab])([ab]...` | `"'bBBAbBBBBAaBAAAAabAAbBaABBAbABBbBAbBBbAAbaBBBABAbBBBBBABbAbBBBbbBbBbBBBabaA...` | `"[120:bBBAbBBBBAaBAAAAabAAbBaABBAbABBbBAbBBbAAbaBBBABAbBBBBBABbAbBBBbbBbBbBBB...` | `"panic: runtime error: index out of range [166] with length 9"` |
| 07-worker-taken-back-from-another | yes | 2236865 | 3.1 | own-all | 8 goroutines | UnmarshalText(used) | `"(?i)ab{1,}bc"` | `"bAAaBbBbcAbAbcAbBABbBBcb\n"` | `"[3 9 ]"` | `"panic: runtime error: index out of range [164] with length 7"` |
| 07-worker-taken-back-from-another | crash | 0 | 0.0 | | fatal error: concurrent map read and map write |
| 07-worker-taken-back-from-another | yes | 158435 | 0.2 | own-evict | 8 goroutines | FindStringSubmatchIndex | `"(?:X(.?){7,}Y){3,5}"` | `"X \n_a YXaa\nY_\nYXaa_\nYX\n\nXbYXa\naYY\nXa YXXX_YXaYX_Yab_ YXb_a_YYXabY bY...` | `"[34 72 71 71 ]"` | `"panic: runtime error: index out of range [235] with length 235"` |
| 07-worker-taken-back-from-another | yes | 284045 | 0.3 | own-tiny | not repeated | FindAllSubmatchIndex(1) | `"(?:ABC){1}"` | `"ABCABC"` | `"[[0 3 ] ]"` | `"panic: runtime error: index out of range [7] with length 5"` |
| 07-worker-taken-back-from-another | yes | 12320 | 0.0 | own-evict | not repeated | FindAllString(-1) | `"(\\S+)-([ \\t]*)"` | `"\x00,-\t\x04:\xc0\x80-\t \t\x04\x04\b-"` | `"[4:\x00,-\t 8:\x04:\xc0\x80-\t \t 4:\x04\x04\b- ]"` | `"panic: runtime error: index out of range [156] with length 11"` |
| 07-worker-taken-back-from-another | crash | 0 | 0.0 | | fatal error: concurrent map writes |

## Where check reach had named a gap

    bin/check faults -dir faults/gaps -engines regolar -cases 10000000 -long 30s

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 10385430 | 52.0 |
| 02-too-many-bytes-are-a-character | yes | 99285 | 0.1 | own-all | one call | Expand | `"(?:.(((()))))"` | `"\xe0\x81\xa9"` | `"4:^\xe0,, 1:,"` | `"4:^\xa9,, 1:,"` |
| 03-must-compile-quotes-otherwise | yes | 22605 | 0.0 | own | one call | Copy | `")"` | `""` | `"panic: regexp: Compile(')'): error parsing regexp: unexpected ): ')'"` | `"panic: regexp: Compile(\")\"): error parsing regexp: unexpected ): ')'"` |
| 04-match-loses-the-error | yes | 22605 | 0.0 | own | one call | regexp.Match | `")"` | `""` | `"false39:error parsing regexp: unexpected ): ')'"` | `"false"` |
| 05-unmarshal-clears-the-old | yes | 22605 | 0.0 | own | one call | UnmarshalText(used) | `")"` | `""` | `"error parsing regexp: unexpected ): ')'14:(a\|ab)(c\|bcd)* [1 5 1 2 2 5 ]"` | `"panic: runtime error: invalid memory address or nil pointer dereference"` |
| 06-long-prefix-cut | yes | 6697330 | 12.4 | own | one call |  | `"w\\[KDD<EjmhUZ\\?\\.akp2dF>qmj;2}YWFdYx\\.Ap]hjCPTP\\(n28k\\+3;o&WXqs/gOXdr\...` | `""` | `"String=270:w\\[KDD<EjmhUZ\\?\\.akp2dF>qmj;2}YWFdYx\\.Ap]hjCPTP\\(n28k\\+3;o&...` | `"String=270:w\\[KDD<EjmhUZ\\?\\.akp2dF>qmj;2}YWFdYx\\.Ap]hjCPTP\\(n28k\\+3;o&...` |
| 07-start-at-most-64-KB-back | yes, long texts | 10022080 | 19.4 | own | one call | FindStringSubmatchIndex | `"(?m)(?:(?:B){1}){2,}"` | `"BBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBBB...` | `"[0 65536 ]"` | `"[1 65536 ]"` |
| 08-nested-100-deep | yes | 604390 | 1.0 | own | after 1 calls | FindAllStringIndex(-1) | `"(?s)(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:...` | `"a"` | `"[[0 1 ] ]"` | `"[[0 0 ] [1 1 ] ]"` |
| 09-all-matches-within-32-KB | yes, long texts | 10039130 | 20.6 | own | one call | FindAllStringSubmatch(-1) | `"(?i)a([bc]*)(c*d)"` | `"cbcAc \nb\n\nbB_\naD\nCcCdaCDBb bCc CC Ccd_d\n_CBAbBCb_bcc\n_bBcaCDcbDBCcaaC...` | `"[[2:aD 0: 1:D ] [3:aCD 1:C 1:D ] [3:aCD 1:C 1:D ] [2:AD 0: 1:D ] [2:AD 0: 1:...` | `"[[2:aD 0: 1:D ] [3:aCD 1:C 1:D ] [3:aCD 1:C 1:D ] [2:AD 0: 1:D ] [2:AD 0: 1:...` |
| 10-match-kept-in-the-worker | yes | 52995 | 0.1 | own-all | 8 goroutines | FindAllStringIndex(1) | `"\\Db"` | `"\x19b/\xc0\x80."` | `"[[0 2 ] ]"` | `"[[6 8 ] ]"` |
| 11-results-share-an-array | yes | 2740 | 0.0 | own | one call | FindAll(kept) | `""` | `"\x9f\xbfA"` | `"true[0 0 ] [0 0 ] [0 0 ] [0 0 ] [[0 0 ] [1 1 ] [2 2 ] [3 3 ] ] [[0 0 ] [1 1 ...` | `"true[0 0 ] [0 0 ] [0 0 ] [0 0 ] [[0 0 ] [1 1 ] [2 2 ] [-7 -7 ] ] [[0 0 ] [1 ...` |
| 12-too-many-patterns | yes | 8336265 | 17.2 | own | its batch | MatchString | `"((?:(?:set){0,1})*?)"` | `"the quick brown fox, the quick brownta\ufffdesetset "` | `"true"` | `"panic: assignment to entry in nil map"` |

11 patches, 0 not found or in error

## Large patterns

    bin/check faults -dir faults/large -engines regolar -large -long 60s

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 48345 | 92.1 |
| 01-recent-class-in-a-byte | yes | 850 | 0.6 | own | after 1 calls | FindStringIndex | `"(?m)[\\x{2E}-\\x{30}][\\x{1F4A5}-\\x{1F4A9}]*[\\x{1F346}-\\x{1F347}]+[\\x{CB...` | `"0\U0001f4a9\U0001f346\u00ce\u0177\u0179\u015f\u019d\u044b\U0001f315\u0175\u5...` | `"[0 418 ]"` | `"nil"` |
| 02-classes-not-numbered-again | yes | 255 | 0.1 | own | after 0 calls | FindString | `"(a)(?:a\|ab){1,257}"` | `"aabbbabbaababbabaababbababbaabbababababababbaabbbababaababaabbabababbabbabab...` | `"2:aa"` | `"0:"` |
| 03-first-64-threads | yes | 10255 | 7.6 | own-all | one call | FindAllStringSubmatchIndex(3) | `"(.*\u4ee1\|[^b]+([^b])[^ ]([^b])[^b]\u4ea3\|[^ ]*.[^ ]([^b])([^b])[^ ].+.*[^ ]...` | `"\xbb\x91\xa2\u4ef7\u4e75\u4ef5\u4ec3\u4e66"` | `"[[0 18 0 18 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 1 2 6 9 ] ]"` | `"nil"` |
| 04-names-in-16-bits | yes | 49235 | 93.7 | own-all | one call | FindStringIndex | `"[\\x{1F308}-\\x{1F313}][\\x{112}-\\x{121}][\\x{47}-\\x{4A}][\\x{1F582}-\\x{1...` | `"\U0001f30b\u011bJ\U0001f586\u0116\u0117\u5560\u5511\u0169\u0169\u016a\U0001f...` | `"[0 5053 ]"` | `"nil"` |
| 05-at-most-1000-threads | yes | 1530 | 3.5 | own-tiny | one call | FindAllSubmatch(1) | `"(?s)[ac](?:[ab]c?){999,}?(?:\\b\|a){999,}\\b"` | `"bbacacbcbbcbcabcbaacbcbabbacbbbcbcaabcbbcbcabcaacabcabbcbcbcacbacacacabcbcba...` | `"[[1187:cacbcbbcbcabcbaacbcbabbacbbbcbcaabcbbcbcabcaacabcabbcbcbcacbacacacabc...` | `"nil"` |
| 06-ends-in-16-bits | no | 50620 | 90.9 |
| 07-hash-stops-growing | hang | 0 | 0.0 | | own-all ran for more than 20s: FindStringSubmatchIndex of "id=(abbaabbbbbbaaaabaabaabbabaabbabbbabaaaabbaabaaaabbaabbbabaaabbabbbbabaaabababbbbabbabbbabbbabbabbbaaaaababaabbabbbaabaababbbaabbbabbaaaaaabbbbbbaaaaaaabababbbababaaaaaabbbbbabbabbbbbabbbbbabbbababaabaaaaaabaabbabbbaababaababbbbbabbaaaaabbaaaaabababababbaababbbababbaabababaaaaabbbbbababbbaabbbaba"... (8180 bytes), perl, on "d\nbid=abbaabbbbbbaaaabaabaabbabaabbabbbabaaaabbaabaaaabbaabbbabaaabbabbbbabaaabababbbbabbabbbabbbabbabbbaaaaababaabbabbbaabaababbbaabbbabbaaaaaabbbbbbaaaaaaabababbbababaaaaaabbbbbabbabbbbbabbbbbabbbababaabaaaaaabaabbabbbaababaababbbbbabbaaaaabbaaaaabababababbaababbxbababbaabababaaaaabbbbbababbbaabbb"... (24539 bytes): check run -large -engines own-all -seed 1 -first 1 -batches 1 -workers 1 |

7 patches, 1 not found or in error

## 06, which needs long texts

    bin/check faults -dir faults/large -engines regolar -long 60s -only 06

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 60700750 | 147.3 |
| 06-ends-in-16-bits | yes, long texts | 60061170 | 89.2 | own | its batch | FindAll(1) | `"(?m)(c\|b)?a.{18}\\n"` | `"acaaaaaaaaaccbaaabadcaca_baabaaddaa caacbaab_aabaca_abcabaaaac_acaa a _aaaba...` | `"[21:baaacaaac__aaa a bb_\n ]"` | `"[20:acccbacca  baaaaadb\n ]"` |

1 patches, 0 not found or in error

## 07, which needs many states

    bin/check faults -dir faults/large -engines regolar -states -long 60s -only hash

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 70415 | 62.5 |
| 07-hash-stops-growing | hang | 0 | 0.0 | | own ran for more than 20s: FindStringSubmatchIndex of "(?m)(a|b)*a(a|b){14}c", perl, on "bbbbabbbbbababbbabbbaababaaabbaaababbbaaababaabbaaabbbbaabababbaaabbaaaaaabbababaabbbaabbbbbbbbbabbababbbababbbbaababbbbbaaabbabbaaaaaabbaaabbabbabbabbaabaaabbababbabbaaababbbbbaaaaaaaabbbaabaaaaababbbbabbbbbbaabbabbabbabbabaabbbabbabbabbabaababbbbaaabbbabaaabbbababbbbbbbabbbabbabaababaababbabbabaaa"... (2097152 bytes): check run -states -engines own -seed 1 -first 9 -batches 1 -workers 1 |

1 patches, 0 not found or in error

## Only time or memory, and two patches that change nothing (00 and 99)

    bin/check faults -dir faults/large/cost -cost -long 3m

| Mistake | Found | Cases | What showed it |
|---|---|---|---|
| 00-nothing | no | 460 |
| 01-threads-not-counted | yes | 660 | case 547: 12.729675ms in Go, 12.94776ms with own, 1.0 times as long; 919068 and 14324848 bytes allocated |
| 02-places-for-bytes | yes | 660 | case 526: 1.253062ms in Go, 12.0873ms with own, 9.6 times as long; 1172327 and 4198065 bytes allocated |
| 03-state-by-search | yes | 660 | case 508: 898.132µs in Go, 9.533694ms with own, 10.6 times as long; 658145 and 1459544 bytes allocated |
| 04-ranges-from-the-first | yes | 260 | case 27: 1.196882ms in Go, 32.967042ms with own, 27.5 times as long; 1231103 and 2295544 bytes allocated |
| 05-never-gives-up | yes | 260 | case 138: 26.138µs in Go, 1.017128ms with own, 38.9 times as long; 32 and 32 bytes allocated |
| 99-nothing | no | 660 |

Without a mistake 2 of 660 cases are over the line.

7 patches, 2 not found or in error

## CL 848107

    bin/check faults -dir faults/dfa -engines cl848107

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 61607828 | 320.1 |
| 100-reverse-fixed-width | yes | 116432 | 0.1 | dfa-all | one call | FindAllStringSubmatchIndex(-1) | `"((?i:K))"` | `"\u212a"` | `"[[0 3 0 3 ] ]"` | `"nil"` |
| 101-utf8-two-byte-runes | yes | 29996 | 0.0 | dfa | one call | ReplaceAll(x) | `"(((?:(\|()))){2}a)"` | `"\xc3a"` | `"2:\xc3x"` | `"2:\xc3a"` |
| 102-pool-shared-machines | yes | 65072 | 0.3 | dfa | its batch | Split(2) | `"(?:(?:(?:(?:a*)\|a))$)$"` | `"aaa"` | `"[0: 0: ]"` | `"[3:aaa ]"` |
| 91-reset-reuse-states | yes | 444 | 0.0 | dfa-tiny | after 2 calls | FindIndex | `"^(?:((?:(ab))a(?:Y\|N))).*"` | `"abaNa\x80"` | `"[0 6 ]"` | `"[0 5 ]"` |
| 92-clear-during-search | yes | 19824864 | 43.1 | dfa-tiny | after 1 calls | FindStringSubmatchIndex | `"((ab)+?)((ab)*)\\B\\B"` | `"brown fox, the quick brown fox, the quick brown fox, the quick brown fox, th...` | `"[4090 4096 4090 4092 4090 4092 4092 4096 4094 4096 ]"` | `"[4099 4101 4099 4101 4099 4101 4101 4101 -1 -1 ]"` |
| 93-reset-insts-arena | yes | 6160 | 0.0 | dfa-tiny | after 5 calls | FindString | `"(\\S+) (\\S+)"` | `"\b \x05"` | `"3:\b \x05"` | `"0:"` |
| 94-key-thread-set | yes | 282576 | 0.7 | dfa | one call | FindAllIndex(3) | `"(c)?[ac](a)"` | `"caaaaa"` | `"[[0 3 ] [3 5 ] ]"` | `"[[0 3 ] [4 6 ] ]"` |
| 95-key-earliest | yes | 6160 | 0.0 | dfa | after 1 calls | FindAllIndex(3) | `"(\\S+) (\\S+)"` | `"\x01 \x06\x0f"` | `"[[0 4 ] ]"` | `"[[0 3 ] ]"` |
| 96-fallback-resume-start | yes | 2192 | 0.0 | dfa-tiny | after 3 calls | FindAllIndex(-1) | `"(?m)(?:\U0001f600b(?U:\u1e60))*"` | `"\xa0\U0001f600b\u1e60\n"` | `"[[0 0 ] [1 9 ] [10 10 ] ]"` | `"[[0 0 ] [9 9 ] [10 10 ] ]"` |
| 97-groups-short-text | yes | 5104604 | 12.6 | dfa | one call | FindStringSubmatchIndex | `"((?:(?:baz){2,}a\|(?:baz){2,}(?i:(?:\\B){1,3}?)))"` | `" b b b b b b b b b b b b b b b b b b b b b b b b b b b b b b b b b b b b b b...` | `"[10435 10450 10435 10450 ]"` | `"[10435 10447 10435 10447 ]"` |
| 98-start-shared-context | yes | 60708 | 0.1 | dfa | one call | ReplaceAllString(x) | `"(((\|())\\b){1})"` | `"a"` | `"3:xax"` | `"2:xa"` |
| 99-context-when-needed | yes | 1748 | 0.0 | dfa | one call | ReplaceAllFunc(changing) | `"()([^0])((?m:^)\u00df)(b{2})"` | `"\n\u00dfbb"` | `"5:_____"` | `"5:\n\u00dfbb"` |

12 patches, 0 not found or in error

## Go's own code, the first set

    bin/check faults 

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 61322900 | 283.4 |
| 01-lost-match-alternate-min-sentinel | yes | 4960 | 0.0 | auto | one call | FindAllStringSubmatchIndex(-1) | `"()((())\|(A))"` | `""` | `"[[0 0 0 0 0 0 0 0 0 0 -1 -1 ] ]"` | `"nil"` |
| 02-lost-match-backtrack-skip-prefix | yes | 395830 | 0.8 | auto | one call | Expand | `"(((?:a{2})(?:B\|\u212a[k-s])){2})"` | `"aaaaaBaa\u212am"` | `"21:^aaBaa\u212am,aaBaa\u212am, 7:aa\u212am,"` | `""` |
| 03-lost-match-rune-class-last-range | yes | 7145 | 0.0 | auto | one call | FindAll(-1) | `"((($))\|(\\pL))"` | `"I"` | `"[1:I ]"` | `"[0: ]"` |
| 04-lost-match-nfa-prefix-search-from-next | yes | 3850 | 0.0 | nfa | one call | FindAllIndex(1) | `"(?:c()\|c())"` | `"c"` | `"[[0 1 ] ]"` | `"nil"` |
| 05-lost-match-onepass-multiline-end | yes | 4852760 | 10.1 | auto | one call |  | `"(?m)\\A(?:n)$"` | `""` | `"String=12:(?m)\\A(?:n)$ NumSubexp=0 SubexpNames=[0: ] SubexpIndex=-1 -1 -1 L...` | `"String=12:(?m)\\A(?:n)$ NumSubexp=0 SubexpNames=[0: ] SubexpIndex=-1 -1 -1 L...` |
| 06-position-factor-variable-repeat | yes | 494640 | 0.9 | auto | one call |  | `"(?:b{1,3}?(())\|b{1,3}?)"` | `""` | `"String=23:(?:b{1,3}?(())\|b{1,3}?) NumSubexp=2 SubexpNames=[0: 0: 0: ] Subexp...` | `"String=23:(?:b{1,3}?(())\|b{1,3}?) NumSubexp=2 SubexpNames=[0: 0: 0: ] Subexp...` |
| 07-position-start-before-prefix-skip | yes | 3850 | 0.0 | auto | one call | Find | `"(?:c()\|c())"` | `"\xdfc"` | `"1:c"` | `"2:\xdfc"` |
| 08-position-alternate-nullable | yes | 624405 | 1.4 | auto | one call | FindAllSubmatch(-1) | `"(((([)]))\|)*)"` | `""` | `"[[0: 0: 0: nil nil ] ]"` | `"[[0: 0: nil nil nil ] ]"` |
| 09-position-simplify-mixed-greedy | yes | 760190 | 1.5 | auto | one call | FindStringSubmatchIndex | `"(?:(?:(?:((?:((()))){1})){0,1}){1})??"` | `""` | `"[0 0 -1 -1 -1 -1 -1 -1 -1 -1 ]"` | `"[0 0 0 0 0 0 0 0 0 0 ]"` |
| 10-position-repeat-inner-greedy | yes | 4925 | 0.0 | auto | one call | FindAllString(-1) | `"(?i:\u00e9){1,3}?"` | `"\u00c9\u00c9"` | `"[2:\u00c9 2:\u00c9 ]"` | `"[4:\u00c9\u00c9 ]"` |
| 11-capture-nfa-reuse-thread-in-capture | yes | 555 | 0.0 | auto | one call | FindReaderSubmatchIndex | `"(?:(((b)\|N)))"` | `"N"` | `"[0 1 0 1 0 1 -1 -1 ]"` | `"[0 1 0 -1 0 -1 -1 -1 ]"` |
| 12-capture-backtrack-no-restore-unset | yes | 2185 | 0.0 | auto | one call | FindAllStringSubmatch(1) | `"(A)\|"` | `""` | `"[[0: 0: ] ]"` | `"panic: runtime error: slice bounds out of range [:-1]"` |
| 13-capture-expand-leading-zero | yes | 20890 | 0.0 | auto | one call | ReplaceAll(${01}) | `"(?:((?<x>([^a]){2})))"` | `"\x98\x80"` | `"nil"` | `"2:\x98\x80"` |
| 14-capture-onepass-prefix-skips-capture | yes | 10995 | 0.0 | auto | one call |  | `"(?:^())"` | `""` | `"String=7:(?:^()) NumSubexp=1 SubexpNames=[0: 0: ] SubexpIndex=-1 -1 -1 Liter...` | `"String=7:(?:^()) NumSubexp=1 SubexpNames=[0: 0: ] SubexpIndex=-1 -1 -1 Liter...` |
| 15-capture-expand-first-name-only | yes | 1150150 | 1.3 | auto | one call | Expand | `"(?:(((?<x>)\|(?<x>b))))"` | `"b"` | `"5:^b,b, 3:b,b"` | `"5:^b,b, 2:b,"` |
| 16-empty-replace-empty-at-start | yes | 2185 | 0.0 | auto | one call | ReplaceAllStringFunc(panicking) | `"()()(())(())"` | `"b"` | `"at the second match: true[0 0 ] [0 0 ] [0 0 0 0 0 0 0 0 0 0 0 0 0 0 ]"` | `"1:b <nil>true[0 0 ] [0 0 ] [0 0 0 0 0 0 0 0 0 0 0 0 0 0 ]"` |
| 17-empty-nfa-stop-at-end | yes | 10440 | 0.0 | auto | one call | FindReaderIndex(broken) | `"((($))\|(A))"` | `"V"` | `"[1 1 ]"` | `"nil"` |
| 18-empty-limit-counts-rejected | yes | 4405 | 0.0 | auto | one call | FindAllIndex(3) | `"(?:\U0001f600)*"` | `"a\U0001f600b"` | `"[[0 0 ] [1 5 ] [6 6 ] ]"` | `"[[0 0 ] [1 5 ] ]"` |
| 19-empty-submatch-empty-is-nil | yes | 2185 | 0.0 | auto | one call | FindSubmatch | `""` | `""` | `"[0: ]"` | `"[nil ]"` |
| 20-empty-split-one-fewer-match | yes | 2740 | 0.0 | auto | one call | Split(2) | `"(())"` | `"\x80b"` | `"[1:\x80 1:b ]"` | `"[2:\x80b ]"` |
| 21-utf8-bytes-empty-match-width | yes | 2740 | 0.0 | auto | one call | FindAllSubmatch(-1) | `"(())"` | `"\x80"` | `"[[0: 0: 0: ] [0: 0: 0: ] ]"` | `"[[0: 0: 0: ] ]"` |
| 22-utf8-reader-width-from-rune | yes | 1110 | 0.0 | auto | one call | FindReaderSubmatchIndex | `"(?:((())))."` | `"\x80"` | `"[0 1 0 0 0 0 0 0 ]"` | `"[0 3 0 0 0 0 0 0 ]"` |
| 23-utf8-onepass-prefix-replacement-char | yes | 840870 | 1.0 | auto | one call |  | `"\\A\\x{FFFD}"` | `""` | `"String=10:\\A\\x{FFFD} NumSubexp=0 SubexpNames=[0: ] SubexpIndex=-1 -1 -1 Li...` | `"String=10:\\A\\x{FFFD} NumSubexp=0 SubexpNames=[0: ] SubexpIndex=-1 -1 -1 Li...` |
| 24-utf8-extract-ascii-name | yes | 2740 | 0.0 | auto | one call | ReplaceAll(0é$1٣9}) | `""` | `""` | `"4:0\u00e9}"` | `"7:0\u00e9\u06639}"` |
| 25-utf8-backtrack-step-one-byte | yes | 136625 | 0.1 | auto | one call | FindAllString(1) | `"(}\|[\\x{A0D}-\\x{3A7C3}].((((())))){0})"` | `"\u00df\x9f"` | `"nil"` | `"[2:\x9f\x9f ]"` |
| 26-case-min-fold-to-upper | yes | 373270 | 0.5 | auto | one call | ReplaceAllStringFunc(searching) | `"(?i)(?:(,}\|(\u212a){1}))"` | `"K"` | `"true[0 1 ] [0 1 ] [0 1 0 1 0 1 ] [[0 1 ] ] true3:<K>"` | `"1:K"` |
| 27-case-onepass-single-fold | yes | 1897710 | 3.4 | auto | one call | Expand | `"(?i)^(\u03b9(\u03c2)?)$"` | `"\u1fbe"` | `"9:^\u1fbe,\u1fbe, 1:,"` | `""` |
| 28-case-range-has-both-cases | yes | 456260 | 0.6 | auto | one call | FindAllStringSubmatchIndex(2) | `"(?i)[\\x{F}-\\x{1E6}]{0,}"` | `"\u0288"` | `"[[0 2 ] ]"` | `"[[0 0 ] [2 2 ] ]"` |
| 29-case-ascii-fold-by-bit | yes | 23160 | 0.0 | auto | one call | FindAll(kept) | `"(?i)(s)"` | `"\u017f"` | `"falsenil nil nil [0 2 0 2 ] [[0 2 ] ] [[0 2 0 2 ] ]"` | `"falsenil nil nil nil nil nil"` |
| 30-case-fold-flag-from-upper-lower | yes | 31390 | 0.1 | auto | one call | FindAllIndex(-1) | `"(?i)(\u00df)"` | `"\u1e9e"` | `"[[0 3 ] ]"` | `"nil"` |
| 31-boundary-simplify-repeated-assertion | yes | 210670 | 0.2 | auto | one call |  | `"^b(?:^)*$"` | `""` | `"String=9:^b(?:^)*$ NumSubexp=0 SubexpNames=[0: ] SubexpIndex=-1 -1 -1 Litera...` | `"String=9:^b(?:^)*$ NumSubexp=0 SubexpNames=[0: ] SubexpIndex=-1 -1 -1 Litera...` |
| 32-boundary-nfa-multiline-anchored | yes | 9365 | 0.0 | nfa | one call | Find | `"(?m:^(\\S))"` | `"\n-"` | `"1:-"` | `"nil"` |
| 33-boundary-lazy-flag-sign-extension | yes | 2185 | 0.0 | auto | one call | FindAllStringSubmatchIndex(3) | `"(A)\|(\\A)"` | `"b"` | `"[[0 0 -1 -1 0 0 ] ]"` | `"[[0 0 -1 -1 0 0 ] [1 1 -1 -1 1 1 ] ]"` |
| 34-boundary-onepass-flag-from-prefix-rune | yes | 1136290 | 1.3 | auto | one call | FindAll(kept) | `"^xx\U0001f600\\B\u03c2"` | `"xx\U0001f600\u03c2"` | `"falsenil nil nil [0 8 ] [[0 8 ] ] [[0 8 ] ]"` | `"falsenil nil nil nil nil nil"` |
| 35-boundary-nfa-flag-at-later-start | yes | 2185 | 0.0 | nfa | one call | FindAllStringSubmatchIndex(3) | `"(A)\|(\\A)"` | `"b"` | `"[[0 0 -1 -1 0 0 ] ]"` | `"[[0 0 -1 -1 0 0 ] [1 1 -1 -1 1 1 ] ]"` |
| 36-longest-nfa-drop-same-start | yes | 7735 | 0.0 | auto | one call | FindReaderIndex(broken) | `"(?:c(?:\\x{7FF})\|(){0})"` | `"c\u07ff"` | `"[0 3 ]"` | `"[0 0 ]"` |
| 37-longest-nfa-keep-later-start | yes | 3295 | 0.0 | auto | one call | FindReaderIndex(searching) | `"[^F]"` | `"\xbf\xbf"` | `"[0 1 ]"` | `"[1 2 ]"` |
| 38-longest-backtrack-empty-at-zero | yes | 45170 | 0.0 | auto | one call | FindAllStringIndex(-1) | `"(?:((())))"` | `"b"` | `"[[0 0 ] [1 1 ] ]"` | `"[[1 1 ] ]"` |
| 39-longest-backtrack-prune-behind-match | yes | 13215 | 0.0 | auto | one call | FindAllIndex(2) | `"(=(\\x{27}[^}]\\x{27}\|[^>]*))"` | `"='\x14'3"` | `"[[0 5 ] ]"` | `"[[0 4 ] ]"` |
| 40-longest-must-compile-posix-helper | yes | 414070 | 0.6 | auto | one call | MustCompilePOSIX | `"((\|b))"` | `"b"` | `"[0 1 0 1 0 1 ]"` | `"[0 0 0 0 0 0 ]"` |
| 41-state-backtrack-stale-captures | yes | 2185 | 0.0 | auto | after 0 calls | FindAllStringSubmatchIndex(3) | `"(($))\|(\\A)"` | `"b"` | `"[[0 0 -1 -1 -1 -1 0 0 ] [1 1 1 1 1 1 -1 -1 ] ]"` | `"[[0 0 -1 -1 -1 -1 0 0 ] [1 1 1 1 1 1 0 0 ] ]"` |
| 42-state-visited-not-cleared-on-exit | yes | 1110 | 0.0 | auto | its batch | FindAllIndex(3) | `"^(?:((?:(ab))a(?:Y\|N))).*"` | `"abaNabaYOOXM"` | `"[[0 12 ] ]"` | `"nil"` |
| 43-state-reader-position-kept | yes | 1110 | 0.0 | auto | after 1 calls | FindReaderIndex | `"}"` | `"}"` | `"[0 1 ]"` | `"nil"` |
| 44-state-nfa-queue-left-after-match | yes | 555 | 0.0 | nfa | after 1 calls | FindStringSubmatchIndex | `"((()))"` | `""` | `"[0 0 0 0 0 0 0 0 ]"` | `"panic: runtime error: index out of range [11] with length 9"` |
| 45-state-nfa-stale-longest | yes | 47390 | 0.0 | auto | after 1 calls | FindReaderIndex | `".*?"` | `"b"` | `"[0 1 ]"` | `"[0 0 ]"` |
| 46-shared-onepass-captures-in-regexp | yes | 83710 | 0.1 | auto | 8 goroutines | FindAll(kept) | `"^(?:(?:(?:$)\|\\n))$"` | `"\n"` | `"true[0 1 ] [0 1 ] [0 1 ] [0 1 ] [[0 1 ] ] [[0 1 ] ]"` | `"true[0 1 ] [-1 -1 ] [-1 -1 ] [-1 -1 ] [[0 1 ] ] [[0 1 ] ]"` |
| 47-shared-visited-global | yes | 8775 | 0.0 | tiny | its batch | ReplaceAllStringFunc(panicking) | `"(?m)([^\\x{7055}-\\x{830C}])(\\A)?((?m:^))(\u00df)(b{2})(\u00e9)(\\x{D7FF})?...` | `"b"` | `"at the second match: true[0 0 ] [0 0 ] [0 0 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1...` | `"at the second match: true[0 0 ] [0 0 ] [0 0 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1...` |
| 48-shared-find-buffer-in-regexp | yes | 20890 | 0.1 | backtrack | 8 goroutines | FindString | `"(?s)foo(k\|s)"` | `"kfook"` | `"4:fook"` | `"panic: runtime error: slice bounds out of range [:186] with length 5"` |
| 49-shared-last-rune-cache-in-inst | yes | 2381095 | 5.4 | auto | 8 goroutines | FindAllString(-1) | `"(?i)a{0}(a*)\\PL"` | `"A\xf0\x9e\xb9\xed\xa0\x80\x93AA\u12bfz"` | `"[2:A\xf0 1:\x9e 1:\xb9 1:\xed 1:\xa0 1:\x80 1:\x93 5:AA\u12bf ]"` | `"[2:A\xf0 1:\xb9 1:\xed 1:\xa0 1:\x80 1:\x93 5:AA\u12bf ]"` |
| 50-shared-sparse-set-in-regexp | yes | 2314550 | 4.5 | nfa | 8 goroutines | FindStringSubmatchIndex | `"X(.?){1,8}Y"` | `"\n XX\x7fXYb"` | `"[2 7 6 6 ]"` | `"panic: runtime error: slice bounds out of range [:129] with capacity 128"` |
| known-rust-reverse-suffix | yes | 108640 | 0.3 | nfa | one call | FindAllIndex(-1) | `"\na{2}\|a"` | `"\naa"` | `"[[0 3 ] ]"` | `"[[1 2 ] [2 3 ] ]"` |

| Published fault | Engine | Its example | Found by itself | Cases | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|
| A letter whose other case is longer (k) | grafana | wrong: `"nil"` | yes, one call | 63831 | FindAll(-1) | `"(?i:(K))"` | `"\u212a"` | `"[3:\u212a ]"` | `"nil"` |
| The same, with the long s | grafana | wrong: `"nil"` | yes, one call | 35892 | FindAllStringIndex(1) | `"(?i)S"` | `"\u017f"` | `"[[0 2 ] ]"` | `"nil"` |
| Wrong choice in a long list | grafana | wrong: `"[0 2 ]"` | yes, one call | 2868389 | FindAllStringSubmatchIndex(-1) | `"d\|ad\|c\|kk\|k\|dk\|f\|bk\|s\|ks\|k\|kk\|s\|ld\|c\|ds\|s\|sc\|bd\|cs\|b\|ke\|ba"` | `"bk"` | `"[[0 2 ] ]"` | `"[[0 1 ] [1 2 ] ]"` |
| A word in a list is missed | coregex | wrong: `"false"` | yes, after 1 calls | 15153453 | MatchString | `"\\b(?:mask\|baz\|panic\|ab)\\b"` | `"c baz"` | `"true"` | `"false"` |

51 patches, 0 not found or in error

## Go's own code, the second set

    bin/check faults -dir faults/second

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 61126950 | 291.6 |
| 51-lost-match-onepass-touching-ranges | yes | 5477560 | 12.6 | auto | one call | FindAllIndex(3) | `"^((((()\|(2[8]))-((0[1-9])))\|((3())\|((2\|30)(()))))-((20[0-9][0-9])))$"` | `"28-03-2035"` | `"[[0 10 ] ]"` | `"nil"` |
| 52-lost-match-dot-or-class-newline | yes | 3825935 | 6.8 | auto | one call | FindAllString(-1) | `"(?:()(?:((?:[^}]\|.))){0,})"` | `"\n"` | `"[1:\n ]"` | `"[0: 0: ]"` |
| 53-position-simplify-nested-repeat | yes | 759635 | 1.0 | auto | one call | FindAll(-1) | `"(?:(?:b{3}){0,2}(?:((()))))"` | `"b"` | `"[0: 0: ]"` | `"[1:b ]"` |
| 54-position-compile-keeps-last-empty | yes | 2119740 | 3.9 | auto | one call | FindAllIndex(3) | `"(?i)a\|ab\|a"` | `"AB"` | `"[[0 1 ] ]"` | `"[[0 2 ] ]"` |
| 55-capture-replace-one-digit-group | yes | 4621395 | 7.8 | auto | one call | ReplaceAllString($12 $999999999}$10}) | `"([b])()([b])([a])([b])([b])([b])([a])([b])([b])"` | `"bbabbbabb"` | `"4: }b}"` | `"3: }}"` |
| 56-capture-simplify-drops-early-captures | yes | 83710 | 0.1 | auto | one call | FindAllStringSubmatchIndex(2) | `"(()d\|){2}"` | `"d"` | `"[[0 1 1 1 0 0 ] ]"` | `"[[0 1 1 1 -1 -1 ] ]"` |
| 57-empty-replace-step-old-width | yes | 390870 | 0.6 | auto | one call | ReplaceAll(x) | `"(?m:$)"` | `"\u00e9\n"` | `"5:\u00e9x\nx"` | `"4:\u00e9x"` |
| 58-empty-star-drops-empty-branch | yes | 607265 | 1.1 | auto | one call | FindAllIndex(1) | `"(?:(?i:\u03a6)(?:(?:(?:\|a))*))"` | `"\u03d5a"` | `"[[0 2 ] ]"` | `"[[0 3 ] ]"` |
| 59-utf8-string-two-byte-fast-path | yes | 4405 | 0.0 | auto | one call | ReplaceAllString($999999999 $$1) | `"[^F]"` | `"\xc2\xf0"` | `"6: $1 $1"` | `"3: $1"` |
| 60-utf8-class-min-length | yes | 3295 | 0.0 | auto | one call | ReplaceAllStringFunc(searching) | `"[^\\0-\\x7F]"` | `"\xf0"` | `"true[0 1 ] [0 1 ] [0 1 ] [[0 1 ] ] true3:<\xf0>"` | `"1:\xf0"` |
| 61-case-factor-ignores-fold-flag | yes | 348680 | 0.5 | auto | one call |  | `"(?:A\|(?i:A(((())))))"` | `""` | `"String=20:(?:A\|(?i:A(((()))))) NumSubexp=4 SubexpNames=[0: 0: 0: 0: 0: ] Sub...` | `"String=20:(?:A\|(?i:A(((()))))) NumSubexp=4 SubexpNames=[0: 0: 0: 0: 0: ] Sub...` |
| 62-case-backtrack-three-form-fold | yes | 1831350 | 3.9 | auto | one call | FindAll(1) | `"(?i)((\u1c85()))"` | `"\u1c84"` | `"[3:\u1c84 ]"` | `"nil"` |
| 63-boundary-word-table-truncates | yes | 25935 | 0.0 | auto | one call | FindAll(1) | `"(?i)\\b(baz)\\b"` | `"\u6771BAZ"` | `"[3:BAZ ]"` | `"nil"` |
| 64-boundary-find-all-cuts-context | yes | 2185 | 0.0 | auto | one call | FindAllStringSubmatchIndex(3) | `"(A)\|(\\A)"` | `"b"` | `"[[0 0 -1 -1 0 0 ] ]"` | `"[[0 0 -1 -1 0 0 ] [1 1 -1 -1 1 1 ] ]"` |
| 65-longest-drop-lazy-tail | yes | 372715 | 0.5 | auto | one call |  | `"(?:(){1,3}?)"` | `""` | `"String=12:(?:(){1,3}?) NumSubexp=1 SubexpNames=[0: 0: ] SubexpIndex=-1 -1 -1...` | `"String=12:(?:(){1,3}?) NumSubexp=1 SubexpNames=[0: 0: ] SubexpIndex=-1 -1 -1...` |
| 66-longest-nfa-moves-end-only | yes | 13215 | 0.0 | nfa | one call | FindAllStringSubmatch(-1) | `"/?(\\w)(())\|"` | `"Q"` | `"[[1:Q 1:Q 0: 0: ] ]"` | `"[[1:Q 0: 0: 0: ] ]"` |
| 67-state-backtrack-jobs-left | yes | 1110 | 0.0 | auto | after 1 calls | Expand | `"(?:((Y\|N)))"` | `"\xa1"` | `""` | `"panic: runtime error: index out of range [11] with length 7"` |
| 68-state-ascii-flag-kept | yes | 3295 | 0.0 | auto | after 1 calls | FindAllSubmatch(1) | `"[^F]"` | `"\u009d"` | `"[[2:\u009d ] ]"` | `"[[1:\xc2 ] ]"` |
| 69-shared-replace-buffer-in-regexp | yes | 34165 | 0.0 | auto | 8 goroutines | ReplaceAllString(<$0>) | `"\\Db"` | `"\xf4\x8f\xbe/\n\x00\x18bb0"` | `"12:\xf4\x8f\xbe/\n\x00<\x18b>b0"` | `"12:\xf4/\xc0\x80.\x00<\x18b>b0"` |
| 70-shared-nfa-flag-in-regexp | yes | 5515 | 0.0 | nfa | one call | FindReaderIndex(searching) | `"(?:((?:$))\|(\\\|))"` | `"7Y"` | `"[2 2 ]"` | `"[1 1 ]"` |

20 patches, 0 not found or in error

## Go's own code, the third set

    bin/check faults -dir faults/third

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 61172730 | 310.2 |
| 71-lost-match-common-prefix-fallback | yes | 2882675 | 5.0 | backtrack | one call | FindAllStringIndex(-1) | `"a[ab]bba[b]"` | `"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa...` | `"[[1024 1030 ] ]"` | `"nil"` |
| 72-lost-match-first-byte-set-ends-only | yes | 248545 | 0.3 | auto | one call | FindAllStringSubmatchIndex(1) | `"[}-\\x{B60}]A\\x{FFFD}"` | `"\u0373A\xef"` | `"[[0 4 ] ]"` | `"nil"` |
| 73-position-nfa-first-window | yes | 6898190 | 13.2 | auto | one call | ReplaceAllFunc(changing) | `"(?im)(\u00df)([a-c])\|(\u212b)((?m:$))?(bar)(\\b)(b??)(b??)(S)\|(a{1,3}?)\|"` | `"Cbbbd BbABCBBaS\u00dfA'Cbbbd BbABCBBaS\u00dfA'Cbbbd BbABCBBaS\u00dfA'Cbbbd B...` | `"5826:Cbbbd Bb_BCBB_S___'Cbbbd Bb_BCBB_S___'Cbbbd Bb_BCBB_S___'Cbbbd Bb_BCBB_...` | `"5826:Cbbbd Bb_BCBB_S___'Cbbbd Bb_BCBB_S___'Cbbbd Bb_BCBB_S___'Cbbbd Bb_BCBB_...` |
| 74-position-submatch-index-arena | yes | 1961680 | 3.9 | auto | one call | FindAllStringSubmatchIndex(-1) | `"()((((((((((((((((((((((((((((((((((((((((((((((((((((((((((((((((((((((((((...` | `"AAaBbbaAAAaAAaAAaaAAA"` | `"[[0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 ...` | `"[[21 21 21 21 21 21 21 21 21 21 21 21 21 21 21 21 21 21 21 21 21 21 21 21 21...` |
| 75-capture-groups-in-second-pass | yes, long texts | 60065390 | 149.9 | auto | one call | FindStringSubmatchIndex | `"(.*)*$\|\u00e9t\u00e9"` | `"atab\u00e9b\n\n\nbbt\n\u00e9 a\u00e9b\u00e9t__  __\nb_t \u00e9 _\n_t\na\n_ t...` | `"[163 168 -1 -1 ]"` | `"[163 168 163 168 ]"` |
| 76-capture-onepass-group-set-once | yes | 121740 | 0.2 | auto | one call | FindStringSubmatchIndex | `"^\"((?:[^\"])\|b)*\\z"` | `"\"\xf0\x80"` | `"[0 3 2 3 ]"` | `"[0 3 1 2 ]"` |
| 77-empty-empty-text-shortcut | yes | 83055 | 0.2 | auto | one call | ReplaceAllStringFunc(searching) | `"((\\b){1})"` | `""` | `"0:"` | `"true[0 0 ] [0 0 ] nil [[0 0 ] ] true2:<>"` |
| 78-empty-replace-nil-means-unchanged | yes | 2740 | 0.0 | auto | one call | ReplaceAllString() | `"(?:((0[1-9]))/(\\d{4})){1}"` | `"07/3301"` | `"0:"` | `"7:07/3301"` |
| 79-utf8-prefix-blocks-overlap-runes | no | 61155045 | 310.0 |
| 80-utf8-reader-invalid-is-end | yes | 555 | 0.0 | auto | one call | FindReaderSubmatchIndex | `"(?:((())))."` | `"\x80"` | `"[0 1 0 0 0 0 0 0 ]"` | `"nil"` |
| 81-case-tail-length-ignores-fold | yes | 18295675 | 39.1 | auto | one call | Expand(12é) | `"(?i)ss$"` | `"s\u017f"` | `"5:^12\u00e9 4:12\u00e9"` | `""` |
| 82-case-concat-caseless-literal | yes | 1505630 | 2.6 | auto | one call |  | `"(?i: )r"` | `""` | `"String=7:(?i: )r NumSubexp=0 SubexpNames=[0: ] SubexpIndex=-1 -1 -1 LiteralP...` | `"String=7:(?i: )r NumSubexp=0 SubexpNames=[0: ] SubexpIndex=-1 -1 -1 LiteralP...` |
| 83-boundary-nfa-skips-long-lines | yes | 23994470 | 64.2 | nfa | one call | FindStringSubmatch | `"(?m)^a"` | `"\nabc\x000d\x00pqr\x000xyz\x0000ABdbpqr\x00e quick brown fox, the quick brow...` | `"[1:a ]"` | `"nil"` |
| 84-boundary-prefix-behind-assertion | yes | 1110 | 0.0 | nfa | one call | Expand(9�${name ${120a) | `"\\bs"` | `"\n{s"` | `"16:^9\xff${name ${120a 15:9\xff${name ${120a"` | `""` |
| 85-longest-job-stack-drops-oldest | yes | 4303735 | 6.7 | auto | one call | FindAllIndex(-1) | `"(?:((?:.)*)\u00df\|(()))"` | `"x, the quick brown fox, the quick brown fox, the quick brown fox, the quick ...` | `"[[0 0 ] [1 1 ] [2 2 ] [3 3 ] [4 4 ] [5 5 ] [6 6 ] [7 7 ] [8 8 ] [9 9 ] [10 1...` | `"[[1 1 ] [2 2 ] [3 3 ] [4 4 ] [5 5 ] [6 6 ] [7 7 ] [8 8 ] [9 9 ] [10 10 ] [11...` |
| 86-longest-unmarshal-keeps-mode | yes | 23715 | 0.0 | auto | one call | UnmarshalText(used) | `"(?:(a)+?)"` | `"aa"` | `"[0 1 0 1 ]"` | `"[0 2 1 2 ]"` |
| 87-state-visited-dirty-mark | yes | 304500 | 0.5 | auto | its batch | FindStringSubmatchIndex | `"(a\|b)(a\|b)(a\|b)(a\|b)(a\|b)(a\|b)(a\|b)(a\|b)(a\|b)(a\|b)(a\|b)(a\|b)(a\|b)(a\|b)(a\|b)(...` | `"baaabaaabaaaabaaabaabbbbababaaabaaabbbbbaaabaabbbbaabbbbabbbabbbbbabbbbbaabb...` | `"[0 107 0 1 1 2 2 3 3 4 4 5 5 6 6 7 7 8 8 9 9 10 10 11 11 12 12 13 13 14 14 1...` | `"nil"` |
| 88-state-last-find-survives-longest | yes | 36385 | 0.1 | auto | one call | Copy | `"(?i)a+?"` | `"Aa"` | `"true[0 1 ] [0 1 ] [0 1 ] true[0 1 ] [0 1 ] [0 1 ] true[0 2 ] [0 2 ] [0 2 ] t...` | `"true[0 1 ] [0 1 ] [0 1 ] true[0 1 ] [0 1 ] [0 1 ] true[0 1 ] [0 2 ] [0 2 ] t...` |
| 89-shared-match-turns-longest-off | yes | 429125 | 0.8 | backtrack | 8 goroutines | FindAllStringIndex(-1) | `"(in)([\\x{7FF}-\\x{8C639}])(panic)(b)?(\\t)(\u00df)(\U0001f600b)(a*?)\|(.*?)(...` | `"b\u00df\u00dfbin\u081cpanic\t\u00df\U0001f600baa"` | `"[[6 26 ] ]"` | `"[[6 24 ] ]"` |
| 90-shared-group-count-in-regexp | yes | 153835 | 0.1 | nfa | 8 goroutines | ReplaceAllString($1\|${2}$name$$) | `"(?m)((?i:\\nK)(?:(\u1c83c)){2})"` | `"caK  \nk\u1c83c\u1c83c\n\u212a\u1c83c\u1c83c\nK\u1c83c\u1c83caK\u1c83"` | `"60:caK  \nk\u1c83c\u1c83c\|\u1c83c$\n\u212a\u1c83c\u1c83c\|\u1c83c$\nK\u1c83c\...` | `"46:caK  \nk\u1c83c\u1c83c\|\u1c83c$\n\u212a\u1c83c\u1c83c\|\u1c83c$\|$aK\u1c83"` |

20 patches, 1 not found or in error

# Again, with the last texts of -long

## Go's own code, 71 to 79, seed 1

    bin/check faults -dir faults/third -cases 200000 -only 7 -seed 1

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 1327610 | 181.0 |
| 71-lost-match-common-prefix-fallback | yes, long texts | 272900 | 9.2 | backtrack | one call | FindAllStringSubmatchIndex(3) | `"a[ ]?(\\d)"` | `"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa...` | `"[[1024 1026 1025 1026 ] ]"` | `"nil"` |
| 72-lost-match-first-byte-set-ends-only | yes, long texts | 491715 | 55.5 | auto | one call | FindStringSubmatchIndex | `"[}-\\x{DCC6}]"` | `"\u0800"` | `"[0 3 ]"` | `"nil"` |
| 73-position-nfa-first-window | yes, long texts | 221320 | 0.7 | auto | one call | FindAllStringSubmatchIndex(1) | `"(?:\U0001f600((a)(b)c)(d)){2,}"` | `"\x9f\x98\x80abcd\U0001f600abcd\U0001f600abcd\U0001f600abcd\U0001f600abcd\U00...` | `"[[7 9039 9035 9038 9035 9036 9036 9037 9038 9039 ] ]"` | `"[[7 9031 9027 9030 9027 9028 9028 9029 9030 9031 ] ]"` |
| 74-position-submatch-index-arena | yes, long texts | 223430 | 1.9 | auto | one call | FindAllStringSubmatchIndex(-1) | `"((()()())){0}"` | `"h__a_tt tt ebaaabab_h__a_tt tt ebaaabab_h__a_tt tt ebaaabab_h__a_tt tt ebaaa...` | `"[[0 0 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 ] [1 1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 ] [...` | `"[[341 341 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 ] [1 1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1...` |
| 75-capture-groups-in-second-pass | yes, long texts | 324665 | 21.8 | auto | one call | FindStringSubmatchIndex | `"($)\|()?()?()(eor)(b4F0}-FF}])(1,3}?)?()?()?(sky)\|()\|"` | `"\tb\n\taarK\na\ua4efasr1bba .\ufffdb_bK\ua4f0rb \ufffdr_\nao.\ud7fe\ua4efrar...` | `"[0 0 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 0 0 ]"` | `"[0 0 0 0 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 -1 ]"` |
| 76-capture-onepass-group-set-once | yes | 121740 | 0.2 | auto | one call | FindStringSubmatchIndex | `"^\"((?:[^\"])\|b)*\\z"` | `"\"\xf0\x80"` | `"[0 3 2 3 ]"` | `"[0 3 1 2 ]"` |
| 77-empty-empty-text-shortcut | yes | 70335 | 0.1 | auto | one call | ReplaceAllStringFunc(searching) | `"((\\b){1})"` | `""` | `"0:"` | `"true[0 0 ] [0 0 ] nil [[0 0 ] ] true2:<>"` |
| 78-empty-replace-nil-means-unchanged | yes | 3295 | 0.0 | auto | one call | ReplaceAllStringFunc(panicking) | `"[-]"` | `"-"` | `"0: <nil>true[0 1 ] [0 1 ] [0 1 ]"` | `"1:- <nil>true[0 1 ] [0 1 ] [0 1 ]"` |
| 79-utf8-prefix-blocks-overlap-runes | yes, long texts | 758340 | 105.6 | auto | one call | Expand($9 $9 ${0�${9٣) | `"(?:ab)(a\u4e16)\\d"` | `"in th set foobar token pass error key kelvin mask ab \U0001f600b baz is is s...` | `"12:^  ${0\xff${9\u0663 11:  ${0\xff${9\u0663"` | `""` |
| 87-state-visited-dirty-mark | yes | 111915 | 0.2 | auto | not repeated | FindStringSubmatchIndex | `"(a\|ab(?:\|a)cd){3,10}(d*)"` | `"the quick brown fox, the quick brown fox, the quick brown fox, the quick bro...` | `"[1149 1153 1152 1153 1153 1153 ]"` | `"nil"` |

10 patches, 0 not found or in error

## Go's own code, 71 to 79, seed 2

    bin/check faults -dir faults/third -cases 200000 -only 7 -seed 2

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 1333280 | 183.2 |
| 71-lost-match-common-prefix-fallback | yes, long texts | 238900 | 4.1 | backtrack | one call | FindAllIndex(3) | `"(?<x>(\\n)(.\|b){2})"` | `"\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n\n...` | `"[[1024 1027 ] ]"` | `"nil"` |
| 72-lost-match-first-byte-set-ends-only | yes, long texts | 394080 | 33.7 | backtrack | one call | FindAll(-1) | `"(?:((((?:[}-\\x{D7FF}])))))"` | `"\u2028"` | `"[3:\u2028 ]"` | `"nil"` |
| 73-position-nfa-first-window | yes, long texts | 219740 | 1.6 | auto | one call | FindAllStringSubmatchIndex(3) | `"((?:(?:.*\|(?:(?:\U0001f600)+?\u017f\|(?:\U0001f600)+?A))\u03d5a){2,})"` | `"\x98\x80\U0001f600\U0001f600\U0001f600\U0001f600\U0001f600\U0001f600\U0001f6...` | `"[[0 9041 0 9041 ] ]"` | `"[[0 9025 0 9025 ] ]"` |
| 74-position-submatch-index-arena | yes, long texts | 218155 | 2.0 | auto | one call | FindAllStringSubmatchIndex(-1) | `"(?:b?\|A)"` | `"aa_bA\nA_abb\nb_AA b_bAbA__\n_b a ababbaA\n_ba\naAb\n____bb_A b\na\naA  bAb_...` | `"[[0 0 ] [1 1 ] [2 2 ] [3 4 ] [5 5 ] [6 6 ] [7 7 ] [8 8 ] [9 10 ] [10 11 ] [1...` | `"[[2582 2582 ] [1 1 ] [2 2 ] [3 4 ] [5 5 ] [6 6 ] [7 7 ] [8 8 ] [9 10 ] [10 1...` |
| 75-capture-groups-in-second-pass | yes, long texts | 242880 | 9.1 | auto | one call | FindStringSubmatchIndex | `"($)\|()"` | `" ab\xa9b\xa9 \xa9 \u00e9  \xa9\xc3 aa bab\u00e9\xa9\xa9\xa9aa  \xa9\xa9 \xc3...` | `"[0 0 -1 -1 0 0 ]"` | `"[0 0 0 0 -1 -1 ]"` |
| 76-capture-onepass-group-set-once | yes, long texts | 487285 | 47.9 | auto | one call | FindAllStringSubmatchIndex(2) | `"^(a \\x{00c0}-\\x{01ff}a-zA\\b-Z'])+$"` | `"a \u00c0-\u01ffa-zA-Z']a \u00c0-\u01ffa-zA-Z']a \u00c0-\u01ffa-zA-Z']a \u00c...` | `"[[0 16395 16380 16395 ] ]"` | `"[[0 16395 0 15 ] ]"` |
| 77-empty-empty-text-shortcut | yes | 2270 | 0.0 | auto | one call | Expand(${9٣${-1é) | `"\\b(?:(?:(?:(?))))"` | `""` | `""` | `"12:^${9\u0663${-1\u00e9 11:${9\u0663${-1\u00e9"` |
| 78-empty-replace-nil-means-unchanged | yes | 1160 | 0.0 | auto | one call | ReplaceAllString() | `"(?:((?:.)))"` | `" "` | `"0:"` | `"1:"` |
| 79-utf8-prefix-blocks-overlap-runes | yes, long texts | 225830 | 2.4 | auto | one call | ReplaceAll($1\|${2}$name$$) | `"\u212a"` | `"xxbxbxxxbbxbbbxbxbbxbxxxxbbxbxbxxxbxxbxbbbxbxxxbxbxbxxbxbxxxbbxbbbxxbbbxbxxx...` | `"32768:xxbxbxxxbbxbbbxbxbbxbxxxxbbxbxbxxxbxxbxbbbxbxxxbxbxbxxbxbxxxbbxbbbxxbb...` | `"32769:xxbxbxxxbbxbbbxbxbbxbxxxxbbxbxbxxxbxxbxbbbxbxxxbxbxbxxbxbxxxbbxbbbxxbb...` |
| 87-state-visited-dirty-mark | yes | 27180 | 0.1 | auto | not repeated | FindStringSubmatchIndex | `"(?im)(bss\|dss\|\u00e9t\u00e9sksc\|foobarbsks\|errors\|bcbs\|ssd\|bcs\|s\|dssf\|\U0001...` | `"the quick brown fox, the quick brown fox, the quick brown fox, the quick bro...` | `"[1300 1310 1300 1310 ]"` | `"nil"` |

10 patches, 0 not found or in error

## Go's own code, 71 to 79, seed 3

    bin/check faults -dir faults/third -cases 200000 -only 7 -seed 3

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 712010 | 194.2 |
| 71-lost-match-common-prefix-fallback | yes, long texts | 226950 | 2.9 | auto | one call | FindAllStringSubmatchIndex(3) | `"a\u03a3*c"` | `"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa...` | `"[[1024 1028 ] ]"` | `"nil"` |
| 72-lost-match-first-byte-set-ends-only | yes, long texts | 227375 | 2.9 | auto | one call | FindAllStringSubmatch(1) | `"(?:((?<x>[}-\\x{DFFF}]))?){3}a"` | `"\u0814a"` | `"[[4:\u0814a 3:\u0814 3:\u0814 ] ]"` | `"[[1:a 0: 0: ] ]"` |
| 73-position-nfa-first-window | yes, long texts | 240185 | 5.5 | auto | one call | Expand | `"(?i)secret.*token"` | `"ic baz pass b ab stra\u00dfe panic baz a\u4e16 error in b fatal abc stra\u00...` | `"16261:^secret \u6771\u4eac \U0001f600b \U0001f600b sky fatal baz sky b secre...` | `"16097:^secret \u6771\u4eac \U0001f600b \U0001f600b sky fatal baz sky b secre...` |
| 74-position-submatch-index-arena | yes | 97680 | 0.5 | auto | one call | FindAllStringSubmatchIndex(-1) | `"(?:(((())){0}))"` | `", the quick brown fox, the quick brown fox, the quick brown fox, the quick b...` | `"[[0 0 0 0 -1 -1 -1 -1 -1 -1 ] [1 1 1 1 -1 -1 -1 -1 -1 -1 ] [2 2 2 2 -1 -1 -1...` | `"[[409 409 409 409 -1 -1 -1 -1 -1 -1 ] [1 1 1 1 -1 -1 -1 -1 -1 -1 ] [2 2 2 2 ...` |
| 75-capture-groups-in-second-pass | yes, long texts | 230930 | 3.7 | auto | one call | FindSubmatch | `"(?s)(?:(?:(?<x>$)){2}){0,1}"` | `"\xc3\xc3 \xc3bba \xa9\xc3a \xa9  \xa9aa\xc3\xc3 ab \xa9bb\xa9a\xa9a\xa9\xa9a...` | `"[0: nil ]"` | `"[0: 0: ]"` |
| 76-capture-onepass-group-set-once | no | 747160 | 180.6 |
| 77-empty-empty-text-shortcut | yes | 44205 | 0.1 | auto | one call | FindAll(1) | `"\\b"` | `""` | `"nil"` | `"[0: ]"` |
| 78-empty-replace-nil-means-unchanged | yes | 2775 | 0.0 | auto | one call | ReplaceAllString($01a) | `"()((b\|((?:(()))\\x{7FF})))"` | `"\u07ff"` | `"0:"` | `"2:\u07ff"` |
| 79-utf8-prefix-blocks-overlap-runes | yes, long texts | 278230 | 15.4 | auto | one call | FindAllSubmatch(1) | `"(?i)\u6771\u4eac"` | `"\n\xc3ab\xa9\nb\xa9\nab\xc3ba\xc3\n\xa9\xa9\xa9\n\na\xa9a\xc3b\n\xa9\u00e9\x...` | `"[[6:\u6771\u4eac ] ]"` | `"nil"` |
| 87-state-visited-dirty-mark | yes | 22770 | 0.1 | auto | one call | ReplaceAllStringFunc(searching) | `"(?i)kbpokbpokbpokbpokbpokbpokbpokbpokbpokbpokbpokbpokbpokbpokbpokbpokbpokbpo"` | `"OKbpo\u212aBPOkbPOkbPOkBPoKBpO\u212aBPoKbPo\u212abpokbPoKbpO\u212aBPOkbPoKBp...` | `"true[1 83 ] [1 83 ] [1 83 ] [[1 83 ] [83 165 ] ] truetrue[1 83 ] [1 83 ] [1 ...` | `"true[1 83 ] [1 83 ] [1 83 ] [[1 83 ] [83 165 ] ] truetrue[1 83 ] [1 83 ] [1 ...` |

10 patches, 1 not found or in error

## A table that grows, seed 1

    bin/check faults -dir faults/engine-6 -engines regolar -cases 200000 -long 90s -only growing -seed 1

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 1392670 | 90.5 |
| 04-growing-forgets-the-state | yes, long texts | 219655 | 0.4 | own-evict | after 0 calls | FindStringSubmatchIndex | `"(?m)([ab])([ab])([ab])([ab])([ab])([ab])([ab])([ab])([ab])([ab])([ab])([ab])...` | `"bbbbbbbbbabbababababbabaabbbabbbaabbbbbabbbaaabbabbbbbaababaabaabbbaababaabb...` | `"[0 83 0 1 1 2 2 3 3 4 4 5 5 6 6 7 7 8 8 9 9 10 10 11 11 12 12 13 13 14 14 15...` | `"[9011 9094 9011 9012 9012 9013 9013 9014 9014 9015 9015 9016 9016 9017 9017 ...` |
| 05-growing-moves-the-place | yes, long texts | 219655 | 0.3 | own-evict | its batch | FindStringSubmatchIndex | `"(?m)([ab])([ab])([ab])([ab])([ab])([ab])([ab])([ab])([ab])([ab])([ab])([ab])...` | `"b ba'bbcbcaaba'bb'abcaabac'cb'c''ac'baabacbcaacacb'ba'abbbbaaaac'abbba'aacba...` | `"[8189 8272 8189 8190 8190 8191 8191 8192 8192 8193 8193 8194 8194 8195 8195 ...` | `"[16382 16465 16382 16383 16383 16384 16384 16385 16385 16386 16386 16387 163...` |

2 patches, 0 not found or in error

## A table that grows, seed 2

    bin/check faults -dir faults/engine-6 -engines regolar -cases 200000 -long 90s -only growing -seed 2

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 1192065 | 90.5 |
| 04-growing-forgets-the-state | yes, long texts | 213445 | 0.3 | own-evict | one call | FindStringSubmatchIndex | `"(?s)bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb...` | `"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb...` | `"[0 98 ]"` | `"nil"` |
| 05-growing-moves-the-place | yes, long texts | 397825 | 16.2 | own-tiny | one call | Find | `"(?m)(a\|b)*[ac](a\|b){18}c"` | `"babbaaac'abbbbabaa\xe0\x81\xa2babbabaaacbb_baaaaabbabbbabbbcabababbbbbab'baa...` | `"22:abaaaabbbbabbbbbbabaac"` | `"nil"` |

2 patches, 0 not found or in error

## A table that grows, seed 3

    bin/check faults -dir faults/engine-6 -engines regolar -cases 200000 -long 90s -only growing -seed 3

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 967240 | 102.2 |
| 04-growing-forgets-the-state | yes, long texts | 329305 | 44.6 | own-evict | after 0 calls | regexp.Match | `"(?im)([ab])([ab])([ab])([ab])([ab])([ab])([ab])([ab])([ab])([ab])([ab])([ab]...` | `"'BaBBbbABBBBABbBbBBABbbABBAABABbBaBBBaBbABBBBBAABAbBBABBbBaaabaaBAaBbbAABaBB...` | `"true"` | `"false"` |
| 05-growing-moves-the-place | yes, long texts | 291960 | 11.1 | own | its batch | FindStringSubmatchIndex | `"(?m)(c\|b)?[ac].{180}c"` | `"cacacca'bacccaccccccacacccadaaaaacaccccdaaaacccaacacdabcacacbcaaccaabacccbac...` | `"[68 251 68 69 ]"` | `"nil"` |

2 patches, 0 not found or in error

## Gaps, seed 1

    bin/check faults -dir faults/gaps -engines regolar -cases 10000000 -long 60s -seed 1

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 10729235 | 88.5 |
| 02-too-many-bytes-are-a-character | yes | 102110 | 0.2 | own-all | one call | Expand | `"(?:.(((()))))"` | `"\xe0\x81\xa9"` | `"4:^\xe0,, 1:,"` | `"4:^\xa9,, 1:,"` |
| 03-must-compile-quotes-otherwise | yes | 30835 | 0.1 | own | one call | Copy | `")"` | `""` | `"panic: regexp: Compile(')'): error parsing regexp: unexpected ): ')'"` | `"panic: regexp: Compile(\")\"): error parsing regexp: unexpected ): ')'"` |
| 04-match-loses-the-error | yes | 22605 | 0.1 | own | one call | regexp.Match | `")"` | `""` | `"false39:error parsing regexp: unexpected ): ')'"` | `"false"` |
| 05-unmarshal-clears-the-old | yes | 22605 | 0.0 | own | one call | UnmarshalText(used) | `")"` | `""` | `"error parsing regexp: unexpected ): ')'14:(a\|ab)(c\|bcd)* [1 5 1 2 2 5 ]"` | `"panic: runtime error: invalid memory address or nil pointer dereference"` |
| 06-long-prefix-cut | yes | 6698280 | 16.6 | own | one call |  | `"w\\[KDD<EjmhUZ\\?\\.akp2dF>qmj;2}YWFdYx\\.Ap]hjCPTP\\(n28k\\+3;o&WXqs/gOXdr\...` | `""` | `"String=270:w\\[KDD<EjmhUZ\\?\\.akp2dF>qmj;2}YWFdYx\\.Ap]hjCPTP\\(n28k\\+3;o&...` | `"String=270:w\\[KDD<EjmhUZ\\?\\.akp2dF>qmj;2}YWFdYx\\.Ap]hjCPTP\\(n28k\\+3;o&...` |
| 07-start-at-most-64-KB-back | yes, long texts | 10027720 | 20.3 | own | one call | FindStringSubmatchIndex | `"(?s)[a-c]{2,}a\u4e16$"` | `"abacbcbabbcbbbaccccbccabcbcccccbaaaccacabccaccbaacabcabcccccabbaabbacabcacba...` | `"[0 65542 ]"` | `"[1 65542 ]"` |
| 08-nested-100-deep | yes | 594415 | 0.7 | own | after 1 calls | ReplaceAllFunc | `"(?s)(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:(?:...` | `"a"` | `"2:<a"` | `"3:<a<"` |
| 09-all-matches-within-32-KB | yes, long texts | 10026720 | 28.1 | own | one call | FindAllStringSubmatchIndex(-1) | `"(?m)(?:(?:(_)b\|(_)($)the)){0,2}"` | `"b a a bb  aaa bbabaa  b abb b baa  bbbbbbb  ba a  a aaa  a aabbaa b aa     b...` | `"[[0 0 -1 -1 -1 -1 -1 -1 ] [1 1 -1 -1 -1 -1 -1 -1 ] [2 2 -1 -1 -1 -1 -1 -1 ] ...` | `"[[0 0 -1 -1 -1 -1 -1 -1 ] [1 1 -1 -1 -1 -1 -1 -1 ] [2 2 -1 -1 -1 -1 -1 -1 ] ...` |
| 10-match-kept-in-the-worker | yes | 141085 | 0.2 | own-all | 8 goroutines | Split(3) | `"(?:(?:\\w){2,})*"` | `"69k"` | `"[0: 0: ]"` | `"panic: runtime error: slice bounds out of range [:8] with length 3"` |
| 11-results-share-an-array | yes | 2740 | 0.0 | own | one call | FindAll(kept) | `""` | `"\x9f\xbfA"` | `"true[0 0 ] [0 0 ] [0 0 ] [0 0 ] [[0 0 ] [1 1 ] [2 2 ] [3 3 ] ] [[0 0 ] [1 1 ...` | `"true[0 0 ] [0 0 ] [0 0 ] [0 0 ] [[0 0 ] [1 1 ] [2 2 ] [-7 -7 ] ] [[0 0 ] [1 ...` |
| 12-too-many-patterns | yes | 8336165 | 23.7 | own | its batch | FindAllString(-1) | `"(?:$B\|$b\\pL)\u00e9"` | `"B\u00e9b\uab25\xc3\xf0\x8f\xbf\xbdB\u00e9the quick brown fox, the quick brow...` | `"nil"` | `"panic: assignment to entry in nil map"` |

11 patches, 0 not found or in error

## Gaps, seed 2

    bin/check faults -dir faults/gaps -engines regolar -cases 10000000 -long 60s -seed 2

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 10434840 | 103.4 |
| 02-too-many-bytes-are-a-character | yes | 8910 | 0.1 | own-all | one call | FindAll(-1) | `"[a].{10}"` | `"a'b_d b'\xe0\x80\x80"` | `"[11:a'b_d b'\xe0\x80\x80 ]"` | `"nil"` |
| 03-must-compile-quotes-otherwise | yes | 50 | 0.0 | own | one call | Copy | `")"` | `""` | `"panic: regexp: Compile(')'): error parsing regexp: unexpected ): ')'"` | `"panic: regexp: Compile(\")\"): error parsing regexp: unexpected ): ')'"` |
| 04-match-loses-the-error | yes | 50 | 0.0 | own | one call | regexp.Match | `")"` | `""` | `"false39:error parsing regexp: unexpected ): ')'"` | `"false"` |
| 05-unmarshal-clears-the-old | yes | 605 | 0.0 | own | one call | UnmarshalText(used) | `")"` | `""` | `"error parsing regexp: unexpected ): ')'14:(a\|ab)(c\|bcd)* [1 5 1 2 2 5 ]"` | `"panic: runtime error: invalid memory address or nil pointer dereference"` |
| 06-long-prefix-cut | yes | 2647615 | 15.3 | own | one call |  | `"8901234567890123456789012345678901234567890123456789012345678901234567567890...` | `""` | `"String=256:89012345678901234567890123456789012345678901234567890123456789012...` | `"String=256:89012345678901234567890123456789012345678901234567890123456789012...` |
| 07-start-at-most-64-KB-back | yes, long texts | 10028805 | 44.2 | own | one call | Expand | `"[m-y][m-y]*"` | `"yortpmqvsrypmyynquwwyqwoxysxosvrnyovotpnttuvypmyyyqppuxryxyxvqyonpyvrpnwyvrx...` | `"65539:^yortpmqvsrypmyynquwwyqwoxysxosvrnyovotpnttuvypmyyyqppuxryxyxvqyonpyvr...` | `"65538:^ortpmqvsrypmyynquwwyqwoxysxosvrnyovotpnttuvypmyyyqppuxryxyxvqyonpyvrp...` |
| 08-nested-100-deep | yes | 1981330 | 15.4 | own | after 1 calls | Expand(${9}$name}$$11٣) | `"(?s)(((((((((((((((((((((((((((((((((((((((((((((((((((a\|b)*\|b)*\|b)*\|b)*\|b)*...` | `"abb"` | `"10:^abb}$11\u0663 9:abb}$11\u0663"` | `"7:^}$11\u0663 6:}$11\u0663"` |
| 09-all-matches-within-32-KB | yes, long texts | 10044295 | 45.6 | own | one call | FindAllSubmatch(-1) | `"([ab])\u03a3\|a([bc])"` | `"abbbbbaabbaabbbaabaabaaabbbabaaaababaaaaaabbabbbbaaababaabababababbabbaaabba...` | `"[[2:ab nil 1:b ] [2:ab nil 1:b ] [2:ab nil 1:b ] [2:ab nil 1:b ] [2:ab nil 1...` | `"[[2:ab nil 1:b ] [2:ab nil 1:b ] [2:ab nil 1:b ] [2:ab nil 1:b ] [2:ab nil 1...` |
| 10-match-kept-in-the-worker | yes | 32120 | 0.1 | own-all | not repeated | FindAllSubmatch(-1) | `"(?s)(?:((b+)))??"` | `"b _b_b _b_b _b_b _b_b _b_b _b_b _b_b _b_b _b_b _b_b _b_b _b_b _b_b _b_b _b_b...` | `"[[0: nil nil ] [0: nil nil ] [0: nil nil ] [0: nil nil ] [0: nil nil ] [0: n...` | `"[[0: nil nil ] [0: nil nil ] [0: nil nil ] [0: nil nil ] [0: nil nil ] [0: n...` |
| 11-results-share-an-array | yes | 605 | 0.0 | own | one call | FindAll(kept) | `"(((())))"` | `"\x9f\x9fa"` | `"true[0 0 ] [0 0 ] [0 0 0 0 0 0 0 0 0 0 ] [0 0 0 0 0 0 0 0 0 0 ] [[0 0 ] [1 1...` | `"true[0 0 ] [0 0 ] [0 0 0 0 0 0 0 0 0 0 ] [0 0 0 0 0 0 0 0 0 0 ] [[0 0 ] [1 1...` |
| 12-too-many-patterns | yes | 8001775 | 37.2 | own | its batch | Expand(01${_é$$2_$11é) | `"(?m)^[a-z]+$"` | `"the quick brown fox, txrp ' \n\xed\xa0\x80t\nlzpayzhe quick brown fox, the q...` | `""` | `"panic: assignment to entry in nil map"` |

11 patches, 0 not found or in error

## Gaps, seed 3

    bin/check faults -dir faults/gaps -engines regolar -cases 10000000 -long 60s -seed 3

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 10656895 | 76.7 |
| 02-too-many-bytes-are-a-character | yes | 4440 | 0.0 | own-all | one call | FindAllStringIndex(-1) | `"(?<e>(()(?<e>(.(())))))"` | `"\xe0\x80\xad"` | `"[[0 1 ] [1 2 ] [2 3 ] ]"` | `"[[2 3 ] ]"` |
| 03-must-compile-quotes-otherwise | yes | 3935 | 0.0 | own | one call | Copy | `"?"` | `""` | `"panic: regexp: Compile('?'): error parsing regexp: missing argument to repet...` | `"panic: regexp: Compile(\"?\"): error parsing regexp: missing argument to rep...` |
| 04-match-loses-the-error | yes | 5045 | 0.0 | own | one call | regexp.Match | `"?"` | `""` | `"false66:error parsing regexp: missing argument to repetition operator: '?'"` | `"false"` |
| 05-unmarshal-clears-the-old | yes | 5045 | 0.0 | own | one call | UnmarshalText(used) | `"?"` | `""` | `"error parsing regexp: missing argument to repetition operator: '?'14:(a\|ab)(...` | `"panic: runtime error: invalid memory address or nil pointer dereference"` |
| 06-long-prefix-cut | no | 10618320 | 79.2 |
| 07-start-at-most-64-KB-back | yes, long texts | 10018700 | 19.2 | own | one call | FindAll(1) | `"(?i)(?P<name>(?:(?:\\x{FFFD}){1,}?){2,})"` | `"\ufffd\xff\xff\xff\ufffd\xff\xff\ufffd\ufffd\ufffd\ufffd\xff\xff\xff\xff\xff...` | `"[65536:\ufffd\xff\xff\xff\ufffd\xff\xff\ufffd\ufffd\ufffd\ufffd\xff\xff\xff\...` | `"[65533:\xff\xff\xff\ufffd\xff\xff\ufffd\ufffd\ufffd\ufffd\xff\xff\xff\xff\xf...` |
| 08-nested-100-deep | yes | 2154250 | 3.7 | own-all | one call | UnmarshalText(used) | `"((((((((((((((((((((((((((((((((((((((((((((((((((((((((((((((((((((((((((((...` | `"a"` | `"[0 1 0 1 0 1 0 1 0 1 0 1 0 1 0 1 0 1 0 1 0 1 0 1 0 1 0 1 0 1 0 1 0 1 0 1 0 1...` | `"[0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0...` |
| 09-all-matches-within-32-KB | yes, long texts | 10046590 | 20.9 | own | one call | FindAllSubmatchIndex(-1) | `"(a+\|b)*"` | `"b_aaaabb_ \nba_ \nab_\n\n a \n \naab_aaaabb_ \nba_ \nab_\n\n a \n \naab_aaaa...` | `"[[0 1 0 1 ] [2 8 7 8 ] [9 9 -1 -1 ] [10 10 -1 -1 ] [11 13 12 13 ] [14 14 -1 ...` | `"[[0 1 0 1 ] [2 8 7 8 ] [9 9 -1 -1 ] [10 10 -1 -1 ] [11 13 12 13 ] [14 14 -1 ...` |
| 10-match-kept-in-the-worker | yes | 14985 | 0.0 | own-all | 8 goroutines | FindAllStringSubmatchIndex(3) | `"^(?:(?:(?:b{0,1}){0,1}))"` | `"b_b"` | `"[[0 1 ] ]"` | `"[[0 0 ] ]"` |
| 11-results-share-an-array | yes | 4440 | 0.0 | own | one call | FindAll(kept) | `"(?<e>())"` | `"a\x02c"` | `"true[0 0 ] [0 0 ] [0 0 0 0 0 0 ] [0 0 0 0 0 0 ] [[0 0 ] [1 1 ] [2 2 ] [3 3 ]...` | `"true[0 0 ] [0 0 ] [0 0 0 0 0 0 ] [0 0 0 0 0 0 ] [[0 0 ] [1 1 ] [2 2 ] [-7 -7...` |
| 12-too-many-patterns | yes | 8051555 | 16.5 | own | its batch | FindAllSubmatch(-1) | `"[\\[\\]\\\\]+(?:x\|)"` | `"_[\\[xbb]\\xZ\n]x]\\^b_b[ba _[\\[xbb]\\xZ\n]x]\\^b_b[ba _[\\[x]x\\][]]Z"` | `"[[4:[\\[x ] [3:]\\x ] [2:]x ] [2:]\\ ] [1:[ ] [4:[\\[x ] [3:]\\x ] [2:]x ] [...` | `"panic: assignment to entry in nil map"` |

11 patches, 1 not found or in error

## Large, 06, seed 1

    bin/check faults -dir faults/large -engines regolar -cases 200000 -long 90s -only 06 -seed 1

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 1185590 | 90.7 |
| 06-ends-in-16-bits | yes, long texts | 547605 | 30.1 | own | its batch | regexp.MatchString | `"(?s)(c\|b)?[ac][ab]{66}(c\|\u00e9)"` | `"caaaaabaaaaaaabaabaaaabaabbaaaaabaaaabbbaaaaaababaaaaaaa\u00e9caabacbbbaacaa...` | `"true"` | `"false"` |

1 patches, 0 not found or in error

## Large, 06, seed 2

    bin/check faults -dir faults/large -engines regolar -cases 200000 -long 90s -only 06 -seed 2

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 1030035 | 102.6 |
| 06-ends-in-16-bits | yes, long texts | 733075 | 57.5 | own-all | one call | FindStringSubmatchIndex | `"(?m)(c\|b)?[ac].{79}\\n"` | `"aaacacccaacbacccdcdaacccacccaacccaaaaacccaaaaaacacdbacaccbccccacbaccabaccbaa...` | `"[1001 1083 1001 1002 ]"` | `"nil"` |

1 patches, 0 not found or in error

## Large, 06, seed 3

    bin/check faults -dir faults/large -engines regolar -cases 200000 -long 90s -only 06 -seed 3

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 715965 | 94.6 |
| 06-ends-in-16-bits | yes, long texts | 291960 | 11.5 | own | after 1 calls | Expand(${0-$$0�0-) | `"(?m)(c\|b)?[ac].{180}c"` | `"ac ccccacbcccbccca_acc'acccacabacaacacca'bacccc'caaaaaacaccaaaaacacccccbbadb...` | `"10:^${0-$0\xff0- 9:${0-$0\xff0-"` | `""` |

1 patches, 0 not found or in error

## 301, seed 1

    bin/check faults -dir faults/candidate-1 -engines regolar -cases 200000 -long 90s -only 301 -seed 1

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 1266100 | 92.5 |
| 301-growing-forgets-the-state | yes, long texts | 285870 | 8.3 | own-evict | after 30 calls | FindAllStringSubmatch(1) | `"word (?:[0-9A-Za-z]+ ){0,300}oth\U0001f600rword\|k\U0001f600lvin"` | `"word F448999336z9899yq7kHgk95fzk97940ZE29900Cfv5kO936Z9j99GP7d319L9645090203...` | `"[[24588:word F448999336z9899yq7kHgk95fzk97940ZE29900Cfv5kO936Z9j99GP7d319L96...` | `"nil"` |

1 patches, 0 not found or in error

## 301, seed 2

    bin/check faults -dir faults/candidate-1 -engines regolar -cases 200000 -long 90s -only 301 -seed 2

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 1028025 | 98.2 |
| 301-growing-forgets-the-state | yes, long texts | 213250 | 0.3 | own-evict | one call | FindStringSubmatchIndex | `"(?s)bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb...` | `"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb...` | `"[0 98 ]"` | `"nil"` |

1 patches, 0 not found or in error

## 301, seed 3

    bin/check faults -dir faults/candidate-1 -engines regolar -cases 200000 -long 90s -only 301 -seed 3

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 689675 | 100.9 |
| 301-growing-forgets-the-state | yes, long texts | 396085 | 45.7 | own-tiny | one call | FindStringSubmatchIndex | `"(?i)(c\|b)?(a)[ab]{196}\\b"` | `"AAAaAabAaAAAaAbaAabaAaAAAbaAAaaBaaaAbaAaAaabAAaABaAAaAAaABbABAAbbaAbabaaAaaA...` | `"[1048381 1048578 -1 -1 1048381 1048382 ]"` | `"[1048374 -1 -1 -1 -1 -1 ]"` |

1 patches, 0 not found or in error

# The two that seed 3 missed, with the usual number of cases

## Go's own code, 76, seed 3

    bin/check faults -dir faults/third -only 76 -seed 3

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 62256795 | 253.2 |
| 76-capture-onepass-group-set-once | yes | 5167465 | 10.0 | auto | one call | FindAllStringSubmatchIndex(2) | `"^(?:a(bb))+$"` | `"abbabb"` | `"[[0 6 4 6 ] ]"` | `"[[0 6 1 3 ] ]"` |

1 patches, 0 not found or in error

## Gaps, 06, seed 3

    bin/check faults -dir faults/gaps -engines regolar -only 06 -seed 3

| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 63643830 | 247.9 |
| 06-long-prefix-cut | yes | 11969680 | 20.5 | own | one call |  | `"abbabababacbbbcababccccbbaabcbbabbbabbccbcbcacbcbcaabcababcabbcccaacabcaabba...` | `""` | `"String=256:abbabababacbbbcababccccbbaabcbbabbbabbccbcbcacbcbcaabcababcabbccc...` | `"String=256:abbabababacbbbcababccccbbaabcbbabbbabbccbcbcacbcbcaabcababcabbccc...` |

1 patches, 0 not found or in error

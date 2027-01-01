| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 65460375 | 214.6 |
| 01-lost-match-alternate-min-sentinel | yes | 78990 | 0.1 | auto | one call | FindAllIndex(1) | `"\|\u00df"` | `""` | `"[[0 0 ] ]"` | `"nil"` |
| 02-lost-match-backtrack-skip-prefix | yes | 60300 | 0.0 | auto | one call | FindAll(-1) | `"(?:((?:b{1}){2}))$"` | `"bbb"` | `"[2:bb ]"` | `"nil"` |
| 03-lost-match-rune-class-last-range | yes | 3335 | 0.0 | auto | one call | Find | `"(?:b{0}(\\W){3})"` | `"\x85\xab\x85"` | `"3:\x85\xab\x85"` | `"nil"` |
| 04-lost-match-nfa-prefix-search-from-next | yes | 1670 | 0.0 | nfa | one call | FindAllStringSubmatchIndex(2) | `"A"` | `"A"` | `"[[0 1 ] ]"` | `"nil"` |
| 05-lost-match-onepass-multiline-end | yes | 638085 | 0.3 | auto | one call |  | `"^(?:(?m)]$)"` | `""` | `"String=11:^(?:(?m)]$) NumSubexp=0 SubexpNames=[0: ] SubexpIndex=-1 -1 -1 Lit...` | `"String=11:^(?:(?m)]$) NumSubexp=0 SubexpNames=[0: ] SubexpIndex=-1 -1 -1 Lit...` |
| 06-position-factor-variable-repeat | yes | 186295 | 0.1 | auto | one call |  | `"(?:(?:b){1,3}?\|(?:b){1,3}?)"` | `""` | `"String=27:(?:(?:b){1,3}?\|(?:b){1,3}?) NumSubexp=0 SubexpNames=[0: ] SubexpIn...` | `"String=27:(?:(?:b){1,3}?\|(?:b){1,3}?) NumSubexp=0 SubexpNames=[0: ] SubexpIn...` |
| 07-position-start-before-prefix-skip | yes | 1670 | 0.0 | auto | one call | FindAllStringIndex(1) | `"E"` | `"ME"` | `"[[1 2 ] ]"` | `"[[0 2 ] ]"` |
| 08-position-alternate-nullable | yes | 1371370 | 0.9 | auto | one call | FindAllSubmatch(-1) | `"(?:(((\u00df)\|))){0,}"` | `""` | `"[[0: 0: 0: nil ] ]"` | `"[[0: nil nil nil ] ]"` |
| 09-position-simplify-mixed-greedy | yes | 896295 | 0.5 | auto | one call | FindAll(-1) | `"(?:((?:b){2})*)*?"` | `"bb"` | `"[0: 0: 0: ]"` | `"[2:bb ]"` |
| 10-position-repeat-inner-greedy | yes | 80100 | 0.0 | auto | one call | FindAllStringSubmatch(1) | `"(?:((?:((?:([a])))){1,3}?))"` | `"aa"` | `"[[1:a 1:a 1:a 1:a ] ]"` | `"[[2:aa 2:aa 1:a 1:a ] ]"` |
| 11-capture-nfa-reuse-thread-in-capture | yes | 6110 | 0.0 | auto | one call | FindReaderSubmatchIndex | `"((?<n>[}-\\x{5B1}]))"` | `"\u04a6"` | `"[0 2 0 2 0 2 ]"` | `"[0 2 0 -1 0 -1 ]"` |
| 12-capture-backtrack-no-restore-unset | yes | 10520 | 0.0 | auto | one call | FindAllSubmatchIndex(1) | `"(])?"` | `""` | `"[[0 0 -1 -1 ] ]"` | `"[[0 0 0 -1 ] ]"` |
| 13-capture-expand-leading-zero | yes | 14370 | 0.0 | auto | one call | Expand($01�$-1٣$11}) | `"(a)"` | `"a"` | `"8:^\xff$-1\u0663} 7:\xff$-1\u0663}"` | `"9:^a\xff$-1\u0663} 8:a\xff$-1\u0663}"` |
| 14-capture-onepass-prefix-skips-capture | yes | 33280 | 0.0 | auto | one call |  | `"^(())"` | `""` | `"String=5:^(()) NumSubexp=2 SubexpNames=[0: 0: 0: ] SubexpIndex=-1 -1 -1 Lite...` | `"String=5:^(()) NumSubexp=2 SubexpNames=[0: 0: 0: ] SubexpIndex=-1 -1 -1 Lite...` |
| 15-capture-expand-first-name-only | yes | 106470 | 0.1 | auto | one call | ReplaceAllString($1\|${2}$name$$) | `"(?:(((?<name>)\|(?<name>0))((\\pL))))"` | `"0s"` | `"6:0s\|00$"` | `"5:0s\|0$"` |
| 16-empty-replace-empty-at-start | yes | 7775 | 0.0 | auto | one call | ReplaceAll($1\|${2}$name$$) | `""` | `""` | `"2:\|$"` | `"nil"` |
| 17-empty-nfa-stop-at-end | yes | 1670 | 0.0 | auto | one call | FindReaderIndex | `"(?:())$"` | `"a"` | `"[1 1 ]"` | `"nil"` |
| 18-empty-limit-counts-rejected | yes | 7775 | 0.0 | auto | one call | FindAllIndex(2) | `"(a)*"` | `"a "` | `"[[0 1 ] [2 2 ] ]"` | `"[[0 1 ] ]"` |
| 19-empty-submatch-empty-is-nil | yes | 1670 | 0.0 | auto | one call | FindSubmatch | `"(?:())"` | `""` | `"[0: 0: ]"` | `"[nil nil ]"` |
| 20-empty-split-one-fewer-match | yes | 6665 | 0.0 | auto | one call | Split(2) | `"()"` | `" a"` | `"[1:  1:a ]"` | `"[2: a ]"` |
| 21-utf8-bytes-empty-match-width | yes | 24935 | 0.0 | auto | one call | FindAllIndex(-1) | `"()"` | `"\xc5"` | `"[[0 0 ] [1 1 ] ]"` | `"[[0 0 ] ]"` |
| 22-utf8-reader-width-from-rune | yes | 14925 | 0.0 | auto | one call | FindReaderIndex(broken) | `"$"` | `"\xff"` | `"[1 1 ]"` | `"[3 3 ]"` |
| 23-utf8-onepass-prefix-replacement-char | yes | 1977885 | 1.2 | auto | one call |  | `"^\\x{FFFD}"` | `""` | `"String=9:^\\x{FFFD} NumSubexp=0 SubexpNames=[0: ] SubexpIndex=-1 -1 -1 Liter...` | `"String=9:^\\x{FFFD} NumSubexp=0 SubexpNames=[0: ] SubexpIndex=-1 -1 -1 Liter...` |
| 24-utf8-extract-ascii-name | yes | 1670 | 0.0 | auto | one call | ReplaceAllString(12_0-${-1}$10é) | `"(?:())"` | `""` | `"10:12_0-${-1}"` | `"12:12_0-${-1}\u00e9"` |
| 25-utf8-backtrack-step-one-byte | yes | 19920 | 0.0 | auto | one call | FindAllIndex(2) | `"\\PL"` | `"\u00aa"` | `"nil"` | `"[[1 2 ] ]"` |
| 26-case-min-fold-to-upper | yes | 689785 | 0.4 | auto | one call | Expand(01}$x-${0$x}) | `"(?i)(?:\u212a)"` | `"K"` | `"9:^01}-${0} 8:01}-${0}"` | `""` |
| 27-case-onepass-single-fold | yes | 974975 | 0.6 | auto | one call | Expand | `"(?i)^(?<x>(?:k))"` | `"\u212a"` | `"9:^\u212a,\u212a, 4:,\u212a"` | `""` |
| 28-case-range-has-both-cases | yes | 30505 | 0.0 | auto | one call | FindAllSubmatch(-1) | `"(?i)([0-\\x7F])"` | `"\u212a"` | `"[[3:\u212a 3:\u212a ] ]"` | `"nil"` |
| 29-case-ascii-fold-by-bit | yes | 3335 | 0.0 | auto | one call | Find | `"(?i:kb{0}(){3})"` | `"\u212a"` | `"3:\u212a"` | `"nil"` |
| 30-case-fold-flag-from-upper-lower | yes | 18810 | 0.0 | auto | one call | FindAllString(1) | `"(?i)\u00df"` | `"\u1e9e"` | `"[3:\u1e9e ]"` | `"nil"` |
| 31-boundary-simplify-repeated-assertion | yes | 85110 | 0.0 | auto | one call | FindSubmatch | `"(?:())[\\x57](?:((?<x>(?:\\A)?))*)"` | `"W"` | `"[1:W 0: 0: 0: ]"` | `"[1:W 0: nil nil ]"` |
| 32-boundary-nfa-multiline-anchored | yes | 60865 | 0.0 | nfa | one call | ReplaceAllString(x) | `"(?m:^)"` | `"\n"` | `"3:x\nx"` | `"2:x"` |
| 33-boundary-lazy-flag-sign-extension | yes | 3335 | 0.0 | auto | one call | FindAllStringSubmatchIndex(3) | `"(\\B)"` | `"k"` | `"nil"` | `"[[1 1 1 1 ] ]"` |
| 34-boundary-onepass-flag-from-prefix-rune | yes | 6609660 | 3.6 | auto | one call | Expand | `"^\u4e16\\n(?m:^)A[\u00e9-\u00fc]"` | `"\u4e16\nA\u00f1"` | `"10:^\u4e16\nA\u00f1,, 1:,"` | `""` |
| 35-boundary-nfa-flag-at-later-start | yes | 56420 | 0.0 | nfa | one call | FindAllIndex(3) | `"(?m:^)"` | `" "` | `"[[0 0 ] ]"` | `"[[0 0 ] [1 1 ] ]"` |
| 36-longest-nfa-drop-same-start | yes | 11595 | 0.0 | auto | one call | FindReaderSubmatchIndex | `".*[a]"` | `"aa"` | `"[0 2 ]"` | `"[0 1 ]"` |
| 37-longest-nfa-keep-later-start | yes | 1670 | 0.0 | nfa | one call | FindAllString(1) | `"(){0}k[^n](-\|_)"` | `"k\x05_k\x00_"` | `"[3:k\x05_ ]"` | `"[3:k\x00_ ]"` |
| 38-longest-backtrack-empty-at-zero | yes | 9965 | 0.0 | auto | one call | FindAllIndex(2) | `""` | `"\n"` | `"[[0 0 ] [1 1 ] ]"` | `"[[1 1 ] ]"` |
| 39-longest-backtrack-prune-behind-match | yes | 97195 | 0.0 | auto | one call | Expand | `"a*?a"` | `"aa"` | `"5:^aa,, 1:,"` | `"4:^a,, 1:,"` |
| 40-longest-must-compile-posix-helper | yes | 1338915 | 0.7 | auto | one call | MustCompilePOSIX | `"\|s"` | `"s"` | `"[0 1 ]"` | `"[0 0 ]"` |
| 41-state-backtrack-stale-captures | yes | 6665 | 0.0 | auto | after 1 calls | FindAllStringSubmatch(-1) | `"(?:\\S\|())"` | `"\xa9"` | `"[[1:\xa9 0: ] ]"` | `"panic: runtime error: slice bounds out of range [:8] with length 1"` |
| 42-state-visited-not-cleared-on-exit | yes | 4445 | 0.0 | auto | its batch | FindString | `"(?i)(?is:maskb{0}(?:\\W\u00e5){3,5})"` | `"MAS\u212a\U0010ffff\u00c5\x10\u210b\u0083\u212b\U0010fffe_'maS\u212a=\u212b\...` | `"19:maS\u212a=\u212b\n\u00c5\x0f\u00c5>\u00e5"` | `"0:"` |
| 43-state-reader-position-kept | yes | 1670 | 0.0 | auto | after 1 calls | FindReaderSubmatchIndex | `"E"` | `"E"` | `"[0 1 ]"` | `"nil"` |
| 44-state-nfa-queue-left-after-match | yes | 555 | 0.0 | auto | its batch | FindReaderIndex | `"(?:(?:(?:b{1}){0}))$.*"` | `"\n a__\n"` | `"[6 6 ]"` | `"[6 5 ]"` |
| 45-state-nfa-stale-longest | yes | 43145 | 0.0 | auto | not repeated | FindAllStringSubmatch(1) | `"(?U)(?m)X(.?){1,8}Y"` | `"aaaXba\n\nX\nba  baY bYYXY bXY\n\nXYabaaaXba\n\nX\nba  baY bYYXY bXY\n\nXYab...` | `"[[2:XY 0: ] ]"` | `"[[6:XY bXY 1:X ] ]"` |
| 46-shared-onepass-captures-in-regexp | yes | 239805 | 0.1 | auto | 8 goroutines | FindStringSubmatchIndex | `"^(?:^^$)"` | `""` | `"[0 0 ]"` | `"[-1 -1 ]"` |
| 47-shared-visited-global | yes | 1670 | 0.0 | backtrack | not repeated | FindAllIndex(3) | `"(?:(?:(?:b{1}){0}))$.*"` | `"\n b\nb_"` | `"[[6 6 ] ]"` | `"nil"` |
| 48-shared-find-buffer-in-regexp | yes | 78990 | 0.0 | backtrack | 8 goroutines | FindStringSubmatch | `"b{2}\\D"` | `"\x1db/bb/bbb"` | `"[3:bb/ ]"` | `"[3:b/b ]"` |
| 49-shared-last-rune-cache-in-inst | yes | 1233730 | 0.7 | auto | 8 goroutines | Split(-1) | `"(?:(?:(?:(?:(?U:\u1fbeb{0,2})\|(?:\\p{Lu})+?))+)?){0,2}"` | `"\u0104\u0107\u1fbebb\u1fbe\u00d7\u010f"` | `"[0: 2:\u0107 1:b 1:b 2:\u00d7 2:\u010f ]"` | `"[0: 2:\u0107 0: 1:b 2:\u00d7 2:\u010f ]"` |
| 50-shared-sparse-set-in-regexp | yes | 325225 | 0.3 | nfa | 8 goroutines | FindAllSubmatch(-1) | `"(a*)*"` | `"aaaaaab_a_"` | `"[[6:aaaaaa 6:aaaaaa ] [0: 0: ] [1:a 1:a ] [0: 0: ] ]"` | `"[[6:aaaaaa 0: ] [0: 0: ] [1:a 1:a ] [0: 0: ] ]"` |
| known-rust-reverse-suffix | yes | 225495 | 0.1 | nfa | one call | Expand(-1 $0 0٣${10é) | `"(?:[a-z]b\|)b"` | `"cbb"` | `"17:^-1 cbb 0\u0663${10\u00e9 16:-1 cbb 0\u0663${10\u00e9"` | `"15:^-1 b 0\u0663${10\u00e9 14:-1 b 0\u0663${10\u00e9"` |

| Published fault | Engine | Its example | Found by itself | Cases | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|
| A letter whose other case is longer (k) | grafana | wrong: `"nil"` | yes, one call | 3000 | Find | `"(?i:kb{0}(){3})"` | `"\u212a"` | `"3:\u212a"` | `"nil"` |
| The same, with the long s | grafana | wrong: `"nil"` | yes, one call | 19091 | FindAll(1) | `"(?i)(?<x>(s))"` | `"\u017f"` | `"[2:\u017f ]"` | `"nil"` |
| Wrong choice in a long list | grafana | wrong: `"[0 2 ]"` | yes, one call | 737203 | FindAll(-1) | `"(kk\|e\|kk\|k\|ss\|kk\|kk\|k\|ni\|k\|mk\|cb\|f\|bs\|b\|ss\|d\|bb\|k\|kb\|kc\|k)"` | `"kc"` | `"[1:k ]"` | `"[2:kc ]"` |
| A word in a list is missed | coregex | wrong: `"false"` | yes, after 1 calls | 3456681 | MatchString | `"(?:(.a\|.b).\\b(.a\|.b))+?"` | `"cbb'b"` | `"true"` | `"false"` |

51 patches, 0 not found or in error

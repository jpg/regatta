| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 60025385 | 26.6 |
| 01-lost-match-alternate-min-sentinel | yes | 17795 | 0.0 | auto | one call | FindAllString(-1) | `"(?:(){0}\| )"` | `""` | `"[0: ]"` | `"nil"` |
| 02-lost-match-backtrack-skip-prefix | yes | 37465 | 0.0 | auto | one call | Find | `"b{2}\\PL"` | `"bbb\x10"` | `"3:bb\x10"` | `"nil"` |
| 03-lost-match-rune-class-last-range | yes | 3345 | 0.0 | auto | one call | Expand | `"(?:\\p{L}())"` | `"C"` | `"4:^C,, 1:,"` | `""` |
| 04-lost-match-nfa-prefix-search-from-next | yes | 1670 | 0.0 | nfa | one call | FindAllIndex(2) | `"A"` | `"A"` | `"[[0 1 ] ]"` | `"nil"` |
| 05-lost-match-onepass-multiline-end | yes | 733730 | 0.4 | auto | one call |  | `"^(?:(?m)d$)"` | `""` | `"String=11:^(?:(?m)d$) NumSubexp=0 SubexpNames=[0: ] SubexpIndex=-1 -1 -1 Lit...` | `"String=11:^(?:(?m)d$) NumSubexp=0 SubexpNames=[0: ] SubexpIndex=-1 -1 -1 Lit...` |
| 06-position-factor-variable-repeat | no | 60025385 | 22.2 |
| 07-position-start-before-prefix-skip | yes | 1670 | 0.0 | auto | one call | Expand | `"E"` | `"ME"` | `"4:^E,, 1:,"` | `"5:^ME,, 1:,"` |
| 08-position-alternate-nullable | yes | 6071395 | 2.6 | auto | one call | Expand | `"(?:((k\|())\|(?<x>(?<e>(a)))))*"` | `"a"` | `"3:^,, 1:,"` | `"5:^a,a, 2:,a"` |
| 09-position-simplify-mixed-greedy | yes | 693415 | 0.3 | auto | one call | Expand | `"(((?<e>(?:a+?){2,}())))"` | `"aaa"` | `"9:^aaa,aaa, 4:aaa,"` | `"7:^aa,aa, 3:aa,"` |
| 10-position-repeat-inner-greedy | yes | 91500 | 0.0 | auto | one call | FindAll(1) | `"(?:((th)){1,3}?)"` | `"thth"` | `"[2:th ]"` | `"[4:thth ]"` |
| 11-capture-nfa-reuse-thread-in-capture | yes | 3905 | 0.0 | auto | one call | FindReaderSubmatchIndex | `"((.)\|()){3}"` | `"ab"` | `"[0 2 2 2 1 2 2 2 ]"` | `"[0 2 2 2 0 2 2 2 ]"` |
| 12-capture-backtrack-no-restore-unset | yes | 2790 | 0.0 | auto | one call | FindAllStringSubmatch(-1) | `"((.)\|){3}"` | `""` | `"[[0: 0: 0: ] ]"` | `"panic: runtime error: slice bounds out of range [:-1]"` |
| 13-capture-expand-leading-zero | no | 60025385 | 22.9 |
| 14-capture-onepass-prefix-skips-capture | yes | 203865 | 0.1 | auto | one call |  | `"^()"` | `""` | `"String=3:^() NumSubexp=1 SubexpNames=[0: 0: ] SubexpIndex=-1 -1 -1 LiteralPr...` | `"String=3:^() NumSubexp=1 SubexpNames=[0: 0: ] SubexpIndex=-1 -1 -1 LiteralPr...` |
| 15-capture-expand-first-name-only | yes | 933100 | 0.4 | auto | one call | ReplaceAll($1\|${2}$name$$) | `"((?<name>)\|((?<name>(?:([^}])))))(?<x>h)"` | `"th"` | `"4:t\|t$"` | `"3:t\|$"` |
| 16-empty-replace-empty-at-start | yes | 2225 | 0.0 | auto | one call | ReplaceAll(<$0>) | `"(?:())"` | `""` | `"2:<>"` | `"nil"` |
| 17-empty-nfa-stop-at-end | yes | 1670 | 0.0 | auto | one call | FindReaderSubmatchIndex | `"(?:())$"` | `"\x83"` | `"[1 1 1 1 ]"` | `"nil"` |
| 18-empty-limit-counts-rejected | yes | 5570 | 0.0 | auto | one call | FindAllStringSubmatchIndex(3) | `"(?:\\p{L}(?:c))*"` | `"cc\xe2c"` | `"[[0 2 ] [3 3 ] [4 4 ] ]"` | `"[[0 2 ] [3 3 ] ]"` |
| 19-empty-submatch-empty-is-nil | yes | 1670 | 0.0 | auto | one call | FindSubmatch | `"(?:())"` | `""` | `"[0: 0: ]"` | `"[nil nil ]"` |
| 20-empty-split-one-fewer-match | yes | 5015 | 0.0 | auto | one call | Split(3) | `"(())"` | `"can"` | `"[1:c 1:a 1:n ]"` | `"[1:c 2:an ]"` |
| 21-utf8-bytes-empty-match-width | yes | 7240 | 0.0 | auto | one call | FindAll(-1) | `"(())"` | `"\x80"` | `"[0: 0: ]"` | `"[0: ]"` |
| 22-utf8-reader-width-from-rune | yes | 4460 | 0.0 | auto | one call | FindReaderIndex(broken) | `"((\\PL))"` | `"\xbf"` | `"[0 1 ]"` | `"[0 3 ]"` |
| 23-utf8-onepass-prefix-replacement-char | yes | 8368325 | 4.0 | auto | one call |  | `"^\\x{FFFD}"` | `""` | `"String=9:^\\x{FFFD} NumSubexp=0 SubexpNames=[0: ] SubexpIndex=-1 -1 -1 Liter...` | `"String=9:^\\x{FFFD} NumSubexp=0 SubexpNames=[0: ] SubexpIndex=-1 -1 -1 Liter...` |
| 24-utf8-extract-ascii-name | no | 60025385 | 27.0 |
| 25-utf8-backtrack-step-one-byte | yes | 45770 | 0.0 | auto | one call | Expand | `"(?i)(?:([^0-x])\|(\u4e16))"` | `"\u017f"` | `""` | `"5:^\xbf,\xbf, 1:,"` |
| 26-case-min-fold-to-upper | no | 60025385 | 27.2 |
| 27-case-onepass-single-fold | yes | 1066865 | 0.6 | auto | one call | FindAllIndex(1) | `"(?i)^S(?:mas)"` | `"SmA\u017f"` | `"[[0 5 ] ]"` | `"nil"` |
| 28-case-range-has-both-cases | yes | 49655 | 0.0 | auto | one call | Expand | `"(?i)(?:([0-\\x7F]))"` | `"\u017f"` | `"7:^\u017f,\u017f, 1:,"` | `""` |
| 29-case-ascii-fold-by-bit | yes | 15570 | 0.0 | auto | one call | Expand | `"(?i:(k))"` | `"\u212a"` | `"9:^\u212a,\u212a, 1:,"` | `""` |
| 30-case-fold-flag-from-upper-lower | yes | 55730 | 0.0 | auto | one call | Expand | `"(?i:.((secretpass\u00df())?)){3}"` | `".SECReTPA\u017fs\u00df.SECRETPaSs\u1e9eA"` | `"32:^.SECReTPA\u017fs\u00df.SECRETPaSs\u1e9eA,, 14:SECRETPaSs\u1e9e,"` | `"19:^.SECReTPA\u017fs\u00df.S,, 14:SECReTPA\u017fs\u00df,"` |
| 31-boundary-simplify-repeated-assertion | yes | 110150 | 0.0 | auto | one call | FindAll(-1) | `"(()}\|(?:(?:\\b))?)"` | `"kk"` | `"[0: 0: 0: ]"` | `"[0: 0: ]"` |
| 32-boundary-nfa-multiline-anchored | yes | 3905 | 0.0 | nfa | one call | FindAllIndex(1) | `"(?m)^(?:())$"` | `"\xb5\n"` | `"[[2 2 ] ]"` | `"nil"` |
| 33-boundary-lazy-flag-sign-extension | yes | 3905 | 0.0 | auto | one call | Expand | `"(?m)^(?:())$"` | `"x"` | `""` | `"3:^,, 1:,"` |
| 34-boundary-onepass-flag-from-prefix-rune | no | 60025385 | 24.0 |
| 35-boundary-nfa-flag-at-later-start | yes | 5010 | 0.0 | nfa | one call | FindAll(-1) | `"\\b{starta-half}[a-z]"` | `"z{starta-half}d{starta-half}z"` | `"[14:{starta-half}d 14:{starta-half}z ]"` | `"[14:{starta-half}d ]"` |
| 36-longest-nfa-drop-same-start | yes | 6130 | 0.0 | auto | one call | FindReaderSubmatchIndex | `"(?:(\\PL)\|)"` | `"\n"` | `"[0 1 0 1 ]"` | `"[0 0 -1 -1 ]"` |
| 37-longest-nfa-keep-later-start | yes | 1670 | 0.0 | nfa | one call | FindAllStringSubmatchIndex(2) | `"(?:b)[a-f].\u03a3a"` | `"bf/\u03a3abca\u03a3a"` | `"[[0 6 ] [6 12 ] ]"` | `"[[6 12 ] ]"` |
| 38-longest-backtrack-empty-at-zero | yes | 3905 | 0.0 | auto | one call | FindAllIndex(-1) | `""` | `"\x81"` | `"[[0 0 ] [1 1 ] ]"` | `"[[1 1 ] ]"` |
| 39-longest-backtrack-prune-behind-match | yes | 16030 | 0.0 | auto | one call | FindAllIndex(3) | `"(?:(?:(?:[^a]in))??){0,2}"` | `"\x10in\x06in"` | `"[[0 6 ] ]"` | `"[[0 3 ] [3 6 ] ]"` |
| 40-longest-must-compile-posix-helper | no | 60025385 | 24.0 |
| 41-state-backtrack-stale-captures | yes | 2230 | 0.0 | auto | after 0 calls | FindAllStringSubmatch(-1) | `"((..)\|){3}"` | `"aba"` | `"[[2:ab 0: 2:ab ] [0: 0: 0: ] ]"` | `"[[2:ab 0: 2:ab ] [0: 0: 2:ab ] ]"` |
| 42-state-visited-not-cleared-on-exit | yes | 7235 | 0.0 | auto | after 1 calls | FindAll(-1) | `"((]+)\|.+([!]))"` | `"\x13!"` | `"[2:\x13! ]"` | `"nil"` |
| 43-state-reader-position-kept | yes | 1670 | 0.0 | auto | after 1 calls | FindReaderSubmatchIndex | `"E"` | `"E"` | `"[0 1 ]"` | `"nil"` |
| 44-state-nfa-queue-left-after-match | yes | 555 | 0.0 | auto | after 1 calls | FindReaderIndex(broken) | `"((()))"` | `"b"` | `"[0 0 ]"` | `"[8 1 ]"` |
| 45-state-nfa-stale-longest | yes | 8350 | 0.0 | nfa | its batch | FindAllStringSubmatchIndex(-1) | `"(?:(?:(?s:[^a]in))??){0,2}"` | `"gin"` | `"[[0 3 ] ]"` | `"[[0 0 ] [1 1 ] [2 2 ] [3 3 ] ]"` |
| 46-shared-onepass-captures-in-regexp | yes | 179540 | 0.1 | auto | 8 goroutines | FindStringSubmatchIndex | `"^(?:\\t)"` | `"\t"` | `"[0 1 ]"` | `"[-1 -1 ]"` |
| 47-shared-visited-global | yes | 1670 | 0.0 | auto | its batch | FindIndex | `"SAME"` | `"SAME"` | `"[0 4 ]"` | `"nil"` |
| 48-shared-find-buffer-in-regexp | yes | 22700 | 0.0 | auto | 8 goroutines | FindStringSubmatch | `"(?m)(?:b{1,3}?){0,2}bar"` | `"abbbbarbbbbbarr"` | `"[6:bbbbar ]"` | `"[7:abbbbar ]"` |
| 49-shared-last-rune-cache-in-inst | yes | 233705 | 0.1 | backtrack | 8 goroutines | FindAllStringIndex(-1) | `"(?i)\\b(?:bcks\|bckss\|bk\|cb\|cbs\|bc\|bcksc\|bckssb\|maskc\|b\|bcd\|maskcd\|k\|bs\|s\|b\|b...` | `"the quick brown fox, the quick brown fox, the quick brown fox, the quick bro...` | `"[[109 113 ] [125 127 ] ]"` | `"[[109 113 ] [125 127 ] [315 316 ] ]"` |
| 50-shared-sparse-set-in-regexp | yes | 845010 | 0.3 | nfa | 8 goroutines | FindStringSubmatchIndex | `"^(?:(?:(a*))*){2,}$"` | `" \naaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"` | `"nil"` | `"panic: runtime error: slice bounds out of range [:129] with capacity 128"` |
| known-rust-reverse-suffix | yes | 914350 | 0.5 | nfa | one call | ReplaceAllString(x) | `"(?:.abc)?a"` | `"babca"` | `"1:x"` | `"5:bxbcx"` |

| Published fault | Engine | Its example | Found by itself | Cases | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|
| A letter whose other case is longer (k) | grafana | wrong: `"nil"` | yes, one call | 4322 | FindAllIndex(1) | `"(?i)k"` | `"\u212a"` | `"[[0 3 ] ]"` | `"nil"` |
| The same, with the long s | grafana | wrong: `"nil"` | yes, one call | 62963 | Find | `"(?i)s"` | `"\u017f"` | `"2:\u017f"` | `"nil"` |
| Wrong choice in a long list | grafana | right | yes, one call | 38034 | FindAll(-1) | `"c\|kb\|bs\|f\|bs\|k\|dc\|k\|bt\|fo\|k\|kp\|b\|bd\|e\|dk\|cd\|c\|kd\|d\|bk"` | `"bk"` | `"[1:b 1:k ]"` | `"[2:bk ]"` |
| A word in a list is missed | coregex | right | yes, after 1 calls | 2840614 | MatchString | `"\\b(?:error\|mask\|fatal)\\b"` | `" mask"` | `"true"` | `"false"` |

51 patches, 6 not found or in error

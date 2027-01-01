# Faults in the gaps

`check reach` named kinds of pattern, text and call that no run had tried. These faults need just those. Each patch
applies alone to every form of our own engine.

```
bin/check faults -dir faults/gaps -engines regolar -cases 10000000 -long 30s
```

"Before" says whether the cases of Regatta 4847aa4 found the fault, from before the gaps were closed, with the same
flags. They found 4 of 12. The cases of today find all. 01 was in code that Regolar no longer has, so it is not here.

| Fault | File | What is wrong | It takes | Before |
|---|---|---|---|---|
| 01 first-bytes-at-the-edges | word.go | a class that starts at the last character of two or three bytes takes all its characters for as long as that one | `[\x{7FF}-\x{E000}]a`, and a text long enough to read four bytes at once | no |
| 02 too-many-bytes-are-a-character | dfa.go | a character written with three bytes that needs two is read as if it were valid | such bytes | yes |
| 03 must-compile-quotes-otherwise | regexp.go | the panic of `MustCompile` quotes the pattern in another way | a pattern that Go refuses, and a look at the panic | no |
| 04 match-loses-the-error | regexp.go | `Match` returns no error for a pattern that Go refuses | the same, for the functions of the package | no |
| 05 unmarshal-clears-the-old | regexp.go | `UnmarshalText` clears the Regexp when the new pattern is refused | a look at the Regexp after the error | no |
| 06 long-prefix-cut | regexp.go | of a literal prefix, 255 bytes are kept | a word of more than 255 bytes | no |
| 07 start-at-most-64-KB-back | dfapos.go | the way back to the start of a match stops after 64 KB | a match longer than that | yes |
| 08 nested-100-deep | dfa.go | of choices inside one another, only the first 100 are followed | as many, before a character is read | yes, by a repeat of repeats |
| 09 all-matches-within-32-KB | regexp.go | when all matches are asked for with their groups, those after 32 KB get none | a long text with matches near its end, and a call for all of them | no |
| 10 match-kept-in-the-worker | dfamem.go, regexp.go | the last match is kept with the DFA's memory, which a search inside the caller's function takes over | a function that searches in the middle of `ReplaceAllStringFunc`, or several goroutines | yes, by several goroutines |
| 11 results-share-an-array | regexp.go | all matches of one call lie in one array with room behind each, so adding to one changes the next | a caller that adds to a result | no |
| 12 too-many-patterns | dfamem.go | the count of patterns that may get a DFA is thrown away when it holds 4,096 of them, and the next search panics | as many patterns in use, with little garbage in between | no |

The new cases missed six of them at first: 01, 05, 08, 11, 12, and a tenth that turned out to change nothing and gave way
to this one. For them came texts long enough to read several bytes at once in the complete lists, a look at the old
Regexp, nesting that the parser does not join, results that are kept and added to, and a batch that uses 10,000 patterns
in turn.

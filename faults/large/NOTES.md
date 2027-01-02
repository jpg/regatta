# Planted faults of size

Each patch applies alone to every form of our own engine. They need sizes that ordinary patterns seldom have. That is
what they are for: to try the patterns of `check run -large` and, in `cost/`, the figures of `check cost`.

```
bin/check faults -dir faults/large -engines regolar -large -long 3m              # 01 to 05
bin/check faults -dir faults/large -engines regolar -long 60s -only 06           # 06
bin/check faults -dir faults/large -engines regolar -states -long 60s -only hash # 07
bin/check faults -dir faults/large/cost -cost -long 3m
```

`-cost` runs `check cost` with and without the mistake, on the same cases, 200 at a time. A pattern counts if it goes over
the line of `check cost` and takes at least twice the time or the memory that it takes without the mistake, and does so
three times more. One that is used alone is enough, and it takes three of those used in turn. It is a find too if they
keep more memory than they may.

## Wrong answers

| Fault | File | What is wrong | It takes |
|---|---|---|---|
| 01 recent-class-in-a-byte | dfaclass.go | the class of a character seen a moment ago is kept in 8 bits | over 256 kinds of character |
| 02 classes-not-numbered-again | dfaclass.go | classes keep the numbers that splitting left, so that of an ASCII character can pass 255, and the table for ASCII holds bytes | over 256 kinds, and classes in ASCII |
| 03 first-64-threads | dfa.go | two states are taken as equal if as many threads wait in both and the first 64 are the same | states of more than 64 threads |
| 04 names-in-16-bits | dfapos.go | the name of the next state is cut to 16 bits. A name is the place of its row, so wide rows use the numbers up | over 65,536 places: many states, many kinds of character |
| 05 at-most-1000-threads | dfa.go | further threads are dropped | a state with more than 1,000 threads |
| 06 ends-in-16-bits | dfa.go | where a state's threads end is cut to 16 bits | over 65,536 threads in all states together, so a table that has grown, and it grows only if 512 KB of text or more are left |
| 07 hash-stops-growing | dfa.go | the hash table stays at 4,096 places, so that looking for a free one never ends | over 4,096 states |

## Right answers, at a cost

| Fault | File | What is wrong | What it costs |
|---|---|---|---|
| 01 threads-not-counted | dfa.go | the threads of states are not counted as memory | memory |
| 02 places-for-bytes | dfa.go | places are counted where bytes are meant, so a table can have four times its room | memory |
| 03 state-by-search | dfa.go | a state is looked for among all others, not by its hash | time, for a DFA with many states |
| 04 ranges-from-the-first | dfaclass.go | each set of characters is compared with every range, not only with those it covers | time, when a DFA is made for a pattern with many of both |
| 05 never-gives-up | dfa.go | the DFA goes on when it makes states as fast as it reads | time |

01 to 06 were planted before the patterns were written. 04 was missed at first: lists of many classes put so many threads
into each state that there was no room for many wide rows. Chains of classes, one after the other, were added for it.
It still takes 30,000 to 90,000 cases with most seeds, and sometimes more.
07 needs more states than there is room for with most large patterns, so it takes the small ones of `-states`.

Two others were dropped, because on a closer look neither could change anything: one that took a state too large for an
empty table for a dead one, and one that kept a pattern before there was memory for it, which Regolar asks about earlier.

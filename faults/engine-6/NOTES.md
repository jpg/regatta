# Planted faults in the worker kept for a loop over matches, in a DFA that grows, and in the backtracker's marks

To run them:

	go run ./cmd/check faults -dir faults/engine-6 -engines regolar -long 60s
	go run ./cmd/check faults -dir faults/engine-6 -engines regolar -jumps -long 30s -only 1
	go run ./cmd/check faults -dir faults/engine-6 -engines regolar -states -long 200s -only growing

All are found. (08 and 11 were in code that Regolar no longer has.) Faults 04 and 05 need `-states`, and 04 about 47,000 of its cases, which take 20 seconds
alone and over a minute beside other runs: the ordinary texts are too short for a table to grow.

Fault 07 was found only by luck at first: after 11 million cases in one run, and not in 21 million in two others. Between
two matches a loop gives its worker up for a moment, and another goroutine has to take it just then. So one batch in 200
now has 8 goroutines go through hundreds of matches with the same pattern. That finds it within a million cases, with each
of ten seeds. It sometimes stops the whole program with "concurrent map writes", which counts as found.

Code of the caller makes that moment much longer, and the methods that allow it (`_All` and the others) are not public in
Go 1.27. Once they are, the checker should call them.

Fault 10 is a mistake that was really made: no room for the groups of a match late in a long text.
`check run` found it in the first minute, and Go's and Regolar's tests did not.

Faults 11 and 12 were really made too, and stood in several versions. Both are about surrogates, which a
pattern can name and no text can hold:

- 11: the filter of first bytes took a class that starts among the surrogates for empty, since U+FFFD, which Go
  writes for a surrogate, sorts after the end of the class. Real matches were missed.
- 12: a pattern that is one word with a surrogate matched U+FFFD in the text.

Runs of 60 to 100 million ordinary cases missed both again and again. 200 million for each form found 12 in one
batch of 81,000. So `-jumps` makes such patterns often now: it finds 11 after 1.5 million cases and 12 after
163,000. Ordinary runs without `-jumps` missed 12 in 21 million.

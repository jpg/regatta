# Planted faults in the version of Regolar that is in `engine/`

It has four changes, one after the other, and the first figure of a name is the change that has the mistake. To run them:

	go run ./cmd/check faults -dir faults/candidate-1 -engines regolar -long 30s
	go run ./cmd/check faults -dir faults/candidate-1 -engines regolar -states -long 200s -only 301

All 26 are found: 25 within 3 million ordinary cases, and 301, a table that grows and forgets its state, only with
`-states`, as ordinary texts are too short for a table to grow.

Two more were tried and can change no answer that a caller sees:

- The backward pass reads bytes from before the place where the search began. A search goes on at the end of a match,
  which is never inside a rune. Regolar's `TestDFAPlace` starts searches there too, and finds it.
- The NFA starts threads at later places when the match is known. They come after those of the right start, which wins.
  That costs only time.

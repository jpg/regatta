# Planted faults in the searches for words, and the jumps

Each patch puts one mistake into `word.go`, `dfa.go` or `dfapos.go` of Regolar. To run them:

	go run ./cmd/check faults -dir faults/engine-4 -engines regolar -jumps -long 45s

There were 17, and `check run -jumps` found them all, each in about a second. In its first form it missed six: it had no
classes with ranges, no `\B`, and no invalid bytes or surrogates in its texts. The five here still fit Regolar. The others
were in code that it no longer has.

Two more were tried and can change no answer, so they are not here:

- A jump that stops one byte before the end. The last byte is then read as usual.
- After a jump, reading only the last byte again, not the last rune. All runes but one lead back to the same
  state, so what the last one was does not matter.

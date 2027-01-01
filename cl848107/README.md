# CL 848107

`regexp/` is Go's regexp with the lazy DFA that Alexandre Daubois proposed on 13 October 2026 in [CL 848107](https://go-review.googlesource.com/c/go/+/848107), patch set 2, commit 5e621b04. The work is Alexandre's and is under Go's licence, in `LICENSE`.

`hook.patch` is ours. It lets the checker lift the DFA's limits and count what it did, and changes nothing without a hook. `scripts/get-cl848107.sh` and `scripts/vendor-cl848107.sh` make this folder again. The timings use the change without the patch.

| Engine | What it is |
|---|---|
| `dfa` | The change as written |
| `dfa-all` | Every search goes to the DFA, except with Longest, POSIX and readers |
| `dfa-full` | The same as `dfa-all`, without the pause of 64 searches after the cache fills. Not part of `cl848107`; it is for `check run -states` |
| `dfa-pause` | The same as `dfa-all`, with room for 100 states instead of 2,048 |
| `dfa-tiny` | The same as `dfa-all`, with room for 8 states, one remembered non-ASCII step for each, and no pause after the cache fills |

`regexp.go`, which the change does not touch, is Go 1.27.5's here. The development version of Go that the change is based on had faults of its own in `Split`, which are not the DFA's: the checker finds the same 12,118 differences in 7.4 million cases with and without the change.

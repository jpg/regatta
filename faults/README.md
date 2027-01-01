# Planted mistakes

Each patch puts one small, believable mistake into an engine. `check faults` builds a copy of the checker with each in
turn and sees whether it finds it. A copy without any has to pass. Nothing in the repository is changed.

| Folder | Number | The mistakes are in | To run them |
|---|---|---|---|
| here | 51 | Go's `regexp`, in `hooked/`. One is a mistake that Rust's regex once had | `bin/check faults` |
| `second/`, `third/` | 20 each | the same. Eight of the third set show only on long texts | `bin/check faults -dir faults/second` |
| `dfa/` | 12 | the lazy DFA of CL 848107 | `bin/check faults -dir faults/dfa -engines cl848107` |
| `candidate-1/` | 26 | Regolar, in each of its four changes | [notes](candidate-1/NOTES.md) |
| `engine-4/`, `engine-5/`, `engine-6/` | 5, 7 and 10 | Regolar's searches for words, its jumps, and the DFAs it keeps | notes in each |
| `gaps/` | 11 | Regolar, where `check reach` said that no run had looked | [notes](gaps/NOTES.md) |
| `large/` | 7, and 5 in `large/cost/` | Regolar. They show only with large patterns or long texts, or cost only time or memory | [notes](large/NOTES.md) |

Without `-dir`, `-engines` and `-only` it also tries four known faults in Grafana's fork and Coregex as they were published.

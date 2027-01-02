# A rare bug in Go: a surrogate matches U+FFFD

Go's `regexp` can say that a pattern matches `�`, the replacement character U+FFFD, when it does not. That happens with a
surrogate in the pattern:

```go
re := regexp.MustCompile(`^\x{DC04}$`)
re.MatchString("\ufffd")                             // true, and wrong
re.MatchReader(strings.NewReader("\ufffd"))          // false
regexp.MustCompile(`\x{DC04}`).MatchString("\ufffd") // false
```

Surrogates are the numbers U+D800 to U+DFFF. UTF-16 writes an emoji, or any other character beyond U+FFFF, as two of them.
They are not characters, and UTF-8 has no bytes for them. So no text in a Go string has one, and a surrogate in a pattern
should match nothing there.

## Have you hit it?

All of this has to come together:

- **A surrogate is written out in the pattern,** as `\x{D800}` to `\x{DFFF}`.
- **It is in the fixed text at the start.** The pattern begins with `\A`, or with `^` and no `(?m)`. Between that and the
  surrogate there is no group that captures, no choice, no `*`, `+`, `?` or `{2,3}`, and no class of several characters.
- **Go uses its one-pass matcher.** It does so if each character of the text leaves only one way to go on. A pattern with
  a repeat of no fixed length, or a choice between words, also has to end in `$` or `\z`.
- **The text has `�` in that place.** It often comes from a program that could not decode something. `encoding/json`, for
  example, puts it for half a pair of surrogates.
- **The text is a `string` or a `[]byte`,** not a reader.

| Matches `�`, and should not | Does not |
|---|---|
| `^\x{DC04}$`, `\A\x{DC04}\z`, `^[\x{DC04}]$`, `(?i)^\x{DC04}$` | `\x{DC04}`, `(?m)^\x{DC04}$`, `^(\x{DC04})$` |
| `^\x{DC04}x*$` | `^\x{DC04}x*`, `^x*\x{DC04}$` |
| `^\x{D83D}\x{DE00}`, on `��` | `^\x{D83D}[\x{DE00}-\x{DE4F}]`, on `��` |

The same happens with each of the 2,048 surrogates, in every version we ran: Go 1.25, 1.26, 1.27 and the `regexp` of
1.28's first release candidate. The code that does it came with Go 1.3.

## What to do

Take the surrogate out of the pattern. It cannot find what it was meant for.

- **To match an emoji,** write it as it is, or as one number: `^\x{1F600}`. Patterns for JavaScript, Java or C# may have
  two surrogates in its place, such as `\uD83D\uDE00`.
- **To match `�`,** write `\x{FFFD}`. That also matches each byte that is not valid UTF-8.

## Why it happens

For a pattern with a fixed start, the one-pass matcher first compares that start with the text, as bytes.
`onePassPrefix`, in Go's `regexp/onepass.go`, collects it with `strings.Builder.WriteRune`, which writes a surrogate as
U+FFFD. Then the bytes are the same as those of a real `�`. Go's other matchers, the backtracker and the NFA, compare
characters. So does the one-pass matcher when it reads from a reader.

`LiteralPrefix` is wrong for the same reason: it says that `\x{DC04}` is the text `"\ufffd"` and nothing else.

**A possible fix:** the loop in `onePassPrefix` stops at U+FFFD already. It should stop at a surrogate too, which is any character
for which `utf8.ValidRune` is false, and so should the loop in `Prog.Prefix` in `regexp/syntax`. We tried that. The
patterns on the left above no longer match, and Go's own tests pass.

We found no report of this in Go's issue tracker on 2 January 2027.

## What Regatta does with it

Regatta asks for Go's answer, and here too. A program that moves to another engine should not see a change, not even for
the better.

- **An engine as it is released** has to say `true` for the example above. If it says `false`, that is a difference like any
  other, and the run fails. The report adds that Go's backtracker and NFA say so too. Then you know that your engine does
  not have Go's bug, and can decide what to do.
- **A form that is made to search where Go would use the one-pass matcher** can't know Go's answer. In each search it may
  give the one that Go's backtracker and NFA both give, and nothing else. The report counts that in the column
  `Go's bug`, shows an example, and the run passes. Of Regolar's five forms, four are of this kind. The one that people
  use gives Go's answer.

Every run meets the bug, as two such patterns are in the [list that it tries first](../internal/check/failures.txt).

Found by comparing Go's own matchers with each other on generated patterns.

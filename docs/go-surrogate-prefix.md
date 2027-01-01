# A fault in Go: an anchored pattern with a surrogate matches U+FFFD

Go's matchers do not agree with each other on one kind of pattern. Patterns that meet this are left out of every run, and counted.

**Go version:** 1.27.5. The function is the same in 1.28rc1, which was read but not run.

```go
regexp.MustCompile(`^\x{DC04}$`).MatchString("\ufffd") // true
regexp.MustCompile(`\x{DC04}`).MatchString("\ufffd")   // false
```

The two should agree, and false looks right to us. U+DC04 is a surrogate, so no text can hold it, and U+FFFD is another rune.

**Cause:** `onePassPrefix` gathers the literal start of an anchored pattern with `strings.Builder.WriteRune`. That writes a surrogate as U+FFFD. `doOnePass` then compares these bytes with the text. Go's other matchers compare runes and give the right answer.

**A possible fix:** the loop stops at `utf8.RuneError` already. It could stop at every rune for which `utf8.ValidRune` is false. `Prog.Prefix` in `regexp/syntax` gathers its prefix the same way, so `LiteralPrefix` reports U+FFFD for `\x{DC04}` too.

**How much it matters:** little. It needs a surrogate written out in an anchored pattern.

Found by comparing Go's own matchers with each other on generated patterns.

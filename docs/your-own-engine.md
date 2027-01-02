# Check an engine of your own

Regatta can check any Go package that has the functions and methods of `regexp`. It takes one file with one call.

## Add it

1. Clone Regatta, and get your package: `go get example.com/you/regexp`. Or copy its folder into the clone, for
   example to `yours/regexp`. Then you can also plant mistakes in it, as below.
2. Write `internal/check/yours.go`:

   ```go
   package check

   import "example.com/you/regexp"

   func init() {
   	engines["yours"] = func() *Engine {
   		return newEngine(regexp.Compile, regexp.CompilePOSIX, regexp.MustCompile, regexp.MustCompilePOSIX,
   			regexp.QuoteMeta, regexp.Match, regexp.MatchString, regexp.MatchReader)
   	}
   }
   ```

3. Build it and make a first run:

   ```
   go build -o bin/check ./cmd/check
   bin/check run -engines yours
   ```

The compiler names any method that your `Regexp` lacks. Wrap it in a type that has the missing ones, for example by
asking Go's `regexp` for them. What those say then says nothing about your engine.

Your package needs the names and types of Go's, so `Compile` has to return its own `*Regexp`. An engine in another
language needs a Go package around it.

## Read a difference

Each comes with the pattern, the text, both answers, and a command that repeats it. Regatta makes the case as small as it
can first. Some need earlier calls, or several goroutines at once. Then the command repeats the whole batch:

```
bin/check one -engine yours -mode perl -method FindString -pattern '(?i)kelvin' -e -text '\u212Aelvin'
bin/check run -engines yours -seed 7 -first 1234 -batches 1 -workers 1
```

A call that takes longer than 30 seconds ends the run. It prints where every goroutine is, and then `HANG` with the
command. `-hang 2m` waits longer.

If the report says that Go's backtracker and NFA say so too, your engine has met [a rare bug in Go](go-surrogate-prefix.md)
and does not have it.

If your engine differs from Go on purpose, those differences will fill the report. Leave such patterns out in `compile`,
or change the engine's answer in a wrapper.

## Make every kind of run

The first run has only short texts. Many mistakes hide from it. These go on for about half an hour in all:

```
ENGINES=yours scripts/night.sh
```

Then, for time and memory, and for races:

```
bin/check growth -engines yours           # does the time grow faster than Go's with the length of the text?
bin/check cost -engine yours              # very large patterns, one alone and 60 in turn, next to Go
go run -race ./cmd/check run -engines yours -for 1m
```

Use more than one seed (`-seed 2`). A mistake that shows in very few cases is missed by some runs and found by others.

## Lower its limits

An engine that picks between ways to search does so by size: how long the text is, how many states there are, how much
memory is left. Random cases seldom come near those limits, so the code behind them is hardly tried. We found most of
the mistakes in clearing a DFA's table only after we had made the table small.

So check a second form of your engine in which each limit is near zero, next to the one that you ship. Regolar has five:
as written, with the DFA for every search, with little room and a pause, with room for only eight states, and with so
little memory that patterns push each other out. `scripts/vendor-engine.sh` makes them, and `internal/check/own.go`
names them.

A form that searches where Go would use its one-pass matcher also needs `Forced` set to true, as in `own.go`. It can't
know of [Go's bug](go-surrogate-prefix.md), which that matcher has.

## Plant mistakes in it

No differences can also mean that nobody looked. So make small mistakes of the kind that you fear, one patch for each,
and see whether they are found:

```
bin/check faults -dir faults/yours -engines yours -long 60s
```

A patch names its files from the top of the repository, such as `+++ b/yours/regexp/exec.go`. The command builds a copy
of the checker with each patch in turn, and one without any, which has to pass. Write the patches without looking at how
Regatta makes its cases, or ask somebody else to. Otherwise you plant only what you know it finds.

## See what was never tried

This makes every kind of run and lists what none of them came to: lines of your engine, if its folder is in the clone,
and kinds of pattern, text and call, alone and two at a time. [What we learned from it](reports/reach-arm64.md).

```
bin/check reach -engine yours=./yours/regexp
```

## Time it

`bin/time` puts a folder in the place of Go's `src/regexp`, so that Go's benchmarks, ours and whole programs are built
with it unchanged. It can import only the standard library then, and a `syntax` package of its own beside it.

```
go build -o bin/time ./cmd/time
bin/time -engines go,go-again,yours=yours/regexp -suites go,go-syntax,cases -out .cache/time/yours
```

`go-again` is Go a second time. If it seems to differ from `go`, the machine is too busy to tell.

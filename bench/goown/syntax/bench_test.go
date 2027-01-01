// Copyright 2011 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package syntax holds the benchmarks of Go's own regexp/syntax package,
// copied from prog_test.go in Go 1.27.5.
package syntax

import (
	. "regexp/syntax"
	"testing"
)

func BenchmarkEmptyOpContext(b *testing.B) {
	for i := 0; i < b.N; i++ {
		var r1 rune = -1
		for _, r2 := range "foo, bar, baz\nsome input text.\n" {
			EmptyOpContext(r1, r2)
			r1 = r2
		}
		EmptyOpContext(r1, -1)
	}
}

var sink any

func BenchmarkIsWordChar(b *testing.B) {
	const chars = "Don't communicate by sharing memory, share memory by communicating."
	for i := 0; i < b.N; i++ {
		for _, r := range chars {
			sink = IsWordChar(r)
		}
	}
	if sink == nil {
		b.Fatal("Benchmark did not run")
	}
	sink = nil
}

package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/jpg/regatta/internal/check"
)

// growth looks for searches that cost more than Go's as the text grows, and
// for patterns that hold more memory.
func growth(args []string) {
	fs := flag.NewFlagSet("growth", flag.ExitOnError)
	list := fs.String("engines", strings.Join(check.GoEngines, ","), "engines, separated by commas")
	seed := fs.Uint64("seed", 1, "seed")
	limit := fs.Duration("for", 10*time.Second, "time for each engine")
	patterns := fs.String("patterns", "", "file of further patterns")
	examples := fs.Int("examples", 3, "examples to print for each engine")
	fs.Parse(args)
	bad := false
	for name := range strings.SplitSeq(*list, ",") {
		st, found, err := check.CheckGrowth(name, *seed, *limit, *patterns)
		if err != nil {
			fatal(err)
		}
		fmt.Printf("%s: %d patterns, %d compared at 500 to 4000 bytes, %d grow faster than in Go. Each used pattern keeps %d bytes, Go's %d\n", name, st.Patterns, st.Compared, len(found), st.Live, st.LiveGo)
		for i, g := range found {
			if i < *examples {
				fmt.Println(g)
			}
			bad = true
		}
	}
	if bad {
		os.Exit(1)
	}
}

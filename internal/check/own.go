package check

import (
	allform "github.com/jpg/regatta/engine/all"
	evictform "github.com/jpg/regatta/engine/evict"
	ownform "github.com/jpg/regatta/engine/own"
	pauseform "github.com/jpg/regatta/engine/pause"
	tinyform "github.com/jpg/regatta/engine/tiny"
)

// OwnEngines are the forms of our own engine, made by scripts/vendor-engine.sh:
// as written, then for every search it can run, then with room for 100 states
// and a pause when they fill, then with room for 8 and no pause, then with so
// little memory in all that patterns push each other out.
var OwnEngines = []string{"own", "own-all", "own-pause", "own-tiny", "own-evict"}

func init() {
	engines["own"] = func() *Engine {
		e := newEngine(ownform.Compile, ownform.CompilePOSIX, ownform.MustCompile, ownform.MustCompilePOSIX, ownform.QuoteMeta, ownform.Match, ownform.MatchString, ownform.MatchReader)
		e.Global = ownform.HookStats
		return e
	}
	engines["own-all"] = func() *Engine {
		e := newEngine(allform.Compile, allform.CompilePOSIX, allform.MustCompile, allform.MustCompilePOSIX, allform.QuoteMeta, allform.Match, allform.MatchString, allform.MatchReader)
		e.Global = allform.HookStats
		e.Forced = true
		return e
	}
	engines["own-pause"] = func() *Engine {
		e := newEngine(pauseform.Compile, pauseform.CompilePOSIX, pauseform.MustCompile, pauseform.MustCompilePOSIX, pauseform.QuoteMeta, pauseform.Match, pauseform.MatchString, pauseform.MatchReader)
		e.Global = pauseform.HookStats
		e.Forced = true
		return e
	}
	engines["own-tiny"] = func() *Engine {
		e := newEngine(tinyform.Compile, tinyform.CompilePOSIX, tinyform.MustCompile, tinyform.MustCompilePOSIX, tinyform.QuoteMeta, tinyform.Match, tinyform.MatchString, tinyform.MatchReader)
		e.Global = tinyform.HookStats
		e.Forced = true
		return e
	}
	engines["own-evict"] = func() *Engine {
		e := newEngine(evictform.Compile, evictform.CompilePOSIX, evictform.MustCompile, evictform.MustCompilePOSIX, evictform.QuoteMeta, evictform.Match, evictform.MatchString, evictform.MatchReader)
		e.Global = evictform.HookStats
		e.Forced = true
		return e
	}
}

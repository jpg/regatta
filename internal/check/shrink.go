package check

import (
	"runtime"
	"time"
)

var refEngine = must(NewEngine("ref"))

// Compare runs one case with freshly compiled patterns, after the calls in
// before, and returns both answers.
func Compare(engine string, c Call, before []Call) (want, got string, err error) {
	e, err := NewEngine(engine)
	if err != nil {
		return "", "", err
	}
	rr, err1 := compile(refEngine, c.Pattern, c.Mode)
	// Calls with the same pattern and mode share one compiled Regexp.
	type key struct{ pat, mode string }
	compiled := map[key]Regexp{}
	get := func(c Call) (Regexp, error) {
		k := key{c.Pattern, c.Mode}
		if re := compiled[k]; re != nil {
			return re, nil
		}
		re, err := compile(e, c.Pattern, c.Mode)
		if err == nil {
			compiled[k] = re
		}
		return re, err
	}
	for _, b := range before {
		re, err := get(b)
		if m, ok := FindMethod(b.Method); ok && err == nil {
			m.call(e, re, b.Text, textBytes(b.Text, b.Nil), nil)
		}
	}
	er, err2 := get(c)
	m, ok := FindMethod(c.Method)
	switch {
	case err1 != nil && err2 != nil && ok && m.pkg != nil:
		rr, er = refused{pat: c.Pattern}, refused{pat: c.Pattern}
	case err1 != nil || err2 != nil:
		show := func(err error) string {
			if err == nil {
				return "compiles"
			}
			return err.Error()
		}
		return show(err1), show(err2), nil
	}
	if c.Method == "" {
		return string(describe(rr, nil)), string(describe(er, nil)), nil
	}
	if !ok {
		return "", "", errNoMethod(c.Method)
	}
	return string(m.call(refEngine, rr, c.Text, textBytes(c.Text, c.Nil), nil)), string(m.call(e, er, c.Text, textBytes(c.Text, c.Nil), nil)), nil
}

type errNoMethod string

func (e errNoMethod) Error() string { return "unknown method " + string(e) }

// flushPools empties every sync.Pool, so that a replay starts clean. Two
// collections are needed: the first only moves the contents aside.
func flushPools() {
	runtime.GC()
	runtime.GC()
}

// shrink makes d's example as small as it can within a time limit. If the
// call is right when made first, it looks for the earlier calls that matter.
func shrink(d *Difference) {
	if d.Kind == "text-changed" || d.Kind == "quotemeta" {
		return
	}
	orig, limit := *d, 3*time.Second
	if len(d.Text) > 256<<10 {
		limit = 10 * time.Second
	}
	if shrinkFrom(d, nil, limit, false) {
		// Confirm with clean pools, in case the searches above left the
		// fault in them.
		flushPools()
		if fails(d, d.Pattern, d.Text, nil) {
			d.Before, d.Alone, d.Shrunk = nil, true, true
			if d.Kind == "concurrent" || d.Kind == "in turn" {
				d.Kind = "result"
			}
			return
		}
	}
	before := orig.Before
	*d = orig
	if d.Kind == "concurrent" || len(before) == 0 || !shrinkFrom(d, before, 20*time.Second, true) {
		*d = orig
		return
	}
	d.Shrunk = true
}

// fails reports whether the engine still gives a wrong answer of the same
// kind, and if so keeps both answers in d.
func fails(d *Difference, pat, text string, before []Call) bool {
	if pat != d.Pattern && goFault(pat, d.Mode) && !goFault(d.Pattern, d.Mode) {
		return false // another fault, which would hide this one
	}
	_, err := compile(refEngine, d.Pattern, d.Mode)
	_, err1 := compile(refEngine, pat, d.Mode)
	if (err == nil) != (err1 == nil) {
		return false
	}
	want, got, err := Compare(d.Engine, Call{pat, d.Mode, d.Method, text, d.Nil && text == ""}, before)
	if err != nil || want == got {
		return false
	}
	if d.Kind != "compile" && (want == "compiles" || got == "compiles") {
		return false
	}
	if d.Kind != "compile" && onlyNil(want, got) != (d.Kind == nilOnly) {
		return false
	}
	now := Difference{Pattern: pat, Mode: d.Mode, Method: d.Method, Text: text, Nil: d.Nil && text == "", Got: got}
	if must(NewEngine(d.Engine)).Forced && now.GoFault() {
		return false // Go's own
	}
	d.Want, d.Got = want, got
	return true
}

func shrinkFrom(d *Difference, before []Call, limit time.Duration, flush bool) bool {
	deadline := time.Now().Add(limit)
	late := func() bool { return time.Now().After(deadline) }
	try := func(pat, text string, before []Call) bool {
		if late() {
			return false
		}
		if flush {
			flushPools()
		}
		// A smaller case can send a faulty engine round for ever. Then its
		// goroutine is left to it, and the smallest case so far has to do.
		type answer struct {
			d  Difference
			ok bool
		}
		c := make(chan answer, 1)
		go func(d Difference) {
			ok := fails(&d, pat, text, before)
			c <- answer{d, ok}
		}(*d)
		select {
		case a := <-c:
			if a.ok {
				d.Want, d.Got = a.d.Want, a.d.Got
			}
			return a.ok
		case <-time.After(time.Until(deadline) + time.Second):
			return false
		}
	}
	pat, text := d.Pattern, d.Text
	if !try(pat, text, before) {
		return false
	}
	for changed := true; changed; {
		changed = false
		if len(before) > 0 {
			l := cut(before, late, func(l []Call) bool { return try(pat, text, l) })
			changed = len(l) < len(before)
			before = l
		}
		t := string(cut([]byte(text), late, func(b []byte) bool { return try(pat, string(b), before) }))
		p := string(cut([]rune(pat), late, func(r []rune) bool { return try(string(r), t, before) }))
		changed = changed || len(t) < len(text) || len(p) < len(pat)
		pat, text = p, t
	}
	d.Pattern, d.Text, d.Before = pat, text, before
	return true
}

// cut removes parts of l, large ones first, while ok holds, until it is late.
func cut[T any](l []T, late func() bool, ok func([]T) bool) []T {
	for size := (len(l) + 1) / 2; size > 0; size /= 2 {
		for i := 0; i < len(l) && !late(); {
			j := min(len(l), i+size)
			try := append(append([]T{}, l[:i]...), l[j:]...)
			if ok(try) {
				l = try
			} else {
				i = j
			}
		}
	}
	return l
}

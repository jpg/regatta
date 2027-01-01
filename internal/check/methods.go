package check

import (
	"bytes"
	"encoding"
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// An encoder writes results in a form that is equal only for equal results.
// Nil and empty are different, and every string carries its length.
type encoder struct{ buf []byte }

func (e *encoder) raw(s string) { e.buf = append(e.buf, s...) }
func (e *encoder) bool(v bool)  { e.buf = strconv.AppendBool(e.buf, v) }
func (e *encoder) int(v int)    { e.buf = append(strconv.AppendInt(e.buf, int64(v), 10), ' ') }
func (e *encoder) str(s string) {
	e.buf = strconv.AppendInt(e.buf, int64(len(s)), 10)
	e.buf = append(e.buf, ':')
	e.buf = append(e.buf, s...)
	e.buf = append(e.buf, ' ')
}
func (e *encoder) bytes(b []byte) {
	if b == nil {
		e.raw("nil ")
		return
	}
	e.str(string(b))
}

// slice also records whether the result can be extended over the text.
func (e *encoder) slice(b []byte) {
	e.bytes(b)
	if cap(b) != len(b) {
		e.raw("+cap ")
	}
}

func list[T any](e *encoder, l []T, elem func(T)) {
	if l == nil {
		e.raw("nil ")
		return
	}
	e.raw("[")
	for _, v := range l {
		elem(v)
	}
	e.raw("] ")
}
func (e *encoder) ints(l []int)       { list(e, l, e.int) }
func (e *encoder) intss(l [][]int)    { list(e, l, e.ints) }
func (e *encoder) strs(l []string)    { list(e, l, e.str) }
func (e *encoder) strss(l [][]string) { list(e, l, e.strs) }
func (e *encoder) slices(l [][]byte)  { list(e, l, e.slice) }

// runeReader gives out s one character at a time and fails at the end with
// err. It has no other methods an engine could use to skip ahead.
type runeReader struct {
	s   string
	err error
}

func (r *runeReader) ReadRune() (rune, int, error) {
	if r.s == "" {
		return 0, 0, r.err
	}
	c, n := utf8.DecodeRuneInString(r.s)
	r.s = r.s[n:]
	return c, n, nil
}

var errBroken = errors.New("broken reader")

// searchingReader searches with the same pattern while that is reading.
type searchingReader struct {
	runeReader
	re Regexp
}

func (r *searchingReader) ReadRune() (rune, int, error) {
	if len(r.s)%64 < 2 {
		r.re.FindStringSubmatchIndex(r.s[:min(len(r.s), 100)])
	}
	return r.runeReader.ReadRune()
}

// A Method runs one method of Regexp on a text and records the result.
type Method struct {
	Name   string
	Reader bool // reads an io.RuneReader
	All    bool // may search once for each match
	Few    bool // stops after three matches at most
	run    func(re Regexp, s string, b []byte, e *encoder)
	pkg    func(p funcs, pat, s string, b []byte, e *encoder) // instead of run, for functions of the package
}

// Methods lists every way a pattern is run on a text.
var Methods = buildMethods()

func buildMethods() []Method {
	var ms []Method
	add := func(name string, run func(re Regexp, s string, b []byte, e *encoder)) {
		ms = append(ms, Method{
			Name:   name,
			Reader: strings.Contains(name, "Reader"),
			All:    strings.Contains(name, "All") || strings.HasPrefix(name, "Split"),
			Few:    strings.HasSuffix(name, "(0)") || strings.HasSuffix(name, "(1)") || strings.HasSuffix(name, "(2)") || strings.HasSuffix(name, "(3)"),
			run:    run,
		})
	}
	add("Match", func(re Regexp, s string, b []byte, e *encoder) { e.bool(re.Match(b)) })
	add("MatchString", func(re Regexp, s string, b []byte, e *encoder) { e.bool(re.MatchString(s)) })
	add("Find", func(re Regexp, s string, b []byte, e *encoder) { e.slice(re.Find(b)) })
	add("FindString", func(re Regexp, s string, b []byte, e *encoder) { e.str(re.FindString(s)) })
	add("FindIndex", func(re Regexp, s string, b []byte, e *encoder) { e.ints(re.FindIndex(b)) })
	add("FindStringIndex", func(re Regexp, s string, b []byte, e *encoder) { e.ints(re.FindStringIndex(s)) })
	add("FindSubmatch", func(re Regexp, s string, b []byte, e *encoder) { e.slices(re.FindSubmatch(b)) })
	add("FindStringSubmatch", func(re Regexp, s string, b []byte, e *encoder) { e.strs(re.FindStringSubmatch(s)) })
	add("FindSubmatchIndex", func(re Regexp, s string, b []byte, e *encoder) { e.ints(re.FindSubmatchIndex(b)) })
	add("FindStringSubmatchIndex", func(re Regexp, s string, b []byte, e *encoder) { e.ints(re.FindStringSubmatchIndex(s)) })

	add("MatchReader", func(re Regexp, s string, b []byte, e *encoder) { e.bool(re.MatchReader(strings.NewReader(s))) })
	add("FindReaderIndex", func(re Regexp, s string, b []byte, e *encoder) { e.ints(re.FindReaderIndex(&runeReader{s, io.EOF})) })
	add("FindReaderSubmatchIndex", func(re Regexp, s string, b []byte, e *encoder) {
		e.ints(re.FindReaderSubmatchIndex(&runeReader{s, io.EOF}))
	})
	add("FindReaderIndex(broken)", func(re Regexp, s string, b []byte, e *encoder) {
		e.ints(re.FindReaderIndex(&runeReader{s, errBroken}))
	})

	for _, n := range []int{-1, 0, 1, 2, 3} {
		// The usual call gets every form. The limits get two each.
		arg := fmt.Sprintf("(%d)", n)
		add("FindAllStringSubmatchIndex"+arg, func(re Regexp, s string, b []byte, e *encoder) { e.intss(re.FindAllStringSubmatchIndex(s, n)) })
		add("FindAllIndex"+arg, func(re Regexp, s string, b []byte, e *encoder) { e.intss(re.FindAllIndex(b, n)) })
		add("Split"+arg, func(re Regexp, s string, b []byte, e *encoder) { e.strs(re.Split(s, n)) })
		if n > 1 || n == 0 {
			continue
		}
		add("FindAllSubmatchIndex"+arg, func(re Regexp, s string, b []byte, e *encoder) { e.intss(re.FindAllSubmatchIndex(b, n)) })
		add("FindAllStringIndex"+arg, func(re Regexp, s string, b []byte, e *encoder) { e.intss(re.FindAllStringIndex(s, n)) })
		add("FindAll"+arg, func(re Regexp, s string, b []byte, e *encoder) { e.slices(re.FindAll(b, n)) })
		add("FindAllString"+arg, func(re Regexp, s string, b []byte, e *encoder) { e.strs(re.FindAllString(s, n)) })
		add("FindAllSubmatch"+arg, func(re Regexp, s string, b []byte, e *encoder) { list(e, re.FindAllSubmatch(b, n), e.slices) })
		add("FindAllStringSubmatch"+arg, func(re Regexp, s string, b []byte, e *encoder) { e.strss(re.FindAllStringSubmatch(s, n)) })
	}

	for _, r := range []string{"", "x", "<$0>", "$1|${2}$name$$"} {
		add("ReplaceAllString("+r+")", func(re Regexp, s string, b []byte, e *encoder) { e.str(re.ReplaceAllString(s, r)) })
		add("ReplaceAll("+r+")", func(re Regexp, s string, b []byte, e *encoder) { e.bytes(re.ReplaceAll(b, []byte(r))) })
	}
	add("ReplaceAllLiteralString", func(re Regexp, s string, b []byte, e *encoder) { e.str(re.ReplaceAllLiteralString(s, "$1")) })
	add("ReplaceAllLiteral", func(re Regexp, s string, b []byte, e *encoder) { e.bytes(re.ReplaceAllLiteral(b, []byte("$1"))) })
	add("ReplaceAllStringFunc", func(re Regexp, s string, b []byte, e *encoder) {
		e.str(re.ReplaceAllStringFunc(s, func(m string) string { return "<" + m + ">" }))
	})
	add("ReplaceAllFunc", func(re Regexp, s string, b []byte, e *encoder) {
		e.bytes(re.ReplaceAllFunc(b, func(m []byte) []byte { return append([]byte("<"), m...) }))
	})

	// A caller's function may search too, change the match it is given, or panic.
	add("ReplaceAllStringFunc(searching)", func(re Regexp, s string, b []byte, e *encoder) {
		n := 0
		e.str(re.ReplaceAllStringFunc(s, func(m string) string {
			if n++; n < 4 { // the whole text again for each match would take long
				searches(re, s, b, e)
				e.intss(re.FindAllStringIndex(s, 2))
			}
			e.bool(re.MatchString(m))
			return "<" + m + ">"
		}))
	})
	add("ReplaceAllFunc(changing)", func(re Regexp, s string, b []byte, e *encoder) {
		e.bytes(re.ReplaceAllFunc(bytes.Clone(b), func(m []byte) []byte {
			for i := range m {
				m[i] = '_'
			}
			return m
		}))
	})
	add("ReplaceAllStringFunc(panicking)", func(re Regexp, s string, b []byte, e *encoder) {
		func() {
			defer func() { e.raw(fmt.Sprint(recover())) }()
			n := 0
			e.str(re.ReplaceAllStringFunc(s, func(m string) string {
				if n++; n == 2 {
					panic("at the second match: " + m)
				}
				return ""
			}))
		}()
		searches(re, s, b, e)
	})
	add("FindReaderIndex(searching)", func(re Regexp, s string, b []byte, e *encoder) {
		e.ints(re.FindReaderIndex(&searchingReader{runeReader{s, io.EOF}, re}))
	})
	// Later searches do not change a result, and adding to a part of one changes
	// no other part.
	add("FindAll(kept)", func(re Regexp, s string, b []byte, e *encoder) {
		one, all, groups := re.FindStringSubmatchIndex(s), re.FindAllIndex(b, 9), re.FindAllStringSubmatchIndex(s, 9)
		for _, l := range [][][]int{all, groups} {
			for _, m := range l {
				_ = append(m, -7, -7)
			}
		}
		searches(re, s[len(s)/2:], b[len(b)/2:], e)
		e.ints(one)
		e.intss(all)
		e.intss(groups)
	})
	add("Expand", func(re Regexp, s string, b []byte, e *encoder) {
		if m := re.FindSubmatchIndex(b); m != nil {
			e.bytes(re.Expand([]byte("^"), []byte("$0,$1,${name}"), b, m))
			e.bytes(re.ExpandString(nil, "$2,$x", s, m))
		}
	})
	return ms
}

// packageMethods compile the pattern anew, so they are run less often.
var packageMethods = []Method{
	{Name: "MustCompile", pkg: func(p funcs, pat, s string, b []byte, e *encoder) { compiled(p.mustCompile, pat, s, e) }},
	{Name: "MustCompilePOSIX", pkg: func(p funcs, pat, s string, b []byte, e *encoder) { compiled(p.mustCompilePOSIX, pat, s, e) }},
	unmarshalMethod("UnmarshalText", false),
	unmarshalMethod("UnmarshalText(used)", true),
	// Longest is allowed after a search, and changes later ones.
	{Name: "Longest(used)", pkg: func(p funcs, pat, s string, b []byte, e *encoder) {
		re := p.mustCompile(pat)
		searches(re, s, b, e)
		re.Longest()
		searches(re, s, b, e)
	}},
	{Name: "Copy", pkg: func(p funcs, pat, s string, b []byte, e *encoder) {
		re := p.mustCompile(pat)
		searches(re, s, b, e)
		c := p.copied(re)
		searches(c, s, b, e)
		c.Longest()
		searches(c, s, b, e)
		searches(re, s, b, e)
	}},
	{Name: "regexp.Match", pkg: func(p funcs, pat, s string, b []byte, e *encoder) { matched(e)(p.match(pat, b)) }},
	{Name: "regexp.MatchString", pkg: func(p funcs, pat, s string, b []byte, e *encoder) { matched(e)(p.matchString(pat, s)) }},
	{Name: "regexp.MatchReader", Reader: true, pkg: func(p funcs, pat, s string, b []byte, e *encoder) {
		matched(e)(p.matchReader(pat, &runeReader{s, io.EOF}))
	}},
}

func unmarshalMethod(name string, used bool) Method {
	return Method{Name: name, pkg: func(p funcs, pat, s string, b []byte, e *encoder) {
		re, err := p.unmarshalText(used, []byte(pat))
		if err != nil {
			e.raw(err.Error())
			e.str(re.String()) // as before
			if s = "xabcd"; !used {
				return
			}
		}
		e.ints(re.FindStringSubmatchIndex(s))
	}}
}

func searches(re Regexp, s string, b []byte, e *encoder) {
	e.bool(re.MatchString(s))
	e.ints(re.FindStringIndex(s))
	e.ints(re.FindIndex(b))
	e.ints(re.FindStringSubmatchIndex(s))
}

func matched(e *encoder) func(bool, error) {
	return func(ok bool, err error) {
		e.bool(ok)
		if err != nil {
			e.str(err.Error())
		}
	}
}

// compiled records one search by a pattern compiled with f, or how f refused
// the pattern.
func compiled(f func(string) Regexp, pat, s string, e *encoder) {
	re := func() (re Regexp) {
		defer func() {
			if p := recover(); p != nil {
				e.raw(fmt.Sprint(p))
			}
		}()
		return f(pat)
	}()
	if re != nil {
		e.ints(re.FindStringSubmatchIndex(s))
	}
}

// refused takes the place of a compiled pattern for the package's functions,
// if it does not compile.
type refused struct {
	Regexp
	pat string
}

func (r refused) String() string { return r.pat }

// templateMethod returns the named method with a replacement template. The
// name is one of those below.
func templateMethod(name, t string) (Method, bool) {
	m := Method{Name: name + "(" + t + ")", All: name != "Expand"}
	switch name {
	case "ReplaceAllString":
		m.run = func(re Regexp, s string, b []byte, e *encoder) { e.str(re.ReplaceAllString(s, t)) }
	case "ReplaceAll":
		m.run = func(re Regexp, s string, b []byte, e *encoder) { e.bytes(re.ReplaceAll(b, []byte(t))) }
	case "Expand":
		m.run = func(re Regexp, s string, b []byte, e *encoder) {
			if m := re.FindSubmatchIndex(b); m != nil {
				e.bytes(re.Expand([]byte("^"), []byte(t), b, m))
				e.bytes(re.ExpandString(nil, t, s, m))
			}
		}
	default:
		return Method{}, false
	}
	return m, true
}

var templateNames = []string{"ReplaceAllString", "ReplaceAll", "Expand"}

// method picks what to run next.
func (g *generator) method() *Method {
	switch {
	case g.oneIn(12):
		m, _ := templateMethod(pick(g, templateNames), g.template())
		return &m
	case g.oneIn(40):
		return &packageMethods[g.r.IntN(len(packageMethods))]
	}
	return &Methods[g.r.IntN(len(Methods))]
}

// FindMethod returns the named method.
func FindMethod(name string) (Method, bool) {
	i := slices.IndexFunc(Methods, func(m Method) bool { return m.Name == name })
	if i >= 0 {
		return Methods[i], true
	}
	i = slices.IndexFunc(packageMethods, func(m Method) bool { return m.Name == name })
	if i >= 0 {
		return packageMethods[i], true
	}
	base, arg, _ := strings.Cut(name, "(")
	return templateMethod(base, strings.TrimSuffix(arg, ")"))
}

// call runs m, turning a panic into a result, and returns the encoding in buf.
func (m *Method) call(eng *Engine, re Regexp, s string, b []byte, buf []byte) (out []byte) {
	e := &encoder{buf[:0]}
	defer func() {
		if p := recover(); p != nil {
			out = fmt.Appendf(e.buf[:0], "panic: %v", p)
		}
	}()
	if m.pkg != nil {
		m.pkg(eng.pkg, re.String(), s, b, e)
	} else {
		m.run(re, s, b, e)
	}
	return e.buf
}

// describe encodes the methods that depend on the pattern alone.
func describe(re Regexp, buf []byte) (out []byte) {
	e := &encoder{buf[:0]}
	defer func() {
		if p := recover(); p != nil {
			out = fmt.Appendf(e.buf[:0], "panic: %v", p)
		}
	}()
	e.raw("String=")
	e.str(re.String())
	e.raw("NumSubexp=")
	e.int(re.NumSubexp())
	e.raw("SubexpNames=")
	e.strs(re.SubexpNames())
	e.raw("SubexpIndex=")
	for _, n := range []string{"", "name", "x"} {
		e.int(re.SubexpIndex(n))
	}
	p, full := re.LiteralPrefix()
	e.raw("LiteralPrefix=")
	e.str(p)
	e.bool(full)
	t, err := re.MarshalText()
	e.raw(" MarshalText=")
	e.bytes(t)
	e.bool(err == nil)
	if a, ok := re.(encoding.TextAppender); ok { // since Go 1.24
		if t, err := a.AppendText([]byte("^")); err != nil || string(t) != "^"+re.String() {
			e.raw(" AppendText=")
			e.bytes(t)
		}
	}
	return e.buf
}

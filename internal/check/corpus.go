package check

import (
	"bufio"
	"bytes"
	"compress/bzip2"
	"encoding/csv"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"

	"github.com/BurntSushi/toml"

	hooked "github.com/jpg/regatta/hooked/regexp"
	thirdparty "github.com/jpg/regatta/third_party"
)

// A corpus holds patterns, and texts that came with them, from one source.
type corpus struct {
	name  string
	pats  []string
	own   [][]string // the texts of each pattern, or nil if the source does not say
	texts []string
}

// add adds a pattern with its texts.
func (c *corpus) add(pat string, texts ...string) {
	c.pats = append(c.pats, pat)
	c.own = append(c.own, texts)
	c.texts = append(c.texts, texts...)
}

// corpora loads the embedded test data once.
var corpora = sync.OnceValue(func() []*corpus {
	go tests()
	return append([]*corpus{goExhaustive(), {name: "every part", pats: everyPart()}}, tests()...)
})

// tests returns those of them whose patterns have texts of their own.
var tests = sync.OnceValue(func() []*corpus {
	return append([]*corpus{goTables(), rustCases()}, must(readTests(thirdparty.Tests))...)
})

func must[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

// re2Log reads the quoted patterns and texts of an RE2 test log.
func re2Log(c *corpus, r io.Reader) {
	var into *[]string
	seen := map[string]bool{}
	for s := bufio.NewScanner(r); s.Scan(); {
		switch line := s.Text(); {
		case line == "strings":
			into = &c.texts
		case line == "regexps":
			into = &c.pats
		case strings.HasPrefix(line, `"`):
			v := must(strconv.Unquote(line))
			if !seen[line] {
				seen[line] = true
				*into = append(*into, v)
			}
		}
	}
}

func goExhaustive() *corpus {
	c := &corpus{name: "go-exhaustive"}
	f := must(hooked.TestData.Open("testdata/re2-exhaustive.txt.bz2"))
	defer f.Close()
	re2Log(c, bzip2.NewReader(f))
	return c
}

// goTables reads RE2's search log, the AT&T files that Go has, and Go's table
// of Find tests.
func goTables() *corpus {
	c := &corpus{name: "go-tables"}
	re2Log(c, must(hooked.TestData.Open("testdata/re2-search.txt")))
	c.own = make([][]string, len(c.pats))
	for i := range c.own {
		c.own[i] = c.texts // each is for all of them
	}

	for _, name := range must(fs.Glob(hooked.TestData, "testdata/*.dat")) {
		readATT(string(must(hooked.TestData.ReadFile(name))), func(flags, pat string, texts ...string) {
			if pat, ok := forGo(flags, pat); ok {
				c.add(pat, texts...)
			}
		})
	}

	file := must(parser.ParseFile(token.NewFileSet(), "find_test.go", must(hooked.TestData.ReadFile("find_test.go")), 0))
	ast.Inspect(file, func(n ast.Node) bool {
		lit, ok := n.(*ast.CompositeLit)
		if !ok || len(lit.Elts) != 4 {
			return true
		}
		p, ok1 := lit.Elts[0].(*ast.BasicLit)
		t, ok2 := lit.Elts[1].(*ast.BasicLit)
		if ok1 && ok2 && p.Kind == token.STRING && t.Kind == token.STRING {
			c.add(must(strconv.Unquote(p.Value)), must(strconv.Unquote(t.Value)))
		}
		return false
	})
	return c
}

func rustCases() *corpus {
	c := &corpus{name: "rust"}
	err := fs.WalkDir(thirdparty.RustRegex, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		var file struct {
			Test []struct {
				Regex    any
				Haystack string
				Unescape bool
			}
		}
		if _, err := toml.DecodeFS(thirdparty.RustRegex, path, &file); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		for _, t := range file.Test {
			if t.Unescape {
				if s, err := strconv.Unquote(`"` + strings.ReplaceAll(t.Haystack, `"`, `\"`) + `"`); err == nil {
					t.Haystack = s
				}
			}
			switch re := t.Regex.(type) {
			case string:
				c.add(re, t.Haystack)
			case []any:
				for _, p := range re {
					c.add(p.(string), t.Haystack)
				}
			}
		}
		return nil
	})
	if err != nil {
		panic(err)
	}
	return c
}

// loadPatterns reads a file of patterns, one on each line, or a folder with
// test files of other projects.
func loadPatterns(path string) ([]*corpus, error) {
	if info, err := os.Stat(path); err == nil && info.IsDir() {
		list, err := readTests(os.DirFS(path))
		if err == nil && len(list) == 0 {
			err = fmt.Errorf("%s holds no test files", path)
		}
		return list, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	c := &corpus{name: "public"}
	if strings.HasSuffix(path, ".csv") {
		// The 2017 list: a pattern and its number of uses. Many patterns were
		// copied from Go strings with their escapes, so both readings count.
		rows, err := csv.NewReader(bytes.NewReader(data)).ReadAll()
		if err != nil {
			return nil, err
		}
		for _, row := range rows[1:] {
			c.pats = append(c.pats, row[0])
			if p := strings.ReplaceAll(row[0], `\\`, `\`); p != row[0] {
				c.pats = append(c.pats, p)
			}
		}
	} else {
		for line := range strings.Lines(string(data)) {
			if line = strings.TrimRight(line, "\r\n"); line != "" {
				c.pats = append(c.pats, line)
			}
		}
	}
	if len(c.pats) == 0 {
		return nil, fmt.Errorf("%s holds no patterns", path)
	}
	slices.Sort(c.pats)
	c.pats = slices.Compact(c.pats)
	return []*corpus{c}, nil
}

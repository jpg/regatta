package check

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// A failure is a case in which our engine once gave a wrong answer.
type failure struct {
	pat   string
	texts []string
}

//go:embed failures.txt
var builtIn string

// FailuresFile returns the list of failures in the repository that the program
// runs in, or "" if it runs elsewhere.
func FailuresFile() string {
	for dir, err := os.Getwd(); err == nil; dir = filepath.Dir(dir) {
		if mod, err := os.ReadFile(filepath.Join(dir, "go.mod")); err == nil {
			if strings.HasPrefix(string(mod), "module github.com/jpg/regatta\n") {
				return filepath.Join(dir, "internal", "check", "failures.txt")
			}
			break
		}
		if dir == filepath.Dir(dir) {
			break
		}
	}
	return ""
}

// readFailures reads the list in a file, or the one built in if path is "".
func readFailures(path string) ([]failure, error) {
	list := builtIn
	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		list = string(data)
	}
	var out []failure
	for i, line := range strings.Split(list, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || line[0] == '#' {
			continue
		}
		var words []string
		for line != "" {
			q, err := strconv.QuotedPrefix(line)
			if err != nil {
				return nil, fmt.Errorf("failures, line %d: not a quoted pattern with quoted texts", i+1)
			}
			words = append(words, must(strconv.Unquote(q)))
			line = strings.TrimSpace(line[len(q):])
		}
		f := failure{pat: words[0]}
		if len(words) > 1 {
			f.texts = words[1:]
		}
		out = append(out, f)
	}
	return out, nil
}

// oldFailures returns the failures in a list, each with its texts alone and far
// into texts long enough for a DFA, and for none of the backtracker's.
func oldFailures(list []failure) *plan {
	return &plan{len(list) * len(Modes), func(i int) planned {
		f := list[i/len(Modes)]
		p := planned{pat: f.pat, mode: Modes[i%len(Modes)], source: "old failures"}
		pad := strings.Repeat("- ", 550)
		far := strings.Repeat(pad, 27)
		if f.texts == nil {
			p.texts = []string{""} // the pattern was at fault
		}
		for _, t := range f.texts {
			p.texts = append(p.texts, t, pad+t+pad, far+t)
		}
		return p
	}}
}

// longestFailure is the most that one line of the list may hold, in bytes.
const longestFailure = 4000

// SaveFailures adds differences that the list in a file does not have to its end,
// at most n, and returns the lines. It leaves out cases that are too long, which
// only their batch can repeat.
func SaveFailures(path string, diffs []*Difference, n int, note func(*Difference) string) ([]string, error) {
	list, err := readFailures(path)
	if err != nil {
		return nil, err
	}
	var lines []string
	var out strings.Builder
	for _, d := range diffs {
		f := failure{pat: d.Pattern}
		for _, c := range d.Before { // what it takes for the last text to fail
			if c.Pattern == d.Pattern && d.Shrunk {
				f.texts = append(f.texts, c.Text)
			}
		}
		if d.Method != "" {
			f.texts = append(f.texts, d.Text)
		}
		line := f.String()
		if len(line) > longestFailure || len(lines) == n || slices.ContainsFunc(list, func(o failure) bool { return o.covers(f) }) {
			continue
		}
		list = append(list, f)
		lines = append(lines, line)
		fmt.Fprintf(&out, "\n# %s\n%s\n", strings.ReplaceAll(note(d), "\n", "\n# "), line)
	}
	if len(lines) == 0 {
		return nil, nil
	}
	file, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		return nil, err
	}
	_, err = file.WriteString(out.String())
	return lines, errors.Join(err, file.Close())
}

// covers reports whether f tries all that o does.
func (f failure) covers(o failure) bool {
	return f.pat == o.pat && !slices.ContainsFunc(o.texts, func(t string) bool { return !slices.Contains(f.texts, t) })
}

func (f failure) String() string {
	s := strconv.QuoteToASCII(f.pat)
	if strconv.CanBackquote(f.pat) && !strings.ContainsFunc(f.pat, func(r rune) bool { return r >= 0x80 }) {
		s = "`" + f.pat + "`"
	}
	for _, t := range f.texts {
		s += " " + strconv.QuoteToASCII(t)
	}
	return s
}

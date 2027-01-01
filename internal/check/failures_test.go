package check

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// A failure that a run finds must come back from the file as it was, and make
// the next run fail at once.
func TestFailures(t *testing.T) {
	if list, err := readFailures(""); err != nil || len(list) < 9 {
		t.Fatalf("%d failures, %v", len(list), err)
	}
	path := filepath.Join(t.TempDir(), "failures.txt")
	if err := os.WriteFile(path, []byte("# One that all engines pass.\n`a+b` \"aab\"\n"), 0o666); err != nil {
		t.Fatal(err)
	}
	before, err := readFailures(path)
	if err != nil || len(before) != 1 {
		t.Fatalf("%d failures, %v", len(before), err)
	}
	if got := FailuresFile(); filepath.Base(got) != "failures.txt" {
		t.Errorf("FailuresFile() = %q", got)
	}

	cfg := Config{Engines: []string{"grafana"}, Seed: 1, Workers: 1, Failures: path, Examples: 1, Stop: true}
	old := cfg
	old.Old = true
	if _, diffs, err := Run(old); err != nil || len(diffs) != 0 {
		t.Fatalf("old failures before the new one: %d differences, %v", len(diffs), err)
	}
	cfg.NoOld, cfg.Cases = true, 20_000_000
	cfg.Keep = func(d *Difference) bool { return d.Kind == "result" }
	_, diffs, err := Run(cfg)
	if err != nil || len(diffs) != 1 {
		t.Fatalf("%d differences, %v", len(diffs), err)
	}
	strange := &Difference{Pattern: "`\x00é\n[^\\x{10FFFF}]", Method: "FindString", Text: "\xff\"`é\n"}
	again := &Difference{Pattern: before[0].pat, Method: "MatchString", Text: before[0].texts[0]}
	long := &Difference{Pattern: "a", Method: "MatchString", Text: strings.Repeat("a", longestFailure)}
	late := &Difference{Pattern: "a", Method: "MatchString", Text: "b", Before: []Call{{Pattern: "a", Text: "c"}, {Pattern: "x", Text: "d"}}, Shrunk: true}
	refused := &Difference{Pattern: "(", Kind: "compile"}
	all := []*Difference{diffs[0], strange, again, long, late, strange, refused}
	note := func(d *Difference) string { return "two\nlines" }
	lines, err := SaveFailures(path, all, 10, note)
	if err != nil || len(lines) != 4 {
		t.Fatalf("saved %q, %v", lines, err)
	}
	if lines, err := SaveFailures(path, all, 10, note); err != nil || len(lines) != 0 {
		t.Errorf("saved again: %q, %v", lines, err)
	}
	if lines, _ := SaveFailures(path, []*Difference{{Pattern: "1"}, {Pattern: "2"}, {Pattern: "3"}}, 2, note); len(lines) != 2 {
		t.Errorf("saved %q, want 2 lines", lines)
	}
	after, err := readFailures(path)
	if err != nil {
		t.Fatal(err)
	}
	want := slices.Concat(before, []failure{
		{diffs[0].Pattern, []string{diffs[0].Text}},
		{strange.Pattern, []string{strange.Text}},
		{"a", []string{"c", "b"}},
		{"(", nil}, {"1", nil}, {"2", nil},
	})
	if !slices.EqualFunc(after, want, func(a, b failure) bool { return a.pat == b.pat && slices.Equal(a.texts, b.texts) }) {
		t.Errorf("read back %q, want %q", after, want)
	}
	if _, diffs, err := Run(old); err != nil || len(diffs) != 1 {
		t.Errorf("old failures with the new one: %d differences, %v", len(diffs), err)
	}
	if err := os.WriteFile(path, []byte("\n\"a\" b\n"), 0o666); err != nil {
		t.Fatal(err)
	}
	if _, err := readFailures(path); err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Errorf("a line without quotes: %v", err)
	}
}

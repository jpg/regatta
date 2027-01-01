// Command time compares the speed of regexp engines.
//
// An engine is a folder that takes the place of regexp in Go's standard
// library, so Go's benchmarks, ours and whole programs are all built with it
// unchanged. Each round runs every engine once, in an order that turns, so
// that a slow spell of the machine falls on all of them.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"
)

const cache = ".cache/time"

// A suite is a program that prints benchmark results.
type suite struct {
	name  string
	dir   string // where it is built and run
	pkg   string
	tags  string
	bench string // benchmarks to run
	scan  bool   // gitleaks: a command that is timed from outside
}

var suites = []suite{
	{name: "go", dir: ".", pkg: "./bench/goown", bench: "."},
	{name: "go-syntax", dir: ".", pkg: "./bench/goown/syntax", bench: "."},
	{name: "cases", dir: ".", pkg: "./bench/cases", bench: "."},
	{name: "goawk", dir: ".cache/programs/goawk/interp", pkg: ".", bench: "^Benchmark(RegexMatch|BuiltinMatch|BuiltinSplitRegex|BuiltinGsub)$"},
	{name: "coraza-rules", dir: ".cache/programs/coraza/internal/operators", pkg: ".", tags: "coraza.rule.rx_prefilter", bench: "^BenchmarkCRSPrefilterVsRegex$/regex_only"},
	{name: "coraza", dir: ".cache/programs/coraza/testing/coreruleset", pkg: ".", bench: "^BenchmarkCRS(SimpleGET|SimplePOST|Prefilter)$"},
	{name: "gitleaks", dir: ".cache/programs/gitleaks", pkg: ".", scan: true},
}

// An engine is named on the command line as NAME or NAME=FOLDER.
type engine struct{ name, src string }

func main() {
	if len(os.Args) > 2 && os.Args[1] == "table" {
		if err := table(os.Args[2], os.Stdout); err != nil {
			fatal(err)
		}
		return
	}
	names := flag.String("engines", "go,go-again", "engines, the first being the one to compare with: go, go-again, slow5, grafana, go1.28rc1, regolar (from ../regolar), cl848107, its base, base-again or NAME=FOLDER")
	which := flag.String("suites", "all", "suites, separated by commas")
	bench := flag.String("bench", "", "run only the benchmarks that match, in the suites of Go tests")
	rounds := flag.Int("rounds", 20, "times to run each engine")
	each := flag.Duration("benchtime", 50*time.Millisecond, "time for each benchmark in each round")
	out := flag.String("out", "", "new folder for the results")
	force := flag.Bool("force", false, "time even on a busy machine")
	flag.Parse()
	if *out == "" {
		fatal("give -out, a new folder for the results")
	}

	engines := parseEngines(*names)
	var run []suite
	for _, s := range suites {
		if *which == "all" || slices.Contains(strings.Split(*which, ","), s.name) {
			run = append(run, s)
		}
	}
	if len(run) == 0 {
		fatal("no such suite")
	}
	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		fatal(err)
	}
	if err := os.Mkdir(*out, 0o755); err != nil {
		fatal(err) // results are never overwritten
	}
	bins := map[string]string{}
	for _, e := range engines {
		root, err := goroot(e)
		if err != nil {
			fatal(e.name+":", err)
		}
		for _, s := range run {
			fmt.Fprintf(os.Stderr, "building %s with %s\n", s.name, e.name)
			bin, err := build(s, e, root)
			if err != nil {
				fatal(err)
			}
			bins[e.name+s.name] = bin
		}
	}
	if load := loadavg(); load > 0.4*float64(runtime.NumCPU()) && !*force {
		fmt.Fprintf(os.Stderr, "waiting for the load to fall from %.1f\n", load)
		for i := 0; loadavg() > 0.4*float64(runtime.NumCPU()); i++ {
			if i == 30 {
				fatal("the machine is still busy; use -force to time anyway")
			}
			time.Sleep(10 * time.Second)
		}
	}
	about, _ := json.MarshalIndent(map[string]any{
		"started": time.Now().Format(time.RFC3339), "engines": strings.Split(*names, ","), "rounds": *rounds, "benchtime": each.String(),
		"go": output("go", "version"), "cpu": cpu(), "system": output("uname", "-a"), "commit": output("git", "describe", "--always", "--dirty"), "load": loadavg(),
	}, "", "  ")
	check(os.WriteFile(filepath.Join(*out, "about.json"), append(about, '\n'), 0o644))

	start := time.Now()
	for r := range *rounds {
		for _, s := range run {
			for i := range engines {
				e := engines[(i+r)%len(engines)]
				if r/len(engines)%2 == 1 { // and then backwards
					e = engines[(len(engines)-1-i+r)%len(engines)]
				}
				res, err := s.run(bins[e.name+s.name], *bench, *each)
				if err != nil {
					fatal(s.name, e.name, err)
				}
				f, err := os.OpenFile(filepath.Join(*out, e.name+".txt"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
				check(err)
				_, err = f.Write(res)
				check(err)
				check(f.Close())
			}
		}
		fmt.Fprintf(os.Stderr, "round %d of %d done after %v, load %.1f\n", r+1, *rounds, time.Since(start).Round(time.Second), loadavg())
	}
	f, err := os.Create(filepath.Join(*out, "table.md"))
	check(err)
	check(table(*out, f))
	check(f.Close())
	if _, err := exec.LookPath("benchstat"); err != nil {
		fmt.Fprintln(os.Stderr, "The results are in table.md. For a second opinion in benchstat.txt: go install golang.org/x/perf/cmd/benchstat@latest")
		return
	}
	var files []string
	for _, e := range engines {
		files = append(files, e.name+".txt")
	}
	cmd := exec.Command("benchstat", files...)
	cmd.Dir = *out
	stat, err := cmd.Output()
	check(err)
	check(os.WriteFile(filepath.Join(*out, "benchstat.txt"), stat, 0o644))
}

func parseEngines(names string) []engine {
	var l []engine
	for _, n := range strings.Split(names, ",") {
		name, src, found := strings.Cut(n, "=")
		if !found {
			switch name {
			case "go", "go-again", "slow5":
			case "grafana":
				src = output("go", "list", "-m", "-f", "{{.Dir}}", "github.com/grafana/regexp")
			case "base", "base-again":
				src = ".cache/cl/base/src/regexp"
			case "cl848107":
				src = ".cache/cl/change/src/regexp"
			case "regolar", "engine": // its name in older results
				src = "../regolar/regexp"
			case "go1.28rc1":
				src = ".cache/go1.28rc1/src/regexp"
			default:
				fatal("unknown engine", name)
			}
		}
		if slices.ContainsFunc(l, func(e engine) bool { return e.name == name }) {
			fatal("engine named twice:", name)
		}
		l = append(l, engine{name, src})
	}
	return l
}

// ownSyntax is the import of a syntax package that an engine brings with it. It
// takes the place of Go's regexp/syntax.
var ownSyntax = regexp.MustCompile(`"[\w.~/-]+/syntax"`)

// goroot makes a copy of the Go toolchain with e in place of regexp.
func goroot(e engine) (string, error) {
	root, err := filepath.Abs(filepath.Join(cache, "goroot-"+e.name))
	if err != nil {
		return "", err
	}
	from := output("go", "env", "GOROOT")
	if _, err := os.Stat(filepath.Join(root, "done")); err != nil {
		if _, err := os.Stat(root); err == nil {
			return "", fmt.Errorf("%s is incomplete: delete it", root)
		}
		if err := os.MkdirAll(filepath.Dir(root), 0o755); err != nil {
			return "", err
		}
		args := []string{"-R", from + "/", root}
		if runtime.GOOS == "darwin" {
			args = append([]string{"-c"}, args...) // shares the blocks on disk
		} else {
			args[1] = from
		}
		if err := command("cp", args...); err != nil {
			return "", err
		}
		// A toolchain from the module cache is read-only.
		if err := command("chmod", "-R", "u+w", root); err != nil {
			return "", err
		}
		if err := os.WriteFile(filepath.Join(root, "done"), nil, 0o644); err != nil {
			return "", err
		}
	}
	src := e.src
	if src == "" {
		src = filepath.Join(from, "src/regexp")
	}
	for _, d := range []string{"", "syntax"} {
		if _, err := os.Stat(filepath.Join(src, d)); d != "" && err != nil {
			continue // it uses Go's regexp/syntax
		}
		to := filepath.Join(root, "src/regexp", d)
		old, err := filepath.Glob(filepath.Join(to, "*.go"))
		if err != nil {
			return "", err
		}
		for _, f := range old {
			if err := os.Remove(f); err != nil {
				return "", err
			}
		}
		files, err := filepath.Glob(filepath.Join(src, d, "*.go"))
		if err != nil {
			return "", err
		}
		if len(files) == 0 {
			return "", fmt.Errorf("no Go files in %s", filepath.Join(src, d))
		}
		for _, f := range files {
			if strings.HasSuffix(f, "_test.go") {
				continue
			}
			data, err := os.ReadFile(f)
			if err != nil {
				return "", err
			}
			data = ownSyntax.ReplaceAll(data, []byte(`"regexp/syntax"`))
			if err := os.WriteFile(filepath.Join(to, filepath.Base(f)), data, 0o644); err != nil {
				return "", err
			}
		}
	}
	if e.name == "slow5" {
		return root, command("patch", "-s", "-f", "-p1", "-d", filepath.Join(root, "src"), "-i", mustAbs("timing/slow5.patch"))
	}
	return root, nil
}

func build(s suite, e engine, root string) (string, error) {
	bin := mustAbs(filepath.Join(cache, "bin", e.name, s.name))
	args := []string{"test", "-c"}
	if s.scan {
		args = []string{"build"}
	}
	args = append(args, "-trimpath", "-o", bin)
	if s.tags != "" {
		args = append(args, "-tags", s.tags)
	}
	cmd := exec.Command(filepath.Join(root, "bin/go"), append(args, s.pkg)...)
	cmd.Dir = s.dir
	cmd.Env = append(os.Environ(), "GOROOT="+root, "GOTOOLCHAIN=local", "GOFLAGS=", "GOWORK=off")
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("building %s with %s: %w\n%s", s.name, e.name, err, out)
	}
	return bin, nil
}

func (s suite) run(bin, bench string, each time.Duration) ([]byte, error) {
	if s.scan {
		// The files scanned are part of the Go toolchain, so they are fixed.
		// On one processor the times are steady. On all of them they vary by
		// a quarter, but show what a user would wait for.
		scan := func(procs int, dir string) (wall, used time.Duration, err error) {
			cmd := exec.Command(bin, "dir", "--exit-code", "0", "--no-banner", "--log-level", "error", filepath.Join(output("go", "env", "GOROOT"), "src", dir))
			cmd.Dir = s.dir
			cmd.Env = append(os.Environ(), fmt.Sprint("GOMAXPROCS=", procs))
			t := time.Now()
			out, err := cmd.CombinedOutput()
			wall = time.Since(t)
			if err != nil {
				return 0, 0, fmt.Errorf("%w: %s", err, out)
			}
			return wall, cmd.ProcessState.UserTime() + cmd.ProcessState.SystemTime(), nil
		}
		one, _, err := scan(1, "crypto")
		if err != nil {
			return nil, err
		}
		net, _, err := scan(1, "net")
		if err != nil {
			return nil, err
		}
		wall, used, err := scan(runtime.NumCPU(), "crypto")
		if err != nil {
			return nil, err
		}
		return fmt.Appendf(nil, "pkg: gitleaks\nBenchmarkOneProcessor/crypto 1 %d ns/op\nBenchmarkOneProcessor/net 1 %d ns/op\nBenchmarkScanWall 1 %d ns/op\nBenchmarkScanCPU 1 %d ns/op\n", one.Nanoseconds(), net.Nanoseconds(), wall.Nanoseconds(), used.Nanoseconds()), nil
	}
	if bench == "" {
		bench = s.bench
	}
	cmd := exec.Command(bin, "-test.run", "^$", "-test.bench", bench, "-test.benchtime", each.String(), "-test.timeout", "30m")
	cmd.Dir = s.dir
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("%w: %s", err, out)
	}
	return out, nil
}

func command(name string, args ...string) error {
	if out, err := exec.Command(name, args...).CombinedOutput(); err != nil {
		return fmt.Errorf("%s: %w\n%s", name, err, out)
	}
	return nil
}

func output(name string, args ...string) string {
	out, err := exec.Command(name, args...).Output()
	if err != nil {
		fatal(name, args, err)
	}
	return strings.TrimSpace(string(out))
}

func mustAbs(p string) string {
	a, err := filepath.Abs(p)
	check(err)
	return a
}

// loadavg returns the load over the last minute.
func loadavg() float64 {
	s := output("uptime")
	_, s, _ = strings.Cut(s, "load average")
	_, s, _ = strings.Cut(s, ":")
	var l float64
	fmt.Sscan(strings.TrimRight(strings.Fields(s)[0], ","), &l)
	return l
}

func cpu() string {
	if runtime.GOOS == "darwin" {
		return output("sysctl", "-n", "machdep.cpu.brand_string")
	}
	return output("sh", "-c", "lscpu | grep 'Model name'")
}

func check(err error) {
	if err != nil {
		fatal(err)
	}
}

func fatal(v ...any) {
	fmt.Fprintln(os.Stderr, append([]any{"time:"}, v...)...)
	os.Exit(1)
}

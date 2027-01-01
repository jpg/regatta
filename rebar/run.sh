#!/bin/sh
# Builds and times six engines with rebar at 463d00f, which has to be cloned
# already with extra-engines.patch applied.
#   rebar/run.sh REBAR_DIR OUT_DIR
# The Mac must be otherwise idle. Curated tests get rebar's default time (3 s
# after a 1.5 s warm-up). The rest get a third of that, to finish in an hour.
set -eu
rebar=$1
mkdir -p "$2"
out=$(cd "$2" && pwd)
export GOTOOLCHAIN=go1.27.5 CXXFLAGS="${CXXFLAGS:--I/opt/homebrew/include}"
cd "$rebar"
all='^(go/regexp|go/grafana|go/coregex|rust/regex|rust/regex-current|re2)$'
[ -n "${NOBUILD:-}" ] || ./target/release/rebar build -e "$all" >"$out/build.txt" 2>&1
{ date; uptime; sysctl -n machdep.cpu.brand_string; sw_vers; rustc --version; go version; c++ --version | head -1; git rev-parse HEAD; } >"$out/machine.txt" 2>&1
./target/release/rebar measure -e "$all" -f '^curated/' --timeout 30s >"$out/curated.csv" 2>"$out/curated.err"
uptime >>"$out/machine.txt"
./target/release/rebar measure -e "$all" -E '^rust/regex$' -F '^(test|curated)/' --max-time 1s --max-warmup-time 500ms --timeout 30s >"$out/others.csv" 2>"$out/others.err"
{ uptime; date; } >>"$out/machine.txt"

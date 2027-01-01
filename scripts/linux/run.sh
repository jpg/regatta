#!/bin/bash
# Times a series of commits on a fresh Linux machine, and switches it off.
# Made for Ubuntu 24.04 with nothing on it, on Intel, AMD or Graviton. Run it as
# root in the folder that pack.sh made: bash run.sh
#
#   PUT=URL     an address that takes the results with HTTP PUT
#   HOURS=4     switch off after this long, whatever happens
#   WAIT=0      minutes to stay on at the end, so that somebody can fetch the results
#   ROUNDS=10   of the 238 benchmarks, gitleaks and Coraza
#   SMOKE=1     only see that all parts work: no set-up, one short round, and
#               the machine stays on
set -u
cd "$(dirname "$0")" && top=$PWD
out=$top/results
mkdir -p "$out"
say() { echo "$(date -u +%H:%M:%S) $*" | tee -a "$out/progress.txt"; }
off() {
	say "finished"
	tar -czf "$top/results.tgz" -C "$top" results
	[ -n "${SMOKE:-}" ] && exit
	sent=
	[ -n "${PUT:-}" ] && curl -sS --fail --retry 5 -T "$top/results.tgz" "$PUT" && sent=1
	# The results stay on the disk of a machine that is stopped.
	[ -n "$sent" ] || echo "not sent" >>"$out/progress.txt"
	shutdown -h "+${WAIT:-0}"
}
trap off EXIT

stages=$(cd stages && ls)
rounds=${ROUNDS:-10} each=50ms limits="--max-time 500ms --max-warmup-time 250ms" twice="1 2"
if [ -z "${SMOKE:-}" ]; then
	shutdown -h "+$((${HOURS:-4} * 60))" # costs end here even if all else fails
	say "set up"
	export HOME=/root DEBIAN_FRONTEND=noninteractive
	systemctl stop unattended-upgrades apt-daily.timer apt-daily-upgrade.timer 2>/dev/null
	{ apt-get update && apt-get install -y build-essential cmake pkg-config libabsl-dev git python3 curl; } >"$out/setup.txt" 2>&1 || exit 1
	arch=$(dpkg --print-architecture)
	curl -sSfL "https://go.dev/dl/go1.27.5.linux-$arch.tar.gz" | tar -xz -C /usr/local || exit 1
	curl -sSf https://sh.rustup.rs | sh -s -- -y --profile minimal >>"$out/setup.txt" 2>&1 || exit 1
	export PATH=/usr/local/go/bin:$HOME/.cargo/bin:$PATH
else
	rounds=1 each=1ms limits="--max-time 5ms --max-warmup-time 1ms" twice=1
fi
export GOTOOLCHAIN=go1.27.5

{
	date -u; uname -a; nproc; go version; rustc --version; c++ --version | head -1
	lscpu; cat /proc/meminfo | head -3; cat /sys/devices/system/cpu/cpu0/cpufreq/scaling_governor
	curl -s -m 2 -H "X-aws-ec2-metadata-token: $(curl -s -m 2 -X PUT http://169.254.169.254/latest/api/token -H 'X-aws-ec2-metadata-token-ttl-seconds: 60')" http://169.254.169.254/latest/meta-data/instance-type
	echo; head -1 stages/*/COMMIT regatta/COMMIT
} >"$out/machine.txt" 2>&1

say "programs"
cd regatta
[ -d .cache/programs/goawk ] || sh scripts/get-programs.sh >>"$out/setup.txt" 2>&1 || exit 1
# time asks git for the commit.
[ -d .git ] || { git init -q && git add -A && git -c user.name=timing -c user.email=timing@localhost commit -qm "$(cat COMMIT)"; }
go build -o bin/time ./cmd/time || exit 1

say "Go twice and each stage: benchmarks, gitleaks, Coraza, $rounds rounds"
engines=go,go-again
for s in $stages; do engines=$engines,$s=$top/stages/$s/regexp; done
bin/time -engines "$engines" -suites all -rounds "$rounds" -benchtime $each -out "$out/suites" ${SMOKE:+-force} >"$out/suites.txt" 2>&1 || say "the suites failed"

say "rebar"
cd "$top"
if [ ! -d rebar ]; then
	git clone -q https://github.com/BurntSushi/rebar && git -C rebar checkout -q 463d00f && git -C rebar apply ../regatta/rebar/extra-engines.patch || exit 1
fi
cp fresh.toml rebar/benchmarks/definitions/fresh.toml
cd rebar
cargo build --release >>"$out/setup.txt" 2>&1 || exit 1
./target/release/rebar build -e '^(go/regexp|rust/regex-current|re2)$' >>"$out/setup.txt" 2>&1 || say "an engine for rebar was not built"
measure() { ./target/release/rebar measure -e "$1" -f '^fresh/' -M '^compile$' $limits --timeout 30s >"$out/fresh-$2.csv" 2>"$out/fresh-$2.err"; }
for round in $twice; do
	for e in go/regexp rust/regex-current re2; do
		measure "^$e\$" "${e//\//-}-$round"
	done
	measure '^go/regexp$' "go-again-$round"
	for s in $stages; do
		e=engines/go-regolar
		rm -rf $e && mkdir -p $e && cp -r "$top/stages/$s/regexp" $e/
		python3 - "$(cut -c1-7 "$top/stages/$s/COMMIT")" <<'P' && (cd $e && go build -o main) >>"$out/setup.txt" 2>&1 || { say "$s was not built"; continue; }
import sys
s = open("engines/go/main.go").read().replace('	"regexp"\n', "", 1)
i = s.index("\n)")
s = s[:i] + '\n\n	"main/regexp"' + s[i:]
s = s.replace("fmt.Println(runtime.Version())", 'fmt.Println("v0.0.0-%s (" + runtime.Version() + ")")' % sys.argv[1])
open("engines/go-regolar/main.go", "w").write(s)
open("engines/go-regolar/go.mod", "w").write("module main\n\ngo 1.27.5\n")
P
		measure '^go/regolar$' "$s-$round"
	done
done
uptime >>"$out/machine.txt"

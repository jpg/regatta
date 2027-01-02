#!/bin/sh
# Copies the engine from its repository into engine/, once for each form that
# the checker runs, with engine/hook.patch and other limits. The forms are
# packages of their own because the limits hold for a whole program.
# With "verify" it writes nothing and fails if engine/ is not exactly that.
#
#	scripts/vendor-engine.sh ../regolar
#	scripts/vendor-engine.sh ../regolar verify
set -eu
from=$(cd "$1" && pwd)
cd "$(dirname "$0")/.."
out=$PWD/engine
[ "${2:-}" = verify ] && out=$(mktemp -d)

form() { # name, hookAll, hookNFA, hookWord, settings
	d=$out/$1
	rm -rf "$d"
	mkdir -p "$d"
	for f in "$from"/regexp/*.go; do
		case $f in *_test.go) ;; *) cp "$f" "$d/" ;; esac
	done
	chmod u+w "$d"/*
	patch -s -p1 -d "$d" -i "$PWD/engine/hook.patch"
	rm -f "$d"/*.orig
	cp engine/hook.go.txt "$d/hook.go"
	printf '\nconst hookAll, hookNFA, hookWord = %s, %s, %s\n\nfunc init() {\n%b}\n' "$2" "$3" "$4" "$5" >>"$d/hook.go"
	gofmt -w "$d/hook.go"
}

all='	dfaWarmUp, dfaMinText, dfaMinTwice, dfaMaxSkipGroups, dfaNear, dfaSkip, dfaDropCost = 0, 0, 0, 0, 0, 0, 1 << 30\n'
form own false false true ''
form all true false false "$all"
form pause true true true "$all	hookMaxStates, dfaSkip = 100, 64\n"
form tiny true true false "$all	hookMaxStates, dfaBytesPerState = 8, 0\n"
form evict true false false "$all	dfaTotalLimit, dfaEachLimit, dfaMaxIdle, dfaDropCost = 256<<10, 16<<10, 1, 1<<30\n"
cp "$from/LICENSE" "$out/LICENSE"
git -C "$from" rev-parse HEAD >"$out/COMMIT"
[ -z "$(git -C "$from" status --porcelain -- '*.go')" ] || echo "with changes not committed" >>"$out/COMMIT"
if [ "$out" != "$PWD/engine" ]; then
	diff -r -x hook.patch -x hook.go.txt -x README.md "$out" engine && echo "engine/ matches $(cat "$out/COMMIT")"
	rm -rf "$out"
fi

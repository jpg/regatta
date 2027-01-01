#!/bin/sh
# Runs bench/memory with the engines named, whose toolchains bin/time has
# made, and prints the highest memory of the whole gitleaks program.
set -eu
cd "$(dirname "$0")/.."
src=$(go env GOROOT)/src
for e in "$@"; do
	root=$PWD/.cache/time/goroot-$e
	bin=.cache/time/bin/$e/memory
	GOROOT=$root GOTOOLCHAIN=local GOFLAGS= "$root/bin/go" build -trimpath -o "$bin" ./bench/memory
	echo "== $e"
	for g in 1 10 100; do "$bin" many gitleaks 0 $g "$src/crypto"; done
	for n in 1 222 1000; do
		for g in 1 10 100; do "$bin" many generated $n $g "$src/crypto"; done
	done
	"$bin" first
	"$bin" full
	for i in 1 2 3; do
		/usr/bin/time -l ".cache/time/bin/$e/gitleaks" dir --exit-code 0 --no-banner --log-level error "$src/crypto" 2>&1 |
			awk '/maximum resident/ {printf "gitleaks, highest memory of the process: %.0f MB\n", $1/1048576}'
	done
done

#!/bin/sh
# Makes cl848107/regexp from the change that get-cl848107.sh downloads, with
# another import path and cl848107/hook.patch. regexp.go, which the change does
# not touch, is Go 1.27.5's, because its base had faults of its own in Split.
# With "verify" it writes nothing
# and fails if the folder is not exactly that.
set -eu
cd "$(dirname "$0")/.."
src=.cache/cl/change
out=cl848107
[ "${1:-}" = verify ] && out=$(mktemp -d)
mkdir -p "$out"
rm -rf "$out/regexp"
mkdir "$out/regexp"
cp "$src/LICENSE" "$out/LICENSE"
for f in "$src"/src/regexp/*.go; do
	case $f in *_test.go) continue ;; esac
	sed 's|^\t"regexp/syntax"$|\t"github.com/jpg/regatta/ref/regexp/syntax"|' "$f" >"$out/regexp/${f##*/}"
done
cp ref/regexp/regexp.go "$out/regexp/regexp.go"
patch -s -p1 -d "$out" -i "$PWD/cl848107/hook.patch"
if [ "$out" != cl848107 ]; then
	diff -r -x hook.patch -x README.md "$out" cl848107 && echo "cl848107/ matches patch set 2 on Go 1.27.5 with hook.patch"
	rm -rf "$out"
fi

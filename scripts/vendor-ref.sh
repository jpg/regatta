#!/bin/sh
# Copies regexp and regexp/syntax from the Go 1.27.5 source tree into ref/.
# The only edit is the import path of regexp/syntax. With "verify" it writes
# nothing and fails if ref/ is not exactly that copy.
set -eu
cd "$(dirname "$0")/.."
src=${GOSRC:-$(go env GOROOT)}
grep -q '^go1\.27\.5' "$src/VERSION" || { echo "need Go 1.27.5 source, found $(head -1 "$src/VERSION")" >&2; exit 1; }
out=ref
[ "${1:-}" = verify ] && out=$(mktemp -d)
rm -rf "$out/regexp"
mkdir -p "$out/regexp/syntax"
cp "$src/LICENSE" "$out/LICENSE"
for f in "$src"/src/regexp/*.go "$src"/src/regexp/syntax/*.go; do
	case $f in *_test.go|*/make_perl_groups.pl) continue ;; esac
	sed 's|^\t"regexp/syntax"$|\t"github.com/jpg/regatta/ref/regexp/syntax"|' "$f" >"$out/${f#"$src"/src/}"
done
if [ "$out" != ref ]; then
	diff -r "$out" ref && echo "ref/ matches Go 1.27.5"
	rm -rf "$out"
fi

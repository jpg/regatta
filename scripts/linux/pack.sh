#!/bin/sh
# Makes one file with all that a Linux machine needs to time a series of
# commits of Regolar: this repository, the engine at each commit, and the
# unseen patterns. So the machine needs access to neither repository.
#   scripts/linux/pack.sh REGOLAR_DIR FRESH_TOML OUT.tgz STAGE=COMMIT ...
set -eu
here=$(cd "$(dirname "$0")/../.." && pwd)
regolar=$1 fresh=$2 out=$3
shift 3
t=$(mktemp -d)
mkdir -p "$t/timing/regatta" "$t/timing/stages"
git -C "$here" archive HEAD | tar -xf - -C "$t/timing/regatta"
git -C "$here" rev-parse HEAD >"$t/timing/regatta/COMMIT"
for a in "$@"; do
	d=$t/timing/stages/${a%%=*}
	mkdir -p "$d/all"
	git -C "$regolar" archive "${a#*=}" regexp | tar -xf - -C "$d/all"
	mkdir "$d/regexp"
	for f in "$d"/all/regexp/*.go; do
		case $f in *_test.go) ;; *) mv "$f" "$d/regexp/" ;; esac
	done
	rm -rf "$d/all"
	git -C "$regolar" rev-parse "${a#*=}^{commit}" >"$d/COMMIT"
done
cp "$fresh" "$t/timing/fresh.toml"
cp "$here/scripts/linux/run.sh" "$t/timing/run.sh"
tar -czf "$out" -C "$t" timing
rm -rf "$t"
ls -l "$out"

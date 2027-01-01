#!/bin/sh
# Downloads Alexandre Daubois's lazy DFA for Go, CL 848107 patch set 2, and
# the Go it is based on, to .cache/cl/change and .cache/cl/base. It only reads.
# https://go-review.googlesource.com/c/go/+/848107
set -eu
cd "$(dirname "$0")/.."
mkdir -p .cache/cl
cd .cache/cl
[ -d go ] || git init -q go
cd go
git config remote.origin.url https://go.googlesource.com/go
git config remote.origin.promisor true
git config remote.origin.partialclonefilter blob:none
git fetch -q --depth 2 --filter=blob:none origin refs/changes/07/848107/2
get() {
	rm -rf "../$1"
	mkdir "../$1"
	git --work-tree="../$1" checkout -q "$2" -- src/regexp LICENSE
}
get base 0de83291e3bab5ed6eaa0adc3df752e44c9563f2
get change 5e621b04fd639ad8372b73bc6137cb5b77eefc51

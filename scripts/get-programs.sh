#!/bin/sh
# Downloads the programs that cmd/time builds to .cache/programs.
set -eu
cd "$(dirname "$0")/.."
get() {
	git init -q ".cache/programs/$1"
	cd ".cache/programs/$1"
	git remote add origin "$2"
	git fetch -q origin
	git checkout -q "$3"
	cd - >/dev/null
}
get coraza https://github.com/corazawaf/coraza c2d25b483ce63d7162c4798600bf3eccb8003272
get gitleaks https://github.com/gitleaks/gitleaks 5f6ec56cfa6f8c67648d863582c7ae2f206d5c1c
get goawk https://github.com/benhoyt/goawk 3ac14d1fcb42a3a28b7b6d7c855edc33ae757c0c

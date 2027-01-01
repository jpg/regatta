#!/bin/sh
# Downloads the regexp package of Go 1.28rc1 to .cache/go1.28rc1.
set -eu
cd "$(dirname "$0")/.."
git clone -q --depth 1 --branch go1.28rc1 --filter=blob:none --sparse https://github.com/golang/go .cache/go1.28rc1
cd .cache/go1.28rc1
git sparse-checkout set src/regexp
test "$(git rev-parse HEAD)" = adec0c0186b6e1afce883d96c91a82a1b8e61678

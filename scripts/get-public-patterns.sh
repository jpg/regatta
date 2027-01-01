#!/bin/sh
# Downloads the 2017 list of 76,341 uses of regexp in public Go code, from
# golang/go issue 21463. It states no licence, so it stays out of the
# repository: .cache is ignored by git.
set -eu
cd "$(dirname "$0")/.."
mkdir -p .cache
f=.cache/github-regexp.csv
curl -fsSL -o "$f.tmp" https://gist.githubusercontent.com/steren/27caf0eded51b10239a2309275e8d697/raw/284a8d8d8a07e2bf3d691bc43a529e81ef53ba47/github-regexp.csv
echo "8373e051183d6dffe261cc423ffe9f1182ae9c8cde3252ec94dac95a02b35c67  $f.tmp" | shasum -a 256 -c - >/dev/null
mv "$f.tmp" "$f"
echo "$f"

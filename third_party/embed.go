// Package thirdparty embeds test data copied from other projects.
package thirdparty

import "embed"

// RustRegex holds the test suite of github.com/rust-lang/regex at commit
// fde4946. See rust-regex/LICENSE-MIT and rust-regex/LICENSE-APACHE.
//
//go:embed rust-regex/testdata/*.toml rust-regex/testdata/fowler/*.toml
var RustRegex embed.FS

// DotNetPatterns holds 18,964 patterns that the .NET team found in packages on
// nuget.org: src/System.Text.RegularExpressions.TestData in
// github.com/dotnet/runtime-assets at commit 6003aa6. See dotnet/LICENSE.
//
//go:embed dotnet/Regex_RealWorldPatterns.json
var DotNetPatterns []byte

// Tests holds test files of four projects as they are, each next to its
// licence:
//   - att: src/cmd/re in github.com/att/ast at commit cc1bca2, the last
//   - pcre2: testdata in github.com/PCRE2Project/pcre2 at commit 1ebce51
//   - icu: icu4c/source/test/testdata in github.com/unicode-org/icu at commit 37111b8
//   - python: Lib/test in github.com/python/cpython at commit ac56f8c
//
//go:embed att/*.dat pcre2/testinput* icu/regextst.txt python/re_tests.py
var Tests embed.FS

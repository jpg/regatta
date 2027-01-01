#!/bin/sh
# Downloads tests of regular expressions that cannot be copied into this
# repository: Perl's, which come under the GPL or the Artistic License, and six of
# AT&T's files that were converted from projects with terms of their own. They go
# to .cache, which git ignores, for check run -hard -patterns .cache/tests.
set -eu
cd "$(dirname "$0")/.."
mkdir -p .cache/tests
cd .cache/tests
get() { # file, SHA-256, URL
	curl -fsSL -o "$1.tmp" "$3"
	echo "$2  $1.tmp" | shasum -a 256 -c - >/dev/null
	mv "$1.tmp" "$1"
}
get re_tests 47a6428333856b5256f428a5c7973a58fbcb38b40590b2b18dbc9ec344f210e1 https://raw.githubusercontent.com/Perl/perl5/178ef7f511cf4614b0d00166d704ceb176f39696/t/re/re_tests
att=https://raw.githubusercontent.com/att/ast/cc1bca276ca82e6d9687af77531420a3a779a5a8/src/cmd/re
get libtre.dat 6837d920250c8e938922c5d6040c7d150aa44f3cb605f914593588ad8e8b73e3 "$att/libtre.dat"
get pcre-3.dat a0279f087978e0eb0ced1121aa32f5401aab94c5d4ad17905c885dde0966d23a "$att/pcre-3.dat"
get perl.dat 6a8b0222ee51e145073bf1998e72f617fb3070fc716bad7c98ab74675a8b7836 "$att/perl.dat"
get reg.dat e2ae95946744549340e68da9d466b4bce36beff9e6b7d85e762f0756056bd756 "$att/reg.dat"
get regex++.dat f10cd902d25a2b8ac238d0411b2cf8832e94872c9f8c31aa707c611233823d71 "$att/regex++.dat"
get rxposix.dat fa5d3cf6b1fb7404a618e54795ab4ace6c429cf10587815c75a49088932e8f4a "$att/rxposix.dat"
echo .cache/tests

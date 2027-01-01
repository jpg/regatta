#!/usr/bin/env python3
"""Adds versions of Regolar to a clone of rebar that has extra-engines.patch.

    rebar/add-regolar.py REGOLAR_DIR REBAR_DIR COMMIT:FOLDER ...

The patch names the engines go/regolar, go/regolar-small and
go/regolar-no-onepass, which are in the folders go-regolar, go-regolar-small and
go-regolar-no-onepass.
"""
import os, subprocess, sys

regolar, rebar = sys.argv[1:3]
def git(*a): return subprocess.run(['git', '-C', regolar, *a], capture_output=True, text=True, check=True).stdout
main = open(rebar + '/engines/go/main.go').read()
for arg in sys.argv[3:]:
    commit, folder = arg.split(':')
    p = f'{rebar}/engines/{folder}'
    os.makedirs(p + '/regexp', exist_ok=True)
    for f in os.listdir(p + '/regexp'): os.remove(f'{p}/regexp/{f}')
    for f in git('ls-tree', '--name-only', commit, 'regexp/').split():
        if f.endswith('.go') and not f.endswith('_test.go'):
            open(f'{p}/{f}', 'w').write(git('show', f'{commit}:{f}'))
    s = main.replace('	"regexp"\n', '', 1)
    i = s.index('\n)')
    s = s[:i] + '\n\n	"main/regexp"' + s[i:]
    version = 'v0.0.0-%s (' % git('rev-parse', '--short', commit).strip()
    s = s.replace('fmt.Println(runtime.Version())', f'fmt.Println("{version}" + runtime.Version() + ")")')
    open(p + '/main.go', 'w').write(s)
    open(p + '/go.mod', 'w').write('module main\n\ngo 1.27.5\n')
    open(p + '/.gitignore', 'w').write('main\n')

#!/usr/bin/env python3
"""Regolar next to Rust, RE2 and PCRE2: rebar/contenders.py RUN_DIR"""
import csv, math, re, statistics, sys

UNIT = {'ns': 1, 'us': 1e3, 'ms': 1e6, 's': 1e9, 'm': 6e10}
def ns(s): return sum(float(v) * UNIT[u] for v, u in re.findall(r'([\d.]+)(ns|us|ms|s|m)', s))
T, bad, size = {}, {}, {}
for r in csv.DictReader(open(sys.argv[1] + '/curated.csv')):
    n = r['name'].replace('curated/', '')
    size[n] = int(r.get('haystack_len') or 0)
    if r['err']: bad[r['engine'], n] = r['err']
    else: T.setdefault(n, {})[r['engine']] = ns(r['median'])
KINDS = [
    ('One fixed word', r'^01.*sherlock-(en|ru|zh)$'),
    ('Several words', r'^02.*sherlock-(en|ru|zh)$'),
    ('Words in either case', r'^0[12].*casei'),
    ('Long lists', r'^1[23]-'),
    ('No fixed word', r'^(03|06.*long|08|10|14)'),
    ('Groups', r'^(04|05|07|09|11)'),
    ('Short texts', r'^06.*(original|short)'),
]
def kind(n): return next((k for k, p in KINDS if re.search(p, n)), 'Other')
GO = ['go/regexp', 'go/regolar', 'go/regolar-small', 'go/regolar-no-onepass']
OTHER = [('rust/regex-current', 'Rust'), ('re2', 'RE2'), ('pcre2/jit', 'PCRE2')]
def f(x): return f'{x:.0f}' if x >= 99.5 else f'{x:.1f}' if x >= 10 else f'{x:.2f}'
def t(x):
    for u, d in (('s', 1e9), ('ms', 1e6), ('us', 1e3)):
        if x >= d: return f'{x/d:.3g} {u}'
    return f'{x:.3g} ns'
def ratios(a, b, sel=lambda n: True):
    return {n: e[a] / e[b] for n, e in T.items() if a in e and b in e and sel(n)}
gm = lambda v: math.exp(statistics.fmean(map(math.log, v)))
for b, B in OTHER:
    print(f'\n### Times {B}\n\n| Engine | Tests | Median | Geometric mean | Faster | Within 2 | Within 5 | 5 to 10 | Over 10 |\n|---|---|---|---|---|---|---|---|---|')
    for a in GO:
        v = list(ratios(a, b).values())
        if v: print(f'| {a} | {len(v)} | {f(statistics.median(v))} | {f(gm(v))} | {sum(x<1 for x in v)} | {sum(1<=x<=2 for x in v)} | {sum(2<x<=5 for x in v)} | {sum(5<x<=10 for x in v)} | {sum(x>10 for x in v)} |')
print('\n### By kind: geometric mean (median)\n\n| Kind | Tests | Go / Rust | Regolar / Rust | Go / RE2 | Regolar / RE2 | Regolar / PCRE2 | Regolar / Go |\n|---|---|---|---|---|---|---|---|')
def c(a, b, k):
    v = list(ratios(a, b, lambda n: kind(n) == k).values())
    return f'{f(gm(v))} ({f(statistics.median(v))})' if v else '-'
for k in dict.fromkeys(map(kind, sorted(T))):
    R = 'go/regolar'
    print(f'| {k} | {sum(kind(n)==k and R in T[n] for n in T)} |', c(GO[0], OTHER[0][0], k), '|', c(R, OTHER[0][0], k), '|', c(GO[0], 're2', k), '|', c(R, 're2', k), '|', c(R, 'pcre2/jit', k), '|', c(R, GO[0], k), '|')
print('\n### Every test\n\n| Test | Kind | Go | Regolar | Rust | RE2 | PCRE2 | Regolar GB/s | × Rust | × RE2 | × PCRE2 | Small / Regolar | No one-pass / Regolar |\n|---|---|---|---|---|---|---|---|---|---|---|---|---|')
for n in sorted(T, key=lambda n: -T[n].get('go/regolar', 0) / T[n].get('rust/regex-current', 1e99)):
    e = T[n]; r = e.get('go/regolar')
    if not r: continue
    q = lambda b: f(r / e[b]) if b in e else '-'
    g = lambda b: t(e[b]) if b in e else '-'
    print('|', n, '|', kind(n), '|', ' | '.join(map(g, ['go/regexp', 'go/regolar', 'rust/regex-current', 're2', 'pcre2/jit'])), '|', f(size[n] / r), '|', q('rust/regex-current'), '|', q('re2'), '|', q('pcre2/jit'), '|', f(e['go/regolar-small'] / r), '|', f(e['go/regolar-no-onepass'] / r), '|')
print('\nFailed:', bad or 'none')

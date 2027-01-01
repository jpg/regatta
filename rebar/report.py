#!/usr/bin/env python3
"""Tables for a rebar run: rebar/report.py RUN_DIR REBAR_DIR"""
import csv, math, os, re, statistics, sys

run, rebar = sys.argv[1:3]
UNIT = {'ns': 1, 'us': 1e3, 'ms': 1e6, 's': 1e9, 'm': 6e10}

def ns(s):
    return sum(float(v) * UNIT[u] for v, u in re.findall(r'([\d.]+)(ns|us|ms|s|m)', s))

def load(*paths):
    ok, bad = {}, {}
    for p in paths:
        for r in csv.DictReader(open(p)):
            k = (r['engine'], r['name'], r['model'])
            if r['err']: bad[k] = r['err']
            else: ok[k] = ns(r['median'])
    return ok, bad

now, bad = load(f'{run}/curated.csv', f'{run}/others.csv')
curated = lambda n: n.startswith('curated/')
kinds = {'searching': lambda m: m != 'compile', 'compiling': lambda m: m == 'compile'}

def fmt(x): return f'{x:.0f}' if x >= 100 else f'{x:.3g}'
def t(x):
    for u, f in (('s', 1e9), ('ms', 1e6), ('us', 1e3)):
        if x >= f: return f'{x/f:.3g} {u}'
    return f'{x:.3g} ns'

def ratios(d, a, b, sel):
    """time of a / time of b, for tests both ran"""
    out = {}
    for (e, n, m), v in d.items():
        w = d.get((b, n, m))
        if e == a and w and sel(n, m): out[n, m] = v / w
    return out

def line(rs):
    v = list(rs.values())
    if not v: return '- | - | - | - | -'
    g = math.exp(statistics.fmean(map(math.log, v)))
    return f'{len(v)} | {fmt(statistics.median(v))} | {fmt(g)} | {fmt(min(v))} | {fmt(max(v))}'

print('## Go against each engine\n\nTime taken by Go divided by time taken by the other: above 1, Go is slower.\n')
print('| Other engine | Tests | Count | Median | Geometric mean | Lowest | Highest |\n|---|---|---|---|---|---|---|')
others = ['rust/regex', 'rust/regex-current', 're2', 'go/grafana', 'go/coregex']
for kind, f in kinds.items():
    for e in others:
        for label, c in (('curated', curated), ('all', lambda n: True)):
            if e == 'rust/regex' and label == 'all': continue
            rs = ratios(now, 'go/regexp', e, lambda n, m: f(m) and c(n))
            if rs: print(f'| {e} | {label}, {kind} | {line(rs)} |')

print('\n## Against the older records\n\nThe same tests and only those, Go divided by the other. The records were made on an Intel i9-12900K,\nwith the engine versions of the day, so the columns are not like for like.\n')
print('| Other engine | Tests | Count | Record, median | Here, median | Record, geometric mean | Here, geometric mean |\n|---|---|---|---|---|---|---|')
for label, folder in (('all, December 2023', 'record/all/2023-12-30'), ('curated, December 2025', 'record/curated/2025-12-19')):
    old, _ = load(*[f'{rebar}/{folder}/{f}.csv' for f in ('go-regexp', 'rust-regex', 're2')])
    for e, mine in (('rust/regex', 'rust/regex-current'), ('re2', 're2')):
        for kind, f in kinds.items():
            a = ratios(old, 'go/regexp', e, lambda n, m: f(m))
            b = ratios(now, 'go/regexp', mine, lambda n, m: f(m))
            both = a.keys() & b.keys()
            if not both: continue
            med = lambda d: fmt(statistics.median(d[k] for k in both))
            geo = lambda d: fmt(math.exp(statistics.fmean(math.log(d[k]) for k in both)))
            print(f'| {mine} | {label}, {kind} | {len(both)} | {med(a)} | {med(b)} | {geo(a)} | {geo(b)} |')

for e in ('go/grafana', 'go/coregex', 'rust/regex-current', 're2'):
    rs = ratios(now, 'go/regexp', e, lambda n, m: True)
    lose = {k: v for k, v in rs.items() if v < 0.95}
    win = sum(v > 1.05 for v in rs.values())
    print(f'\n## Where {e} is slower than Go\n\nFaster by more than 5% on {win} tests, slower on {len(lose)}, within 5% on {len(rs)-win-len(lose)}.\n')
    if lose:
        print('| Test | Model | Go | ' + e + ' | Times slower |\n|---|---|---|---|---|')
        for (n, m), v in sorted(lose.items(), key=lambda x: x[1]):
            print(f"| {n} | {m} | {t(now['go/regexp', n, m])} | {t(now[e, n, m])} | {fmt(1/v)} |")

for e in ('go/grafana', 'go/coregex'):
    rs = sorted(ratios(now, 'go/regexp', e, lambda n, m: True).items(), key=lambda x: -x[1])
    print(f'\n## Where {e} gains most over Go\n\n| Test | Model | Go | {e} | Times faster |\n|---|---|---|---|---|')
    for (n, m), v in rs[:15]:
        print(f"| {n} | {m} | {t(now['go/regexp', n, m])} | {t(now[e, n, m])} | {fmt(v)} |")

print('\n## Failures\n\nTests an engine ran and got wrong, or did not finish. None is in the ratios above.\n\n| Engine | Test | Model | Error |\n|---|---|---|---|')
for (e, n, m), err in sorted(bad.items()):
    print(f'| {e} | {n} | {m} | {err} |')

print('\n## Every result\n\nMedian times.\n')
cols = ['go/regexp', 'go/grafana', 'go/coregex', 're2', 'rust/regex', 'rust/regex-current']
print('| Test | Model | ' + ' | '.join(cols) + ' |\n|---|---|' + '---|' * len(cols))
for n, m in sorted({k[1:] for k in now} | {k[1:] for k in bad}):
    cell = lambda e: t(now[e, n, m]) if (e, n, m) in now else 'failed' if (e, n, m) in bad else ''
    if any(cell(e) for e in cols[:3]):
        print(f'| {n} | {m} | ' + ' | '.join(map(cell, cols)) + ' |')

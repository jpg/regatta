#!/usr/bin/env python3
"""Compares an engine with others over the results of "rebar measure".

usage: summary.py ENGINE CSV...   (say "-n 15" first for the 15 worst)
"""
import csv, math, re, statistics, sys

args = sys.argv[1:]
worst = 10
if args[0] == "-n":
    worst, args = int(args[1]), args[2:]
engine, files = args[0], args[1:]
unit = {"ns": 1, "us": 1e3, "ms": 1e6, "s": 1e9, "m": 6e10}
time, failed = {}, []
for f in files:
    for r in csv.DictReader(open(f)):
        if r["err"]:
            failed.append((r["engine"], r["name"], r["err"][:100]))
            continue
        time[r["engine"], r["name"]] = sum(float(v) * unit[u] for v, u in re.findall(r"([\d.]+)(ns|us|ms|s|m)", r["median"]))

def times(a, b):
    return {n: t / time[b, n] for (e, n), t in time.items() if e == a and (b, n) in time}

engines = sorted({e for e, _ in time})
print("%-36s %5s %7s %8s %7s %7s %5s %5s %5s" % ("", "tests", "median", "geomean", "faster", "1 to 2", "to 5", "to 10", "over"))
for a in engines:
    for b in engines:
        if a == b or not (a == engine or (b != engine and "go" in a)):
            continue
        v = list(times(a, b).values())
        band = lambda lo, hi: sum(lo <= x < hi for x in v)
        print("%-36s %5d %7.2f %8.2f %7d %7d %5d %5d %5d" % (a + " / " + b, len(v), statistics.median(v), math.exp(statistics.fmean(map(math.log, v))), band(0, 1), band(1, 2), band(2, 5), band(5, 10), band(10, 1e99)))
for b in engines:
    if b != engine:
        print("\nworst against", b)
        for n, x in sorted(times(engine, b).items(), key=lambda p: -p[1])[:worst]:
            print("%9.2f  %-62s %s" % (x, n, "  ".join("%s %.1f us" % (e.split("/")[-1], time[e, n] / 1e3) for e in engines if (e, n) in time)))
for f in failed:
    print("failed:", *f)

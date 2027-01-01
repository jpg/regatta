#!/usr/bin/env python3
"""Prints the mean change of each group of benchmarks in a table.md, and the biggest changes."""
import collections, math, sys

UNITS = {"ns": 1, "µs": 1e3, "ms": 1e6, "s": 1e9}


def ratio(r):
    """From the times, as the change in the table is rounded and can be -100.0%."""
    old, new = (float(v) * UNITS[u] for v, u in (r[1].split(), r[2].split()))
    return new / old


for sec in open(sys.argv[1], encoding="utf8").read().split("\n## ")[1:]:
    rows = []
    for l in sec.splitlines():
        c = [x.strip() for x in l.strip("|").split(" | ")]
        if l.startswith("| ") and len(c) >= 5 and c[0] != "Benchmark":
            mark = c[5].strip(" |") if len(c) > 5 else ""
            rows.append((c[0], c[1], c[2], float(c[3].strip("%")), mark))
    groups = collections.defaultdict(list)
    for r in rows:
        pkg, name = r[0].split(" ", 1)
        if pkg == "cases" or name.startswith("OneProcessor"):
            pkg += " " + name.split("/")[0]
        groups[pkg].append(r)
    print("##", sec.split("\n")[0])
    for k, l in groups.items():
        mean = math.exp(sum(math.log(ratio(r)) for r in l) / len(l)) - 1
        print(f"{k}: {len(l)}, mean {100*mean:+.1f}%, faster {sum(r[4]=='faster' for r in l)}, slower {sum(r[4]=='slower' for r in l)}, over the limit {sum(r[4]=='over the limit' for r in l)}")

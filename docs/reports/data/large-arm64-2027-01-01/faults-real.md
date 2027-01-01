| Fault | Found | Cases | Seconds | Matcher | How | Method | Pattern | Text | Go | Got |
|---|---|---|---|---|---|---|---|---|---|---|
| none | no | 104368160 | 65.5 |
| 01-recent-class-in-a-byte | yes | 36999615 | 28.4 | own-all | one call | FindAllStringIndex(-1) | `"(\u59be(\u306f\u5065\u5168\u306a\u4f53\u5bbf(\u5a18\u4ed8\u639b)\u3051\u5c06...` | `"\u6deb\u58f2"` | `"[[0 6 ] ]"` | `"nil"` |
| 02-classes-not-numbered-again | yes | 1087180 | 0.5 | own-all | one call | Expand(${10$_ ${0) | `"20731065903gso4thp50[1-6]i\|770s\|802sar1knnopaqirisa(tv)abroemujigsddiejigt( ...` | `"770s"` | `"9:^${10 ${0 8:${10 ${0"` | `""` |
| 03-first-64-threads | no | 104368160 | 65.7 |
| 04-names-in-16-bits | no | 104368160 | 64.4 |
| 05-at-most-1000-threads | no | 104368160 | 64.3 |
| 06-ends-in-16-bits | no | 104368160 | 197.3 |
| 07-hash-stops-growing | no | 104368160 | 66.0 |

7 patches, 5 not found or in error
[paused 142 s for timings]

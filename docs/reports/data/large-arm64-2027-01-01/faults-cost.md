| Fault | Found | Cases | Out of bounds, one pattern | In turn | The worst | MB kept |
|---|---|---|---|---|---|---|
| none |  | 325 | 0 | 5 |  | 12.5 |
| 01-threads-not-counted | yes | 345 | 2 | 20 | case 218, 2.0 times Go's time, 40447 KB allocated | 12.0 |
| 02-places-for-bytes | yes | 345 | 1 | 23 | case 218, 1.3 times Go's time, 3066 KB allocated | 11.4 |
| 03-state-by-search | yes | 305 | 2 | 7 | case 233, 11.7 times Go's time, 0 KB allocated | 11.6 |
| 04-ranges-from-the-first | yes | 289 | 3 | 26 | case 58, 34.4 times Go's time, 77 KB allocated | 9.6 |
| 05-never-gives-up | yes | 301 | 2 | 19 | case 238, 4.5 times Go's time, 0 KB allocated | 11.0 |

5 patches, 0 not found or in error

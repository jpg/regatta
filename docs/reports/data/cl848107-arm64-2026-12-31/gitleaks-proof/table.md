Against go. A change is real if it is unlikely to be chance (p < 0.05 after Holm's correction for the number of benchmarks). A benchmark is too noisy if its times vary so much that a slowdown of 5% might not be found.

| Engine | Benchmarks | Really slower | Really faster | No real change | Too noisy to say | Over the limit | Time, geometric mean |
|---|---|---|---|---|---|---|---|
| go-again | 4 | 0 | 0 | 4 | 0 | 0 | -0.3% |
| slow5 | 4 | 2 | 0 | 2 | 0 | 2 | +2.8% |

## go-again

| Benchmark | go | go-again | Change | p | |
|---|---|---|---|---|---|
| gitleaks OneProcessor/crypto | 5.39 s | 5.4 s | +0.1% | 0.66 |  |
| gitleaks OneProcessor/net | 2.62 s | 2.62 s | +0.2% | 0.55 |  |
| gitleaks ScanWall | 947 ms | 937 ms | -1.0% | 0.7 |  |
| gitleaks ScanCPU | 6.78 s | 6.73 s | -0.7% | 0.33 |  |

## slow5

| Benchmark | go | slow5 | Change | p | |
|---|---|---|---|---|---|
| gitleaks OneProcessor/crypto | 5.39 s | 5.69 s | +5.5% | 1.5e-11 | over the limit |
| gitleaks OneProcessor/net | 2.62 s | 2.76 s | +5.4% | 1.5e-11 | over the limit |
| gitleaks ScanWall | 947 ms | 950 ms | +0.4% | 0.56 |  |
| gitleaks ScanCPU | 6.78 s | 6.77 s | -0.0% | 0.7 |  |

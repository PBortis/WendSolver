# Benchmark results

Median of 3 runs. Speedup = sequential time / parallel time.

## small (2000 boards, 6x6-8x8)

Sequential: 8.980 s

| Threads | Pipeline time (s) | Pipeline speedup | Work stealing time (s) | Work stealing speedup |
|---:|---:|---:|---:|---:|
| 2 | 4.588 | 1.96 | 4.620 | 1.94 |
| 4 | 2.637 | 3.41 | 2.493 | 3.60 |
| 6 | 2.441 | 3.68 | 2.127 | 4.22 |
| 8 | 2.376 | 3.78 | 1.861 | 4.83 |
| 12 | 2.380 | 3.77 | 1.881 | 4.77 |

## mixed (60 boards, 6x6-10x10)

Sequential: 17.791 s

| Threads | Pipeline time (s) | Pipeline speedup | Work stealing time (s) | Work stealing speedup |
|---:|---:|---:|---:|---:|
| 2 | 8.939 | 1.99 | 9.712 | 1.83 |
| 4 | 9.639 | 1.85 | 5.049 | 3.52 |
| 6 | 9.068 | 1.96 | 4.350 | 4.09 |
| 8 | 8.920 | 1.99 | 3.967 | 4.48 |
| 12 | 9.336 | 1.91 | 4.368 | 4.07 |

## large (4 hard 10x10 boards)

Sequential: 13.813 s

| Threads | Pipeline time (s) | Pipeline speedup | Work stealing time (s) | Work stealing speedup |
|---:|---:|---:|---:|---:|
| 2 | 10.428 | 1.32 | 6.943 | 1.99 |
| 4 | 10.332 | 1.34 | 3.851 | 3.59 |
| 6 | 10.204 | 1.35 | 3.383 | 4.08 |
| 8 | 10.357 | 1.33 | 3.056 | 4.52 |
| 12 | 10.153 | 1.36 | 2.989 | 4.62 |

# Wend Solver: Sequential, Pipeline and Work-Stealing Versions

A solver for Wend word-path puzzles, with a sequential version and two
parallel versions written in Go. The full write-up, including the
experiments and speedup graphs, is in [report.md](report.md).

## Quick start

All commands are run from this `proj3` directory with Go 1.19 or later.

```bash
# Solve the example puzzle
go run . data/sample.wend

# Run every benchmark and draw the speedup graphs (about 15 minutes)
bash scripts/bench.sh
```

`scripts/bench.sh` writes its results to `results/`: the raw timings
(`times.csv`), tables of median times and speedups (`speedup.md`), and one
speedup graph per parallel version (`speedup-pipe.svg`, `speedup-ws.svg`).

## Running a specific version

```
Usage: go run . [options] <puzzles.wend>

Options:
  -mode string     seq   sequential (default)
                   pipe  pipeline of goroutines connected by channels
                   ws    work stealing with lock-free deques
  -threads int     number of threads for pipe and ws (default 4); seq always
                   uses 1
  -split int       ws only: split every cover search into separate tasks for
                   the first D words placed, up front (default 0)
  -ondemand        ws only: also split a running search whenever another
                   worker is idle (default true; use -ondemand=false to
                   turn it off)
  -dict string     word list, one lowercase word per line
                   (default data/words.txt)
```

Examples:

```bash
go run . -mode=seq data/bench/mixed.wend
go run . -mode=pipe -threads=8 data/bench/mixed.wend
go run . -mode=ws -threads=8 data/bench/mixed.wend
```

Results are printed on standard output, one line per puzzle in input order,
for example:

```
puzzle 1: 1 solution: SAND FANTASY SWIFT ESTABLISH SPECTATE
```

The solving time (not counting loading the word list) is printed on standard
error, so it can be collected separately:

```
mode=ws threads=8 time=3.693483s
```

## Input

Puzzles are stored one per line in `.wend` files; the format is described in
[data/FORMAT.md](data/FORMAT.md).

| File | Contents |
|---|---|
| `data/sample.wend` | One real Wend puzzle, used in the tests |
| `data/bench/small.wend` | 2000 small generated boards (6x6 to 8x8) |
| `data/bench/mixed.wend` | 60 generated boards of very different difficulty (6x6 to 10x10) |
| `data/bench/large.wend` | 4 hard generated 10x10 boards |
| `data/words.txt` | ENABLE word list (172,823 words, public domain) |

The benchmark files can be recreated exactly with
`bash scripts/make_datasets.sh`, and new puzzles can be generated with
`go run ./generator -h`.

## Tests

```bash
go test -race ./tests/
```

The tests check each stage separately, check the lock-free deque under
concurrent use, and check that both parallel versions print exactly the same
output as the sequential version for 1 to 8 threads. `-race` turns on Go's
data race detector.

## Code layout

| Path | Contents |
|---|---|
| `main.go` | Command line: flags, usage message, timing |
| `solver/stages/` | The four stages, shared by every version: reading and parsing (`stage1_reader.go`, `stage1_parse.go`), finding words (`stage2_find.go`, using the trie in `trie.go`), the cover search (`stage3_cover.go`), output (`stage4_output.go`), and the cell bitmask (`mask.go`) |
| `solver/sequential.go` | Sequential version |
| `solver/pipeline.go` | Pipeline version |
| `solver/steal.go` | Work-stealing version |
| `deque/` | Lock-free work-stealing deque |
| `generator/` | Puzzle generator |
| `scripts/` | Benchmark script (`bench.sh`), dataset script (`make_datasets.sh`), per-stage timing (`main.go`, run with `go run ./scripts`) and graph drawing (`plot/`) |
| `tests/` | Tests, one file per source file |

# Project 3 Report: A Parallel Wend Puzzle Solver

## 1. The problem

**Wend** is a LinkedIn word puzzle played on a grid of letters, some of which may be
walls. The player must split every open cell into hidden words. A word is
traced through cells that touch up, down, left or right (not diagonally), no
cell may be used twice, and every open cell must belong to exactly one word.
The puzzle gives only the *lengths* of the hidden words, not the words.

```
# # S A T # #        lengths: 4 5 7 8 9
# A F N F I #
T N # D # W S        solution: SAND, SWIFT, FANTASY,
A H S I E T A                  SPECTATE, ESTABLISH
S Y # L # C T
# E S B P E #
# # T A S # #
```

My system reads a file of puzzles, solves every one, and prints for each
puzzle the **number of solutions** and the smallest solution. Counting every
solution (instead of stopping at the first) means every version of the solver
does the same total work, so the timings are comparable and the outputs can
be checked against each other exactly.

Solving a puzzle is an **exact cover** problem: choose a set of words so that
every cell is covered exactly once. Exact cover is NP-complete in general, so
the solver has to search, and the amount of searching varies enormously from
one board to the next. That makes it a good fit for this assignment: there is
a lot of independent work, but it is very unevenly sized.

## 2. The solver

Every version runs the same four stages for each board. The stage functions
live in `solver/stages/` and are shared by all three versions, so the
versions differ only in how they schedule the work.

| Stage | File | What it does |
|---|---|---|
| 1. Read and parse | `stage1_reader.go`, `stage1_parse.go` | Reads one puzzle per line, validates it, and precomputes each cell's neighbors and a 256-bit mask of open cells. |
| 2. Find candidate words | `stage2_find.go`, `trie.go` | From every open cell, a depth-first search traces letter paths through neighboring cells, guided by a trie of the 172,823-word ENABLE list. A path is abandoned as soon as no dictionary word starts with its letters. Every real word of a required length becomes a candidate, stored with a bitmask of the cells it covers. |
| 3. Cover search | `stage3_cover.go` | Backtracking search (Knuth's Algorithm X) over the candidates. At each step it picks the uncovered cell, or the remaining word length, with the fewest candidates that still fit, and tries each of them. It prunes a branch as soon as a cell or length has no options, or when the uncovered cells split into regions whose sizes cannot be made from the remaining word lengths. |
| 4. Output | `stage4_output.go` | Prints the solution count and the smallest solution. |

Checking whether a word overlaps the words already placed is a bitwise AND of
two masks, and the search state (used cells, remaining lengths, chosen words)
is small enough to copy cheaply. That matters for the parallel versions: a
piece of the search can be handed to another thread as a plain value, with no
shared state to protect.

### Input data

Real daily puzzles are far too easy to measure: the example above solves in
about 0.2 ms with no backtracking at all. I therefore wrote a generator
(`generator/`) that builds random boards with at least one guaranteed
solution. It makes a random path through every cell of the grid (a random
Hamiltonian path, using "backbite" moves), cuts the path into word-length
pieces and writes a random dictionary word along each piece. Short words
(3 to 5 letters) create many decoy words and many alternative solutions,
which is what makes the cover search do real work.

The three benchmark datasets in `data/bench/` are built from fixed seeds by
`scripts/make_datasets.sh`:

| Dataset | Boards | Sequential time | Purpose |
|---|---|---|---|
| **small** | 2000 boards, 6x6 to 8x8 | 9.0 s | Many cheap boards of similar cost: the easy case for load balancing. |
| **mixed** | 60 boards, 6x6 to 10x10 | 17.8 s | Very uneven: most boards take under a millisecond, but one board takes about half of the total time. |
| **large** | 4 hard 10x10 boards | 13.8 s | Fewer boards than threads, and one board takes about three quarters of the total time. |

## 3. Parallel implementations

### 3.1 Pipeline (basic parallel version, `solver/pipeline.go`)

The stages are connected by channels:

```
reader ──► [stage 2 × N goroutines] ──► [stage 3 × N goroutines] ──► writer
```

- The **reader** goroutine parses boards one line at a time and sends them on.
- **N stage 2 workers** and **N stage 3 workers** each take the next board
  from their input channel, process it, and pass it on.
- The **writer** collects finished boards and prints them in input order,
  holding back any board that finishes before an earlier one.

The work is divided in the simplest possible way: one board is one unit of
work, and each worker takes the next available board. Each board passes
through the stages in order, while different boards are in different stages
at the same time.

`runtime.GOMAXPROCS(N)` limits Go to N threads running at once, so a run with
N threads uses at most N cores even though it starts 2N + 2 goroutines.
Goroutines waiting on a channel do not use a core.

**Why a pipeline.** Each board's stages must run in order, and different
boards are completely independent, which is exactly the pipeline's shape. It
also streams: work starts as soon as the first line is read, and memory does
not grow with the size of the input file. The other options fit less well.
A BSP version would advance all boards one stage at a time with a barrier
between stages, so every thread would wait for the slowest board at every
step. Map-reduce fits stage 2 (map over start cells) but stage 3 is a search,
not a reduction. The pipeline also needs no locks at all, since channels
provide all of the synchronization.

### 3.2 Work stealing (`solver/steal.go`, `deque/deque.go`)

The work-stealing version breaks every board into much smaller tasks:

- **Stage 2:** one task per open cell ("find all words starting here"). These
  tasks are dealt out round-robin to the workers before they start. Each task
  writes only its own slot of the board's results and then decrements an
  atomic per-board counter. The task that brings the counter to zero builds
  the board's candidate index and creates the board's first stage 3 task.
  There is no barrier: other boards keep running in the meantime.
- **Stage 3:** a task is "continue the cover search from this partial
  solution". A worker searches its task depth-first. Before trying each
  option it checks whether any worker is idle and its own deque is empty; if
  so, it packages the option and all remaining options at that level as new
  tasks on its own deque and returns. Idle workers then steal them. I call
  this **on-demand splitting**: the search is only split when someone needs
  work, so the even datasets are not slowed down by needless tasks.

Each worker owns a **lock-free Chase-Lev deque**. The owner pushes and pops at
the bottom, newest task first, so it keeps working on the search it just
created while that data is still in its cache. Idle workers steal from the
top, oldest task first. Those tasks sit higher in the search tree and are
usually the largest remaining pieces of work. The deque uses only atomic
operations: `top` and `bottom` are atomic counters, the single contended
operation is a compare-and-swap on `top` (used when a thief and the owner
race for the last task), and the buffer grows by copying into a ring twice
the size and publishing it with an atomic pointer store. Go's atomics are
sequentially consistent, which provides the memory ordering the algorithm
requires. Old rings are never reused, and the garbage collector frees them
once no thief can still be reading them, so there is no ABA problem.

Termination uses an atomic count of tasks that have been pushed but not
finished. A task's children are counted before the task itself is marked
finished, so the count can only reach zero once all work is done. Each worker
records results in its own slot of a per-worker array, and the slots are
merged after all workers have stopped, so no lock is needed for the results
either. Results are merged by adding the solution counts and keeping the
smallest solution, which gives exactly the sequential output whatever order
the tasks ran in.

### 3.3 Correctness

- `go test -race ./tests/` checks each stage separately, runs the deque under
  one owner and four thieves with 100,000 tasks (every task must be taken
  exactly once), and checks that both parallel versions print exactly the
  sequential output for 1, 2, 4 and 8 threads with several splitting
  settings. The race detector finds no data races.
- `scripts/bench.sh` compares every parallel run's output with the sequential
  output and stops if they differ. All 90 parallel runs in the results below
  matched.

## 4. Experiments

**Machine.** Apple M2 laptop: 8 cores, of which 4 are performance cores and 4
are slower efficiency cores, running macOS on battery power with Low Power
Mode off. Go 1.24.5. The experiments were run on this laptop instead of the
Peanut cluster. Because only 8 cores exist, the 12-thread runs share 8 cores.

**Method.** `bash scripts/bench.sh` runs the sequential version and both
parallel versions with 2, 4, 6, 8 and 12 threads on each dataset, three runs
each. The reported time is the median of the three runs and excludes loading
the word list, which is identical for every version. Speedup is sequential
time divided by parallel time. Raw timings are in `results/times.csv`.

### 4.1 Speedup graphs

![Pipeline speedup](results/speedup-pipe.svg)

![Work-stealing speedup](results/speedup-ws.svg)

### 4.2 Results

Median time in seconds, with speedup in parentheses:

| Dataset | Threads | Pipeline | Work stealing |
|---|---:|---:|---:|
| **small** (seq 8.980 s) | 2 | 4.588 (1.96×) | 4.620 (1.94×) |
| | 4 | 2.637 (3.41×) | 2.493 (3.60×) |
| | 6 | 2.441 (3.68×) | 2.127 (4.22×) |
| | 8 | 2.376 (3.78×) | 1.861 (4.83×) |
| | 12 | 2.380 (3.77×) | 1.881 (4.77×) |
| **mixed** (seq 17.791 s) | 2 | 8.939 (1.99×) | 9.712 (1.83×) |
| | 4 | 9.639 (1.85×) | 5.049 (3.52×) |
| | 6 | 9.068 (1.96×) | 4.350 (4.09×) |
| | 8 | 8.920 (1.99×) | 3.967 (4.48×) |
| | 12 | 9.336 (1.91×) | 4.368 (4.07×) |
| **large** (seq 13.813 s) | 2 | 10.428 (1.32×) | 6.943 (1.99×) |
| | 4 | 10.332 (1.34×) | 3.851 (3.59×) |
| | 6 | 10.204 (1.35×) | 3.383 (4.08×) |
| | 8 | 10.357 (1.33×) | 3.056 (4.52×) |
| | 12 | 10.153 (1.36×) | 2.989 (4.62×) |

## 5. Analysis

### 5.1 Hotspots and bottlenecks

`go run ./scripts <file>` times each stage of the sequential solver:

| Dataset | Stage 1 (parse) | Stage 2 (find words) | Stage 3 (cover search) | Slowest board's share of stage 3 |
|---|---:|---:|---:|---:|
| small | 0.1% | 1.9% | 98.0% | 10.8% |
| mixed | 0.0% | 0.1% | 99.9% | 59.2% |
| large | 0.0% | 0.0% | 100.0% | 74.4% |

These shares were measured in a separate run, made while the laptop was in
Low Power Mode, which slows every stage alike; the absolute times from that
run are not used anywhere in this report.

- **Hotspot:** the cover search (stage 3) is 98-100% of the running time.
  Stage 2 is also parallel (one task per start cell) but barely matters.
- **Bottleneck in the sequential design:** the slowest single board. In the
  sequential program the boards are processed one after another, so this
  costs nothing extra. But any version that treats a board as an indivisible
  unit of work can never finish before its slowest board does.
- **Remaining sequential parts:** reading and parsing the input (one reader
  goroutine) and writing results in order. Together they are about 0.1% of
  the time, so they do not limit speedup at these sizes.

Both versions parallelize the hotspot. Only the work-stealing version also
removes the slowest-board bottleneck, by splitting the search inside a board.

### 5.2 Did work stealing improve performance?

Yes, by a large margin on uneven work and moderately on even work. At 8
threads:

| Dataset | Pipeline | Work stealing | Gain |
|---|---:|---:|---:|
| small | 3.78× | 4.83× | 1.28× |
| mixed | 1.99× | 4.48× | 2.25× |
| large | 1.33× | 4.52× | 3.40× |

The reason is load balancing. The pipeline's speedup on **large** is stuck at
1.32-1.36× for every thread count. That matches the slowest board taking
74.4% of the work: 1 / 0.744 = 1.34×. The pipeline gives that board to one
worker, and every other worker goes idle once the three smaller boards are
done. On **mixed** the pipeline reaches 2× with two threads (one worker on
the big board, one on everything else) and then stays there, because the big
board takes about half of the total time. Work stealing splits those big
boards into many tasks that all the workers share, so its speedup keeps
rising with the thread count on all three datasets.

Two experiments on the mixed dataset at 8 threads (median of 3 runs, measured
separately from the main benchmark) show which part of the design causes the
gain:

| Work-stealing variant | Time | Speedup |
|---|---:|---:|
| Split stage 2 only (one task per start cell, each board's search done by one worker) | 10.0 s | 1.8× |
| Also split the search to a fixed depth of 12 words | 3.8 s | 4.7× |
| Also split the search on demand (final design) | 3.7 s | 4.8× |

A deque on its own does not help: with only stage 2 split, the work-stealing
version is no faster than the pipeline, because the cost is in stage 3. The
improvement comes from making the stage 3 tasks small enough to share. A
fixed split depth needed tuning per dataset: in single test runs on mixed,
depth 3 took 7.7 s and depth 12 took 3.8 s, but on small the deeper split was
slower (2.2 s instead of 1.9 s) because it created far more tasks than
necessary. On-demand splitting matched the best fixed depth on every dataset
without any tuning, which is why it is the default.

There is a cost at low thread counts: on mixed with 2 threads, work stealing
(1.83×) is slightly slower than the pipeline (1.99×). Splitting copies search
states, allocates tasks and checks an atomic idle counter before every
option, and an idle worker spins while it looks for work to steal. With only
two threads there is little imbalance to fix, so that overhead is not paid
back.

### 5.3 What limited the speedup?

1. **Load imbalance (pipeline).** Covered above: the pipeline cannot beat the
   time of its slowest board, which limits it to 1.3× on large and 2× on
   mixed.
2. **The hardware (both versions).** Only 4 of the 8 cores are performance
   cores. Up to 4 threads, work stealing reaches 3.5-3.6×, which is 88-90% of
   linear. From 4 to 8 threads it gains only another 0.9 to 1.2×, because the
   extra threads run on the efficiency cores, which are considerably slower.
   The dashed "ideal" line assumes 8 equal cores, which this machine does not
   have. Above 8 threads there are no more cores at all, so 12 threads gives
   no further gain.
3. **Oversubscription (work stealing at 12 threads).** On mixed, 12 threads
   (4.07×) is slower than 8 (4.48×). With more workers than cores, workers
   that are spinning while looking for work take CPU time from workers doing
   real work, and they also trigger more splitting. A worker that went to
   sleep while idle instead of spinning would probably reduce this, but I did
   not test that.
4. **Small dataset tail (pipeline, likely).** On small, the pipeline levels
   off near 3.8× even though the work is fairly even. One likely cause is the
   end of the run: the slowest board takes about a second (10.8% of the
   total), and if it starts late, other workers sit idle while it finishes.
   Each board also passes through three channels, so 2000 boards means 6000
   channel handoffs. I did not measure these effects separately.

Communication and synchronization costs are otherwise small. Most tasks run
for far longer than a deque operation, and stage 2's per-board counter is one
atomic decrement per start cell.

### 5.4 Comparing the two parallel versions

| | Pipeline | Work stealing |
|---|---|---|
| Unit of work | One whole board | One start cell (stage 2) or one branch of the search (stage 3) |
| Load balancing | None: each worker takes the next board | Idle workers steal; busy workers split their search when someone is idle |
| Best case | Many boards of similar cost (small: 3.8×) | Any dataset (4.5-4.8× at 8 threads) |
| Worst case | One board dominates (large: 1.3×) | Few threads and little imbalance (mixed, 2 threads: 1.83× vs 1.99×) |
| Synchronization | Channels only | Atomic counters and compare-and-swap only; no locks |
| Memory | Streams: only boards in flight are in memory | Reads all boards first |
| Output order | Reorder buffer in the writer | Results merged per board after all workers finish |

The pipeline is simpler and does well when the input consists of many boards
of similar cost. The work-stealing version is more complex, but it is the only
one that keeps scaling when a few boards dominate the work, and on this
problem that is the normal case: in a batch of sixteen generated 10x10
boards, the fastest solved in 0.005 s and the slowest took 26 s, more than
5000 times longer.

## 6. Challenges

- **Making the problem hard enough to measure.** Real puzzles solve in well
  under a millisecond, so I had to write a generator and tune board sizes and
  word lengths. The cost grows explosively: 8x8 boards with 3-4 letter words
  took about 16 ms each, 9x9 boards about 0.35 s, and one set of six 10x10
  boards took over 8 minutes in total. Choosing datasets
  that were large enough to measure, but small enough to run 15 or more times,
  took several rounds.
- **Counting each solution exactly once.** Branching on a word length that is
  needed more than once would reach the same solution once for every order of
  its same-length words. The search therefore only branches on a length that
  is needed exactly once. A test with two 2-letter words checks this.
- **Identical output from every version.** Parallel search finishes branches
  in an unpredictable order, so the result keeps the solution count plus the
  smallest solution by candidate index. Merging partial results gives the
  same answer in any order, which made exact output comparison possible.
- **Knowing when the work-stealing version is done.** An empty deque does not
  mean all work is finished, because another worker may be about to create
  tasks. The pending-task counter, incremented before a task is pushed and
  decremented only after its children are pushed, solves this.
- **Getting the split size right.** Fixed-depth splitting was either too
  coarse for uneven datasets or too fine for even ones, which led to on-demand
  splitting.
- **Measurement noise.** The laptop's Low Power Mode and other activity on the
  machine slowed some early benchmark runs by up to 40%, which produced an
  impossible speedup of 2.7× on 2 threads. Those results were discarded and
  the full benchmark was rerun with Low Power Mode off and the machine
  otherwise idle.

What I hoped to learn, and did: how much of parallel speedup comes from
splitting work fairly rather than from simply having more threads. Both
versions use the same cores and the same solver code, but on uneven input the
version that can split a single board is 2.3 to 3.4 times faster.

## 7. How to reproduce

From the `proj3` directory:

```bash
bash scripts/bench.sh                         # all timings, tables and graphs
go test -race ./tests/                        # correctness tests
go run ./scripts data/bench/mixed.wend         # time per stage
bash scripts/make_datasets.sh                 # rebuild the benchmark data
go run . -mode=ws -threads=8 -ondemand=false data/bench/mixed.wend
```

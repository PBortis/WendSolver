#!/bin/bash
# Runs every benchmark and draws the speedup graphs.
#
# Usage (from the proj3 directory):
#
#   bash scripts/bench.sh            # 3 runs of each configuration
#   RUNS=5 bash scripts/bench.sh     # more runs for steadier medians
#
# For each dataset in data/bench/ it times the sequential version, then the
# pipeline and work-stealing versions with 2, 4, 6, 8 and 12 threads. Every
# parallel run's output is compared with the sequential output, and the script
# stops if they differ. Results go to results/:
#
#   results/times.csv           every run: dataset,mode,threads,run,seconds
#   results/speedup.md          median times and speedups as tables
#   results/speedup-pipe.svg    speedup graph for the pipeline version
#   results/speedup-ws.svg      speedup graph for the work-stealing version

set -euo pipefail
cd "$(dirname "$0")/.."

RUNS=${RUNS:-3}
THREADS=(2 4 6 8 12)
DATASETS=(small mixed large)

mkdir -p results
bin=$(mktemp -d)
trap 'rm -rf "$bin"' EXIT
go build -o "$bin/wend" .

csv=results/times.csv
echo "dataset,mode,threads,run,seconds" > "$csv"

# run DATASET MODE THREADS RUN: times one run and checks its output.
run() {
	local data=data/bench/$1.wend out=$bin/$1.$2.out
	local timing
	timing=$("$bin/wend" -mode="$2" -threads="$3" "$data" 2>&1 >"$out")
	local secs=${timing##*time=}
	secs=${secs%s}
	if [[ $2 == seq ]]; then
		cp "$out" "$bin/$1.expected"
	elif ! cmp -s "$out" "$bin/$1.expected"; then
		echo "error: $2 with $3 threads gave different output on $1" >&2
		exit 1
	fi
	echo "$1,$2,$3,$4,$secs" >> "$csv"
	printf '  %-5s %2s threads  run %s  %ss\n' "$2" "$3" "$4" "$secs"
}

for d in "${DATASETS[@]}"; do
	echo "$d ($(wc -l < "data/bench/$d.wend" | tr -d ' ') puzzles)"
	for r in $(seq "$RUNS"); do run "$d" seq 1 "$r"; done
	for mode in pipe ws; do
		for n in "${THREADS[@]}"; do
			for r in $(seq "$RUNS"); do run "$d" "$mode" "$n" "$r"; done
		done
	done
done

go run ./scripts/plot "$csv" results
echo "done: see results/speedup.md and results/speedup-*.svg"

#!/bin/bash
# Recreates the benchmark datasets in data/bench/ from fixed seeds.
#
# Usage (from the proj3 directory):
#
#   bash scripts/make_datasets.sh
#
# small  2000 boards from 6x6 to 8x8. Each board is cheap and the boards
#        cost about the same, so the work is easy to balance.
# mixed  60 boards from 6x6 to 10x10. A few large boards take far longer
#        than the rest, so the work is very uneven.
# large  4 hard 10x10 boards, fewer boards than threads. These are boards
#        8, 10, 12 and 14 of a 16-board batch, renumbered 1-4; together they
#        take about 14 s sequentially, and board 1 alone takes most of that.

set -euo pipefail
cd "$(dirname "$0")/.."

mkdir -p data/bench
gen() { go run ./generator "$@"; }

gen -n 2000 -minsize 6 -maxsize 8 -minlen 3 -maxlen 5 -seed 1 > data/bench/small.wend
gen -n 60 -minsize 6 -maxsize 10 -minlen 3 -maxlen 5 -seed 2 > data/bench/mixed.wend
gen -n 16 -minsize 10 -maxsize 10 -minlen 3 -maxlen 5 -seed 11 |
	awk 'NR==8 || NR==10 || NR==12 || NR==14 { n++; $1 = n; print }' > data/bench/large.wend

wc -l data/bench/*.wend

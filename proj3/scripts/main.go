// Command stages times each stage of the sequential solver separately, to show
// where the time goes (the hotspots) for a puzzle file.
//
// Usage:
//
//	go run ./scripts data/bench/mixed.wend [more files...]
//
// For each file it prints the total time spent in each stage, the share of
// the total, and how uneven the per-board cost of stage 3 is.
package main

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"sort"
	"time"

	"proj3-redesigned/solver/stages"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "usage: go run ./scripts <puzzles.wend>...")
		os.Exit(2)
	}
	runtime.GOMAXPROCS(1)
	trie, err := stages.LoadTrie("data/words.txt")
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	for _, path := range os.Args[1:] {
		if err := measure(path, trie); err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(1)
		}
	}
}

func measure(path string, trie *stages.Trie) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()

	var parse, find, cover, output time.Duration
	var coverEach []time.Duration
	r := stages.NewReader(f)
	for {
		t0 := time.Now()
		b, err := r.Next()
		parse += time.Since(t0)
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		t1 := time.Now()
		c := stages.FindCandidates(b, trie)
		t2 := time.Now()
		res := stages.Cover(b, c)
		t3 := time.Now()
		_ = stages.Format(b, c, res)
		t4 := time.Now()

		find += t2.Sub(t1)
		cover += t3.Sub(t2)
		output += t4.Sub(t3)
		coverEach = append(coverEach, t3.Sub(t2))
	}

	total := parse + find + cover + output
	pct := func(d time.Duration) float64 { return 100 * d.Seconds() / total.Seconds() }
	fmt.Printf("%s (%d boards, %.3f s total)\n", path, len(coverEach), total.Seconds())
	fmt.Printf("  stage 1 read + parse   %8.3f s  %5.1f%%\n", parse.Seconds(), pct(parse))
	fmt.Printf("  stage 2 find words     %8.3f s  %5.1f%%\n", find.Seconds(), pct(find))
	fmt.Printf("  stage 3 cover search   %8.3f s  %5.1f%%\n", cover.Seconds(), pct(cover))
	fmt.Printf("  stage 4 format output  %8.3f s  %5.1f%%\n", output.Seconds(), pct(output))

	sort.Slice(coverEach, func(i, j int) bool { return coverEach[i] > coverEach[j] })
	top := coverEach[0]
	median := coverEach[len(coverEach)/2]
	fmt.Printf("  stage 3 per board: slowest %.3f s (%.1f%% of stage 3), median %.4f s\n",
		top.Seconds(), 100*top.Seconds()/cover.Seconds(), median.Seconds())
	return nil
}

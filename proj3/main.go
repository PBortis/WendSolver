// Command proj3 solves Wend word-path puzzles.
//
// Usage:
//
//	go run . [-mode=seq|pipe|ws] [-threads=N] [-split=D] [-dict=path] puzzles.wend
//
// Each solved puzzle is printed as one line on standard output. The time
// spent solving (excluding loading the dictionary) is printed on standard
// error so it can be collected separately for benchmarks.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"runtime"
	"time"

	"proj3-redesigned/solver"
	"proj3-redesigned/solver/stages"
)

const usage = `Usage: go run . [options] <puzzles.wend>

Solves every Wend puzzle in the file (one puzzle per line; see data/FORMAT.md)
and prints one result line per puzzle, in input order.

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

Examples:
  go run . data/sample.wend
  go run . -mode=pipe -threads=8 data/bench/mixed.wend
  go run . -mode=ws -threads=8 data/bench/mixed.wend
`

func main() {
	flag.Usage = func() { fmt.Fprint(os.Stderr, usage) }
	mode := flag.String("mode", "seq", "")
	threads := flag.Int("threads", 4, "")
	defaults := solver.DefaultStealOptions(1)
	split := flag.Int("split", defaults.SplitDepth, "")
	onDemand := flag.Bool("ondemand", defaults.OnDemand, "")
	dictPath := flag.String("dict", "data/words.txt", "")
	flag.Parse()

	if flag.NArg() != 1 || *threads < 1 || *split < 0 {
		flag.Usage()
		os.Exit(2)
	}
	switch *mode {
	case "seq":
		*threads = 1
	case "pipe", "ws":
	default:
		flag.Usage()
		os.Exit(2)
	}

	steal := solver.StealOptions{Workers: *threads, SplitDepth: *split, OnDemand: *onDemand}
	if err := run(*mode, steal, *dictPath, flag.Arg(0)); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(mode string, steal solver.StealOptions, dictPath, puzzlePath string) error {
	threads := steal.Workers
	trie, err := stages.LoadTrie(dictPath)
	if err != nil {
		return fmt.Errorf("loading dictionary: %w", err)
	}

	f, err := os.Open(puzzlePath)
	if err != nil {
		return err
	}
	defer f.Close()

	// Limit Go to the requested number of OS threads running Go code at once,
	// so a run with N threads really uses at most N cores.
	runtime.GOMAXPROCS(threads)

	reader := stages.NewReader(f)
	out := bufio.NewWriter(os.Stdout)
	defer out.Flush()

	start := time.Now()
	switch mode {
	case "seq":
		err = solver.RunSequential(reader, trie, out)
	case "pipe":
		err = solver.RunPipeline(reader, trie, out, threads)
	case "ws":
		err = solver.RunWorkStealing(reader, trie, out, steal)
	}
	if err != nil {
		return err
	}
	elapsed := time.Since(start)

	if err := out.Flush(); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "mode=%s threads=%d time=%.6fs\n", mode, threads, elapsed.Seconds())
	return nil
}

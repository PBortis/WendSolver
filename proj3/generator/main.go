// Command generator writes random Wend puzzles in the .wend format.
//
// Usage:
//
//	go run ./generator [options] > puzzles.wend
package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

const usage = `Usage: go run ./generator [options] > puzzles.wend

Writes random Wend puzzles, one per line (see data/FORMAT.md). Every puzzle
has at least one solution: the words planted by the generator. The same
options and seed always produce the same file.

Options:
  -n int          number of puzzles (default 100)
  -minsize int    smallest board side length (default 6)
  -maxsize int    largest board side length, at most 16 (default 10)
  -minlen int     shortest word (default 3)
  -maxlen int     longest word (default 6)
  -seed int       random seed (default 1)
  -dict string    word list (default data/words.txt)
  -planted        also write the planted words to standard error
`

func main() {
	flag.Usage = func() { fmt.Fprint(os.Stderr, usage) }
	n := flag.Int("n", 100, "")
	opts := Options{}
	flag.IntVar(&opts.MinSize, "minsize", 6, "")
	flag.IntVar(&opts.MaxSize, "maxsize", 10, "")
	flag.IntVar(&opts.MinLen, "minlen", 3, "")
	flag.IntVar(&opts.MaxLen, "maxlen", 6, "")
	seed := flag.Int64("seed", 1, "")
	dictPath := flag.String("dict", "data/words.txt", "")
	planted := flag.Bool("planted", false, "")
	flag.Parse()

	if flag.NArg() != 0 || *n < 1 {
		flag.Usage()
		os.Exit(2)
	}
	if err := run(*n, opts, *seed, *dictPath, *planted); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(n int, opts Options, seed int64, dictPath string, planted bool) error {
	data, err := os.ReadFile(dictPath)
	if err != nil {
		return err
	}
	g, err := New(strings.Fields(string(data)), opts, seed)
	if err != nil {
		return err
	}

	out := bufio.NewWriter(os.Stdout)
	for k := 0; k < n; k++ {
		p := g.Next()
		fmt.Fprintln(out, p.Line())
		if planted {
			fmt.Fprintf(os.Stderr, "%d %s\n", p.ID, strings.Join(p.Planted, " "))
		}
	}
	return out.Flush()
}

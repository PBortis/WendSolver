// This file holds the puzzle generator itself; main.go is the command line.
// Every generated puzzle is guaranteed to have at least one solution.
//
// A puzzle is built in three steps:
//
//  1. Make a random path that visits every cell of a rows x cols grid exactly
//     once (a random Hamiltonian path), using the "backbite" move: pick an
//     end of the path and a grid neighbor of that end, link them, and reverse
//     the part of the path that this cuts off.
//  2. Cut the path into pieces whose lengths are between MinLen and MaxLen.
//  3. Write a random dictionary word of the right length along each piece.
//
// The planted words are one solution. Other solutions and many decoy words
// appear by chance, especially with short words, which is what makes the
// cover search do real work.

package main

import (
	"fmt"
	"math/rand"
	"strings"
)

// Options controls the size and word lengths of generated puzzles.
type Options struct {
	MinSize, MaxSize int // board side length; each board is square
	MinLen, MaxLen   int // word lengths
}

// Validate reports whether the options can produce puzzles.
func (o Options) Validate() error {
	switch {
	case o.MinSize < 2 || o.MaxSize < o.MinSize || o.MaxSize > 16:
		return fmt.Errorf("board size must satisfy 2 <= min <= max <= 16")
	case o.MinLen < 2 || o.MaxLen < o.MinLen:
		return fmt.Errorf("word length must satisfy 2 <= min <= max")
	case o.MinLen > o.MinSize*o.MinSize:
		return fmt.Errorf("minimum word length does not fit on the smallest board")
	}
	return nil
}

// Puzzle is a generated board together with the words that were planted.
type Puzzle struct {
	ID         int
	Rows, Cols int
	Grid       []byte // uppercase letters, row by row
	Lengths    []int
	Planted    []string
}

// Line renders the puzzle in the .wend format described in data/FORMAT.md.
func (p *Puzzle) Line() string {
	lengths := make([]string, len(p.Lengths))
	for k, n := range p.Lengths {
		lengths[k] = fmt.Sprint(n)
	}
	rows := make([]string, p.Rows)
	for r := range rows {
		rows[r] = string(p.Grid[r*p.Cols : (r+1)*p.Cols])
	}
	return fmt.Sprintf("%d %d %d %s %s", p.ID, p.Rows, p.Cols,
		strings.Join(lengths, ","), strings.Join(rows, "/"))
}

// Generator makes puzzles from a word list. It is not safe for concurrent use.
type Generator struct {
	rng    *rand.Rand
	opts   Options
	byLen  map[int][]string
	nextID int
}

// New returns a generator that draws words from words (lowercase a-z) and
// randomness from seed, so the same seed always gives the same puzzles.
func New(words []string, opts Options, seed int64) (*Generator, error) {
	if err := opts.Validate(); err != nil {
		return nil, err
	}
	g := &Generator{
		rng:    rand.New(rand.NewSource(seed)),
		opts:   opts,
		byLen:  make(map[int][]string),
		nextID: 1,
	}
	for _, w := range words {
		g.byLen[len(w)] = append(g.byLen[len(w)], w)
	}
	for n := opts.MinLen; n <= opts.MaxLen; n++ {
		if len(g.byLen[n]) == 0 {
			return nil, fmt.Errorf("word list has no %d-letter words", n)
		}
	}
	return g, nil
}

// Next generates the next puzzle.
func (g *Generator) Next() *Puzzle {
	size := g.opts.MinSize + g.rng.Intn(g.opts.MaxSize-g.opts.MinSize+1)
	path := g.hamiltonianPath(size, size)
	lengths := g.cut(len(path))

	p := &Puzzle{ID: g.nextID, Rows: size, Cols: size, Grid: make([]byte, size*size)}
	g.nextID++

	pos := 0
	for _, n := range lengths {
		word := g.word(n)
		for k := 0; k < n; k++ {
			p.Grid[path[pos+k]] = word[k] - 'a' + 'A'
		}
		p.Planted = append(p.Planted, word)
		pos += n
	}

	p.Lengths = append([]int(nil), lengths...)
	sortInts(p.Lengths)
	return p
}

// word returns a random word with n letters. If the list has none (possible
// only for a final piece longer than MaxLen), it falls back to random letters.
func (g *Generator) word(n int) string {
	if list := g.byLen[n]; len(list) > 0 {
		return list[g.rng.Intn(len(list))]
	}
	b := make([]byte, n)
	for k := range b {
		b[k] = byte('a' + g.rng.Intn(26))
	}
	return string(b)
}

// cut splits a path of n cells into word lengths between MinLen and MaxLen.
// Each length is chosen so that the rest can still be split; if no length
// works, the remaining cells become one final word.
func (g *Generator) cut(n int) []int {
	var lengths []int
	for n > 0 {
		var choices []int
		for l := g.opts.MinLen; l <= g.opts.MaxLen && l <= n; l++ {
			if rest := n - l; rest == 0 || rest >= g.opts.MinLen {
				choices = append(choices, l)
			}
		}
		l := n
		if len(choices) > 0 {
			l = choices[g.rng.Intn(len(choices))]
		}
		lengths = append(lengths, l)
		n -= l
	}
	return lengths
}

// hamiltonianPath returns a random path through every cell of the grid,
// starting from a serpentine path and applying many backbite moves.
func (g *Generator) hamiltonianPath(rows, cols int) []int {
	n := rows * cols
	path := make([]int, 0, n)
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			if r%2 == 0 {
				path = append(path, r*cols+c)
			} else {
				path = append(path, r*cols+cols-1-c)
			}
		}
	}

	index := make([]int, n) // index[cell] is the cell's position in path
	for k, cell := range path {
		index[cell] = k
	}

	var nbrs [4]int
	for step := 0; step < 20*n; step++ {
		head := g.rng.Intn(2) == 0
		end := path[n-1]
		if head {
			end = path[0]
		}
		r, c := end/cols, end%cols
		count := 0
		if r > 0 {
			nbrs[count] = end - cols
			count++
		}
		if r < rows-1 {
			nbrs[count] = end + cols
			count++
		}
		if c > 0 {
			nbrs[count] = end - 1
			count++
		}
		if c < cols-1 {
			nbrs[count] = end + 1
			count++
		}
		k := index[nbrs[g.rng.Intn(count)]]

		// Link the end to the neighbor at position k and reverse the section
		// between them. If the neighbor is already next to the end, the
		// reversal is empty and nothing changes.
		var lo, hi int
		if head {
			lo, hi = 0, k-1
		} else {
			lo, hi = k+1, n-1
		}
		for ; lo < hi; lo, hi = lo+1, hi-1 {
			path[lo], path[hi] = path[hi], path[lo]
			index[path[lo]], index[path[hi]] = lo, hi
		}
	}
	return path
}

func sortInts(a []int) {
	for i := 1; i < len(a); i++ {
		for j := i; j > 0 && a[j] < a[j-1]; j-- {
			a[j], a[j-1] = a[j-1], a[j]
		}
	}
}

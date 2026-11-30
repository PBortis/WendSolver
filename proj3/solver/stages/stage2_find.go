package stages

// Word is one candidate: a dictionary word of a required length that can be
// traced on the board.
type Word struct {
	Text  string
	Cells Mask  // the cells the word covers
	Path  []int // the same cells in reading order
}

// Candidates holds every candidate word for a board, indexed for the cover
// search.
type Candidates struct {
	Words []Word

	// Through[i] lists indexes into Words of the candidates that use cell i.
	Through [][]int
}

// FindFrom returns every candidate word whose first letter is at cell start.
// Each start cell is independent of the others, so this is the unit of work
// for parallel versions of stage 2.
func FindFrom(b *Board, t *Trie, start int) []Word {
	if !b.IsOpen(start) {
		return nil
	}

	wanted, maxLen := lengthSet(b.Lengths)
	f := pathSearch{b: b, t: t, wanted: wanted, maxLen: maxLen}
	f.path = make([]int, 0, maxLen)
	f.letters = make([]byte, 0, maxLen)

	if n := t.Child(t.Root(), b.Letters[start]); n != NoNode {
		f.visit(start, n, Mask{})
	}
	return f.found
}

// Index combines the words found from each start cell into Candidates,
// dropping duplicates (the same text covering the same cells).
func Index(b *Board, perStart [][]Word) *Candidates {
	type key struct {
		text  string
		cells Mask
	}
	seen := make(map[key]bool)

	c := &Candidates{Through: make([][]int, b.Rows*b.Cols)}
	for _, words := range perStart {
		for _, w := range words {
			k := key{w.Text, w.Cells}
			if seen[k] {
				continue
			}
			seen[k] = true
			idx := len(c.Words)
			c.Words = append(c.Words, w)
			for _, cell := range w.Path {
				c.Through[cell] = append(c.Through[cell], idx)
			}
		}
	}
	return c
}

// FindCandidates is stage 2. It runs FindFrom on every cell in order and
// indexes the results. This is the sequential version of stage 2.
func FindCandidates(b *Board, t *Trie) *Candidates {
	perStart := make([][]Word, b.Rows*b.Cols)
	for i := range perStart {
		perStart[i] = FindFrom(b, t, i)
	}
	return Index(b, perStart)
}

// pathSearch holds the state of one depth-first search over letter paths.
type pathSearch struct {
	b       *Board
	t       *Trie
	wanted  []bool // wanted[n] is true if n is a required word length
	maxLen  int
	path    []int
	letters []byte
	found   []Word
}

// visit extends the current path with cell, where node is the trie node for
// the letters up to and including cell.
func (f *pathSearch) visit(cell, node int, used Mask) {
	used = used.Set(cell)
	f.path = append(f.path, cell)
	f.letters = append(f.letters, f.b.Letters[cell])

	n := len(f.path)
	if f.wanted[n] && f.t.IsWord(node) {
		f.found = append(f.found, Word{
			Text:  string(f.letters),
			Cells: used,
			Path:  append([]int(nil), f.path...),
		})
	}

	if n < f.maxLen {
		for _, next := range f.b.Neighbors[cell] {
			if used.Has(next) {
				continue
			}
			if child := f.t.Child(node, f.b.Letters[next]); child != NoNode {
				f.visit(next, child, used)
			}
		}
	}

	f.path = f.path[:n-1]
	f.letters = f.letters[:n-1]
}

func lengthSet(lengths []int) ([]bool, int) {
	maxLen := 0
	for _, l := range lengths {
		if l > maxLen {
			maxLen = l
		}
	}
	wanted := make([]bool, maxLen+1)
	for _, l := range lengths {
		wanted[l] = true
	}
	return wanted, maxLen
}

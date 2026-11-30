// Package stages contains the four stages of the Wend solver:
//
//  1. read and parse puzzles (stage1_reader.go, stage1_parse.go)
//  2. find every word that can be traced on the board (stage2_find.go)
//  3. search for word sets that cover the board exactly (stage3_cover.go)
//  4. format the result (stage4_output.go)
//
// The stages are the same in every version of the solver. The sequential,
// pipeline and work-stealing versions in package solver differ only in how
// they schedule calls to them.
package stages

import (
	"fmt"
	"strconv"
	"strings"
)

// Wall is the grid character for a blocked cell.
const Wall = '#'

// Board is one parsed Wend puzzle. After Parse returns, a Board is never
// modified, so it can be shared between goroutines without locking.
type Board struct {
	ID      int
	Rows    int
	Cols    int
	Lengths []int // required word lengths, in the order given in the file

	// Letters holds the lowercase letter of each cell, or Wall.
	// Cell i is at row i / Cols, column i % Cols.
	Letters []byte

	// Open is the set of all non-wall cells.
	Open Mask

	// Neighbors[i] lists the open cells adjacent (up, down, left, right) to
	// open cell i. It is nil for wall cells.
	Neighbors [][]int
}

// Parse builds a Board from one .wend line:
//
//	<id> <rows> <cols> <lengths> <grid>
//
// It returns an error if the line breaks any validity rule in FORMAT.md other
// than ID uniqueness, which needs the whole file and is checked by the reader.
func Parse(line string) (*Board, error) {
	fields := strings.Fields(line)
	if len(fields) != 5 {
		return nil, fmt.Errorf("expected 5 fields, got %d", len(fields))
	}

	id, err := positiveInt(fields[0], "id")
	if err != nil {
		return nil, err
	}
	rows, err := positiveInt(fields[1], "rows")
	if err != nil {
		return nil, err
	}
	cols, err := positiveInt(fields[2], "cols")
	if err != nil {
		return nil, err
	}
	if rows*cols > MaxCells {
		return nil, fmt.Errorf("board %dx%d has %d cells, max is %d",
			rows, cols, rows*cols, MaxCells)
	}

	lengths, err := parseLengths(fields[3])
	if err != nil {
		return nil, err
	}

	b := &Board{ID: id, Rows: rows, Cols: cols, Lengths: lengths}
	if err := b.parseGrid(fields[4]); err != nil {
		return nil, err
	}

	total := 0
	for _, l := range lengths {
		total += l
	}
	if open := b.Open.Count(); total != open {
		return nil, fmt.Errorf("word lengths sum to %d but board has %d open cells",
			total, open)
	}

	b.buildNeighbors()
	return b, nil
}

// Row returns the row of cell i.
func (b *Board) Row(i int) int { return i / b.Cols }

// Col returns the column of cell i.
func (b *Board) Col(i int) int { return i % b.Cols }

// Cell returns the index of the cell at row r, column c.
func (b *Board) Cell(r, c int) int { return r*b.Cols + c }

// IsOpen reports whether cell i is not a wall.
func (b *Board) IsOpen(i int) bool { return b.Open.Has(i) }

func positiveInt(s, name string) (int, error) {
	n, err := strconv.Atoi(s)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("%s must be a positive integer, got %q", name, s)
	}
	return n, nil
}

func parseLengths(s string) ([]int, error) {
	parts := strings.Split(s, ",")
	lengths := make([]int, len(parts))
	for k, p := range parts {
		n, err := positiveInt(p, "word length")
		if err != nil {
			return nil, err
		}
		lengths[k] = n
	}
	return lengths, nil
}

func (b *Board) parseGrid(s string) error {
	rowStrs := strings.Split(s, "/")
	if len(rowStrs) != b.Rows {
		return fmt.Errorf("grid has %d rows, expected %d", len(rowStrs), b.Rows)
	}

	b.Letters = make([]byte, b.Rows*b.Cols)
	for r, row := range rowStrs {
		if len(row) != b.Cols {
			return fmt.Errorf("grid row %d has %d characters, expected %d",
				r, len(row), b.Cols)
		}
		for c := 0; c < b.Cols; c++ {
			ch := row[c]
			i := b.Cell(r, c)
			switch {
			case ch == Wall:
				b.Letters[i] = Wall
			case ch >= 'A' && ch <= 'Z':
				b.Letters[i] = ch - 'A' + 'a'
				b.Open = b.Open.Set(i)
			default:
				return fmt.Errorf("grid row %d column %d: invalid character %q",
					r, c, ch)
			}
		}
	}
	return nil
}

func (b *Board) buildNeighbors() {
	b.Neighbors = make([][]int, b.Rows*b.Cols)
	steps := [4][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
	for i := range b.Letters {
		if !b.IsOpen(i) {
			continue
		}
		r, c := b.Row(i), b.Col(i)
		for _, d := range steps {
			nr, nc := r+d[0], c+d[1]
			if nr < 0 || nr >= b.Rows || nc < 0 || nc >= b.Cols {
				continue
			}
			if j := b.Cell(nr, nc); b.IsOpen(j) {
				b.Neighbors[i] = append(b.Neighbors[i], j)
			}
		}
	}
}

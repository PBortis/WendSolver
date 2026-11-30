package stages

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

// maxLineBytes is the longest .wend line accepted (enough for a 16x16 board).
const maxLineBytes = 1 << 16

// Reader is the input side of stage 1. It reads boards from a .wend stream
// one line at a time, parsing each with Parse. It also checks
// that no two boards share an ID, which Parse cannot do on its own.
type Reader struct {
	sc     *bufio.Scanner
	seen   map[int]bool
	lineNo int
}

// NewReader returns a Reader over r.
func NewReader(r io.Reader) *Reader {
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 4096), maxLineBytes)
	return &Reader{sc: sc, seen: make(map[int]bool)}
}

// Next returns the next board, or io.EOF when there are no more.
func (r *Reader) Next() (*Board, error) {
	for r.sc.Scan() {
		r.lineNo++
		line := strings.TrimSpace(r.sc.Text())
		if line == "" {
			continue
		}
		b, err := Parse(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", r.lineNo, err)
		}
		if r.seen[b.ID] {
			return nil, fmt.Errorf("line %d: duplicate puzzle id %d", r.lineNo, b.ID)
		}
		r.seen[b.ID] = true
		return b, nil
	}
	if err := r.sc.Err(); err != nil {
		return nil, err
	}
	return nil, io.EOF
}

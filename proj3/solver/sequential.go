// Package solver contains the three versions of the Wend solver: sequential
// (sequential.go), pipeline (pipeline.go) and work stealing (steal.go). All
// three run the same stages from package solver/stages; they differ only in
// how the work is divided between threads.
package solver

import (
	"io"

	"proj3-redesigned/solver/stages"
)

// Solve runs stage 2 (FindCandidates) and stage 3 (Cover) on one board.
func Solve(b *stages.Board, t *stages.Trie) (*stages.Candidates, stages.Result) {
	c := stages.FindCandidates(b, t)
	return c, stages.Cover(b, c)
}

// RunSequential is the sequential version of the whole program. It reads
// every board from r (stage 1), solves each one in turn (stages 2 and 3) and
// writes one result line per board to w (stage 4), in input order.
func RunSequential(r *stages.Reader, t *stages.Trie, w io.Writer) error {
	for {
		b, err := r.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		c, res := Solve(b, t)
		if _, err := io.WriteString(w, stages.Format(b, c, res)); err != nil {
			return err
		}
	}
}

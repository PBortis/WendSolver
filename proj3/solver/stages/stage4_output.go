package stages

import (
	"fmt"
	"strings"
)

// Format is stage 4. It renders one board's result as a single line, for
// example:
//
//	puzzle 1: 1 solution: SAND FANTASY SWIFT ESTABLISH SPECTATE
//
// When there are several solutions, the one shown is the smallest by
// candidate index, so every version of the solver prints the same line.
func Format(b *Board, c *Candidates, r Result) string {
	noun := "solutions"
	if r.Count == 1 {
		noun = "solution"
	}
	line := fmt.Sprintf("puzzle %d: %d %s", b.ID, r.Count, noun)
	if r.First != nil {
		words := make([]string, len(r.First))
		for k, idx := range r.First {
			words[k] = strings.ToUpper(c.Words[idx].Text)
		}
		line += ": " + strings.Join(words, " ")
	}
	return line + "\n"
}

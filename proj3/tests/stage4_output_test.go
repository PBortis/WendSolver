package tests

import (
	"testing"

	"proj3-redesigned/solver"
	"proj3-redesigned/solver/stages"
)

// Tests for solver/stages/stage4_output.go.

func TestFormat(t *testing.T) {
	b, tr := loadSampleBoard(t), loadWords(t)
	c, res := solver.Solve(b, tr)
	want := "puzzle 1: 1 solution: SAND FANTASY SWIFT ESTABLISH SPECTATE\n"
	if got := stages.Format(b, c, res); got != want {
		t.Errorf("Format = %q, want %q", got, want)
	}
}

package tests

import (
	"strings"
	"testing"

	"proj3-redesigned/solver"
	"proj3-redesigned/solver/stages"
)

// Tests for solver/sequential.go.

func TestRunSequential(t *testing.T) {
	input := "1 2 2 2,2 TO/ON\n2 2 2 2,2 TO/ON\n"
	var out strings.Builder
	err := solver.RunSequential(stages.NewReader(strings.NewReader(input)),
		buildTrie(t, "to", "on", "no"), &out)
	if err != nil {
		t.Fatal(err)
	}
	want := "puzzle 1: 4 solutions: TO ON\npuzzle 2: 4 solutions: TO ON\n"
	if out.String() != want {
		t.Errorf("output:\n%s\nwant:\n%s", out.String(), want)
	}
}

package tests

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"proj3-redesigned/solver/stages"
)

// Tests for solver/stages/stage1_parse.go.

func TestParseSample(t *testing.T) {
	b := loadSampleBoard(t)

	if b.ID != 1 || b.Rows != 7 || b.Cols != 7 {
		t.Errorf("got id=%d rows=%d cols=%d, want 1 7 7", b.ID, b.Rows, b.Cols)
	}
	if got := b.Open.Count(); got != 33 {
		t.Errorf("open cells = %d, want 33", got)
	}
	if got := fmt.Sprint(b.Lengths); got != "[4 5 7 8 9]" {
		t.Errorf("lengths = %s, want [4 5 7 8 9]", got)
	}
	if got := b.Letters[b.Cell(0, 2)]; got != 's' {
		t.Errorf("cell (0,2) = %q, want 's'", got)
	}
	if b.IsOpen(b.Cell(0, 0)) || b.IsOpen(b.Cell(2, 2)) {
		t.Error("wall cells reported as open")
	}
}

func TestNeighbors(t *testing.T) {
	b := loadSampleBoard(t)

	tests := []struct {
		name string
		r, c int
		want [][2]int
	}{
		// Right edge with a wall above: open to the left and below.
		{"S at (2,6)", 2, 6, [][2]int{{2, 5}, {3, 6}}},
		// Center cell: all four neighbors are open.
		{"I at (3,3)", 3, 3, [][2]int{{2, 3}, {4, 3}, {3, 2}, {3, 4}}},
		// Next to walls on both sides: only up and down are open.
		{"D at (2,3)", 2, 3, [][2]int{{1, 3}, {3, 3}}},
		// Corner of the open area.
		{"S at (0,2)", 0, 2, [][2]int{{1, 2}, {0, 3}}},
	}

	for _, tt := range tests {
		got := append([]int(nil), b.Neighbors[b.Cell(tt.r, tt.c)]...)
		want := make([]int, len(tt.want))
		for k, rc := range tt.want {
			want[k] = b.Cell(rc[0], rc[1])
		}
		sort.Ints(got)
		sort.Ints(want)
		if fmt.Sprint(got) != fmt.Sprint(want) {
			t.Errorf("%s: neighbors = %v, want %v", tt.name, got, want)
		}
	}

	if b.Neighbors[b.Cell(0, 0)] != nil {
		t.Error("wall cell has neighbors")
	}
}

func TestParseErrors(t *testing.T) {
	bad := map[string]string{
		"wrong field count": "1 2 2 4",
		"non-numeric id":    "x 2 2 4 AB/CD",
		"zero rows":         "1 0 2 4 AB/CD",
		"negative length":   "1 2 2 -4 AB/CD",
		"too few rows":      "1 3 2 4 AB/CD",
		"short row":         "1 2 2 3 AB/C",
		"bad character":     "1 2 2 4 AB/C1",
		"lowercase letter":  "1 2 2 4 AB/Cd",
		"length sum":        "1 2 2 3 AB/CD",
		"too many cells":    "1 17 16 4 " + strings.Repeat("A", 16),
	}
	for name, line := range bad {
		if _, err := stages.Parse(line); err == nil {
			t.Errorf("%s: Parse(%q) succeeded, want error", name, line)
		}
	}
}

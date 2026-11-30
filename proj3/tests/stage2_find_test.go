package tests

import (
	"sort"
	"strings"
	"testing"

	"proj3-redesigned/solver/stages"
)

// Tests for solver/stages/stage2_find.go.

func TestFindCandidatesSample(t *testing.T) {
	b, tr := loadSampleBoard(t), loadWords(t)
	c := stages.FindCandidates(b, tr)

	got := make([]string, len(c.Words))
	for k, w := range c.Words {
		got[k] = w.Text
	}
	sort.Strings(got)

	want := []string{
		"anta", "antas", "bats", "ceps", "diet", "dish", "dishy",
		"establish", "etas", "fantasy", "pectate", "sabs", "sand",
		"sate", "shat", "spec", "spectate", "stab", "stablish",
		"swift", "tabs", "tate",
	}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Errorf("candidates:\n got  %v\n want %v", got, want)
	}
}

func TestWordPaths(t *testing.T) {
	b, tr := loadSampleBoard(t), loadWords(t)
	c := stages.FindCandidates(b, tr)

	for _, w := range c.Words {
		if len(w.Path) != len(w.Text) || w.Cells.Count() != len(w.Text) {
			t.Errorf("%s: path %v does not match length", w.Text, w.Path)
		}
		for k, cell := range w.Path {
			if b.Letters[cell] != w.Text[k] {
				t.Errorf("%s: letter %d is %q on the board", w.Text, k, b.Letters[cell])
			}
			if k > 0 && !adjacent(b, w.Path[k-1], cell) {
				t.Errorf("%s: cells %d and %d are not adjacent", w.Text, w.Path[k-1], cell)
			}
		}
	}
}

func TestThroughIndex(t *testing.T) {
	b, tr := loadSampleBoard(t), loadWords(t)
	c := stages.FindCandidates(b, tr)

	names := func(cell int) string {
		var s []string
		for _, idx := range c.Through[cell] {
			s = append(s, c.Words[idx].Text)
		}
		sort.Strings(s)
		return strings.Join(s, " ")
	}

	if got := names(b.Cell(0, 2)); got != "sand" {
		t.Errorf("through (0,2) = %q, want \"sand\"", got)
	}
	if got := names(b.Cell(2, 3)); got != "diet dish dishy sand" {
		t.Errorf("through (2,3) = %q, want \"diet dish dishy sand\"", got)
	}
}

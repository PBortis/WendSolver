package tests

import (
	"fmt"
	"testing"

	"proj3-redesigned/solver/stages"
)

// Tests for solver/stages/stage3_cover.go.

func TestCoverSample(t *testing.T) {
	b, tr := loadSampleBoard(t), loadWords(t)
	c := stages.FindCandidates(b, tr)
	res := stages.Cover(b, c)

	if res.Count != 1 {
		t.Fatalf("Count = %d, want 1", res.Count)
	}
	want := "establish fantasy sand spectate swift"
	if got := solutionWords(c, res.First); got != want {
		t.Errorf("solution = %q, want %q", got, want)
	}
}

// TO/ON has no forced first move and four solutions: TO across the top with
// ON or NO across the bottom, or TO down the left with ON or NO on the right.
// Both words have length 2, so this also checks that solutions are not counted
// once per order of same-length words.
func TestCoverNeedsGuessing(t *testing.T) {
	c, res := solveLine(t, "1 2 2 2,2 TO/ON", buildTrie(t, "to", "on", "no"))
	if res.Count != 4 {
		t.Errorf("Count = %d, want 4", res.Count)
	}
	// TO across and down, plus ON and NO along both the bottom row and the
	// right column.
	if len(c.Words) != 6 {
		t.Errorf("found %d candidates, want 6", len(c.Words))
	}
}

func TestCoverNoSolution(t *testing.T) {
	_, res := solveLine(t, "1 2 2 2,2 TO/ON", buildTrie(t, "to"))
	if res.Count != 0 || res.First != nil {
		t.Errorf("got %d solutions, want 0", res.Count)
	}
}

// On a 1x7 row that needs words of length 3 and 4, placing CDE in the middle
// leaves two separate 2-cell regions, and neither can hold the 4-letter word.
// Placing ABC at the left end leaves a single 4-cell region, which is fine.
func TestRegionsOK(t *testing.T) {
	b, err := stages.Parse("1 1 7 3,4 ABCDEFG")
	if err != nil {
		t.Fatal(err)
	}
	c := stages.FindCandidates(b, buildTrie(t, "abc", "cde"))
	p := stages.NewCoverPlan(b, c)

	tests := []struct {
		word string
		want bool
	}{
		{"cde", false},
		{"abc", true},
	}
	for _, tt := range tests {
		s := p.NewSearch(p.Start())
		s.Place(wordIndex(t, c, tt.word))
		if got := s.RegionsOK(); got != tt.want {
			t.Errorf("after placing %s: RegionsOK = %v, want %v", tt.word, got, tt.want)
		}
	}
}

// Splitting the search with Expand and searching each child separately must
// find exactly the same solutions as one sequential search. The work-stealing
// version relies on this.
func TestExpandMatchesSearch(t *testing.T) {
	tests := []struct {
		name string
		line string
		trie func() *stages.Trie
	}{
		{"sample", "", func() *stages.Trie { return loadWords(t) }},
		{"TO/ON", "1 2 2 2,2 TO/ON", func() *stages.Trie { return buildTrie(t, "to", "on", "no") }},
	}
	for _, tt := range tests {
		b := loadSampleBoard(t)
		if tt.line != "" {
			var err error
			if b, err = stages.Parse(tt.line); err != nil {
				t.Fatal(err)
			}
		}
		c := stages.FindCandidates(b, tt.trie())
		want := stages.Cover(b, c)

		p := stages.NewCoverPlan(b, c)
		var got stages.Result
		var expand func(st stages.CoverState)
		expand = func(st stages.CoverState) {
			s := p.NewSearch(st)
			if s.Done() || s.Depth() >= 2 {
				s.Search()
				got.Merge(s.Result())
				return
			}
			s.Expand(expand)
		}
		expand(p.Start())

		if got.Count != want.Count || fmt.Sprint(got.First) != fmt.Sprint(want.First) {
			t.Errorf("%s: split search = %+v, sequential = %+v", tt.name, got, want)
		}
	}
}

func wordIndex(t *testing.T, c *stages.Candidates, text string) int {
	t.Helper()
	for k, w := range c.Words {
		if w.Text == text {
			return k
		}
	}
	t.Fatalf("candidate %q not found", text)
	return -1
}

func TestMergeKeepsSmallest(t *testing.T) {
	var r stages.Result
	r.Merge(stages.Result{Count: 2, First: stages.Solution{3, 5}})
	r.Merge(stages.Result{Count: 1, First: stages.Solution{1, 9}})
	r.Merge(stages.Result{})
	if r.Count != 3 {
		t.Errorf("Count = %d, want 3", r.Count)
	}
	if r.First[0] != 1 || r.First[1] != 9 {
		t.Errorf("First = %v, want [1 9]", r.First)
	}
}

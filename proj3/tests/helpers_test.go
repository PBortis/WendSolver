// Package tests holds the tests for every package in the project, one test
// file per source file. The tests use only exported names, so they check each
// package the same way the rest of the program uses it.
//
// Run with:
//
//	go test ./tests/ -v
package tests

import (
	"os"
	"sort"
	"strings"
	"testing"

	"proj3-redesigned/solver"
	"proj3-redesigned/solver/stages"
)

// Helpers shared by the test files.

const (
	samplePath = "../data/sample.wend"
	wordsPath  = "../data/words.txt"
)

func loadSampleBoard(t *testing.T) *stages.Board {
	t.Helper()
	data, err := os.ReadFile(samplePath)
	if err != nil {
		t.Fatal(err)
	}
	b, err := stages.Parse(strings.TrimSpace(string(data)))
	if err != nil {
		t.Fatalf("Parse(sample.wend): %v", err)
	}
	return b
}

// words is loaded once and shared by every test that needs it.
var words *stages.Trie

func loadWords(t *testing.T) *stages.Trie {
	t.Helper()
	if words == nil {
		tr, err := stages.LoadTrie(wordsPath)
		if err != nil {
			t.Fatal(err)
		}
		words = tr
	}
	return words
}

func buildTrie(t *testing.T, words ...string) *stages.Trie {
	t.Helper()
	tr, err := stages.BuildTrie(words)
	if err != nil {
		t.Fatal(err)
	}
	return tr
}

func walk(tr *stages.Trie, s string) int {
	n := tr.Root()
	for k := 0; k < len(s); k++ {
		if n = tr.Child(n, s[k]); n == stages.NoNode {
			return stages.NoNode
		}
	}
	return n
}

func solveLine(t *testing.T, line string, tr *stages.Trie) (*stages.Candidates, stages.Result) {
	t.Helper()
	b, err := stages.Parse(line)
	if err != nil {
		t.Fatal(err)
	}
	return solver.Solve(b, tr)
}

func solutionWords(c *stages.Candidates, s stages.Solution) string {
	words := make([]string, len(s))
	for k, idx := range s {
		words[k] = c.Words[idx].Text
	}
	sort.Strings(words)
	return strings.Join(words, " ")
}

func adjacent(b *stages.Board, i, j int) bool {
	for _, n := range b.Neighbors[i] {
		if n == j {
			return true
		}
	}
	return false
}

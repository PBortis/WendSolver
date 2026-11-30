package tests

import (
	"strings"
	"testing"

	"proj3-redesigned/solver/stages"
)

// Tests for solver/stages/trie.go.

func TestTrie(t *testing.T) {
	tr := buildTrie(t, "sand", "san", "swift")

	for _, w := range []string{"sand", "san", "swift"} {
		if n := walk(tr, w); n == stages.NoNode || !tr.IsWord(n) {
			t.Errorf("%q should be a word", w)
		}
	}
	if n := walk(tr, "sa"); n == stages.NoNode || tr.IsWord(n) {
		t.Error(`"sa" should be a prefix but not a word`)
	}
	if walk(tr, "sf") != stages.NoNode {
		t.Error(`"sf" should not be a prefix`)
	}
}

func TestTrieReadErrors(t *testing.T) {
	if _, err := stages.ReadTrie(strings.NewReader("good\nBad\n")); err == nil {
		t.Error("uppercase word accepted")
	}
	tr, err := stages.ReadTrie(strings.NewReader("one\r\n\ntwo\n"))
	if err != nil {
		t.Fatalf("CRLF and blank lines rejected: %v", err)
	}
	if tr.Size() == 1 {
		t.Error("no words loaded")
	}
}

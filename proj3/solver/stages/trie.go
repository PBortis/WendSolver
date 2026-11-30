package stages

// This file holds the read-only prefix tree (trie) of dictionary words used
// by stage 2.

import (
	"bufio"
	"fmt"
	"io"
	"os"
)

// NoNode is returned by Child when no word continues with the given letter.
// The root is node 0 and can never be a child, so 0 is safe to use for this.
const NoNode = 0

type node struct {
	children [26]int32
	isWord   bool
}

// Trie is a prefix tree over lowercase a-z words. It is built once by LoadTrie or
// BuildTrie and never modified afterwards, so it can be shared between goroutines
// without locking.
type Trie struct {
	nodes []node
}

// Root returns the node for the empty prefix.
func (t *Trie) Root() int { return 0 }

// Child returns the node reached by appending letter (a-z) to the prefix at n,
// or NoNode if no word has that prefix.
func (t *Trie) Child(n int, letter byte) int {
	return int(t.nodes[n].children[letter-'a'])
}

// IsWord reports whether the prefix at n is a complete word.
func (t *Trie) IsWord(n int) bool { return t.nodes[n].isWord }

// Size returns the number of nodes in the trie.
func (t *Trie) Size() int { return len(t.nodes) }

// LoadTrie reads a word list with one lowercase word per line.
func LoadTrie(path string) (*Trie, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return ReadTrie(f)
}

// ReadTrie builds a trie from a reader with one lowercase word per line. Blank
// lines are skipped; any other line containing a character outside a-z is an
// error.
func ReadTrie(r io.Reader) (*Trie, error) {
	t := &Trie{nodes: make([]node, 1)}
	sc := bufio.NewScanner(r)
	lineNo := 0
	for sc.Scan() {
		lineNo++
		word := sc.Text()
		if len(word) > 0 && word[len(word)-1] == '\r' {
			word = word[:len(word)-1]
		}
		if word == "" {
			continue
		}
		if err := t.insert(word); err != nil {
			return nil, fmt.Errorf("line %d: %w", lineNo, err)
		}
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return t, nil
}

// BuildTrie creates a trie from a list of words. It is mainly used by tests.
func BuildTrie(words []string) (*Trie, error) {
	t := &Trie{nodes: make([]node, 1)}
	for _, w := range words {
		if err := t.insert(w); err != nil {
			return nil, err
		}
	}
	return t, nil
}

func (t *Trie) insert(word string) error {
	n := 0
	for k := 0; k < len(word); k++ {
		ch := word[k]
		if ch < 'a' || ch > 'z' {
			return fmt.Errorf("invalid character %q in word %q", ch, word)
		}
		next := t.nodes[n].children[ch-'a']
		if next == NoNode {
			t.nodes = append(t.nodes, node{})
			next = int32(len(t.nodes) - 1)
			t.nodes[n].children[ch-'a'] = next
		}
		n = int(next)
	}
	t.nodes[n].isWord = true
	return nil
}

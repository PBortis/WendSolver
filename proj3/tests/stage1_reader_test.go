package tests

import (
	"errors"
	"io"
	"strings"
	"testing"

	"proj3-redesigned/solver/stages"
)

// Tests for solver/stages/stage1_reader.go.

func TestReader(t *testing.T) {
	input := "1 2 2 2,2 TO/ON\n\n   \n2 2 2 4 AB/CD\n"
	r := stages.NewReader(strings.NewReader(input))

	var ids []int
	for {
		b, err := r.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("Next: %v", err)
		}
		ids = append(ids, b.ID)
	}
	if len(ids) != 2 || ids[0] != 1 || ids[1] != 2 {
		t.Errorf("read ids %v, want [1 2]", ids)
	}
}

func TestReaderErrors(t *testing.T) {
	tests := map[string]string{
		"duplicate id": "1 2 2 4 AB/CD\n1 2 2 4 EF/GH\n",
		"bad line":     "1 2 2 4 AB/CD\nnot a puzzle\n",
	}
	for name, input := range tests {
		r := stages.NewReader(strings.NewReader(input))
		if _, err := r.Next(); err != nil {
			t.Fatalf("%s: first line rejected: %v", name, err)
		}
		_, err := r.Next()
		if err == nil || errors.Is(err, io.EOF) {
			t.Errorf("%s: second line accepted, want error", name)
		} else if !strings.Contains(err.Error(), "line 2") {
			t.Errorf("%s: error %q does not name line 2", name, err)
		}
	}
}

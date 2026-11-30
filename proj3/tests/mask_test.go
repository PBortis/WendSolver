package tests

import (
	"testing"

	"proj3-redesigned/solver/stages"
)

// Tests for solver/stages/mask.go.

func TestMask(t *testing.T) {
	var m stages.Mask
	m = m.Set(0).Set(63).Set(64).Set(255)
	if m.Count() != 4 {
		t.Errorf("Count = %d, want 4", m.Count())
	}
	for _, i := range []int{0, 63, 64, 255} {
		if !m.Has(i) {
			t.Errorf("Has(%d) = false", i)
		}
	}
	if m.Has(1) {
		t.Error("Has(1) = true")
	}

	other := stages.Mask{}.Set(1).Set(128)
	if !m.Disjoint(other) {
		t.Error("Disjoint = false for disjoint masks")
	}
	if m.Disjoint(other.Set(64)) {
		t.Error("Disjoint = true for overlapping masks")
	}
	if got := m.Union(other).Count(); got != 6 {
		t.Errorf("Union count = %d, want 6", got)
	}
	if got := m.Union(other).Minus(other); got != m {
		t.Error("Minus did not undo Union")
	}
}

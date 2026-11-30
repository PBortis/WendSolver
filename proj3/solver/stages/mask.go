package stages

import "math/bits"

// MaxCells is the largest number of cells a board may have (16x16).
const MaxCells = 256

// Mask is a fixed-size bitset over the cells of a board. Bit i represents
// cell i, where cell i is at row i / Cols and column i % Cols. Masks are plain
// values, so copying one is cheap and needs no synchronization.
type Mask [MaxCells / 64]uint64

// Set returns a copy of m with cell i added.
func (m Mask) Set(i int) Mask {
	m[i/64] |= 1 << uint(i%64)
	return m
}

// Has reports whether cell i is in m.
func (m Mask) Has(i int) bool {
	return m[i/64]&(1<<uint(i%64)) != 0
}

// Union returns the cells in m or o.
func (m Mask) Union(o Mask) Mask {
	for k := range m {
		m[k] |= o[k]
	}
	return m
}

// Minus returns the cells in m that are not in o.
func (m Mask) Minus(o Mask) Mask {
	for k := range m {
		m[k] &^= o[k]
	}
	return m
}

// Disjoint reports whether m and o share no cells.
func (m Mask) Disjoint(o Mask) bool {
	for k := range m {
		if m[k]&o[k] != 0 {
			return false
		}
	}
	return true
}

// Count returns the number of cells in m.
func (m Mask) Count() int {
	n := 0
	for _, w := range m {
		n += bits.OnesCount64(w)
	}
	return n
}

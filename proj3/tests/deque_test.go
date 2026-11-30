package tests

import (
	"sync"
	"sync/atomic"
	"testing"

	"proj3-redesigned/deque"
)

// Tests for deque/deque.go.

func TestDequeOwnerOrder(t *testing.T) {
	d := deque.New[int]()
	if d.PopBottom() != nil || d.Steal() != nil {
		t.Fatal("empty deque returned an element")
	}

	// Push more than the initial ring size to force it to grow.
	const n = 200
	vals := make([]int, n)
	for k := range vals {
		vals[k] = k
		d.PushBottom(&vals[k])
	}
	if d.Len() != n {
		t.Fatalf("Len = %d, want %d", d.Len(), n)
	}

	// Thieves take the oldest element, the owner takes the newest.
	if x := d.Steal(); x == nil || *x != 0 {
		t.Errorf("Steal = %v, want 0", x)
	}
	for want := n - 1; want >= 1; want-- {
		x := d.PopBottom()
		if x == nil || *x != want {
			t.Fatalf("PopBottom = %v, want %d", x, want)
		}
	}
	if d.PopBottom() != nil || d.Len() != 0 {
		t.Error("deque not empty after removing every element")
	}
}

// One owner pushes and pops while several thieves steal. Every element must
// be taken exactly once. Run with -race to also check for data races.
func TestDequeConcurrent(t *testing.T) {
	const (
		n       = 100000
		thieves = 4
	)
	d := deque.New[int]()
	vals := make([]int, n)
	taken := make([]atomic.Int32, n)
	var total atomic.Int64
	var done atomic.Bool

	take := func(x *int) {
		if taken[*x].Add(1) != 1 {
			t.Errorf("element %d taken twice", *x)
		}
		total.Add(1)
	}

	var wg sync.WaitGroup
	wg.Add(thieves)
	for k := 0; k < thieves; k++ {
		go func() {
			defer wg.Done()
			for !done.Load() || d.Len() > 0 {
				if x := d.Steal(); x != nil {
					take(x)
				}
			}
		}()
	}

	for k := range vals {
		vals[k] = k
		d.PushBottom(&vals[k])
		if k%3 == 0 {
			if x := d.PopBottom(); x != nil {
				take(x)
			}
		}
	}
	for {
		x := d.PopBottom()
		if x == nil {
			break
		}
		take(x)
	}
	done.Store(true)
	wg.Wait()

	if total.Load() != n {
		t.Errorf("%d elements taken, want %d", total.Load(), n)
	}
}

// Package deque provides a lock-free work-stealing double-ended queue.
//
// It follows the Chase-Lev design ("Dynamic Circular Work-Stealing Deque",
// SPAA 2005). Each deque has one owner and any number of thieves:
//
//   - the owner pushes and pops at the bottom (newest tasks first), so it
//     keeps working on the part of the search it just created;
//   - thieves steal from the top (oldest tasks first), which are usually the
//     largest pieces of remaining work.
//
// No locks are used. top and bottom are atomic counters, the only contested
// update is a compare-and-swap on top, and the buffer grows by copying into a
// larger ring that is published with an atomic pointer store. Go's atomic
// operations are sequentially consistent, which provides the memory ordering
// the algorithm requires. Old rings are never reused, and the garbage
// collector frees them once no thief can still be reading them.
package deque

import "sync/atomic"

const initialSize = 64

// Deque is a work-stealing deque of *T. PushBottom and PopBottom may only be
// called by the owner goroutine; Steal may be called by any goroutine.
type Deque[T any] struct {
	top    atomic.Int64
	bottom atomic.Int64
	ring   atomic.Pointer[ring[T]]
}

// ring is a fixed-size circular buffer. Its length is a power of two so that
// an index can be reduced with a mask.
type ring[T any] struct {
	slots []atomic.Pointer[T]
	mask  int64
}

func newRing[T any](size int64) *ring[T] {
	return &ring[T]{slots: make([]atomic.Pointer[T], size), mask: size - 1}
}

func (r *ring[T]) get(i int64) *T    { return r.slots[i&r.mask].Load() }
func (r *ring[T]) put(i int64, x *T) { r.slots[i&r.mask].Store(x) }

// grow returns a ring twice as large holding the elements from top to bottom.
func (r *ring[T]) grow(top, bottom int64) *ring[T] {
	bigger := newRing[T](2 * int64(len(r.slots)))
	for i := top; i < bottom; i++ {
		bigger.put(i, r.get(i))
	}
	return bigger
}

// New returns an empty deque.
func New[T any]() *Deque[T] {
	d := &Deque[T]{}
	d.ring.Store(newRing[T](initialSize))
	return d
}

// PushBottom adds x at the bottom. Only the owner may call it.
func (d *Deque[T]) PushBottom(x *T) {
	b := d.bottom.Load()
	t := d.top.Load()
	r := d.ring.Load()
	if b-t >= int64(len(r.slots)) {
		r = r.grow(t, b)
		d.ring.Store(r)
	}
	r.put(b, x)
	d.bottom.Store(b + 1)
}

// PopBottom removes and returns the newest element, or nil if the deque is
// empty. Only the owner may call it.
func (d *Deque[T]) PopBottom() *T {
	b := d.bottom.Load() - 1
	r := d.ring.Load()
	d.bottom.Store(b) // claim slot b before checking for thieves
	t := d.top.Load()

	if t > b {
		// Empty: undo the claim.
		d.bottom.Store(b + 1)
		return nil
	}
	x := r.get(b)
	if t == b {
		// Last element: a thief may be taking it at the same time. Whoever
		// advances top first gets it.
		if !d.top.CompareAndSwap(t, t+1) {
			x = nil
		}
		d.bottom.Store(b + 1)
	}
	return x
}

// Steal removes and returns the oldest element, or nil if the deque is empty
// or another goroutine took that element first. Any goroutine may call it.
func (d *Deque[T]) Steal() *T {
	t := d.top.Load()
	b := d.bottom.Load()
	if t >= b {
		return nil
	}
	r := d.ring.Load()
	x := r.get(t)
	if !d.top.CompareAndSwap(t, t+1) {
		return nil
	}
	return x
}

// Len returns the number of elements. It is only a snapshot when other
// goroutines are using the deque.
func (d *Deque[T]) Len() int {
	n := d.bottom.Load() - d.top.Load()
	if n < 0 {
		return 0
	}
	return int(n)
}

package stages

// Solution is a set of candidate words that covers the board exactly, given
// as indexes into Candidates.Words in ascending order.
type Solution []int

// Result summarizes the cover search for one board. It counts every solution
// and keeps the smallest one (comparing index lists), so results from separate
// parts of the search can be merged in any order and still match the
// sequential answer.
type Result struct {
	Count int64
	First Solution // nil if Count is 0
}

// Merge adds the solutions in o to r.
func (r *Result) Merge(o Result) {
	r.Count += o.Count
	if o.First != nil && (r.First == nil || lessSolution(o.First, r.First)) {
		r.First = o.First
	}
}

// Cover is stage 3. It runs the full cover search on one board and returns
// every solution found. It is the sequential version of stage 3.
func Cover(b *Board, c *Candidates) Result {
	p := NewCoverPlan(b, c)
	s := p.NewSearch(p.Start())
	s.Search()
	return s.Result()
}

// CoverPlan holds the read-only data the cover search needs for one board.
// It is built once per board and shared by every search over that board,
// including searches running in different goroutines.
type CoverPlan struct {
	b       *Board
	c       *Candidates
	open    []int   // all open cells
	byLen   [][]int // byLen[n] lists the candidates with n letters
	wordLen []int   // wordLen[w] is the length of candidate w
}

// NewCoverPlan prepares the cover search data for board b.
func NewCoverPlan(b *Board, c *Candidates) *CoverPlan {
	_, maxLen := lengthSet(b.Lengths)
	p := &CoverPlan{
		b:       b,
		c:       c,
		byLen:   make([][]int, maxLen+1),
		wordLen: make([]int, len(c.Words)),
	}
	for i := range b.Letters {
		if b.IsOpen(i) {
			p.open = append(p.open, i)
		}
	}
	for w, word := range c.Words {
		n := len(word.Text)
		p.wordLen[w] = n
		p.byLen[n] = append(p.byLen[n], w)
	}
	return p
}

// CoverState is a snapshot of a partial solution. It is a plain value that
// owns its slices, so it can be handed to another goroutine as a task.
type CoverState struct {
	Used   Mask  // cells covered by placed words
	Need   []int // Need[n] is how many more n-letter words are required
	Chosen []int // placed words, in placement order
}

// Start returns the state with no words placed.
func (p *CoverPlan) Start() CoverState {
	need := make([]int, len(p.byLen))
	for _, n := range p.b.Lengths {
		need[n]++
	}
	return CoverState{Need: need}
}

// NewSearch returns a search that continues from st. The search keeps its own
// copy of st, so st can be reused afterwards.
func (p *CoverPlan) NewSearch(st CoverState) *CoverSearch {
	words := len(p.b.Lengths)
	s := &CoverSearch{
		plan:    p,
		used:    st.Used,
		need:    append([]int(nil), st.Need...),
		chosen:  append(make([]int, 0, words), st.Chosen...),
		options: make([][]int, words+1),
		reach:   make([]bool, p.b.Open.Count()+1),
		scratch: make(Solution, words),
	}
	return s
}

// CoverSearch performs the backtracking cover search from one starting state.
// Its fields are changed in place while searching and restored on the way
// back, so a CoverSearch must only be used by one goroutine. The CoverPlan it
// reads is never modified and can be shared.
type CoverSearch struct {
	plan   *CoverPlan
	used   Mask
	need   []int
	chosen []int
	result Result

	options [][]int  // reusable option buffer per search depth
	stack   []int    // reusable buffer for the region flood fill
	reach   []bool   // reusable buffer for the region size check
	scratch Solution // reusable buffer for recording solutions
}

// Result returns the solutions found so far.
func (s *CoverSearch) Result() Result { return s.result }

// Depth returns the number of words placed so far.
func (s *CoverSearch) Depth() int { return len(s.chosen) }

// Done reports whether every required word has been placed.
func (s *CoverSearch) Done() bool { return len(s.chosen) == len(s.plan.b.Lengths) }

// State returns a snapshot of the current partial solution.
func (s *CoverSearch) State() CoverState {
	return CoverState{
		Used:   s.used,
		Need:   append([]int(nil), s.need...),
		Chosen: append([]int(nil), s.chosen...),
	}
}

// Search explores every way to complete the current partial solution and adds
// each complete solution to the result.
func (s *CoverSearch) Search() {
	if s.Done() {
		s.record()
		return
	}
	for _, w := range s.Options() {
		s.Place(w)
		if s.RegionsOK() {
			s.Search()
		}
		s.Unplace(w)
	}
}

// Expand calls spawn once for every child of the current state that passes
// the pruning checks, instead of searching the children itself. The parallel
// versions use it to split the search into tasks.
func (s *CoverSearch) Expand(spawn func(CoverState)) {
	for _, w := range s.Options() {
		s.Place(w)
		if s.RegionsOK() {
			spawn(s.State())
		}
		s.Unplace(w)
	}
}

// SearchSplitting is Search with on-demand splitting. Before trying each
// option it asks split whether other workers need work; if so, it hands this
// option and every remaining one at this level to spawn as separate states
// and stops searching this level itself. Branches it has already started are
// unaffected, so every solution is still found exactly once.
func (s *CoverSearch) SearchSplitting(split func() bool, spawn func(CoverState)) {
	if s.Done() {
		s.record()
		return
	}
	opts := s.Options()
	for k, w := range opts {
		if split() {
			for _, rest := range opts[k:] {
				s.Place(rest)
				if s.RegionsOK() {
					spawn(s.State())
				}
				s.Unplace(rest)
			}
			return
		}
		s.Place(w)
		if s.RegionsOK() {
			s.SearchSplitting(split, spawn)
		}
		s.Unplace(w)
	}
}

// Options returns the candidates to try next, or nil if the current partial
// solution cannot be completed. It branches on whichever uncovered cell, or
// remaining word length needed exactly once, has the fewest candidates that
// still fit. The returned slice is reused at this depth, so it is only valid
// until the search returns to this depth.
func (s *CoverSearch) Options() []int {
	p := s.plan
	bestCount := -1
	bestCell, bestLen := -1, -1

	for _, cell := range p.open {
		if s.used.Has(cell) {
			continue
		}
		n := s.countFits(p.c.Through[cell])
		if n == 0 {
			return nil
		}
		if bestCount < 0 || n < bestCount {
			bestCount, bestCell = n, cell
		}
	}
	if bestCount < 0 {
		return nil // no uncovered cells, but words are still needed
	}

	for length, k := range s.need {
		if k == 0 {
			continue
		}
		n := s.countFits(p.byLen[length])
		if n < k {
			return nil
		}
		// Branching on a length is only exact when exactly one word of that
		// length is still needed; otherwise each solution would be reached
		// once for every order its same-length words could be placed in.
		if k == 1 && n < bestCount {
			bestCount, bestCell, bestLen = n, -1, length
		}
	}

	var from []int
	if bestCell >= 0 {
		from = p.c.Through[bestCell]
	} else {
		from = p.byLen[bestLen]
	}
	depth := len(s.chosen)
	opts := s.options[depth][:0]
	for _, w := range from {
		if s.fits(w) {
			opts = append(opts, w)
		}
	}
	s.options[depth] = opts
	return opts
}

// Place adds candidate w to the partial solution.
func (s *CoverSearch) Place(w int) {
	s.used = s.used.Union(s.plan.c.Words[w].Cells)
	s.need[s.plan.wordLen[w]]--
	s.chosen = append(s.chosen, w)
}

// Unplace removes candidate w, which must be the most recently placed word.
func (s *CoverSearch) Unplace(w int) {
	s.chosen = s.chosen[:len(s.chosen)-1]
	s.need[s.plan.wordLen[w]]++
	s.used = s.used.Minus(s.plan.c.Words[w].Cells)
}

// RegionsOK reports whether the uncovered cells could still be filled by the
// remaining word lengths. If the uncovered cells form several separate
// regions, each region's size must be a sum of some of the remaining lengths.
func (s *CoverSearch) RegionsOK() bool {
	remaining := 0
	for length, k := range s.need {
		remaining += length * k
	}
	if remaining == 0 {
		return true
	}

	var seen Mask
	var sizes [MaxCells]int
	regions := 0
	for _, start := range s.plan.open {
		if s.used.Has(start) || seen.Has(start) {
			continue
		}
		seen = seen.Set(start)
		size := 0
		stack := append(s.stack[:0], start)
		for len(stack) > 0 {
			cell := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			size++
			for _, next := range s.plan.b.Neighbors[cell] {
				if !s.used.Has(next) && !seen.Has(next) {
					seen = seen.Set(next)
					stack = append(stack, next)
				}
			}
		}
		s.stack = stack
		sizes[regions] = size
		regions++
	}
	if regions <= 1 {
		return true
	}

	reach := s.reach[:remaining+1]
	for k := range reach {
		reach[k] = false
	}
	reach[0] = true
	for length, k := range s.need {
		for ; k > 0; k-- {
			for sum := remaining; sum >= length; sum-- {
				if reach[sum-length] {
					reach[sum] = true
				}
			}
		}
	}
	for _, size := range sizes[:regions] {
		if !reach[size] {
			return false
		}
	}
	return true
}

func (s *CoverSearch) fits(w int) bool {
	return s.need[s.plan.wordLen[w]] > 0 && s.used.Disjoint(s.plan.c.Words[w].Cells)
}

func (s *CoverSearch) countFits(words []int) int {
	n := 0
	for _, w := range words {
		if s.fits(w) {
			n++
		}
	}
	return n
}

// record counts the current complete solution. It only allocates when the
// solution is smaller than the one already kept, so boards with many
// solutions do not allocate once per solution.
func (s *CoverSearch) record() {
	s.result.Count++
	sol := s.scratch[:len(s.chosen)]
	copy(sol, s.chosen)
	sortInts(sol)
	if s.result.First == nil || lessSolution(sol, s.result.First) {
		s.result.First = append(Solution(nil), sol...)
	}
}

func lessSolution(a, b Solution) bool {
	for k := 0; k < len(a) && k < len(b); k++ {
		if a[k] != b[k] {
			return a[k] < b[k]
		}
	}
	return len(a) < len(b)
}

// sortInts is an insertion sort; solutions have only a handful of words.
func sortInts(a []int) {
	for i := 1; i < len(a); i++ {
		for j := i; j > 0 && a[j] < a[j-1]; j-- {
			a[j], a[j-1] = a[j-1], a[j]
		}
	}
}

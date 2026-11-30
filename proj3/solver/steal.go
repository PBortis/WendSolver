package solver

import (
	"io"
	"runtime"
	"sync"
	"sync/atomic"

	"proj3-redesigned/deque"
	"proj3-redesigned/solver/stages"
)

// StealOptions configures the work-stealing version.
type StealOptions struct {
	Workers int

	// SplitDepth is how many words deep every cover search is split into
	// separate tasks up front, before any worker asks for work.
	SplitDepth int

	// OnDemand makes a worker that is deeper than SplitDepth hand out the rest
	// of its current branch whenever another worker is idle and its own deque
	// is empty. Without it, everything below SplitDepth is searched by
	// whichever worker took that task.
	OnDemand bool
}

// DefaultStealOptions returns the settings used when none are given.
func DefaultStealOptions(workers int) StealOptions {
	return StealOptions{Workers: workers, SplitDepth: 0, OnDemand: true}
}

// stealJob holds one board's shared progress in the work-stealing version.
type stealJob struct {
	idx int
	b   *stages.Board

	// Stage 2: each start-cell task writes only its own perStart entry.
	// The task that brings remaining to zero builds c and plan.
	perStart  [][]stages.Word
	remaining atomic.Int64
	c         *stages.Candidates
	plan      *stages.CoverPlan
}

// stealTask is one unit of work. A task with a nil state finds the candidate
// words starting at one cell (stage 2); otherwise it continues the cover
// search from state (stage 3).
type stealTask struct {
	job   *stealJob
	start int
	state *stages.CoverState
}

// stealPool runs tasks on a fixed set of workers, each with its own deque.
type stealPool struct {
	opts    StealOptions
	trie    *stages.Trie
	deques  []*deque.Deque[stealTask]
	pending atomic.Int64      // tasks pushed but not yet finished
	idle    atomic.Int64      // workers currently looking for a task
	results [][]stages.Result // results[worker][job], merged after all workers stop
}

// RunWorkStealing is the work-stealing version. Every board is split into
// small tasks: one per open cell for stage 2, then branches of the cover
// search for stage 3. Each worker runs tasks from its own lock-free deque and
// steals from the other workers' deques when it runs out, so a hard board is
// shared out instead of keeping one worker busy while the others sit idle.
// Results are written in input order.
func RunWorkStealing(r *stages.Reader, t *stages.Trie, w io.Writer, opts StealOptions) error {
	var jobs []*stealJob
	for {
		b, err := r.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		jobs = append(jobs, &stealJob{idx: len(jobs), b: b, perStart: make([][]stages.Word, len(b.Letters))})
	}

	p := &stealPool{
		opts:    opts,
		trie:    t,
		deques:  make([]*deque.Deque[stealTask], opts.Workers),
		results: make([][]stages.Result, opts.Workers),
	}
	for k := range p.deques {
		p.deques[k] = deque.New[stealTask]()
		p.results[k] = make([]stages.Result, len(jobs))
	}

	// Deal the stage 2 tasks out round-robin before any worker starts, so the
	// pushes happen before the workers' goroutines exist.
	next := 0
	for _, j := range jobs {
		j.remaining.Store(int64(j.b.Open.Count()))
		for cell := range j.b.Letters {
			if j.b.IsOpen(cell) {
				p.pending.Add(1)
				p.deques[next].PushBottom(&stealTask{job: j, start: cell})
				next = (next + 1) % opts.Workers
			}
		}
	}

	var wg sync.WaitGroup
	wg.Add(opts.Workers)
	for k := 0; k < opts.Workers; k++ {
		go func(id int) {
			defer wg.Done()
			p.work(id)
		}(k)
	}
	wg.Wait()

	for _, j := range jobs {
		var res stages.Result
		for k := range p.results {
			res.Merge(p.results[k][j.idx])
		}
		if _, err := io.WriteString(w, stages.Format(j.b, j.c, res)); err != nil {
			return err
		}
	}
	return nil
}

// work is one worker's loop: run its own newest task, otherwise steal the
// oldest task from another worker, and stop once no task is pending anywhere.
// While it has nothing to do it counts itself in idle, which tells busy
// workers to split their searches.
func (p *stealPool) work(id int) {
	own := p.deques[id]
	rng := uint64(id)*0x9E3779B97F4A7C15 + 1
	isIdle := false

	for {
		task := own.PopBottom()
		if task == nil {
			task = p.steal(id, &rng)
		}
		if task == nil {
			if !isIdle {
				p.idle.Add(1)
				isIdle = true
			}
			if p.pending.Load() == 0 {
				return
			}
			runtime.Gosched()
			continue
		}
		if isIdle {
			p.idle.Add(-1)
			isIdle = false
		}
		p.run(id, task)
		p.pending.Add(-1)
	}
}

// steal tries every other worker once, starting from a random one.
func (p *stealPool) steal(id int, rng *uint64) *stealTask {
	n := len(p.deques)
	if n == 1 {
		return nil
	}
	*rng ^= *rng << 13
	*rng ^= *rng >> 7
	*rng ^= *rng << 17
	first := int(*rng % uint64(n))
	for k := 0; k < n; k++ {
		victim := (first + k) % n
		if victim == id {
			continue
		}
		if task := p.deques[victim].Steal(); task != nil {
			return task
		}
	}
	return nil
}

// spawn adds a new task to worker id's deque. The pending count goes up
// before the parent task finishes, so it can never reach zero early.
func (p *stealPool) spawn(id int, task *stealTask) {
	p.pending.Add(1)
	p.deques[id].PushBottom(task)
}

func (p *stealPool) run(id int, task *stealTask) {
	j := task.job

	if task.state == nil {
		// Stage 2 for one start cell.
		j.perStart[task.start] = stages.FindFrom(j.b, p.trie, task.start)
		if j.remaining.Add(-1) == 0 {
			// Last start cell for this board: index the candidates and start
			// stage 3 with the empty board.
			j.c = stages.Index(j.b, j.perStart)
			j.plan = stages.NewCoverPlan(j.b, j.c)
			start := j.plan.Start()
			p.spawn(id, &stealTask{job: j, state: &start})
		}
		return
	}

	// Stage 3 from task.state.
	s := j.plan.NewSearch(*task.state)
	spawn := func(child stages.CoverState) {
		p.spawn(id, &stealTask{job: j, state: &child})
	}
	switch {
	case !s.Done() && s.Depth() < p.opts.SplitDepth:
		s.Expand(spawn)
		return
	case p.opts.OnDemand:
		own := p.deques[id]
		s.SearchSplitting(func() bool {
			return p.idle.Load() > 0 && own.Len() == 0
		}, spawn)
	default:
		s.Search()
	}
	p.results[id][j.idx].Merge(s.Result())
}

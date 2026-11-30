package solver

import (
	"io"
	"sync"

	"proj3-redesigned/solver/stages"
)

// pipeJob carries one board through the pipeline. Each stage fills in its own
// field and passes the job on, so no two goroutines ever use a job at the
// same time.
type pipeJob struct {
	seq int // position in the input, used to restore input order
	b   *stages.Board
	c   *stages.Candidates
	res stages.Result
}

// RunPipeline is the pipeline version. Each stage runs in its own goroutines
// and the stages are connected by channels:
//
//	reader -> [stage 2 x workers] -> [stage 3 x workers] -> writer
//
// Boards are solved in parallel with each other, but each board passes
// through the stages in order. Results are written in input order.
func RunPipeline(r *stages.Reader, t *stages.Trie, w io.Writer, workers int) error {
	boards := make(chan *pipeJob, workers)
	found := make(chan *pipeJob, workers)
	solved := make(chan *pipeJob, workers)

	// Stage 1: read and parse boards one line at a time.
	readErr := make(chan error, 1)
	go func() {
		defer close(boards)
		for seq := 0; ; seq++ {
			b, err := r.Next()
			if err == io.EOF {
				readErr <- nil
				return
			}
			if err != nil {
				readErr <- err
				return
			}
			boards <- &pipeJob{seq: seq, b: b}
		}
	}()

	// Stage 2: find candidate words.
	runStage(workers, boards, found, func(j *pipeJob) {
		j.c = stages.FindCandidates(j.b, t)
	})

	// Stage 3: cover search.
	runStage(workers, found, solved, func(j *pipeJob) {
		j.res = stages.Cover(j.b, j.c)
	})

	// Stage 4: write results in input order. Jobs can finish out of order, so
	// early finishers wait in pending until every job before them is written.
	pending := make(map[int]*pipeJob)
	next := 0
	var writeErr error
	for j := range solved {
		pending[j.seq] = j
		for {
			ready, ok := pending[next]
			if !ok {
				break
			}
			delete(pending, next)
			next++
			if writeErr == nil {
				_, writeErr = io.WriteString(w, stages.Format(ready.b, ready.c, ready.res))
			}
		}
	}

	if err := <-readErr; err != nil {
		return err
	}
	return writeErr
}

// runStage starts workers goroutines that apply work to every job from in and
// send it to out. It closes out once in is closed and every job is done.
func runStage(workers int, in <-chan *pipeJob, out chan<- *pipeJob, work func(*pipeJob)) {
	var wg sync.WaitGroup
	wg.Add(workers)
	for k := 0; k < workers; k++ {
		go func() {
			defer wg.Done()
			for j := range in {
				work(j)
				out <- j
			}
		}()
	}
	go func() {
		wg.Wait()
		close(out)
	}()
}

package tests

import (
	"fmt"
	"os"
	"strings"
	"testing"

	"proj3-redesigned/solver"
	"proj3-redesigned/solver/stages"
)

// Tests for solver/pipeline.go and solver/steal.go. Both parallel versions
// must print exactly what the sequential version prints, for any number of
// threads. Run with -race to also check for data races.

// parallelInput mixes the sample puzzle with several copies of a small
// multi-solution board, under IDs that are not in sorted order.
func parallelInput(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(samplePath)
	if err != nil {
		t.Fatal(err)
	}
	sample := strings.Fields(strings.TrimSpace(string(data)))
	var sb strings.Builder
	for k, id := range []int{9, 3, 7, 1, 12, 5} {
		if k%2 == 0 {
			sample[0] = fmt.Sprint(id)
			sb.WriteString(strings.Join(sample, " ") + "\n")
		} else {
			fmt.Fprintf(&sb, "%d 2 4 2,2,2,2 TOON/ONTO\n", id)
		}
	}
	return sb.String()
}

func runMode(t *testing.T, input string, tr *stages.Trie, run func(*stages.Reader, *strings.Builder) error) string {
	t.Helper()
	var out strings.Builder
	if err := run(stages.NewReader(strings.NewReader(input)), &out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestParallelMatchesSequential(t *testing.T) {
	input := parallelInput(t)
	tr := loadWords(t)
	want := runMode(t, input, tr, func(r *stages.Reader, w *strings.Builder) error {
		return solver.RunSequential(r, tr, w)
	})

	for _, threads := range []int{1, 2, 4, 8} {
		got := runMode(t, input, tr, func(r *stages.Reader, w *strings.Builder) error {
			return solver.RunPipeline(r, tr, w, threads)
		})
		if got != want {
			t.Errorf("pipeline, %d threads:\n%s\nwant:\n%s", threads, got, want)
		}

		for _, split := range []int{0, 1, 3} {
			for _, onDemand := range []bool{false, true} {
				opts := solver.StealOptions{Workers: threads, SplitDepth: split, OnDemand: onDemand}
				got := runMode(t, input, tr, func(r *stages.Reader, w *strings.Builder) error {
					return solver.RunWorkStealing(r, tr, w, opts)
				})
				if got != want {
					t.Errorf("work stealing %+v:\n%s\nwant:\n%s", opts, got, want)
				}
			}
		}
	}
}

func TestParallelBadInput(t *testing.T) {
	input := "1 2 2 2,2 TO/ON\nnot a puzzle\n"
	tr := buildTrie(t, "to", "on", "no")

	var out strings.Builder
	if err := solver.RunPipeline(stages.NewReader(strings.NewReader(input)), tr, &out, 4); err == nil {
		t.Error("pipeline accepted a bad line")
	}
	if err := solver.RunWorkStealing(stages.NewReader(strings.NewReader(input)), tr, &out,
		solver.DefaultStealOptions(4)); err == nil {
		t.Error("work stealing accepted a bad line")
	}
}

// Command plot turns the benchmark timings written by scripts/bench.sh into
// speedup tables and one speedup graph per parallel version.
//
// Usage:
//
//	go run ./scripts/plot results/times.csv results
//
// It writes speedup.md, speedup-pipe.svg and speedup-ws.svg into the output
// directory. Speedup is the median sequential time divided by the median
// parallel time for the same dataset.
package main

import (
	"encoding/csv"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Datasets in the order they are drawn, with the categorical color slot and
// marker shape each one keeps in every chart.
var datasets = []struct {
	name   string
	about  string
	slot   int
	marker string
}{
	{"small", "2000 boards, 6x6-8x8", 1, "circle"},
	{"mixed", "60 boards, 6x6-10x10", 2, "square"},
	{"large", "4 hard 10x10 boards", 3, "triangle"},
}

var modes = []struct{ key, title string }{
	{"pipe", "Pipeline"},
	{"ws", "Work stealing"},
}

// key identifies one benchmark configuration.
type key struct {
	dataset, mode string
	threads       int
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: go run ./scripts/plot <times.csv> <output dir>")
		os.Exit(2)
	}
	if err := run(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(csvPath, outDir string) error {
	times, runs, err := readTimes(csvPath)
	if err != nil {
		return err
	}
	med := make(map[key]float64)
	threadSet := make(map[int]bool)
	for k, v := range times {
		med[k] = median(v)
		if k.mode != "seq" {
			threadSet[k.threads] = true
		}
	}
	var threads []int
	for n := range threadSet {
		threads = append(threads, n)
	}
	sort.Ints(threads)

	speedup := func(d, mode string, n int) (float64, bool) {
		seq, ok1 := med[key{d, "seq", 1}]
		par, ok2 := med[key{d, mode, n}]
		if !ok1 || !ok2 || par == 0 {
			return 0, false
		}
		return seq / par, true
	}

	// One y-scale for both charts so they can be compared directly.
	maxSpeedup := 1.0
	for _, d := range datasets {
		for _, m := range modes {
			for _, n := range threads {
				if s, ok := speedup(d.name, m.key, n); ok && s > maxSpeedup {
					maxSpeedup = s
				}
			}
		}
	}

	for _, m := range modes {
		svg := drawChart(m.key, m.title, threads, runs, maxSpeedup, speedup)
		path := filepath.Join(outDir, "speedup-"+m.key+".svg")
		if err := os.WriteFile(path, []byte(svg), 0o644); err != nil {
			return err
		}
	}
	return os.WriteFile(filepath.Join(outDir, "speedup.md"),
		[]byte(tables(threads, runs, med, speedup)), 0o644)
}

func readTimes(path string) (map[key][]float64, int, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, 0, err
	}
	defer f.Close()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		return nil, 0, err
	}
	if len(rows) < 2 {
		return nil, 0, fmt.Errorf("%s has no timings", path)
	}
	times := make(map[key][]float64)
	runs := 0
	for _, row := range rows[1:] {
		if len(row) != 5 {
			return nil, 0, fmt.Errorf("bad row %v", row)
		}
		n, err1 := strconv.Atoi(row[2])
		r, err2 := strconv.Atoi(row[3])
		secs, err3 := strconv.ParseFloat(row[4], 64)
		if err1 != nil || err2 != nil || err3 != nil {
			return nil, 0, fmt.Errorf("bad row %v", row)
		}
		k := key{row[0], row[1], n}
		times[k] = append(times[k], secs)
		if r > runs {
			runs = r
		}
	}
	return times, runs, nil
}

func runsText(runs int) string {
	if runs == 1 {
		return "Single run"
	}
	return fmt.Sprintf("Median of %d runs", runs)
}

func median(v []float64) float64 {
	s := append([]float64(nil), v...)
	sort.Float64s(s)
	if len(s)%2 == 1 {
		return s[len(s)/2]
	}
	return (s[len(s)/2-1] + s[len(s)/2]) / 2
}

// tables renders the medians and speedups as Markdown, one table per dataset.
func tables(threads []int, runs int, med map[key]float64,
	speedup func(string, string, int) (float64, bool)) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "# Benchmark results\n\n%s. Speedup = sequential time / parallel time.\n", runsText(runs))
	for _, d := range datasets {
		fmt.Fprintf(&sb, "\n## %s (%s)\n\nSequential: %.3f s\n\n", d.name, d.about, med[key{d.name, "seq", 1}])
		sb.WriteString("| Threads | Pipeline time (s) | Pipeline speedup | Work stealing time (s) | Work stealing speedup |\n")
		sb.WriteString("|---:|---:|---:|---:|---:|\n")
		for _, n := range threads {
			fmt.Fprintf(&sb, "| %d", n)
			for _, m := range modes {
				s, ok := speedup(d.name, m.key, n)
				if !ok {
					sb.WriteString(" | - | -")
					continue
				}
				fmt.Fprintf(&sb, " | %.3f | %.2f", med[key{d.name, m.key, n}], s)
			}
			sb.WriteString(" |\n")
		}
	}
	return sb.String()
}

// Chart geometry, in SVG user units (pixels).
const (
	width, height = 680.0, 440.0
	left, right   = 56.0, 150.0
	top, bottom   = 92.0, 52.0
	plotW         = width - left - right
	plotH         = height - top - bottom
)

func drawChart(mode, title string, threads []int, runs int, maxSpeedup float64,
	speedup func(string, string, int) (float64, bool)) string {

	xMax := 12.0
	if len(threads) > 0 {
		xMax = math.Max(xMax, float64(threads[len(threads)-1]))
	}
	yMax := math.Ceil(maxSpeedup + 0.25)
	yStep := 1.0
	if yMax > 8 {
		yStep = 2
	}
	x := func(n float64) float64 { return left + (n-1)/(xMax-1)*plotW }
	y := func(s float64) float64 { return top + plotH - s/yMax*plotH }

	var sb strings.Builder
	fmt.Fprintf(&sb, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %g %g" width="%g" height="%g" role="img" aria-labelledby="t d">
<style>
  .viz { --surface:#ffffff; --ink:#191919; --ink2:#666666; --grid:#e7e7e7; --axis:#c2c2c2;
         --s1:#257de0; --s2:#f47230; --s3:#00b894;
         font-family: system-ui, -apple-system, "Segoe UI", sans-serif; }
  @media (prefers-color-scheme: dark) {
    .viz { --surface:#191919; --ink:#efefef; --ink2:#9c9c9c; --grid:#303030; --axis:#474747;
           --s1:#338ced; --s2:#e76624; --s3:#00a888; }
  }
  .bg { fill: var(--surface); }
  .title { fill: var(--ink); font-size: 17px; font-weight: 600; }
  .sub, .tick, .axis-title, .legend { fill: var(--ink2); font-size: 12px; }
  .tick { font-variant-numeric: tabular-nums; }
  .label { fill: var(--ink); font-size: 12px; }
  .grid { stroke: var(--grid); stroke-width: 1; }
  .axis { stroke: var(--axis); stroke-width: 1; }
  .ideal { stroke: var(--axis); stroke-width: 1.5; stroke-dasharray: 5 4; fill: none; }
  .line { stroke-width: 2; fill: none; stroke-linejoin: round; stroke-linecap: round; }
  .mark { stroke: var(--surface); stroke-width: 2; }
  .s1 { stroke: var(--s1); } .f1 { fill: var(--s1); }
  .s2 { stroke: var(--s2); } .f2 { fill: var(--s2); }
  .s3 { stroke: var(--s3); } .f3 { fill: var(--s3); }
  .hit { fill: transparent; }
  .pt:hover .mark { stroke: var(--ink); }
</style>
`, width, height, width, height)
	fmt.Fprintf(&sb, "<title id=\"t\">%s speedup</title>\n", title)
	fmt.Fprintf(&sb, "<desc id=\"d\">Speedup over the sequential version for 1 to %g threads, one line per dataset. The numbers are listed in speedup.md.</desc>\n", xMax)
	sb.WriteString("<g class=\"viz\">\n")
	fmt.Fprintf(&sb, "<rect class=\"bg\" width=\"%g\" height=\"%g\"/>\n", width, height)

	// Title and subtitle.
	fmt.Fprintf(&sb, "<text class=\"title\" x=\"%g\" y=\"26\">%s speedup</text>\n", left, title)
	fmt.Fprintf(&sb, "<text class=\"sub\" x=\"%g\" y=\"45\">%s. Speedup = sequential time ÷ parallel time.</text>\n", left, runsText(runs))

	// Legend, in one row above the plot.
	lx := left
	for _, d := range datasets {
		fmt.Fprintf(&sb, "<line class=\"line s%d\" x1=\"%g\" y1=\"68\" x2=\"%g\" y2=\"68\"/>\n", d.slot, lx, lx+22)
		sb.WriteString(marker(d.marker, d.slot, lx+11, 68))
		label := fmt.Sprintf("%s (%s)", d.name, d.about)
		fmt.Fprintf(&sb, "<text class=\"legend\" x=\"%g\" y=\"72\">%s</text>\n", lx+28, label)
		lx += 36 + float64(len(label))*6.4
	}

	// Gridlines and y ticks.
	for s := 0.0; s <= yMax+1e-9; s += yStep {
		cls := "grid"
		if s == 0 {
			cls = "axis"
		}
		fmt.Fprintf(&sb, "<line class=\"%s\" x1=\"%g\" y1=\"%.1f\" x2=\"%g\" y2=\"%.1f\"/>\n", cls, left, y(s), left+plotW, y(s))
		fmt.Fprintf(&sb, "<text class=\"tick\" x=\"%g\" y=\"%.1f\" text-anchor=\"end\">%g×</text>\n", left-8, y(s)+4, s)
	}

	// X ticks at 1 (sequential) and every measured thread count.
	xs := append([]int{1}, threads...)
	for _, n := range xs {
		fmt.Fprintf(&sb, "<line class=\"axis\" x1=\"%.1f\" y1=\"%g\" x2=\"%.1f\" y2=\"%g\"/>\n", x(float64(n)), top+plotH, x(float64(n)), top+plotH+5)
		fmt.Fprintf(&sb, "<text class=\"tick\" x=\"%.1f\" y=\"%g\" text-anchor=\"middle\">%d</text>\n", x(float64(n)), top+plotH+19, n)
	}
	fmt.Fprintf(&sb, "<text class=\"axis-title\" x=\"%g\" y=\"%g\" text-anchor=\"middle\">Threads</text>\n", left+plotW/2, height-10)

	// Ideal (linear) speedup, clipped to the top of the plot.
	idealEnd := math.Min(xMax, yMax)
	fmt.Fprintf(&sb, "<line class=\"ideal\" x1=\"%.1f\" y1=\"%.1f\" x2=\"%.1f\" y2=\"%.1f\"/>\n", x(1), y(1), x(idealEnd), y(idealEnd))
	fmt.Fprintf(&sb, "<text class=\"legend\" x=\"%.1f\" y=\"%.1f\">ideal</text>\n", x(idealEnd)+6, y(idealEnd)+4)

	// One line per dataset, starting from speedup 1 at one thread.
	type endLabel struct {
		y    float64
		text string
	}
	var ends []endLabel
	for _, d := range datasets {
		pts := [][2]float64{{1, 1}}
		for _, n := range threads {
			if s, ok := speedup(d.name, mode, n); ok {
				pts = append(pts, [2]float64{float64(n), s})
			}
		}
		if len(pts) < 2 {
			continue
		}
		var path strings.Builder
		for k, p := range pts {
			cmd := "L"
			if k == 0 {
				cmd = "M"
			}
			fmt.Fprintf(&path, "%s%.1f %.1f ", cmd, x(p[0]), y(p[1]))
		}
		fmt.Fprintf(&sb, "<path class=\"line s%d\" d=\"%s\"/>\n", d.slot, strings.TrimSpace(path.String()))
		for _, p := range pts {
			tip := fmt.Sprintf("%s, %g threads: %.2f× speedup", d.name, p[0], p[1])
			if p[0] == 1 {
				tip = fmt.Sprintf("%s, sequential: 1× (baseline)", d.name)
			}
			fmt.Fprintf(&sb, "<g class=\"pt\"><title>%s</title><circle class=\"hit\" cx=\"%.1f\" cy=\"%.1f\" r=\"12\"/>%s</g>\n",
				tip, x(p[0]), y(p[1]), marker(d.marker, d.slot, x(p[0]), y(p[1])))
		}
		last := pts[len(pts)-1]
		ends = append(ends, endLabel{y(last[1]), fmt.Sprintf("%s %.1f×", d.name, last[1])})
	}

	// Direct labels at the line ends, nudged apart so they never overlap.
	sort.Slice(ends, func(i, j int) bool { return ends[i].y < ends[j].y })
	for k := 1; k < len(ends); k++ {
		if ends[k].y-ends[k-1].y < 15 {
			ends[k].y = ends[k-1].y + 15
		}
	}
	for _, e := range ends {
		fmt.Fprintf(&sb, "<text class=\"label\" x=\"%.1f\" y=\"%.1f\">%s</text>\n", x(xMax)+12, e.y+4, e.text)
	}

	sb.WriteString("</g>\n</svg>\n")
	return sb.String()
}

// marker draws a 9px data marker with a surface-colored ring.
func marker(shape string, slot int, cx, cy float64) string {
	switch shape {
	case "square":
		return fmt.Sprintf("<rect class=\"mark f%d\" x=\"%.1f\" y=\"%.1f\" width=\"9\" height=\"9\" rx=\"1.5\"/>", slot, cx-4.5, cy-4.5)
	case "triangle":
		return fmt.Sprintf("<path class=\"mark f%d\" d=\"M%.1f %.1f L%.1f %.1f L%.1f %.1f Z\"/>", slot, cx, cy-5.5, cx+5.5, cy+4.5, cx-5.5, cy+4.5)
	default:
		return fmt.Sprintf("<circle class=\"mark f%d\" cx=\"%.1f\" cy=\"%.1f\" r=\"4.5\"/>", slot, cx, cy)
	}
}

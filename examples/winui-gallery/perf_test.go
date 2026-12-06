package main

import (
	"fmt"
	"os"
	"sort"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// BenchmarkPages renders every page of the gallery once per iteration, so
// a run shows the cost of a page and the cost of the whole gallery.
//
//	go test ./examples/winui-gallery -bench BenchmarkPages -benchtime 3x
func BenchmarkPages(b *testing.B) {
	a := &App{}
	for _, p := range pages {
		p := p
		b.Run(p.ID, func(b *testing.B) {
			a.page = p.ID
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				ui.Render(testView(a), 1240, 840, 1)
			}
		})
	}
}

// TestRenderTimings measures the time to draw each page and reports the
// total, the mean and the slowest pages. It is opt-in because it renders
// every page several times.
//
//	FUI_PERF=1 go test ./examples/winui-gallery -run TestRenderTimings -v
func TestRenderTimings(t *testing.T) {
	if os.Getenv("FUI_PERF") == "" {
		t.Skip("set FUI_PERF=1 to measure every page")
	}
	a := &App{}
	type result struct {
		id   string
		mean time.Duration
	}
	var results []result
	var total time.Duration
	const runs = 5
	for _, p := range pages {
		a.page = p.ID
		ui.Render(testView(a), 1240, 840, 1)
		start := time.Now()
		for i := 0; i < runs; i++ {
			ui.Render(testView(a), 1240, 840, 1)
		}
		mean := time.Since(start) / runs
		total += mean
		results = append(results, result{p.ID, mean})
	}
	sort.Slice(results, func(i, j int) bool { return results[i].mean > results[j].mean })
	t.Logf("pages: %d, mean render: %v, total: %v", len(results), total/time.Duration(len(results)), total)
	for i := 0; i < 5 && i < len(results); i++ {
		t.Logf("slowest %d: %s %v", i+1, results[i].id, results[i].mean)
	}
	if mean := total / time.Duration(len(results)); mean > 100*time.Millisecond {
		t.Fatalf("mean page render %v is over the 100ms budget", mean)
	}
	fmt.Fprintf(os.Stderr, "mean render per page: %v\n", total/time.Duration(len(results)))
}

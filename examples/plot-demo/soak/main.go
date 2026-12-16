// Command soak exercises the combined widgets on Fyne's desktop driver.
package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"math"
	"os"
	"runtime"
	"runtime/pprof"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"github.com/blues-alex/fyne_ts_widgets/entry"
	"github.com/blues-alex/fyne_ts_widgets/plot"
	"github.com/blues-alex/fyne_ts_widgets/table"
)

type view struct {
	window fyne.Window
	grid   *entry.Grid
	table  *table.Table
	fields []*entry.Entry
	charts []*plot.Plot
}

func open(a fyne.App, data [][]binding.Float, plots int) *view {
	rows, cols := len(data), len(data[0])
	v := &view{window: a.NewWindow("Widgets soak")}
	fields := make([]entry.Field, 0, rows*cols)
	for _, row := range data {
		for _, value := range row {
			e := entry.NewFloat(value)
			v.fields = append(v.fields, e)
			fields = append(fields, e)
		}
	}
	var err error
	v.grid, err = entry.NewGrid(rows, cols, fields...)
	check(err)
	v.grid.SetTabOrder(entry.ByColumn)
	v.table = table.New(v.grid)
	labels := func(n int) []string {
		out := make([]string, n)
		for i := range out {
			out[i] = strconv.Itoa(i + 1)
		}
		return out
	}
	check(v.table.SetRowLabels(labels(rows)...))
	check(v.table.SetColumnLabels(labels(cols)...))
	charts := container.NewGridWithColumns(plots)
	for i := range plots {
		p := plot.New(plot.Series{Y: plot.Cells(data[i%rows]...), Mode: plot.Lines | plot.Points})
		v.charts = append(v.charts, p)
		charts.Add(p)
	}
	v.window.SetContent(container.NewBorder(nil, v.table, nil, nil, charts))
	v.window.Resize(v.window.Content().MinSize().AddWidthHeight(20, 20))
	v.window.Show()
	return v
}

func (v *view) close() {
	for _, e := range v.fields {
		e.Unbind()
	}
	for _, p := range v.charts {
		p.SetSeries()
	}
	v.window.Close()
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	rows := flag.Int("rows", 5, "table rows (at least 2)")
	cols := flag.Int("cols", 11, "table columns (at least 2)")
	plots := flag.Int("plots", 1, "number of graphs (1–3)")
	rate := flag.Int("rate", 100, "target binding writes per second across five producers (5–100)")
	duration := flag.Duration("duration", 30*time.Minute, "run duration")
	cycle := flag.Duration("cycle", time.Minute, "interval between window recreations")
	reuseWindow := flag.Bool("reuse-window", false, "hide and show the same window instead of recreating it")
	heapProfile := flag.String("heap-profile", "", "write a heap profile after the run")
	flag.Parse()
	if *rows < 2 || *cols < 2 || *plots < 1 || *plots > 3 || *rate < 5 || *rate > 100 || *duration <= 0 || *cycle <= 0 {
		log.Fatal("invalid soak configuration")
	}
	a := app.New()
	data := make([][]binding.Float, *rows)
	for r := range data {
		data[r] = make([]binding.Float, *cols)
		for c := range data[r] {
			data[r][c] = binding.NewFloat()
		}
	}
	// Keep the driver alive while the test window is closed and recreated.
	keeper := a.NewWindow("Soak control")
	keeper.Show()
	v := open(a, data, *plots)
	a.Lifecycle().SetOnStarted(func() {
		go func() {
			run(a, data, v, *rate, *duration, *cycle, *reuseWindow)
		}()
	})
	a.Run()
	if *heapProfile != "" {
		f, err := os.Create(*heapProfile)
		check(err)
		runtime.GC()
		check(pprof.WriteHeapProfile(f))
		check(f.Close())
	}
}

func run(a fyne.App, data [][]binding.Float, v *view, rate int, duration, cycle time.Duration, reuseWindow bool) {
	rows, cols := len(data), len(data[0])
	plots := len(v.charts)
	var writes atomic.Uint64
	var workers sync.WaitGroup
	stop := make(chan struct{})
	const producers = 5
	for worker := range producers {
		workers.Go(func() {
			tick := time.NewTicker(time.Second * producers / time.Duration(rate))
			defer tick.Stop()
			for n := 0; ; n++ {
				select {
				case <-stop:
					return
				case <-tick.C:
					// Reserve the first column for edits and exact assertions.
					cell := (worker + n*producers) % (rows * (cols - 1))
					check(data[cell/(cols-1)][1+cell%(cols-1)].Set(float64(n + 1)))
					writes.Add(1)
				}
			}
		})
	}
	started := time.Now()
	deadline := time.NewTimer(duration)
	defer deadline.Stop()
	edits := time.NewTicker(time.Second)
	defer edits.Stop()
	cycles := time.NewTicker(cycle)
	defer cycles.Stop()
	report := func(event string, edits, recreated int) {
		runtime.GC()
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		log.Printf("%s elapsed=%s writes=%d edits=%d windows_recreated=%d heap_bytes=%d goroutines=%d", event,
			time.Since(started).Round(time.Millisecond), writes.Load(), edits, recreated, m.HeapAlloc, runtime.NumGoroutine())
	}
	report(fmt.Sprintf("start %dx%d plots=%d rate=%d reuse_window=%t", rows, cols, plots, rate, reuseWindow), 0, 0)
	n, recreated := 0, 0
	for {
		select {
		case <-edits.C:
			fyne.DoAndWait(func() {
				r := n % rows
				e := v.grid.At(r, 0).(*entry.Entry)
				values := make([]any, rows)
				values[r] = math.NaN()
				check(v.grid.SetColumn(0, values...))
				check(v.grid.Focus(r, 0))
				e.TypedRune('7')
				got, err := data[r][0].Get()
				check(err)
				if got != 7 || e.Text != "7" || v.window.Canvas().Focused() != e {
					log.Fatalf("edit %d: binding=%v text=%q, focus=%T", n, got, e.Text, v.window.Canvas().Focused())
				}
				if n%2 == 0 {
					check(v.table.HighlightColumn(cols - 1))
				} else {
					v.table.FollowFocus()
				}
			})
			n++
		case <-cycles.C:
			fyne.DoAndWait(func() {
				v.window.Hide()
				v.window.Show()
				check(v.charts[0].WritePNG(io.Discard, 320, 200))
				if !reuseWindow {
					v.close()
					v = open(a, data, plots)
				}
			})
			if !reuseWindow {
				recreated++
			}
			report("sample", n, recreated)
		case <-deadline.C:
			close(stop)
			workers.Wait()
			fyne.DoAndWait(func() {
				for r := range data {
					for c, b := range data[r] {
						value, err := b.Get()
						check(err)
						want := strconv.FormatFloat(value, 'f', -1, 64)
						if math.IsNaN(value) {
							want = ""
						}
						if got := v.fields[r*cols+c].Text; want != got {
							log.Fatalf("cell (%d,%d): text=%q want=%q", r, c, got, want)
						}
					}
				}
				v.close()
				v = nil
			})
			report("PASS", n, recreated)
			fyne.DoAndWait(a.Quit)
			return
		}
	}
}

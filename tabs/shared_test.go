package tabs_test

import (
	"bytes"
	"errors"
	"image/color"
	"math"
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/test"
	"github.com/blues-alex/fyne_ts_widgets/entry"
	"github.com/blues-alex/fyne_ts_widgets/plot"
	"github.com/blues-alex/fyne_ts_widgets/table"
	"github.com/blues-alex/fyne_ts_widgets/tabs"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func window(t *testing.T, content fyne.CanvasObject) fyne.Window {
	t.Helper()
	w := test.NewWindow(content)
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(content.MinSize().Max(fyne.NewSize(540, 320)))
	w.Show()
	return w
}

func row(t *testing.T, values ...float64) []binding.Float {
	t.Helper()
	items := make([]binding.Float, len(values))
	for i, v := range values {
		items[i] = binding.NewFloat()
		must(t, items[i].Set(v))
	}
	return items
}

func checkValue(t *testing.T, b binding.Float, want float64) {
	t.Helper()
	got, err := b.Get()
	must(t, err)
	if got != want && !(math.IsNaN(got) && math.IsNaN(want)) {
		t.Fatalf("binding = %v, want %v", got, want)
	}
}

func shared(t *testing.T, g *entry.Grid, chart *plot.Plot, items ...*tabs.TabItem) (*tabs.Tabs, fyne.Canvas) {
	t.Helper()
	var content fyne.CanvasObject = table.New(g)
	if chart != nil {
		content = container.NewBorder(nil, content, nil, nil, chart)
	}
	p, err := tabs.NewShared(content, g, chart, items...)
	must(t, err)
	w := window(t, p)
	t.Cleanup(p.Unbind)
	return p, w.Canvas()
}

func selected(t *testing.T, p *tabs.Tabs, i int, item *tabs.TabItem) {
	t.Helper()
	if p.SelectedIndex() != i || p.Selected() != item {
		t.Fatalf("selected (%d, %p), want (%d, %p)", p.SelectedIndex(), p.Selected(), i, item)
	}
}

// Compare fresh frames with a standalone plot, without waiting for a screen redraw.
func checkPlot(t *testing.T, chart *plot.Plot, style plot.Style, series ...plot.Series) {
	t.Helper()
	reference := plot.New(series...)
	reference.SetStyle(style)
	var got, want bytes.Buffer
	must(t, chart.WritePNG(&got, 360, 240))
	must(t, reference.WritePNG(&want, 360, 240))
	if !bytes.Equal(got.Bytes(), want.Bytes()) {
		t.Fatal("shared plot does not match the selected data and style")
	}
}

func TestProgrammaticSequenceFromWorker(t *testing.T) {
	first, second := entry.NewFloat(), entry.NewFloat()
	g, err := entry.NewGrid(1, 2, first, second)
	must(t, err)
	chart := plot.New()
	var items []*tabs.TabItem
	var rows [][]binding.Float
	for i, name := range []string{"A", "B", "C"} {
		r := row(t, float64(i+1), 0)
		rows = append(rows, r)
		data := tabs.FloatRows(r)
		data.Series[0].Color = color.RGBA{R: 60, G: uint8(i * 100), B: 160, A: 255}
		items = append(items, &tabs.TabItem{Text: name, Data: data})
	}
	p, c := shared(t, g, chart, items...)
	selected(t, p, 0, items[0])
	var events []string
	p.OnUnselected = func(item *tabs.TabItem) { events = append(events, "-"+item.Text) }
	p.OnSelected = func(item *tabs.TabItem) {
		events = append(events, "+"+item.Text+":"+first.Text)
	}
	must(t, g.SetColumn(1, 10))
	for i := 1; i < len(items); i++ {
		done := make(chan error, 1)
		go func() {
			var err error
			fyne.DoAndWait(func() {
				err = p.SelectIndex(i)
				if err == nil {
					err = g.SetColumn(1, 10*(i+1))
				}
			})
			done <- err
		}()
		must(t, <-done)
		selected(t, p, i, items[i])
		if c.Focused() != first || g.At(0, 1) != second || first.SelectedText() != first.Text {
			t.Fatal("new page did not focus and select the original first editor")
		}
		checkPlot(t, chart, plot.Style{}, items[i].Data.Series...)
	}
	for i, r := range rows {
		checkValue(t, r[1], float64(10*(i+1)))
	}
	must(t, p.Select(items[2])) // No duplicate notification or implicit wrap.
	if p.SelectIndex(3) == nil {
		t.Fatal("accepted index after last page")
	}
	selected(t, p, 2, items[2])
	must(t, p.Select(items[0]))
	if !slices.Equal(events, []string{"-A", "+B:2", "-B", "+C:3", "-C", "+A:1"}) || second.Text != "10" {
		t.Fatalf("events %v, restored A value %q", events, second.Text)
	}
}

func TestSharedPlotBackgroundAndLiveRows(t *testing.T) {
	a, b := row(t, 1, 2, 3), row(t, 9, math.NaN(), 7)
	x := &tabs.TabItem{Text: "A", Color: tabs.Hex("#216432"), Data: tabs.FloatRows(a)}
	y := &tabs.TabItem{Text: "B", Color: tabs.Hex("#713411"), Data: tabs.FloatRows(b)}
	middle := entry.NewFloat()
	g, err := entry.NewGrid(1, 3, entry.NewFloat(), middle, entry.NewFloat())
	must(t, err)
	style := plot.Style{Background: tabs.Hex("#562145"), Grid: tabs.Hex("#236781")}
	chart := plot.New()
	chart.SetStyle(style)
	p, _ := shared(t, g, chart, x, y)
	checkPlot(t, chart, style, plot.Series{Y: plot.Cells(a...)})
	must(t, p.Select(y))
	if middle.Text != "" {
		t.Fatal("NaN was not displayed as an empty field")
	}
	checkPlot(t, chart, style, plot.Series{Y: plot.Cells(b...)})
	must(t, a[1].Set(10))
	middle.SetText("0")
	checkValue(t, b[1], 0)
	p.SetPlotBackgroundFromTab(true)
	tinted := style
	tinted.Background = y.Color
	checkPlot(t, chart, tinted, plot.Series{Y: plot.Cells(b...)})
	must(t, p.Select(x))
	if middle.Text != "10" {
		t.Fatalf("missed inactive update: %q", middle.Text)
	}
	tinted.Background = x.Color
	checkPlot(t, chart, tinted, plot.Series{Y: plot.Cells(a...)})
	tinted.Background = tabs.Hex("#2055AA")
	must(t, p.SetColor(0, tinted.Background))
	checkPlot(t, chart, tinted, plot.Series{Y: plot.Cells(a...)})
	p.SetPlotBackgroundFromTab(false)
	checkPlot(t, chart, style, plot.Series{Y: plot.Cells(a...)})
}

// Keep copies of callbacks to simulate already queued notifications after detach.
type observedFloat struct {
	binding.Float
	listeners []binding.DataListener
	readErr   error
}

func (b *observedFloat) Get() (float64, error) {
	if b.readErr != nil {
		return 0, b.readErr
	}
	return b.Float.Get()
}

func (b *observedFloat) AddListener(l binding.DataListener) {
	b.listeners = append(b.listeners, l)
	b.Float.AddListener(l)
}

func (b *observedFloat) RemoveListener(l binding.DataListener) {
	b.listeners = slices.DeleteFunc(b.listeners, func(x binding.DataListener) bool { return x == l })
	b.Float.RemoveListener(l)
}

func TestDetachedNotificationsAndUnbind(t *testing.T) {
	a := &observedFloat{Float: row(t, 1)[0]}
	b := &observedFloat{Float: row(t, 2)[0]}
	e := entry.NewFloat()
	g, err := entry.NewGrid(1, 1, e)
	must(t, err)
	p, _ := shared(t, g, plot.New(),
		&tabs.TabItem{Text: "A", Data: tabs.FloatRows([]binding.Float{a})},
		&tabs.TabItem{Text: "B", Data: tabs.FloatRows([]binding.Float{b})})
	queued := slices.Clone(a.listeners)
	if len(queued) == 0 || len(b.listeners) != 0 {
		t.Fatal("expected subscriptions only on A")
	}
	must(t, p.SelectIndex(1))
	must(t, a.Set(90))
	for _, l := range queued {
		l.DataChanged()
	}
	if e.Text != "2" || len(a.listeners) != 0 || len(b.listeners) == 0 {
		t.Fatalf("stale update: %q; listeners A=%d B=%d", e.Text, len(a.listeners), len(b.listeners))
	}
	p.Unbind()
	if len(b.listeners) != 0 {
		t.Fatal("Unbind left subscriptions on B")
	}
	e.SetText("77")
	checkValue(t, b, 2)
}

func TestSharedEmptyAndDisabledPages(t *testing.T) {
	initial := &observedFloat{Float: row(t, 10)[0]}
	active := &observedFloat{Float: row(t, 20)[0]}
	e := entry.NewFloat(initial)
	g, err := entry.NewGrid(1, 1, e)
	must(t, err)
	chart := plot.New(plot.Series{Y: plot.Cells(initial)})
	p, c := shared(t, g, chart)
	if len(initial.listeners) != 0 {
		t.Fatal("empty strip still subscribed to original data")
	}
	checkPlot(t, chart, plot.Style{})
	a := &tabs.TabItem{Text: "A", Data: tabs.FloatRows([]binding.Float{active})}
	must(t, p.Append(a))
	e.TypedRune('-')
	must(t, p.DisableItem(a))
	selected(t, p, -1, nil)
	if c.Focused() == e || len(active.listeners) != 0 {
		t.Fatal("hidden page retained focus or subscriptions")
	}
	must(t, p.EnableItem(a))
	if c.Focused() != e || e.Text != "-" {
		t.Fatal("draft lost while disabled")
	}
	must(t, p.Remove(a))
	must(t, p.Append(a))
	if e.Text != "20" || e.SelectedText() != "20" {
		t.Fatal("removed page retained editing state")
	}
}

func TestSelectionFailurePreservesActiveDataAndDraft(t *testing.T) {
	a := row(t, 1, 2)
	bad := &observedFloat{Float: binding.NewFloat()}
	b := []binding.Float{row(t, 99)[0], bad}
	e, last := entry.NewFloat(), entry.NewFloat()
	g, err := entry.NewGrid(1, 2, e, last)
	must(t, err)
	x := &tabs.TabItem{Text: "A", Color: tabs.Hex("#216432"), Data: tabs.FloatRows(a)}
	y := &tabs.TabItem{Text: "B", Color: tabs.Hex("#713411"), Data: tabs.FloatRows(b)}
	chart := plot.New()
	p, c := shared(t, g, chart, x, y)
	bad.readErr = errors.New("unavailable") // Fail on the last cell, after construction.
	e.TypedRune('-')
	p.OnSelected = func(*tabs.TabItem) { t.Error("spurious selection") }
	p.OnUnselected = func(*tabs.TabItem) { t.Error("spurious deselection") }
	p.OnError = func(error) { t.Error("programmatic error sent to mouse callback") }
	if p.SelectIndex(-1) == nil || p.Select(&tabs.TabItem{}) == nil || p.Select(y) == nil {
		t.Fatal("accepted invalid selection")
	}
	var reported []error
	p.OnError = func(err error) { reported = append(reported, err) }
	r := header(t, c.Capture(), y.Color)
	test.TapCanvas(c, fyne.NewPos(float32(r.Min.X+r.Max.X)/2, float32(r.Min.Y+r.Max.Y)/2))
	if len(reported) != 1 || reported[0] == nil {
		t.Fatalf("mouse selection errors: %v", reported)
	}
	selected(t, p, 0, x)
	if c.Focused() != e || e.Text != "-" || last.Text != "2" || len(bad.listeners) != 0 {
		t.Fatal("failed selection changed the displayed row or subscriptions")
	}
	must(t, g.SetColumn(1, 42))
	checkValue(t, a[1], 42)
	checkPlot(t, chart, plot.Style{}, x.Data.Series...)
}

func TestSharedMatrixAtLastColumn(t *testing.T) {
	const rows, cols = 5, 11
	var fields []entry.Field
	var a, b [][]binding.Float
	for r := range rows {
		values := make([]float64, cols)
		for col := range cols {
			fields = append(fields, entry.NewFloat())
			values[col] = float64(r*cols + col)
		}
		a = append(a, row(t, values...))
		b = append(b, row(t, make([]float64, cols)...))
	}
	g, err := entry.NewGrid(rows, cols, fields...)
	must(t, err)
	chart := plot.New()
	p, c := shared(t, g, chart,
		&tabs.TabItem{Text: "A", Data: tabs.FloatRows(a...)},
		&tabs.TabItem{Text: "B", Data: tabs.FloatRows(b...)})
	must(t, g.Focus(4, 10))
	must(t, p.SelectIndex(1))
	must(t, g.SetColumn(10, 1, 2, 3, 4, 5))
	var series []plot.Series
	for r := range rows {
		checkValue(t, a[r][10], float64(r*cols+10))
		checkValue(t, b[r][10], float64(r+1))
		series = append(series, plot.Series{Y: plot.Cells(b[r]...)})
	}
	checkPlot(t, chart, plot.Style{}, series...)
	must(t, p.SelectIndex(0))
	last := fields[54].(*entry.Entry)
	if c.Focused() != last || last.Text != "54" {
		t.Fatal("did not restore original cell (4,10)")
	}
}

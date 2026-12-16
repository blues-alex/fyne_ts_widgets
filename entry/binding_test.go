package entry_test

import (
	"math"
	"strconv"
	"sync"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/data/binding"
	"github.com/blues-alex/fyne_ts_widgets/entry"
)

// The software driver normally executes fyne.Do inline, even on a worker.
// Queue asynchronous binding notifications for delivery by the test UI goroutine.
type queuedDriver struct {
	fyne.Driver
	mu      sync.Mutex
	pending []func()
}

func (d *queuedDriver) DoFromGoroutine(fn func(), wait bool) {
	if wait {
		d.Driver.DoFromGoroutine(fn, true)
		return
	}
	d.mu.Lock()
	d.pending = append(d.pending, fn)
	d.mu.Unlock()
}

type queuedApp struct {
	fyne.App
	driver *queuedDriver
}

func (a *queuedApp) Driver() fyne.Driver { return a.driver }

func TestBindingUpdatesFromWorkers(t *testing.T) {
	m := newMatrix(t)
	app := fyne.CurrentApp()
	d := &queuedDriver{Driver: app.Driver()}
	fyne.SetCurrentApp(&queuedApp{app, d})
	defer fyne.SetCurrentApp(app)

	// One producer per row; each producer writes a burst to the same column.
	const col = 4
	for burst := range 3 {
		var workers sync.WaitGroup
		for r := range rows {
			workers.Go(func() {
				for i := 1; i <= 20; i++ {
					if err := m.data[r][col].Set(float64(burst*1000 + r*100 + i)); err != nil {
						t.Errorf("row %d: %v", r, err)
						return
					}
				}
			})
		}
		workers.Wait()
		pending := d.pending
		d.pending = nil
		for _, fn := range pending {
			fn()
		}
		for r := range rows {
			want := strconv.Itoa(burst*1000 + r*100 + 20)
			if got := m.cells[r][col].Text; got != want {
				t.Fatalf("burst %d row %d: want %s, got %s", burst, r, want, got)
			}
		}
	}
}

func TestExternalUpdateOfActiveCell(t *testing.T) {
	v := binding.NewFloat()
	e := entry.NewFloat(v)
	g := newGrid(t, 1, 2, e, entry.NewString())
	c := window(t, e, g.At(0, 1))
	if err := g.Focus(0, 0); err != nil {
		t.Fatal(err)
	}
	e.TypedRune('-')
	if e.Validate() == nil {
		t.Fatal("expected a draft")
	}
	var changes []string
	e.OnChanged = func(s string) { changes = append(changes, s) }
	if err := v.Set(123.5); err != nil {
		t.Fatal(err)
	}
	if len(changes) != 1 || changes[0] != "123.5" || e.Text != "123.5" || e.Validate() != nil {
		t.Fatalf("external change: text %q, notifications %v", e.Text, changes)
	}
	if r, col, ok := g.Focused(); !ok || r != 0 || col != 0 || c.Focused() != e {
		t.Fatal("lost active cell")
	}
	e.TypedShortcut(&fyne.ShortcutUndo{})
	if e.Text != "123.5" {
		t.Fatalf("undo restored stale text: %q", e.Text)
	}
	e.TypedShortcut(&fyne.ShortcutSelectAll{})
	e.TypedRune('+')
	key(e, fyne.KeyEscape)
	if e.Text != "123.5" || e.SelectedText() != e.Text {
		t.Fatal("Esc did not restore the new value")
	}
}

func TestColumnWriteBeforeBindingNotification(t *testing.T) {
	b := binding.NewFloat()
	if err := b.Set(1); err != nil {
		t.Fatal(err)
	}
	e := entry.NewFloat(b)
	g := newGrid(t, 1, 1, e)
	window(t, e)
	app := fyne.CurrentApp()
	d := &queuedDriver{Driver: app.Driver()}
	fyne.SetCurrentApp(&queuedApp{app, d})
	defer fyne.SetCurrentApp(app)
	done := make(chan error, 1)
	go func() { done <- b.Set(2) }()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if e.Text != "1" || len(d.pending) == 0 {
		t.Fatal("expected a pending update")
	}
	if err := g.SetColumn(0, 1); err != nil {
		t.Fatal(err)
	}
	for len(d.pending) > 0 {
		fn := d.pending[0]
		d.pending = d.pending[1:]
		fn()
	}
	if got, err := b.Get(); got != 1 || err != nil || e.Text != "1" {
		t.Fatalf("after SetColumn(0, 1): binding=%v, field=%q, err=%v", got, e.Text, err)
	}
}

func TestUnbindWithPendingNotification(t *testing.T) {
	b := binding.NewFloat()
	e := entry.NewFloat(b)
	window(t, e)
	app := fyne.CurrentApp()
	d := &queuedDriver{Driver: app.Driver()}
	fyne.SetCurrentApp(&queuedApp{app, d})
	defer fyne.SetCurrentApp(app)
	if err := b.Set(2); err != nil {
		t.Fatal(err)
	}
	e.Unbind()
	for _, fn := range d.pending {
		fn()
	}
	if e.Text != "0" {
		t.Fatalf("detached editor received queued update: %q", e.Text)
	}
	e.SetText("3")
	if got, err := b.Get(); err != nil || got != 2 || e.Text != "3" {
		t.Fatalf("detached edit: binding=%v, field=%q, err=%v", got, e.Text, err)
	}
}

func TestColumnFloatLimits(t *testing.T) {
	b := binding.NewFloat()
	e := entry.NewFloat(b)
	g := newGrid(t, 1, 1, e)
	for _, want := range []float64{math.MaxFloat64, math.SmallestNonzeroFloat64, 0} {
		if err := g.SetColumn(0, want); err != nil {
			t.Fatal(err)
		}
		got, err := strconv.ParseFloat(e.Text, 64)
		if err != nil || got != want {
			t.Fatalf("field round trip: got %v, want %v, err=%v", got, want, err)
		}
		if got, err := b.Get(); err != nil || got != want {
			t.Fatalf("binding round trip: got %v, want %v, err=%v", got, want, err)
		}
	}
	for _, value := range []float64{math.Inf(1), math.Inf(-1)} {
		if err := g.SetColumn(0, value); err == nil || e.Text != "0" {
			t.Fatalf("infinity write: field=%q, err=%v", e.Text, err)
		}
	}
	if err := g.SetColumn(0, math.NaN()); err != nil || e.Text != "" {
		t.Fatalf("missing value: field=%q, err=%v", e.Text, err)
	}
	if got, err := b.Get(); err != nil || !math.IsNaN(got) {
		t.Fatalf("missing binding value: got %v, err=%v", got, err)
	}
}

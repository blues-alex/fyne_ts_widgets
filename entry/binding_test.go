package entry_test

import (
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

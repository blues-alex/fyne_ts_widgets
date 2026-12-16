package table_test

import (
	"errors"
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/blues-alex/fyne_ts_widgets/entry"
	"github.com/blues-alex/fyne_ts_widgets/table"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func grid(t *testing.T, rows, cols int, fields ...entry.Field) *entry.Grid {
	t.Helper()
	if len(fields) == 0 {
		for range rows * cols {
			fields = append(fields, entry.NewFloat())
		}
	}
	g, err := entry.NewGrid(rows, cols, fields...)
	must(t, err)
	return g
}

// Use an unpadded window so that content and canvas coordinates coincide.
func window(t *testing.T, content fyne.CanvasObject) fyne.Window {
	t.Helper()
	w := test.NewWindow(content)
	t.Cleanup(w.Close)
	w.SetPadded(false)
	w.Resize(content.MinSize())
	return w
}

func pos(o fyne.CanvasObject) fyne.Position {
	return fyne.CurrentApp().Driver().AbsolutePositionForObject(o)
}

func center(o fyne.CanvasObject) fyne.Position {
	return pos(o).AddXY(o.Size().Width/2, o.Size().Height/2)
}

func TestGridIntegration(t *testing.T) {
	value := binding.NewFloat()
	level, count := entry.NewFloat(value), entry.NewInt()
	count.Validator = func(s string) error {
		if s == "13" {
			return errors.New("reserved")
		}
		return nil
	}
	g := grid(t, 2, 3,
		entry.NewFloat(), level, entry.NewFloat(),
		entry.NewInt(), count, entry.NewInt())
	g.SetTabOrder(entry.ByColumn)
	var path [][2]int
	g.OnFocusChanged = func(r, c int) { path = append(path, [2]int{r, c}) }
	v := table.New(g)
	must(t, v.SetRowLabels("Уровень, В", "Количество"))
	must(t, v.SetColumnLabels("A", "B", "C"))
	c := window(t, v).Canvas()
	must(t, g.SetColumn(1, 2.75, 12))
	if g.SetColumn(1, 4.5, 13) == nil || level.Text != "2.75" || count.Text != "12" {
		t.Fatal("original validator or column values lost")
	}
	must(t, g.Focus(0, 1))
	if c.Focused() != level || level.SelectedText() != "2.75" {
		t.Fatal("expected the original field with its value selected")
	}
	for _, r := range "3,5" {
		c.Focused().TypedRune(r)
	}
	if got, err := value.Get(); err != nil || got != 3.5 {
		t.Fatalf("edit: binding = %v, err = %v", got, err)
	}
	level.TypedKey(&fyne.KeyEvent{Name: fyne.KeyTab})
	if c.Focused() != count || count.SelectedText() != "12" {
		t.Fatal("Tab did not follow ByColumn")
	}
	must(t, value.Set(7.25))
	shift := &fyne.KeyEvent{Name: desktop.KeyShiftLeft}
	count.KeyDown(shift)
	count.TypedKey(&fyne.KeyEvent{Name: fyne.KeyTab})
	level.KeyUp(shift)
	if c.Focused() != level || level.SelectedText() != "7.25" ||
		!slices.Equal(path, [][2]int{{0, 1}, {1, 1}, {0, 1}}) {
		t.Fatalf("Shift+Tab: selection %q, focus path %v", level.SelectedText(), path)
	}
}

func TestOptionalLabels(t *testing.T) {
	v := table.New(grid(t, 2, 3))
	window(t, v)
	bare := v.MinSize()
	if len(v.RowLabels) != 0 || len(v.ColumnLabels) != 0 {
		t.Fatal("unexpected initial labels")
	}
	must(t, v.SetRowLabels("Ток", ""))
	rows := v.MinSize()
	if rows.Width <= bare.Width || len(v.RowLabels) != 2 || v.RowLabels[1].Text != "" {
		t.Fatal("empty label must retain its slot")
	}
	must(t, v.SetColumnLabels("A", "B", "C"))
	both := v.MinSize()
	if both.Height <= rows.Height || both.Width != rows.Width {
		t.Fatal("column labels must add height only")
	}
	if v.SetRowLabels("bad") == nil || v.SetColumnLabels("1", "2", "3", "4") == nil {
		t.Fatal("accepted wrong label count")
	}
	if v.MinSize() != both || len(v.RowLabels) != 2 || len(v.ColumnLabels) != 3 ||
		v.RowLabels[0].Text != "Ток" || v.ColumnLabels[1].Text != "B" {
		t.Fatal("failed update modified labels or geometry")
	}
	must(t, v.SetRowLabels())
	if len(v.RowLabels) != 0 || v.MinSize().Width != bare.Width || v.MinSize().Height != both.Height {
		t.Fatal("removing row labels must keep the header only")
	}
	must(t, v.SetColumnLabels())
	if len(v.ColumnLabels) != 0 || v.MinSize() != bare {
		t.Fatal("removed labels still occupy space")
	}
}

func TestRelayoutDuringEdit(t *testing.T) {
	g := grid(t, 2, 2)
	v := table.New(g)
	must(t, v.SetRowLabels("X", "Y"))
	must(t, v.SetColumnLabels("A", "B"))
	w := window(t, v)
	e := g.At(1, 0).(*entry.Entry)
	e.SetText("123.45")
	must(t, g.Focus(1, 0))
	e.TypedKey(&fyne.KeyEvent{Name: fyne.KeyHome})
	e.KeyDown(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	e.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	e.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
	e.KeyUp(&fyne.KeyEvent{Name: desktop.KeyShiftLeft})
	check := func() {
		t.Helper()
		if w.Canvas().Focused() != e || e.Text != "123.45" || e.SelectedText() != "12" || e.CursorColumn != 2 {
			t.Fatalf("editing state changed: text %q, selection %q, caret %d", e.Text, e.SelectedText(), e.CursorColumn)
		}
	}
	check()
	before := v.MinSize()
	w.Resize(before.AddWidthHeight(400, 200))
	check()
	done := make(chan struct{})
	go fyne.Do(func() {
		defer close(done)
		v.RowLabels[0].SetText("Напряжение, В")
		v.ColumnLabels[1].SetText("Канал\nB")
		v.Refresh()
	})
	<-done
	if size := v.MinSize(); size.Width <= before.Width || size.Height <= before.Height {
		t.Fatalf("minimum after label edits: %v, before %v", size, before)
	}
	check()
	v.SetCorner(widget.NewButton("Сброс", nil))
	w.Resize(v.MinSize())
	check()
	e.TypedRune('9')
	if e.Text != "93.45" {
		t.Fatalf("edit after relayout: %q", e.Text)
	}
}

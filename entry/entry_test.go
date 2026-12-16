package entry_test

import (
	"errors"
	"math"
	"strconv"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/blues-alex/fyne_ts_widgets/entry"
	"github.com/blues-alex/fyne_ts_widgets/plot"
)

func window(t *testing.T, objects ...fyne.CanvasObject) fyne.Canvas {
	t.Helper()
	w := test.NewWindow(container.NewVBox(objects...))
	t.Cleanup(w.Close)
	return w.Canvas()
}

func paste(e fyne.Shortcutable, text string) {
	clipboard := test.NewClipboard()
	clipboard.SetContent(text)
	e.TypedShortcut(&fyne.ShortcutPaste{Clipboard: clipboard})
}

func key(e fyne.Focusable, name fyne.KeyName) { e.TypedKey(&fyne.KeyEvent{Name: name}) }

func tab(c fyne.Canvas, backwards bool) {
	e := c.Focused()
	shift := &fyne.KeyEvent{Name: desktop.KeyShiftLeft}
	if backwards {
		e.(desktop.Keyable).KeyDown(shift)
	}
	if v, ok := e.(fyne.Tabbable); ok && v.AcceptsTab() {
		key(e, fyne.KeyTab)
	} else if backwards {
		c.FocusPrevious()
	} else {
		c.FocusNext()
	}
	if backwards {
		if target, ok := c.Focused().(desktop.Keyable); ok {
			target.KeyUp(shift)
		}
	}
}

func TestFormatsAndPaste(t *testing.T) {
	for _, tc := range []struct {
		e              *entry.Entry
		valid, invalid []string
	}{
		{entry.NewString(), []string{"", "  Канал 001  ", "🌐"}, []string{"a\tb", "a\nb", "a\rb"}},
		{entry.NewInt(nil), []string{"+12", "-7", "0", strconv.Itoa(math.MinInt)}, []string{"1.0", "3,5", "1e3", " 1", strconv.Itoa(math.MaxInt) + "0"}},
		{entry.NewFloat(), []string{"12", "-0.25", "3,5", ".5", "+.1"}, []string{"NaN", "Inf", "1e3", "3,,2", "1.2.3", "1 2"}},
	} {
		e := tc.e
		for _, s := range tc.valid {
			e.SetText(s)
			if e.Text != s || e.Commit() != nil {
				t.Fatalf("rejected %q", s)
			}
		}
		previous := e.Text
		for _, s := range tc.invalid {
			e.TypedShortcut(&fyne.ShortcutSelectAll{})
			paste(e, s)
			if e.Text != previous || e.SelectedText() != previous {
				t.Fatalf("bad paste %q changed %q to %q", s, previous, e.Text)
			}
			e.SetText(s)
			if e.Text != previous {
				t.Fatalf("SetText accepted %q", s)
			}
		}
	}
}

func TestDraftAndCommit(t *testing.T) {
	v := binding.NewFloat()
	e, next := entry.NewFloat(v), entry.NewString()
	c := window(t, e, next)
	c.Focus(e)
	submitted := 0
	e.OnSubmitted = func(string) { submitted++ }
	for _, s := range []string{"", "-", "+", "1,", "."} {
		e.SetText(s)
		key(e, fyne.KeyReturn)
		tab(c, false)
		val, _ := v.Get()
		if val != 0 || e.Text != s || e.Validate() == nil || e.Commit() == nil || c.Focused() != e || submitted != 0 {
			t.Fatalf("draft %q committed or lost focus", s)
		}
	}
	key(e, fyne.KeyEscape)
	if e.Text != "0" {
		t.Fatal(e.Text)
	}
	e.SetText("1,50")
	val, _ := v.Get()
	if e.Text != "1,50" || val != 1.5 {
		t.Fatalf("text %q, value %v", e.Text, val)
	}
	key(e, fyne.KeyReturn)
	if submitted != 1 {
		t.Fatal("submit")
	}
	e.SetText("-")
	c.Focus(next)
	if e.Text != "-" || e.Validate() == nil {
		t.Fatal("lost draft")
	}
	_ = v.Set(-10)
	if e.Text != "-10" || c.Focused() != next {
		t.Fatal("external update")
	}
}

func TestBindings(t *testing.T) {
	s := binding.NewString()
	_ = s.Set("001")
	e := entry.NewString(s)
	if e.Text != "001" {
		t.Fatal(e.Text)
	}
	changed := ""
	e.OnChanged = func(text string) { changed = text }
	e.SetText("канал")
	if got, _ := s.Get(); got != "канал" || changed != got {
		t.Fatal(got, changed)
	}
	e.SetText("")
	if got, _ := s.Get(); got != "" {
		t.Fatal(got)
	}
	n := binding.NewInt()
	a, b := entry.NewInt(n), entry.NewInt(n)
	a.SetText("+12")
	if b.Text != "12" || a.Text != "+12" {
		t.Fatal(a.Text, b.Text)
	}
	b.Unbind()
	_ = n.Set(34)
	b.SetText("-")
	b.Revert()
	if a.Text != "34" || b.Text != "12" {
		t.Fatal(a.Text, b.Text)
	}
}

func TestExtraBindingRejected(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("multiple bindings silently accepted")
		}
	}()
	entry.NewInt(binding.NewInt(), binding.NewInt())
}

func TestMissingFloatAndPlot(t *testing.T) {
	v := binding.NewFloat()
	_ = v.Set(math.NaN())
	e := entry.NewFloat(v)
	src := plot.Cells(v)
	if e.Text != "" {
		t.Fatal(e.Text)
	}
	e.SetText("0")
	values, err := src.Get()
	if err != nil || values[0] != 0 {
		t.Fatal(values, err)
	}
	e.SetText("")
	if got, _ := v.Get(); got != 0 {
		t.Fatal("deleting wrote a value")
	}
	e.Revert()
	if e.Text != "0" {
		t.Fatal(e.Text)
	}
	grid := newGrid(t, 1, 1, e)
	if err := grid.SetColumn(0, math.NaN()); err != nil {
		t.Fatal(err)
	}
	values, _ = src.Get()
	if !math.IsNaN(values[0]) || e.Text != "" {
		t.Fatal(values, e.Text)
	}
}

func TestClickSelectsAndTypingReplaces(t *testing.T) {
	e := entry.NewInt()
	e.SetText("12345")
	c := window(t, e)
	click := &desktop.MouseEvent{Button: desktop.MouseButtonPrimary}
	e.MouseDown(click)
	e.MouseUp(click)
	if c.Focused() != e || e.SelectedText() != "12345" {
		t.Fatal("first click must select all")
	}
	e.TypedRune('.')
	e.TypedRune('8')
	if e.Text != "8" {
		t.Fatal(e.Text)
	}
	e.MouseDown(click)
	e.MouseUp(click)
	if e.SelectedText() != "" {
		t.Fatal("second click must position caret")
	}
}

func newGrid(t *testing.T, rows, cols int, fields ...entry.Field) *entry.Grid {
	t.Helper()
	g, err := entry.NewGrid(rows, cols, fields...)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestGridAddresses(t *testing.T) {
	e := entry.NewString()
	var missing *entry.Entry
	for _, fields := range [][]entry.Field{{e}, {e, nil}, {e, missing}, {e, e}} {
		if _, err := entry.NewGrid(1, 2, fields...); err == nil {
			t.Fatal("invalid grid")
		}
	}
	if _, err := entry.NewGrid(0, 0); err == nil {
		t.Fatal("empty grid")
	}
	fields := make([]entry.Field, 55)
	view := container.NewGridWithColumns(11)
	for i := range fields {
		fields[i] = entry.NewString()
		view.Add(fields[i])
	}
	g := newGrid(t, 5, 11, fields...)
	button := widget.NewButton("ok", nil)
	c := window(t, view, button)
	if _, _, ok := g.Current(); ok {
		t.Fatal("current before focus")
	}
	if g.Rows() != 5 || g.Cols() != 11 || g.At(2, 4) != fields[26] || g.At(0, 11) != nil {
		t.Fatal("geometry")
	}
	if err := g.FocusIndex(26); err != nil {
		t.Fatal(err)
	}
	if r, col, ok := g.Focused(); !ok || r != 2 || col != 4 {
		t.Fatal(r, col, ok)
	}
	if g.Focus(0, 11) == nil || g.FocusIndex(-1) == nil || g.FocusIndex(55) == nil {
		t.Fatal("bounds")
	}
	c.Focus(button)
	if _, _, ok := g.Focused(); ok {
		t.Fatal("focus outside grid")
	}
	if idx, ok := g.Index(); !ok || idx != 26 {
		t.Fatal(idx, ok)
	}
}

func TestGridFocusListeners(t *testing.T) {
	e := entry.NewString()
	g := newGrid(t, 1, 1, e)
	c := window(t, e)
	changes := 0
	g.OnFocusChanged = func(int, int) { changes++ }
	var states []bool
	stop := g.AddFocusListener(func() {
		_, _, ok := g.Focused()
		states = append(states, ok)
	})
	other := 0
	remove := g.AddFocusListener(func() { other++ })
	c.Focus(e)
	remove()
	c.Unfocus()
	c.Focus(e)
	stop()
	c.Unfocus()
	if changes != 1 || other != 1 || len(states) != 3 || !states[0] || states[1] || !states[2] {
		t.Fatalf("logical changes=%d, listener states=%v, other calls=%d", changes, states, other)
	}
}

func TestTabOrderAndSelection(t *testing.T) {
	a, b, d, e := entry.NewInt(), entry.NewInt(), entry.NewInt(), entry.NewInt()
	g := newGrid(t, 2, 2, a, b, d, e)
	_ = g.SetColumn(0, 1, 3)
	_ = g.SetColumn(1, 2, 4)
	end := widget.NewButton("end", nil)
	c := window(t, a, b, d, e, end)
	if err := g.Focus(0, 0); err != nil {
		t.Fatal(err)
	}
	tab(c, false)
	if c.Focused() != b || b.SelectedText() != "2" {
		t.Fatal("row order")
	}
	b.TypedRune('7')
	if b.Text != "7" {
		t.Fatal(b.Text)
	}
	g.SetTabOrder(entry.ByColumn)
	tab(c, true)
	if c.Focused() != d {
		t.Fatal("reverse column order")
	}
	d.SetText("-")
	if g.Focus(0, 1) == nil || c.Focused() != d {
		t.Fatal("left invalid cell")
	}
	d.Revert()
	b.Hide()
	if g.Focus(0, 1) == nil {
		t.Fatal("hidden cell")
	}
	tab(c, false)
	if c.Focused() != e {
		t.Fatal("skip hidden")
	}
	tab(c, false)
	if c.Focused() != end {
		t.Fatal("outer boundary")
	}
	d.Disable()
	if err := g.Focus(0, 0); err != nil {
		t.Fatal(err)
	}
	tab(c, false)
	if c.Focused() != e {
		t.Fatal("skip disabled")
	}
}

func TestColumnValidation(t *testing.T) {
	n := binding.NewFloat()
	a, b, d, e := entry.NewFloat(n), entry.NewInt(), entry.NewString(), entry.NewIPv4()
	d.Validator = func(s string) error {
		if s == "bad" {
			return errors.New("bad")
		}
		return nil
	}
	g := newGrid(t, 4, 1, a, b, d, e)
	if err := g.SetColumn(0, 1, 2, "ok", "10.0.0.1"); err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]any{{3, 4}, {3, 2.0, nil, nil}, {3, 4, "bad", nil}, {3, nil, nil, "10.0.0.256"}, {math.Inf(1), nil, nil, nil}} {
		if g.SetColumn(0, bad...) == nil {
			t.Fatal("accepted", bad)
		}
		if v, _ := n.Get(); v != 1 || b.Text != "2" || d.Text != "ok" || e.Text() != "10.0.0.1" {
			t.Fatal("partial write on invalid column")
		}
	}
	if g.SetColumn(1, nil, nil, nil, nil) == nil {
		t.Fatal("invalid column")
	}
	b.SetText("-")
	if err := g.SetColumn(0, 0, nil, "", nil); err != nil || b.Text != "-" || a.Text != "0" || d.Text != "" {
		t.Fatal(err)
	}
}

type brokenInt struct {
	binding.Int
	err error
}

func (b brokenInt) Set(int) error { return b.err }

func TestBindingFailure(t *testing.T) {
	fail := errors.New("write failed")
	a, b := entry.NewInt(), entry.NewInt(brokenInt{binding.NewInt(), fail})
	g := newGrid(t, 2, 1, a, b)
	if err := g.SetColumn(0, 1, 2); !errors.Is(err, fail) || a.Text != "1" || b.Text != "0" {
		t.Fatal(err, a.Text, b.Text)
	}
}

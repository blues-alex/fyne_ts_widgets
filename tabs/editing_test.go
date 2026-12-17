package tabs_test

import (
	"errors"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/driver/desktop"
	"github.com/blues-alex/fyne_ts_widgets/entry"
	"github.com/blues-alex/fyne_ts_widgets/plot"
	"github.com/blues-alex/fyne_ts_widgets/tabs"
)

func TestDraftPerPageWithExternalUpdate(t *testing.T) {
	a, b := row(t, 1, 2), row(t, 8, 9)
	x := &tabs.TabItem{Text: "A", Data: tabs.FloatRows(a)}
	y := &tabs.TabItem{Text: "B", Data: tabs.FloatRows(b)}
	first, last := entry.NewFloat(), entry.NewFloat()
	g, err := entry.NewGrid(1, 2, first, last)
	must(t, err)
	chart := plot.New()
	p, c := shared(t, g, chart, x, y)
	if c.Focused() != first || first.SelectedText() != "1" {
		t.Fatal("first page did not select (0,0) on show")
	}
	first.TypedRune('-')
	c.Focus(last) // Leave an unfinished value in a second, unfocused editor.
	for _, r := range "12," {
		last.TypedRune(r)
	}
	checkValue(t, a[1], 12)
	must(t, p.SelectIndex(1))
	if c.Focused() != first || first.SelectedText() != "8" || last.Text != "9" {
		t.Fatal("first visit to B inherited editing state from A")
	}
	first.TypedShortcut(&fyne.ShortcutUndo{})
	if first.Text != "8" {
		t.Fatal("Undo on B reached A")
	}
	first.TypedShortcut(&fyne.ShortcutSelectAll{})
	first.TypedRune('+')
	must(t, a[1].Set(15))
	must(t, p.Select(x))
	if first.Text != "-" || last.Text != "12," || last.CursorColumn != 3 || last.SelectedText() != "" || c.Focused() != last {
		t.Fatalf("restored A: %q %q, caret %d, selection %q", first.Text, last.Text, last.CursorColumn, last.SelectedText())
	}
	checkValue(t, a[0], 1)
	checkValue(t, a[1], 15)
	checkPlot(t, chart, plot.Style{}, x.Data.Series...)
	last.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if last.Text != "15" {
		t.Fatalf("Esc restored %q instead of current binding", last.Text)
	}
	must(t, p.Select(y))
	if c.Focused() != first || first.Text != "+" || first.CursorColumn != 1 {
		t.Fatal("lost B's independent draft")
	}
	first.TypedRune('7')
	checkValue(t, b[0], 7)
	checkValue(t, a[0], 1)
}

func TestSelectionTracksItemAcrossReorderAndDisable(t *testing.T) {
	x := &tabs.TabItem{Text: "A", Data: tabs.FloatRows(row(t, 12345))}
	y := &tabs.TabItem{Text: "B", Data: tabs.FloatRows(row(t, 6))}
	e := entry.NewFloat()
	g, err := entry.NewGrid(1, 1, e)
	must(t, err)
	p, c := shared(t, g, nil, x, y)
	e.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEnd})
	shift := &fyne.KeyEvent{Name: desktop.KeyShiftLeft}
	e.KeyDown(shift)
	for range 2 {
		e.TypedKey(&fyne.KeyEvent{Name: fyne.KeyLeft})
	}
	e.KeyUp(shift)
	check := func() {
		t.Helper()
		if c.Focused() != e || e.SelectedText() != "45" || e.CursorColumn != 3 {
			t.Fatalf("selection %q, caret %d", e.SelectedText(), e.CursorColumn)
		}
	}
	check()
	p.SetTabLocation(container.TabLocationTrailing)
	must(t, p.SetColor(0, tabs.Hex("#23456780")))
	p.Resize(p.MinSize().AddWidthHeight(150, 120))
	must(t, p.Select(x))
	check()
	must(t, p.DisableItem(x))
	selected(t, p, 1, y)
	x.Text = "Renamed"
	p.Refresh()
	must(t, p.SetItems([]*tabs.TabItem{y, x}))
	must(t, p.EnableItem(x))
	must(t, p.Select(x))
	selected(t, p, 1, x)
	check()
	must(t, p.Select(y))
	must(t, x.Data.Cells[0][0].(binding.Float).Set(3))
	must(t, p.Select(x))
	if e.Text != "3" || e.CursorColumn != 1 || e.SelectedText() != "" {
		t.Fatalf("selection not clamped to shorter text %q", e.Text)
	}
}

func TestMixedGridPreservesOctetValidatorAndTabOrder(t *testing.T) {
	item := func(name, addr string) *tabs.TabItem {
		ip, label := binding.NewString(), binding.NewString()
		must(t, ip.Set(addr))
		must(t, label.Set(name))
		return &tabs.TabItem{Text: name, Data: &tabs.Data{Cells: [][]binding.DataItem{
			{ip, binding.NewFloat()}, {binding.NewInt(), label},
		}}}
	}
	a, b := item("A", "10.20.30.40"), item("B", "192.168.0.1")
	ip, count, label := entry.NewIPv4(), entry.NewInt(), entry.NewString()
	count.Validator = func(s string) error {
		if s == "13" {
			return errors.New("reserved")
		}
		return nil
	}
	g, err := entry.NewGrid(2, 2, ip, entry.NewFloat(), count, label)
	must(t, err)
	g.SetTabOrder(entry.ByColumn)
	p, c := shared(t, g, nil, a, b)
	tab := func() { c.Focused().TypedKey(&fyne.KeyEvent{Name: fyne.KeyTab}) }
	tab()
	second := c.Focused()
	must(t, p.Select(b))
	if ip.Text() != "192.168.0.1" || label.Text != "B" || c.Focused() == second {
		t.Fatal("failed to load mixed data and focus first octet of B")
	}
	must(t, p.Select(a))
	if c.Focused() != second || ip.Text() != "10.20.30.40" || label.Text != "A" {
		t.Fatal("lost original octet or mixed bindings")
	}
	second.TypedRune('7')
	if got, err := a.Data.Cells[0][0].(binding.String).Get(); err != nil || got != "10.7.30.40" {
		t.Fatalf("edited address = %q, err %v", got, err)
	}
	for range 3 {
		tab()
	}
	if c.Focused() != count || g.SetColumn(0, nil, 13) == nil {
		t.Fatal("lost ByColumn order or validator")
	}
	must(t, g.SetColumn(0, nil, 14))
	if got, err := a.Data.Cells[1][0].(binding.Int).Get(); err != nil || got != 14 {
		t.Fatalf("edited count = %d, err %v", got, err)
	}
}

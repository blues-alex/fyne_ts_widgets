package table_test

import (
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/blues-alex/fyne_ts_widgets/table"
)

func TestCornerNeedsBothHeaders(t *testing.T) {
	v := table.New(grid(t, 1, 1))
	w := window(t, v)
	bare := v.MinSize()
	check := widget.NewCheck("Auto", nil)
	v.SetCorner(check)
	visible := func(want bool) {
		t.Helper()
		w.Resize(v.MinSize())
		if strings.Contains(test.RenderToMarkup(w.Canvas()), "Auto") != want {
			t.Fatalf("expected corner visible = %t", want)
		}
	}
	visible(false)
	if v.MinSize() != bare {
		t.Fatal("hidden corner reserved space")
	}
	must(t, v.SetRowLabels("R"))
	visible(false)
	must(t, v.SetColumnLabels("C"))
	visible(true)
	test.TapCanvas(w.Canvas(), pos(check).AddXY(check.MinSize().Width/2, check.Size().Height/2))
	if !check.Checked {
		t.Fatal("checkbox did not receive tap")
	}
	must(t, v.SetRowLabels())
	visible(false)
	must(t, v.SetRowLabels("R"))
	visible(true)
	test.TapCanvas(w.Canvas(), pos(check).AddXY(check.MinSize().Width/2, check.Size().Height/2))
	if check.Checked {
		t.Fatal("restored corner did not reuse original checkbox")
	}
}

func TestReplaceAndRemoveCorner(t *testing.T) {
	g := grid(t, 1, 1)
	v := table.New(g)
	must(t, v.SetRowLabels("R"))
	must(t, v.SetColumnLabels("C"))
	w := window(t, v)
	bare, field := v.MinSize(), g.At(0, 0).Size()
	large := canvas.NewRectangle(nil)
	large.SetMinSize(fyne.NewSize(240, 110))
	v.SetCorner(large)
	w.Resize(v.MinSize())
	if large.Size().Width < 240 || large.Size().Height < 110 ||
		right(large) > pos(v.ColumnLabels[0]).X || bottom(large) > pos(v.RowLabels[0]).Y {
		t.Fatalf("corner too small or overlaps a label: %v at %v", large.Size(), pos(large))
	}
	near(t, "label column", v.RowLabels[0].Size().Width, 240)
	near(t, "header row", v.ColumnLabels[0].Size().Height, 110)
	if g.At(0, 0).Size() != field {
		t.Fatal("corner changed field minimum")
	}

	clicks := 0
	button := widget.NewButton("Reset", func() { clicks++ })
	v.SetCorner(container.NewHBox(widget.NewLabel("Mode"), button))
	w.Resize(v.MinSize())
	if v.MinSize().Height >= 110 {
		t.Fatal("replaced corner still affects height")
	}
	point := center(button)
	test.TapCanvas(w.Canvas(), point)
	if _, ok := g.Index(); ok || clicks != 1 {
		t.Fatal("corner action lost or counted as grid focus")
	}
	v.SetCorner(nil)
	test.TapCanvas(w.Canvas(), point)
	if v.MinSize() != bare || clicks != 1 {
		t.Fatal("removed corner still participates in layout or input")
	}
}

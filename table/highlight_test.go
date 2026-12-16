package table_test

import (
	"image"
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/blues-alex/fyne_ts_widgets/entry"
	"github.com/blues-alex/fyne_ts_widgets/table"
)

// Measure the painted background rather than relying on a particular renderer
// tree. The most frequent interior color excludes text, cursor and icons.
func background(img image.Image, obj fyne.CanvasObject) color.RGBA {
	p := pos(obj)
	bounds := image.Rect(int(p.X), int(p.Y), int(right(obj)), int(bottom(obj))).Inset(4).Intersect(img.Bounds())
	counts := make(map[color.RGBA]int)
	var mode color.RGBA
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			pixel := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
			counts[pixel]++
			if counts[pixel] > counts[mode] {
				mode = pixel
			}
		}
	}
	return mode
}

// Capture the unhighlighted colors of this particular window. A negative
// coordinate means no highlight on that axis. Fyne owns the active editor's
// selection and focus visuals, so check both arms outside their intersection.
func highlightCheck(t *testing.T, c fyne.Canvas, v *table.Table, g *entry.Grid) func(int, int) {
	t.Helper()
	plain := c.Capture()
	return func(row, col int) {
		t.Helper()
		img := c.Capture()
		check := func(o fyne.CanvasObject, want bool) {
			t.Helper()
			before, after := background(plain, o), background(img, o)
			if before.A == 0 || after.A == 0 || (before != after) != want {
				t.Fatalf("highlight (%d,%d), %T at %v: background %v -> %v, want changed=%t", row, col, o, pos(o), before, after, want)
			}
		}
		for r, label := range v.RowLabels {
			check(label, r == row)
		}
		for k, label := range v.ColumnLabels {
			check(label, k == col)
		}
		for r := range g.Rows() {
			for k := range g.Cols() {
				if r != row || k != col {
					check(g.At(r, k), r == row || k == col)
				}
			}
		}
	}
}

func labeled(t *testing.T, g *entry.Grid) *table.Table {
	t.Helper()
	v := table.New(g)
	must(t, v.SetRowLabels("X", "Y"))
	must(t, v.SetColumnLabels("A", "B"))
	return v
}

func TestCrosshairFollowsActualFocus(t *testing.T) {
	g := grid(t, 2, 2)
	v := labeled(t, g)
	c := window(t, v).Canvas()
	changed := 0
	g.OnFocusChanged = func(int, int) { changed++ }
	check := highlightCheck(t, c, v, g)
	test.MoveMouse(c, center(g.At(1, 1)))
	test.TapCanvas(c, center(v.RowLabels[0]))
	test.TapCanvas(c, center(v.ColumnLabels[1]))
	check(-1, -1)
	if _, ok := g.Index(); ok {
		t.Fatal("hover or header tap selected a cell")
	}
	e := g.At(0, 0).(*entry.Entry)
	e.SetText("42")
	click := &desktop.MouseEvent{Button: desktop.MouseButtonPrimary}
	e.MouseDown(click)
	e.MouseUp(click)
	check(0, 0)
	test.MoveMouse(c, center(g.At(1, 0)))
	check(0, 0)
	c.Unfocus()
	check(-1, -1)
	must(t, g.Focus(0, 0)) // Current has not changed, but Focused has.
	check(0, 0)
	e.TypedKey(&fyne.KeyEvent{Name: fyne.KeyTab})
	check(0, 1)
	if changed != 2 {
		t.Fatalf("got %d application callbacks, want 2", changed)
	}
}

func TestIPv4Crosshair(t *testing.T) {
	ip := entry.NewIPv4()
	must(t, ip.SetText("10.20.30.40"))
	g := grid(t, 2, 2, ip, entry.NewString(), entry.NewFloat(), entry.NewFloat())
	v := labeled(t, g)
	c := window(t, v).Canvas()
	check := highlightCheck(t, c, v, g)
	must(t, g.Focus(0, 0))
	for range 4 {
		check(0, 0)
		c.Focused().TypedKey(&fyne.KeyEvent{Name: fyne.KeyTab})
	}
	check(0, 1)
	if c.Focused() != g.At(0, 1).(*entry.Entry) {
		t.Fatal("did not leave IPv4 as a single logical cell")
	}
}

func TestProgrammaticHighlight(t *testing.T) {
	data := binding.NewFloat()
	e := entry.NewFloat(data)
	g := grid(t, 2, 2, e, entry.NewFloat(), entry.NewFloat(), entry.NewFloat())
	v := labeled(t, g)
	c := window(t, v).Canvas()
	check := highlightCheck(t, c, v, g)
	must(t, v.HighlightColumn(1))
	check(-1, 1)
	must(t, g.SetColumn(1, 3.25, 4))
	must(t, data.Set(12.5))
	check(-1, 1)
	must(t, g.Focus(0, 0))
	check(-1, 1)
	caret := e.CursorColumn
	must(t, v.HighlightRow(1))
	check(1, -1)
	for _, i := range []int{-1, 2} {
		if v.HighlightRow(i) == nil || v.HighlightColumn(i) == nil {
			t.Fatalf("accepted index %d", i)
		}
		check(1, -1)
	}
	v.FollowFocus()
	check(0, 0)
	if c.Focused() != e || e.Text != "12.5" || e.SelectedText() != e.Text || e.CursorColumn != caret {
		t.Fatal("highlight command disturbed editing")
	}
	v.ClearHighlight()
	check(-1, -1)
	must(t, g.Focus(1, 1))
	check(-1, -1)
	c.Unfocus()
	v.FollowFocus()
	check(-1, -1)
	must(t, g.Focus(0, 1))
	check(0, 1)
}

func TestCornerModeSwitch(t *testing.T) {
	g := grid(t, 2, 2)
	v := labeled(t, g)
	auto := widget.NewCheck("Авто", func(on bool) {
		if on {
			must(t, v.HighlightColumn(0))
		} else {
			v.FollowFocus()
		}
	})
	v.SetCorner(auto)
	c := window(t, v).Canvas()
	check := highlightCheck(t, c, v, g)
	must(t, g.Focus(1, 1))
	check(1, 1)
	test.TapCanvas(c, center(auto))
	check(-1, 0)
	if c.Focused() != auto || !auto.Checked {
		t.Fatal("corner checkbox lost focus or state")
	}
	test.TapCanvas(c, center(auto))
	check(-1, -1)
	must(t, g.Focus(1, 1))
	check(1, 1)
}

func TestHighlightWithoutLabels(t *testing.T) {
	g := grid(t, 2, 3)
	v := table.New(g)
	c := window(t, v).Canvas()
	check := highlightCheck(t, c, v, g)
	must(t, v.HighlightColumn(2))
	check(-1, 2)
	if v.HighlightRow(2) == nil {
		t.Fatal("column index accepted as row index")
	}
	check(-1, 2)
	must(t, v.HighlightRow(0))
	check(0, -1)
	v.FollowFocus()
	must(t, g.Focus(1, 2))
	check(1, 2)
}

func TestHighlightColors(t *testing.T) {
	g := grid(t, 2, 2)
	v := labeled(t, g)
	c := window(t, v).Canvas()
	plain := c.Capture()
	must(t, g.Focus(0, 0))
	v.SetStyle(table.Style{
		RowHighlight:         color.NRGBA{R: 255, A: 128},
		ColumnHighlight:      color.NRGBA{B: 255, A: 128},
		RowLabelHighlight:    color.NRGBA{G: 255, A: 192},
		ColumnLabelHighlight: color.NRGBA{R: 255, B: 255, A: 192},
	})
	img := c.Capture()
	r, b := background(img, g.At(0, 1)), background(img, g.At(1, 0))
	green, purple := background(img, v.RowLabels[0]), background(img, v.ColumnLabels[0])
	if r.R <= r.G || r.R <= r.B || r.R == 255 || b.B <= b.G || b.B <= b.R || b.B == 255 ||
		green.G <= green.R || green.G <= green.B || purple.R <= purple.G || purple.B <= purple.G {
		t.Fatalf("unexpected highlight colors: row=%v column=%v labels=%v,%v", r, b, green, purple)
	}
	v.SetStyle(table.Style{})
	defaults := c.Capture()
	for _, o := range []fyne.CanvasObject{g.At(0, 1), g.At(1, 0), v.RowLabels[0], v.ColumnLabels[0]} {
		if got := background(defaults, o); got == background(plain, o) || got == background(img, o) {
			t.Fatalf("theme highlight not restored at %v", pos(o))
		}
	}
}

func TestHighlightPreservesValidationIndicator(t *testing.T) {
	g := grid(t, 1, 2)
	v := table.New(g)
	c := window(t, v).Canvas()
	must(t, g.Focus(0, 0))
	e := g.At(0, 0).(*entry.Entry)
	e.TypedRune('-')
	e.TypedKey(&fyne.KeyEvent{Name: fyne.KeyTab})
	if c.Focused() != e || e.Text != "-" {
		t.Fatal("invalid draft lost focus")
	}
	must(t, v.HighlightRow(0))
	img := c.Capture()
	want := color.RGBAModel.Convert(theme.Color(theme.ColorNameError))
	// Look for a visible stretch of error outline, not the validation icon.
	x0, y0 := c.PixelCoordinateForPosition(pos(e))
	count := 0
	for y := y0; y < y0+4; y++ {
		for x := x0 + 4; x < x0+int(e.Size().Width)-4; x++ {
			if color.RGBAModel.Convert(img.At(x, y)) == want {
				count++
			}
		}
	}
	if count < int(e.Size().Width)/2 {
		t.Fatalf("highlight obscured validation outline: %d error pixels", count)
	}
}

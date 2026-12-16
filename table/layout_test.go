package table_test

import (
	"math"
	"regexp"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"github.com/blues-alex/fyne_ts_widgets/entry"
	"github.com/blues-alex/fyne_ts_widgets/table"
)

func near(t *testing.T, what string, got, want float32) {
	t.Helper()
	if !(math.Abs(float64(got-want)) <= 0.5) {
		t.Fatalf("%s: got %.2f, want %.2f", what, got, want)
	}
}

func right(o fyne.CanvasObject) float32  { return pos(o).X + o.Size().Width }
func bottom(o fyne.CanvasObject) float32 { return pos(o).Y + o.Size().Height }

func TestMinimumAndSpacing5x11(t *testing.T) {
	g := grid(t, 5, 11)
	v := table.New(g)
	must(t, v.SetRowLabels("U", "I", "P", "T", "R"))
	must(t, v.SetColumnLabels("0", "1", "2", "3", "4", "5", "6", "7", "8", "9", "10"))
	parent := container.NewStack(v)
	w := window(t, parent)
	minimum := v.MinSize()
	if len(v.RowLabels) != 5 || len(v.ColumnLabels) != 11 {
		t.Fatal("expected 5 row and 11 column labels")
	}
	if parent.MinSize() != minimum || w.Canvas().Size() != minimum {
		t.Fatal("minimum not propagated to parent")
	}
	width := func(s string) float32 { return fyne.MeasureText(s, theme.TextSize(), fyne.TextStyle{}).Width }
	gap := max(theme.Padding(), width("0"))
	// Leave room for the validation icon as well as the actual digits.
	minWidth := max(width("100.0"), width("100,0")) + 2*theme.InnerPadding() + theme.IconInlineSize()
	for r, label := range v.RowLabels {
		for c, heading := range v.ColumnLabels {
			cell := g.At(r, c)
			if cell.Size().Width < max(minWidth, cell.MinSize().Width) || cell.Size().Height < cell.MinSize().Height {
				t.Fatalf("(%d,%d) too small: %v, need width >= %.2f", r, c, cell.Size(), minWidth)
			}
			near(t, "heading x", pos(heading).X, pos(cell).X)
			near(t, "heading width", heading.Size().Width, cell.Size().Width)
			near(t, "label y", pos(label).Y, pos(cell).Y)
			near(t, "label height", label.Size().Height, cell.Size().Height)
			left, top := right(label), bottom(heading)
			if c > 0 {
				left = right(g.At(r, c-1))
			}
			if r > 0 {
				top = bottom(g.At(r-1, c))
			}
			if pos(cell).X-left < gap-0.01 || pos(cell).Y-top < gap-0.01 {
				t.Fatalf("(%d,%d): gaps %.2f, %.2f, need >= %.2f", r, c, pos(cell).X-left, pos(cell).Y-top, gap)
			}
		}
	}
	near(t, "right edge", right(g.At(4, 10)), minimum.Width)
	near(t, "bottom edge", bottom(g.At(4, 10)), minimum.Height)
}

func TestIndependentMinimaAndEqualSurplus(t *testing.T) {
	ip := entry.NewIPv4()
	g := grid(t, 2, 3, entry.NewFloat(), entry.NewString(), entry.NewInt(),
		entry.NewFloat(), ip, entry.NewFloat())
	v := table.New(g)
	must(t, v.SetRowLabels("A", "B\nC\nD"))
	w := window(t, v)
	base := v.MinSize()
	if ip.Size().Width <= g.At(0, 0).Size().Width || ip.Size().Width < ip.MinSize().Width {
		t.Fatal("IPv4 must widen only its own column")
	}
	near(t, "same column", g.At(0, 1).Size().Width, ip.Size().Width)
	if g.At(0, 0).Size().Height >= g.At(1, 0).Size().Height || g.At(1, 0).Size().Height < v.RowLabels[1].MinSize().Height {
		t.Fatal("tall row label must increase only its own row height")
	}
	objects := []fyne.CanvasObject{v.RowLabels[0], g.At(0, 0), ip, g.At(1, 2)}
	var sizes []fyne.Size
	for _, o := range objects {
		sizes = append(sizes, o.Size())
	}
	w.Resize(base.AddWidthHeight(120, 50))
	for i, o := range objects {
		near(t, "extra width", o.Size().Width-sizes[i].Width, 30)
		near(t, "extra height", o.Size().Height-sizes[i].Height, 25)
	}
	if v.MinSize() != base {
		t.Fatal("extra space changed minimum")
	}
	w.Resize(base)
	for i, o := range objects {
		if o.Size() != sizes[i] {
			t.Fatalf("size drift after resize: %v -> %v", sizes[i], o.Size())
		}
	}
}

func TestHeadingReflow(t *testing.T) {
	for _, tc := range []struct{ name, text string }{
		{"words", "Среднее значение за весь период"},
		{"longWord", strings.Repeat("Ж", 24)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := grid(t, 2, 2)
			v := table.New(g)
			must(t, v.SetColumnLabels("A", "B"))
			short := v.MinSize()
			must(t, v.SetColumnLabels(tc.text, "B"))
			w := window(t, v)
			minSize := v.MinSize()
			near(t, "heading must not widen column", minSize.Width, short.Width)
			if minSize.Height <= short.Height {
				t.Fatal("no room for wrapped heading")
			}
			h := v.ColumnLabels[0].Size().Height
			near(t, "common heading height", v.ColumnLabels[1].Size().Height, h)
			first := g.At(0, 0).Size().Height
			w.Resize(minSize.AddWidthHeight(1000, 0))
			released := h - v.ColumnLabels[0].Size().Height
			near(t, "single-line heading at full width", released, minSize.Height-short.Height)
			for r := range 2 {
				near(t, "redistributed height", g.At(r, 0).Size().Height-first, released/2)
			}
			if v.MinSize() != minSize {
				t.Fatal("MinSize depends on current width")
			}
			w.Resize(minSize)
			near(t, "wrapped again", v.ColumnLabels[0].Size().Height, h)
		})
	}
}

func TestRenderedHeadingLines(t *testing.T) {
	// This table has a single heading and an empty field. Inspect the lines
	// Fyne actually paints: growing the header while clipping text isn't enough.
	v := table.New(grid(t, 1, 1))
	must(t, v.SetColumnLabels("Сила тока за час"))
	w := window(t, v)
	text := regexp.MustCompile(`<text[^>]*>([^<]+)</text>`)
	lines := func() []string {
		var result []string
		for _, m := range text.FindAllStringSubmatch(test.RenderToMarkup(w.Canvas()), -1) {
			if s := strings.TrimSpace(m[1]); s != "" {
				result = append(result, s)
			}
		}
		return result
	}
	if got := lines(); len(got) < 2 || strings.Join(got, " ") != "Сила тока за час" {
		t.Fatalf("expected whole words on multiple lines, got %q", got)
	}
	word := strings.Repeat("Ж", 24)
	must(t, v.SetColumnLabels(word))
	w.Resize(v.MinSize())
	if got := lines(); len(got) < 2 || strings.Join(got, "") != word {
		t.Fatalf("long word clipped instead of wrapped: %q", got)
	}
}

func TestExplicitHeadingBreak(t *testing.T) {
	v := table.New(grid(t, 1, 1))
	must(t, v.SetColumnLabels("A"))
	w := window(t, v)
	one := v.ColumnLabels[0].Size().Height
	must(t, v.SetColumnLabels("A\nB"))
	w.Resize(v.MinSize().AddWidthHeight(500, 0))
	if v.ColumnLabels[0].Size().Height <= one {
		t.Fatal("explicit line break disappeared")
	}
}

func TestThemeChangeUpdatesMinimum(t *testing.T) {
	old := fyne.CurrentApp().Settings().Theme()
	t.Cleanup(func() { test.ApplyTheme(t, old) })
	g := grid(t, 1, 2)
	v := table.New(g)
	w := window(t, container.NewStack(v))
	before := w.Content().MinSize()
	test.ApplyTheme(t, test.NewTheme()) // larger text and padding
	after := w.Content().MinSize()
	if after.Width <= before.Width || after.Height <= before.Height {
		t.Fatalf("minimum did not grow with theme: %v -> %v", before, after)
	}
	w.Resize(after)
	if pos(g.At(0, 1)).X-right(g.At(0, 0)) < theme.Padding()-0.01 {
		t.Fatal("old spacing after theme change")
	}
}

func TestThemeChangeDuringEdit(t *testing.T) {
	old := fyne.CurrentApp().Settings().Theme()
	t.Cleanup(func() { test.ApplyTheme(t, old) })
	g := grid(t, 2, 2)
	v := labeled(t, g)
	v.ColumnLabels[0].SetText("Среднее значение за весь период")
	v.Refresh()
	w := window(t, v)
	e := g.At(0, 0).(*entry.Entry)
	e.SetText("42")
	must(t, g.Focus(0, 0))
	test.ApplyTheme(t, test.NewTheme())
	w.Resize(v.MinSize())
	near(t, "last row after theme change", bottom(g.At(1, 0)), v.MinSize().Height)
	if w.Canvas().Focused() != e || e.SelectedText() != "42" {
		t.Fatal("theme change interrupted editing")
	}
	img := w.Canvas().Capture()
	for _, o := range []fyne.CanvasObject{g.At(0, 1), g.At(1, 0), v.RowLabels[0], v.ColumnLabels[0]} {
		if got := background(img, o); got.G <= got.B || got.G == 0 {
			t.Fatalf("missing new theme's green tint at %v: %v", pos(o), got)
		}
	}
}

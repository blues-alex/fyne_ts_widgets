package tabs_test

import (
	"image"
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/blues-alex/fyne_ts_widgets/entry"
	"github.com/blues-alex/fyne_ts_widgets/tabs"
)

func TestDynamicTabs(t *testing.T) {
	p, err := tabs.New()
	must(t, err)
	window(t, p)
	selected(t, p, -1, nil)
	a := &tabs.TabItem{Text: "A", Content: widget.NewLabel("first")}
	b := &tabs.TabItem{Text: "B", Content: widget.NewLabel("second")}
	c := &tabs.TabItem{Text: "C", Content: widget.NewLabel("third")}
	for _, item := range []*tabs.TabItem{a, b, c} {
		must(t, p.Append(item))
	}
	selected(t, p, 0, a)
	must(t, p.DisableIndex(1))
	if !b.Disabled() || p.SelectIndex(1) == nil || p.Select(b) == nil {
		t.Fatal("disabled page was selectable")
	}
	selected(t, p, 0, a)
	must(t, p.EnableIndex(1))
	must(t, p.Select(b))
	must(t, p.Remove(b))
	selected(t, p, 1, c)
	must(t, p.RemoveIndex(1))
	selected(t, p, 0, a)
	must(t, p.DisableItem(a))
	selected(t, p, -1, nil)
	must(t, p.EnableItem(a))
	selected(t, p, 0, a)
	must(t, p.SetItems(nil))
	selected(t, p, -1, nil)
}

func TestSharedDataValidation(t *testing.T) {
	good := &tabs.TabItem{Text: "A", Data: tabs.FloatRows(row(t, 1, 2))}
	bad := []*tabs.Data{
		tabs.FloatRows(row(t, 1)),
		tabs.FloatRows(row(t, 1, 2), row(t, 3, 4)),
		{Cells: [][]binding.DataItem{{binding.NewFloat(), binding.NewInt()}}},
		{Cells: [][]binding.DataItem{{binding.NewFloat(), nil}}},
	}
	for i, data := range bad {
		e := entry.NewFloat()
		g, err := entry.NewGrid(1, 2, e, entry.NewFloat())
		must(t, err)
		item := &tabs.TabItem{Text: "invalid", Data: data}
		if _, err := tabs.NewShared(container.NewStack(e, g.At(0, 1)), g, nil, good, item); err == nil {
			t.Fatalf("NewShared accepted invalid matrix %d on an inactive page", i)
		}
		p, _ := shared(t, g, nil, good)
		if p.Append(item) == nil || p.SetItems([]*tabs.TabItem{item}) == nil {
			t.Fatalf("accepted invalid matrix %d after construction", i)
		}
		selected(t, p, 0, good)
		if len(p.Items) != 1 || e.Text != "1" {
			t.Fatal("failed validation mutated existing pages")
		}
	}
}

func TestHex(t *testing.T) {
	for input, want := range map[string]color.NRGBA{
		"#1234ab":   {R: 18, G: 52, B: 171, A: 255},
		"1234AB80":  {R: 18, G: 52, B: 171, A: 128},
		"#ff000000": {R: 255},
	} {
		got, err := tabs.ParseHex(input)
		must(t, err)
		if got != want || tabs.Hex(input) != want {
			t.Fatalf("%q: got %v, want %v", input, got, want)
		}
	}
	for _, input := range []string{"", "#xyz", "12345", "#1234567", "FF00ZZ"} {
		if _, err := tabs.ParseHex(input); err == nil {
			t.Fatalf("accepted %q", input)
		}
	}
	defer func() {
		if recover() == nil {
			t.Error("Hex did not panic on malformed constant")
		}
	}()
	tabs.Hex("#oops")
}

// Find an inactive header by its fill rather than relying on the renderer tree.
func header(t *testing.T, img image.Image, fill color.Color) image.Rectangle {
	t.Helper()
	want := color.RGBAModel.Convert(fill)
	var bounds image.Rectangle
	for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
		for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
			if color.RGBAModel.Convert(img.At(x, y)) == want {
				bounds = bounds.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	if bounds.Empty() {
		t.Fatalf("no header with color %v", fill)
	}
	return bounds
}

func TestHeadersAndPageBackground(t *testing.T) {
	wide, tall := canvas.NewRectangle(color.Transparent), canvas.NewRectangle(color.Transparent)
	wide.SetMinSize(fyne.NewSize(300, 50))
	tall.SetMinSize(fyne.NewSize(40, 200))
	a := &tabs.TabItem{Text: "First", Content: wide, Color: color.RGBA{R: 210, G: 83, B: 54, A: 255}}
	b := &tabs.TabItem{Text: "Second", Content: tall, Color: tabs.Hex("#1A7653")}
	p, err := tabs.New(a, b)
	must(t, err)
	w := window(t, p)
	c := w.Canvas()
	checkFill := func(want color.Color) {
		t.Helper()
		img := c.Capture()
		got := color.RGBAModel.Convert(img.At(img.Bounds().Dx()/2, img.Bounds().Dy()/2))
		if got != color.RGBAModel.Convert(want) {
			t.Fatalf("page fill %v, want %v", got, want)
		}
	}
	for _, loc := range []container.TabLocation{container.TabLocationTop, container.TabLocationBottom, container.TabLocationLeading, container.TabLocationTrailing} {
		p.SetTabLocation(loc)
		must(t, p.Select(a))
		checkFill(a.Color)
		img := c.Capture()
		r := header(t, img, b.Color)
		x, y := (r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2
		size := p.MinSize()
		if size.Width < 300 || size.Height < 200 {
			t.Fatalf("location %v: minimum %v ignores content", loc, size)
		}
		width, height := img.Bounds().Dx(), img.Bounds().Dy()
		switch loc {
		case container.TabLocationTop, container.TabLocationBottom:
			if size.Height <= 200 || (y < height/2) != (loc == container.TabLocationTop) {
				t.Fatalf("wrong horizontal layout: location %v, header %v, minimum %v", loc, r, size)
			}
		case container.TabLocationLeading, container.TabLocationTrailing:
			if size.Width <= 300 || (x < width/2) != (loc == container.TabLocationLeading) {
				t.Fatalf("wrong vertical layout: location %v, header %v, minimum %v", loc, r, size)
			}
		}
		test.TapCanvas(c, fyne.NewPos(float32(x), float32(y)))
		selected(t, p, 1, b)
		checkFill(b.Color)
	}
	newColor := tabs.Hex("#8053C8")
	must(t, p.SetColor(1, newColor))
	checkFill(newColor)
	must(t, p.SelectIndex(0))
	header(t, c.Capture(), newColor)
}

package plot_test

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/blues/fyne_ts_widgets/plot"
)

func TestHex(t *testing.T) {
	for _, s := range []string{"#01fF83", "01FF83", "#01FF83ff", "01ff83FF"} {
		if got := plot.Hex(s); got != (color.NRGBA{1, 255, 131, 255}) {
			t.Errorf("%s: %v", s, got)
		}
	}
	if plot.Hex("#ffffff30") != (color.NRGBA{255, 255, 255, 48}) {
		t.Error("alpha must not premultiply HEX components")
	}
	for _, s := range []string{"", "#123", "##123456", "#abcdef0", "GG000000"} {
		if _, err := plot.ParseHex(s); err == nil {
			t.Errorf("accepted %q", s)
		}
	}
}

func values(v ...float64) binding.FloatList {
	l := binding.NewFloatList()
	_ = l.Set(v)
	return l
}

func export(t *testing.T, p *plot.Plot, w, h int) image.Image {
	t.Helper()
	var buf bytes.Buffer
	if err := p.WritePNG(&buf, w, h); err != nil {
		t.Fatal(err)
	}
	im, err := png.Decode(&buf)
	if err != nil || im.Bounds().Size() != image.Pt(w, h) {
		t.Fatalf("invalid PNG for %dx%d: %v", w, h, err)
	}
	return im
}

var red = color.RGBA{255, 0, 0, 255}

// Find the extent of a solid feature without depending on font or padding metrics.
func extent(im image.Image, c color.Color) image.Rectangle {
	var r image.Rectangle
	for y := range im.Bounds().Dy() {
		for x := range im.Bounds().Dx() {
			if color.RGBAModel.Convert(im.At(x, y)) == color.RGBAModel.Convert(c) {
				r = r.Union(image.Rect(x, y, x+1, y+1))
			}
		}
	}
	return r
}

func TestEntryAndExport(t *testing.T) {
	v := binding.NewFloat()
	entry := widget.NewEntryWithData(binding.FloatToString(v))
	p := plot.New(plot.Series{Y: plot.Cells(v), Color: red, PointSize: 10})
	p.ShowLegend(false)
	p.SetAxes(plot.Axis{}, plot.Axis{Limits: &plot.Range{Min: 0, Max: 10}})
	entry.SetText("2")
	first := extent(export(t, p, 400, 250), red)
	_ = v.Set(8)
	second := extent(export(t, p, 400, 250), red)
	if first.Empty() || second.Empty() || first.Min.Y-second.Min.Y < 90 || entry.Text != "8.000000" {
		t.Fatalf("binding: %v -> %v, entry %q", first, second, entry.Text)
	}
	if p.Size() != (fyne.Size{}) {
		t.Fatal("export resized widget")
	}
}

type brokenWriter struct{}

func (brokenWriter) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestPNGFileAndErrors(t *testing.T) {
	p := plot.New()
	path := filepath.Join(t.TempDir(), "empty.png")
	if err := p.SavePNG(path, 640, 360); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width != 640 || cfg.Height != 360 {
		t.Fatal(cfg, err)
	}
	if err := p.WritePNG(brokenWriter{}, 120, 90); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatal("writer error lost:", err)
	}
	if p.WritePNG(io.Discard, -1, 10) == nil || p.SavePNG(path, 10, 0) == nil {
		t.Fatal("accepted nonpositive size")
	}
	after, _ := os.ReadFile(path)
	if !bytes.Equal(data, after) {
		t.Fatal("invalid size destroyed existing file")
	}
}

func TestModesAndGaps(t *testing.T) {
	s := plot.Series{Y: values(1, 1, 1), Color: red, Mode: plot.Points, PointSize: 14}
	p := plot.New(s)
	p.ShowLegend(false)
	check := func() image.Rectangle {
		p.SetSeries(s)
		return extent(export(t, p, 400, 240), red)
	}
	if r := check(); r.Dy() < 12 || r.Dy() > 14 {
		t.Fatal("point diameter:", r)
	}
	s.Mode, s.LineWidth = plot.Lines, 5
	if r := check(); r.Dy() < 3 || r.Dy() > 5 || r.Dx() < 260 {
		t.Fatal("line:", r)
	}
	s.Y = values(1, math.NaN(), 1)
	im := exportAfterChange(t, p, s)
	if r := extent(im, red); r.Empty() || im.At(r.Min.X+r.Dx()/2, r.Min.Y+r.Dy()/2) == red {
		t.Fatal("gap not preserved", r)
	}
	s.Mode, s.Y, s.BarFill = plot.Bars, values(-2), 0.5
	a := check()
	s.BarFill = 1
	b := check()
	if a.Dy() < 130 || math.Abs(float64(b.Dx()-2*a.Dx())) > 3 {
		t.Fatal("bar fill or baseline:", a, b)
	}
}

func exportAfterChange(t *testing.T, p *plot.Plot, s plot.Series) image.Image {
	p.SetSeries(s)
	return export(t, p, 400, 240)
}

func TestContrastAndLegend(t *testing.T) {
	s := plot.Series{Name: "АБ", Y: values(1, 1), Color: color.Black, LineWidth: 5,
		NameColors: []color.Color{red, plot.Hex("#00FF00")}}
	p := plot.New(s)
	p.SetStyle(plot.Style{Background: color.Black, Grid: color.Black})
	im := export(t, p, 400, 240)
	if extent(im, red).Empty() || extent(im, color.RGBA{0, 255, 0, 255}).Empty() {
		t.Fatal("missing Cyrillic legend colors")
	}
	p.ShowLegend(false)
	s.Outline.Width = 3
	a := exportAfterChange(t, p, s)
	s.Outline.Mode = plot.Off
	b := exportAfterChange(t, p, s)
	if !extent(a, red).Empty() {
		t.Fatal("hidden legend still visible")
	}
	diff := 0
	for y := range a.Bounds().Dy() {
		for x := range a.Bounds().Dx() {
			if a.At(x, y) != b.At(x, y) {
				diff++
			}
		}
	}
	if diff < 900 {
		t.Fatal("black on black lacks auto outline")
	}
	s.Outline = plot.Outline{Mode: plot.Always, Width: 2, Color: red}
	if extent(exportAfterChange(t, p, s), red).Dx() < 260 {
		t.Fatal("missing explicit outline")
	}
}

func TestRendererLifecycle(t *testing.T) {
	l := values(1, 2)
	p := plot.New(plot.Series{Y: l, Color: red})
	p.ShowLegend(false)
	r := test.WidgetRenderer(p)
	defer r.Destroy()
	p.Resize(fyne.NewSize(400, 240))
	_ = l.Append(3)
	_ = l.SetValue(0, 3)
	_ = l.SetValue(1, 3)
	if box := extent(export(t, p, 400, 240), red); box.Dy() > 3 || box.Dx() < 250 {
		t.Fatal(box)
	}
	p.SetSeries()
	if !extent(export(t, p, 400, 240), red).Empty() {
		t.Fatal("stale series")
	}
}

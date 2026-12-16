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
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
	"github.com/blues-alex/fyne_ts_widgets/plot"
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

func TestExtremeFinitePlotRanges(t *testing.T) {
	for _, tc := range []struct {
		name   string
		lo, hi float64
	}{
		{"huge", -math.MaxFloat64, math.MaxFloat64},
		{"subnormal", 0, math.SmallestNonzeroFloat64},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := plot.New(plot.Series{X: values(tc.lo, tc.hi), Y: values(tc.lo, tc.hi), Color: red})
			p.ShowLegend(false)
			for _, axis := range []plot.Axis{{}, {Limits: &plot.Range{Min: tc.lo, Max: tc.hi}}} {
				p.SetAxes(axis, axis)
				if box := extent(export(t, p, 400, 250), red); box.Dx() < 200 || box.Dy() < 100 {
					t.Fatalf("finite points not spread across plot: %v (limits %v)", box, axis.Limits)
				}
			}
		})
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
	// Antialiased strokes of a small glyph may not cover a full pixel.
	redX, greenX := -1, -1
	for y := range 30 {
		for x := range im.Bounds().Dx() {
			c := color.RGBAModel.Convert(im.At(x, y)).(color.RGBA)
			if c.R > 220 && c.G < 20 && c.B < 20 {
				redX = x
			}
			if c.G > 220 && c.R < 20 && c.B < 20 {
				greenX = x
			}
		}
	}
	if redX < 0 || greenX <= redX {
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
	raster := r.Objects()[0].(*canvas.Raster)
	if box := extent(raster.Generator(400, 240), red); box.Dy() < 150 {
		t.Fatal("initial slope:", box)
	}
	_ = l.Append(3)
	_ = l.SetValue(0, 3)
	_ = l.SetValue(1, 3)
	if box := extent(raster.Generator(400, 240), red); box.Dy() > 3 || box.Dx() < 250 {
		t.Fatal(box)
	}
	p.Resize(fyne.NewSize(800, 300))
	if raster.Size() != p.Size() || extent(raster.Generator(800, 300), red).Dx() < 650 {
		t.Fatal("resize failed")
	}
	p.SetSeries()
	if !extent(raster.Generator(800, 300), red).Empty() {
		t.Fatal("stale series")
	}
}

func TestGroupedBarsAndInvalidAxes(t *testing.T) {
	blue := plot.Hex("0000ff")
	p := plot.New(plot.Series{Y: values(2), Mode: plot.Bars, Color: red}, plot.Series{Y: values(1), Mode: plot.Bars, Color: blue})
	im := export(t, p, 480, 250)
	a, b := extent(im, red), extent(im, blue)
	if a.Empty() || b.Empty() || a.Max.X >= b.Min.X || a.Dy() <= b.Dy() {
		t.Fatal("bar layout:", a, b)
	}
	p.SetAxes(plot.Axis{Log: true, Limits: &plot.Range{Min: 0, Max: 100}}, plot.Axis{})
	if err := p.WritePNG(io.Discard, 400, 250); err == nil {
		t.Fatal("accepted log(0)")
	}
}

// Observe refresh requests: Fyne's software canvas normally ignores Refresh.
type observedCanvas struct {
	fyne.Canvas
	frames atomic.Int32
}

func (c *observedCanvas) Refresh(fyne.CanvasObject) { c.frames.Add(1) }

type observedDriver struct {
	fyne.Driver
	target *observedCanvas
}

func (d observedDriver) CanvasForObject(fyne.CanvasObject) fyne.Canvas { return d.target }

type observedApp struct {
	fyne.App
	driver observedDriver
}

func (a observedApp) Driver() fyne.Driver { return a.driver }

func TestLiveUpdates(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		app := fyne.CurrentApp()
		defer fyne.SetCurrentApp(app)
		target := &observedCanvas{Canvas: test.NewCanvas()}
		fyne.SetCurrentApp(&observedApp{app, observedDriver{app.Driver(), target}})
		v := binding.NewFloat()
		p := plot.New(plot.Series{Y: plot.Cells(v)})
		r := p.CreateRenderer()
		defer r.Destroy()
		advance := func() { time.Sleep(40 * time.Millisecond); synctest.Wait() }
		advance()
		target.frames.Store(0)
		go func() {
			for i := range 100 {
				_ = v.Set(float64(i))
			}
		}()
		synctest.Wait()
		if target.frames.Load() != 0 {
			t.Fatal("refreshed during a burst")
		}
		advance()
		if got := target.frames.Load(); got != 1 {
			t.Fatalf("want one trailing refresh, got %d", got)
		}
		list := values(0, 1)
		p.SetSeries(plot.Series{Y: list})
		advance()
		target.frames.Store(0)
		_ = v.Set(100)
		advance()
		if target.frames.Load() != 0 {
			t.Fatal("old cell still subscribed")
		}
		_ = list.SetValue(0, 2)
		advance()
		if target.frames.Load() != 1 {
			t.Fatal("list item edit missed")
		}
		_ = list.Append(3)
		advance()
		if target.frames.Load() != 2 {
			t.Fatal("list append missed")
		}
		_ = list.SetValue(0, 5)
		r.Destroy()
		advance()
		_ = list.SetValue(0, 6)
		advance()
		if target.frames.Load() != 2 {
			t.Fatal("destroyed renderer refreshed after a pending or new update")
		}
	})
}

func TestLogScaleAndAutoscale(t *testing.T) {
	y := values(10000, 1, 2, 3, 10000)
	p := plot.New(plot.Series{X: values(0, 1, 10, 100), Y: y, Color: red, Mode: plot.Points, PointSize: 10})
	p.SetAxes(plot.Axis{Log: true}, plot.Axis{})
	// Ignore X=0 and the unpaired final Y. Updating both extrema must
	// expand, then shrink the range around the same three visible points.
	for _, span := range []float64{1, 500, 0.01} {
		_ = y.SetValue(1, 2-span)
		_ = y.SetValue(3, 2+span)
		im := export(t, p, 480, 270)
		r := extent(im, red)
		mid := r.Min.Add(r.Size().Div(2))
		if r.Dy() < 190 || r.Dx() < 320 || color.RGBAModel.Convert(im.At(mid.X, mid.Y)) != red {
			t.Fatalf("log X / auto Y: span %g, bounds %v", span, r)
		}
	}
}

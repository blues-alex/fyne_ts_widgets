package plot_test

import (
	"image"
	"image/color"
	"math"
	"slices"
	"testing"

	"fyne.io/fyne/v2/canvas"
	"github.com/blues-alex/fyne_ts_widgets/plot"
)

// Compare the rendered curve with a reference marker on the same axes. This
// avoids assuming a particular label width or plot margin.
func checkSample(t *testing.T, im image.Image, x, y plot.Axis, u, v float64) {
	t.Helper()
	ref := plot.New(plot.Series{X: values(u), Y: values(v), Mode: plot.Points, Color: red, PointSize: 10})
	ref.SetAxes(x, y)
	box := extent(export(t, ref, im.Bounds().Dx(), im.Bounds().Dy()), red)
	if box.Empty() {
		t.Fatal("missing reference marker")
	}
	center := box.Min.Add(box.Size().Div(2))
	if color.RGBAModel.Convert(im.At(center.X, center.Y)) != red {
		t.Fatalf("curve missed (%g, %g) at pixel %v", u, v, center)
	}
}

func TestInterpolatedSamples(t *testing.T) {
	// At x=0.5 the natural cubic through [0,1,0,3] has y=0.8,
	// Hermite has y=0.6875 and the straight segment has y=0.5.
	for _, tc := range []struct {
		mode plot.Mode
		want float64
	}{
		{0, .5}, {plot.Spline, .8}, {plot.Hermite, .6875},
		{plot.Lines | plot.Spline | plot.Hermite | plot.Points, .6875},
	} {
		for _, logAxis := range []bool{false, true} {
			x := plot.Axis{Limits: &plot.Range{Min: 0, Max: 3}}
			y := plot.Axis{Limits: &plot.Range{Min: -.2, Max: 1.2}}
			s := plot.Series{Y: values(0, 1, 0, 3), Mode: tc.mode, LineWidth: 6, Color: red}
			u, v := .5, tc.want
			if logAxis {
				x = plot.Axis{Log: true, Limits: &plot.Range{Min: 1, Max: 1000}}
				y = plot.Axis{Log: true, Limits: &plot.Range{Min: .5, Max: 20}}
				s.X, s.Y = values(1, 10, 100, 1000), values(1, 10, 1, 1000)
				u, v = math.Sqrt(10), math.Pow(10, v)
			}
			p := plot.New(s)
			p.SetAxes(x, y)
			checkSample(t, export(t, p, 500, 320), x, y, u, v)
		}
	}
}

func TestSplineBoundaries(t *testing.T) {
	x := plot.Axis{Limits: &plot.Range{Min: 0, Max: 3}}
	y := plot.Axis{Limits: &plot.Range{Min: -1, Max: 4}}
	for _, mode := range []plot.Mode{plot.Spline, plot.Hermite} {
		for _, opt := range []plot.SplineOptions{
			{Left: plot.FirstDeriv, Right: plot.FirstDeriv, RightValue: 4},
			{Left: plot.SecondDeriv, LeftValue: 2, Right: plot.SecondDeriv, RightValue: 2},
		} {
			// Both conditions reproduce the parabola y=x² on uneven knots.
			p := plot.New(plot.Series{X: values(0, .5, 2), Y: values(0, .25, 4), Mode: mode, SplineOptions: &opt, Color: red, LineWidth: 7})
			opt.RightValue = 100 // SetSeries must copy the settings.
			p.SetAxes(x, y)
			checkSample(t, export(t, p, 480, 360), x, y, 1, 1)
		}
	}
	opt := &plot.SplineOptions{Left: plot.NotAKnot, Right: plot.NotAKnot}
	s := plot.Series{Y: values(0, 1, 8, 27), Mode: plot.Spline, SplineOptions: opt, Color: red, LineWidth: 7}
	p := plot.New(s)
	p.SetAxes(x, y)
	checkSample(t, export(t, p, 480, 360), x, y, 1.5, 3.375)
	s.Y = values(0, 1, 0)
	p.SetSeries(s)
	checkSample(t, export(t, p, 480, 360), x, y, .5, .6875)
}

func TestSplineGapsAndFallback(t *testing.T) {
	p := plot.New()
	for _, mode := range []plot.Mode{plot.Spline, plot.Hermite} {
		for _, s := range []plot.Series{
			{Y: values()}, {Y: values(1)}, {Y: values(0, 1)},
			{X: values(0, 1, 1, 2), Y: values(0, 1, -1, 2)},
			{X: values(0, 2, 1, 3), Y: values(0, 1, -1, 2)},
			{Y: values(0, 1, 0), SplineOptions: &plot.SplineOptions{Left: plot.FirstDeriv, LeftValue: math.Inf(1)}},
		} {
			s.Mode = mode
			got := exportAfterChange(t, p, s)
			s.Mode = plot.Lines
			if !samePixels(got, exportAfterChange(t, p, s)) {
				t.Fatalf("mode %d: expected linear fallback for %+v", mode, s)
			}
		}
		x := plot.Axis{Limits: &plot.Range{Min: 0, Max: 6}}
		y := plot.Axis{Limits: &plot.Range{Min: -.1, Max: 1.1}}
		q := plot.New(plot.Series{Y: values(0, 1, 0, math.NaN(), 0, 1, 0), Color: red, Mode: mode, LineWidth: 6})
		q.SetAxes(x, y)
		im := export(t, q, 640, 280)
		checkSample(t, im, x, y, .5, .6875)
		checkSample(t, im, x, y, 4.5, .6875)
		box := extent(im, red)
		for j := box.Min.Y; j < box.Max.Y; j++ {
			if color.RGBAModel.Convert(im.At(box.Min.X+box.Dx()/2, j)) == red {
				t.Fatal("bridged a gap")
			}
		}
	}
}

func samePixels(a, b image.Image) bool {
	if a.Bounds() != b.Bounds() {
		return false
	}
	for y := range a.Bounds().Dy() {
		for x := range a.Bounds().Dx() {
			if color.RGBAModel.Convert(a.At(x, y)) != color.RGBAModel.Convert(b.At(x, y)) {
				return false
			}
		}
	}
	return true
}

func TestSplineLiveDataAndMarkers(t *testing.T) {
	list := values(0, 1)
	s := plot.Series{Y: list, Mode: plot.Spline | plot.Points, PointSize: 18, Color: red, LineWidth: 5}
	p := plot.New(s)
	x := plot.Axis{Limits: &plot.Range{Min: 0, Max: 2}}
	y := plot.Axis{Limits: &plot.Range{Min: -.1, Max: 1.1}}
	p.SetAxes(x, y)
	r := p.CreateRenderer()
	defer r.Destroy()
	frame := r.Objects()[0].(*canvas.Raster).Generator
	checkSample(t, frame(500, 300), x, y, .5, .5)
	if err := list.Append(0); err != nil {
		t.Fatal(err)
	}
	im := frame(500, 300)
	checkSample(t, im, x, y, .5, .6875)
	if !samePixels(im, export(t, p, 500, 300)) {
		t.Fatal("PNG differs from widget")
	}
	if got, err := list.Get(); err != nil || !slices.Equal(got, []float64{0, 1, 0}) {
		t.Fatalf("modified input %v: %v", got, err)
	}
	if err := list.SetValue(1, 0); err != nil {
		t.Fatal(err)
	}
	flat := frame(500, 300)
	box := extent(flat, red)
	if box.Dy() < 16 {
		t.Fatal("missing point marker")
	}
	for _, frac := range []float64{.25, .5, .75} {
		n := 0
		for j := box.Min.Y; j < box.Max.Y; j++ {
			if color.RGBAModel.Convert(flat.At(box.Min.X+int(frac*float64(box.Dx())), j)) == red {
				n++
			}
		}
		if (n > 10) != (frac == .5) {
			t.Errorf("unexpected marker thickness at %g: %d", frac, n)
		}
	}
}

func TestSplineMonotonicAndLegend(t *testing.T) {
	s := plot.Series{Y: values(0, 1, 1, 2), Mode: plot.Spline, Name: "A", Color: red, LineWidth: 5}
	p := plot.New(s)
	a := export(t, p, 400, 240)
	if extent(a, red).Min.Y > 20 {
		t.Fatal("missing legend sample")
	}
	s.SplineOptions = &plot.SplineOptions{Monotonic: true}
	if samePixels(a, exportAfterChange(t, p, s)) {
		t.Fatal("monotonicity setting ignored")
	}
	s.Mode |= plot.Bars
	if extent(exportAfterChange(t, p, s), red).Dx() < 320 {
		t.Fatal("missing bars")
	}
}

func TestSplineClippedZoom(t *testing.T) {
	// At this zoom the knots and control points are far outside the canvas.
	p := plot.New(plot.Series{Y: values(0, 1, 0), Mode: plot.Spline, LineWidth: 6, Color: red})
	x := plot.Axis{Limits: &plot.Range{Min: .49999999, Max: .50000001}}
	y := plot.Axis{Limits: &plot.Range{Min: .68749998, Max: .68750002}}
	p.SetAxes(x, y)
	im := export(t, p, 420, 300)
	checkSample(t, im, x, y, .5, .6875)
	if box := extent(im, red); box.Dx() < 280 || box.Dy() < 100 {
		t.Fatal("clipped curve", box)
	}
}

package plot

import (
	"math"
	"testing"

	"fyne.io/fyne/v2/data/binding"
)

func TestSplineExtrema(t *testing.T) {
	// The exact cubic x(x-1)(x-2) has two stationary points inside
	// [0,2], neither of which belongs to the three supplied samples.
	y := binding.NewFloatList()
	_ = y.Set([]float64{0, 0, 0})
	p := New(Series{Y: y, Mode: Spline, SplineOptions: &SplineOptions{Left: FirstDeriv, LeftValue: 2, Right: FirstDeriv, RightValue: 2}})
	c, err := p.snapshot()
	want := 1.1 * 2 / (3 * math.Sqrt(3))
	if err != nil || math.Abs(c.y.Max-want) > 1e-12 || math.Abs(c.y.Min+want) > 1e-12 {
		t.Fatalf("auto Y=%v, want ±%g: %v", c.y, want, err)
	}
}

func BenchmarkInterpolation(b *testing.B) {
	for _, tc := range []struct {
		name string
		mode Mode
	}{{"Lines", Lines}, {"Spline", Spline}, {"Hermite", Hermite}} {
		b.Run(tc.name, func(b *testing.B) {
			var rows []Series
			for i := range 5 {
				y := binding.NewFloatList()
				v := make([]float64, 11)
				for j := range v {
					v[j] = math.Sin(float64(j)) + float64(i)
				}
				_ = y.Set(v)
				rows = append(rows, Series{Y: y, Mode: tc.mode | Points})
			}
			p := New(rows...)
			b.ReportAllocs()
			for b.Loop() {
				if _, err := p.render(1000, 400, 1); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

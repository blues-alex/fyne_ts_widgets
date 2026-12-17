package plot

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
)

type point struct{ x, y float64 }
type trace struct {
	Series
	points []point
	curves []controls // Indexed by the left knot, before mapping to pixels.
}

type barGroup struct {
	width        float64
	count, drawn int
}

type chart struct {
	x, y   Range
	traces []trace
	bars   map[float64]*barGroup
	empty  bool
}

func finite(x float64) bool { return !math.IsNaN(x) && !math.IsInf(x, 0) }
func (p point) valid() bool { return finite(p.x) && finite(p.y) }

func (a Axis) project(x float64) float64 {
	if a.Log {
		return math.Log10(x)
	}
	return x
}

func (r *Range) include(v float64) {
	r.Min, r.Max = min(r.Min, v), max(r.Max, v)
}

func (r Range) fraction(v float64) float64 {
	span := r.Max - r.Min
	if math.IsInf(span, 1) {
		return (v/2 - r.Min/2) / (r.Max/2 - r.Min/2)
	}
	return (v - r.Min) / span
}

func (a Axis) limits(r Range) (Range, error) {
	if a.Limits != nil {
		lo, hi := a.project(a.Limits.Min), a.project(a.Limits.Max)
		if !finite(lo) || !finite(hi) || lo >= hi {
			return Range{}, errors.New("plot: invalid axis limits")
		}
		return Range{lo, hi}, nil
	}
	if r.Min > r.Max {
		return Range{0, 1}, nil
	}
	pad := (r.Max/2 - r.Min/2) * .1
	if r.Min == r.Max {
		pad = max(1, math.Abs(r.Min)*1e-15)
	}
	return Range{max(-math.MaxFloat64, r.Min-pad), min(math.MaxFloat64, r.Max+pad)}, nil
}

// The slice returned by FloatList.Get belongs to Fyne. The UI goroutine
// copies coordinates into the frame and never writes to the source.
func read(src Source) ([]float64, error) {
	if src == nil {
		return nil, errors.New("plot: missing Y source")
	}
	return src.Get()
}

func (p *Plot) snapshot() (chart, error) {
	extent := Range{math.Inf(1), math.Inf(-1)}
	c := chart{x: extent, y: extent, bars: make(map[float64]*barGroup), empty: true}
	for i, s := range p.series {
		y, err := read(s.Y)
		if err != nil {
			return c, fmt.Errorf("series %d Y: %w", i, err)
		}
		var x []float64
		if s.X != nil {
			x, err = read(s.X)
			if err != nil {
				return c, fmt.Errorf("series %d X: %w", i, err)
			}
			y = y[:min(len(x), len(y))]
		}
		t := trace{Series: s, points: make([]point, len(y))}
		for j, v := range y {
			u := float64(j)
			if s.X != nil {
				u = x[j]
			}
			q := point{p.x.project(u), p.y.project(v)}
			t.points[j] = q
			if !q.valid() {
				continue
			}
			c.empty = false
			c.x.include(q.x)
			c.y.include(q.y)
			if s.Mode&Bars != 0 {
				if !p.y.Log {
					c.y.include(0)
				}
				if c.bars[q.x] == nil {
					c.bars[q.x] = &barGroup{}
				}
				c.bars[q.x].count++
			}
		}
		if s.Mode&(Spline|Hermite) != 0 {
			t.interpolate(&c.y)
		}
		c.traces = append(c.traces, t)
	}
	c.spaceBars()
	var err error
	c.x, err = p.x.limits(c.x)
	if err != nil {
		return c, err
	}
	c.y, err = p.y.limits(c.y)
	return c, err
}

func (c *chart) spaceBars() {
	if len(c.bars) < 2 {
		return
	}
	keys := make([]float64, 0, len(c.bars))
	for x := range c.bars {
		keys = append(keys, x)
	}
	slices.Sort(keys)
	for i, x := range keys {
		gap := math.Inf(1)
		if i > 0 {
			gap = x - keys[i-1]
		}
		if i+1 < len(keys) {
			gap = min(gap, keys[i+1]-x)
		}
		c.bars[x].width = gap
		c.x.include(x - gap/2)
		c.x.include(x + gap/2)
	}
}

type tick struct {
	frac  float64
	label string
}

func ticks(a Axis, r Range, n int) []tick {
	n = max(2, n)
	span := r.Max - r.Min
	step := span / float64(n)
	power := math.Pow(10, math.Floor(math.Log10(step)))
	if !finite(span) || power == 0 {
		// Even spacing still works when the span overflows or a nice step
		// underflows. Omit positions that round to the same float.
		var ts []tick
		var previous float64
		for i := 0; i <= n; i++ {
			f := float64(i) / float64(n)
			v := r.Min*(1-f) + r.Max*f
			if i == 0 || v > previous {
				ts = append(ts, a.tick(r, v))
				previous = v
			}
		}
		return ts
	}
	for _, m := range []float64{1, 2, 5, 10} {
		if m*power >= step {
			step = m * power
			break
		}
	}
	if a.Log && span >= 1 {
		step = math.Ceil(step)
	}
	start := math.Ceil(r.Min / step)
	var ts []tick
	for i := 0; i <= n+2; i++ {
		v := (start + float64(i)) * step
		if !finite(v) || v > r.Max {
			break
		}
		ts = append(ts, a.tick(r, v))
	}
	return ts
}

func (a Axis) tick(r Range, v float64) tick {
	x := v
	if a.Log {
		x = math.Pow(10, v)
	}
	text := strconv.FormatFloat(x, 'g', 6, 64)
	if a.Format != nil {
		text = a.Format(x)
	}
	return tick{r.fraction(v), text}
}

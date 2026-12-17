package plot

import (
	"math"

	spline "github.com/blues-alex/go-spline"
)

// Boundary selects the condition at one end of each uninterrupted run.
type Boundary uint8

const (
	Natural     Boundary = iota // Zero second derivative.
	FirstDeriv                  // Prescribed slope.
	SecondDeriv                 // Prescribed second derivative.
	NotAKnot                    // Match third derivatives at the adjacent knot.
)

// SplineOptions configures Spline and Hermite in projected axis coordinates.
// Monotonic limits slopes and can change the requested boundary derivatives.
type SplineOptions struct {
	Monotonic             bool
	Left, Right           Boundary
	LeftValue, RightValue float64
}

func (b Boundary) condition(value float64) (spline.BoundaryType, float64) {
	switch b {
	case Natural:
		return spline.SecondDeriv, 0
	case FirstDeriv:
		return spline.FirstDeriv, value
	case SecondDeriv:
		return spline.SecondDeriv, value
	case NotAKnot:
		return spline.NotAKnot, 0
	default:
		return 0, 0 // NewSpline rejects unknown conditions.
	}
}

// X is linear along a cubic Bézier segment, so only the two interior
// Y coordinates need storage. The zero value draws an ordinary segment.
type controls struct {
	a, b   float64
	curved bool
}

func (t *trace) interpolate(limits *Range) {
	var opts SplineOptions
	if t.SplineOptions != nil {
		opts = *t.SplineOptions
	}
	kind := spline.CSpline
	if t.Mode&Hermite != 0 {
		kind = spline.CSplineHermite
	}
	for i := 0; i < len(t.points); {
		if !t.points[i].valid() {
			i++
			continue
		}
		start := i
		for i < len(t.points) && t.points[i].valid() {
			i++
		}
		if i-start < 3 {
			continue
		}
		if t.curves == nil {
			t.curves = make([]controls, len(t.points)-1)
		}
		opts.fit(t.points[start:i], t.curves[start:i-1], kind, limits)
	}
}

func (o SplineOptions) fit(knots []point, out []controls, kind spline.SplineType, limits *Range) {
	n := len(knots)
	if n == 3 && (o.Left == NotAKnot || o.Right == NotAKnot) {
		o.Left, o.Right = Natural, Natural
	}
	x, y := make([]float64, n), make([]float64, n)
	for i, p := range knots {
		x[i], y[i] = p.x, p.y
	}
	l, lv := o.Left.condition(o.LeftValue)
	r, rv := o.Right.condition(o.RightValue)
	s, err := spline.NewSpline(x, y, kind, o.Monotonic, l, lv, r, rv)
	if err != nil {
		return
	}

	// The endpoint slopes determine the Bézier handles exactly. Commit
	// the range only if the entire run can be represented.
	extent := *limits
	slope := s.Deriv(1, x[0])
	for i := range out {
		next := s.Deriv(1, x[i+1])
		dx := (x[i+1] - x[i]) / 3
		c := controls{y[i] + dx*slope, y[i+1] - dx*next, true}
		if !finite(c.a) || !finite(c.b) {
			clear(out)
			return
		}
		out[i] = c
		c.extrema(y[i], y[i+1], &extent)
		slope = next
	}
	*limits = extent
}

func (c controls) extrema(start, end float64, limits *Range) {
	// A Bézier curve stays in the convex hull of its control points.
	if min(c.a, c.b) >= limits.Min && max(c.a, c.b) <= limits.Max {
		return
	}
	// Solve the quadratic derivative on (0,1), scaling before squaring.
	scale := max(math.Abs(start), math.Abs(c.a), math.Abs(c.b), math.Abs(end))
	d0, d1, d2 := c.a/scale-start/scale, c.b/scale-c.a/scale, end/scale-c.b/scale
	a, b := d0-2*d1+d2, d1-d0
	include := func(t float64) {
		if t > 0 && t < 1 {
			u := 1 - t
			v := u*u*u*start + 3*u*u*t*c.a + 3*u*t*t*c.b + t*t*t*end
			if finite(v) {
				limits.include(v)
			}
		}
	}
	if a == 0 {
		if b != 0 {
			include(-d0 / (2 * b))
		}
		return
	}
	if disc := b*b - a*d0; disc >= 0 {
		q := -b - math.Copysign(math.Sqrt(disc), b)
		include(q / a)
		if q != 0 {
			include(d0 / q)
		}
	}
}

package plot

import "math"

func (d painter) series(t trace, c chart, a area, logY bool) {
	edge, bw := t.Outline.resolve(t.Color, d.bg, 3, d.scale)
	xpos := func(v float64) float64 { return a.left + c.x.fraction(v)*a.width }
	ypos := func(v float64) float64 { return a.top + (1-c.y.fraction(v))*a.height }
	base := a.top + a.height
	if !logY {
		base = ypos(0)
	}
	// Keep original slopes for lines crossing fixed axis limits. Clamp only
	// rectangles, whose sides are parallel to the clipping boundaries.
	clamp := func(x, limit float64) float64 { return max(-limit, min(x, 2*limit)) }
	base = clamp(base, d.h)
	for i, q := range t.points {
		if !q.valid() {
			continue
		}
		x, y := xpos(q.x), ypos(q.y)
		t.points[i] = point{x, y}
		if t.Mode&Bars == 0 {
			continue
		}
		g := c.bars[q.x]
		width := a.width
		if g.width > 0 {
			width *= g.width / (c.x.Max - c.x.Min)
		}
		slot := width / float64(g.count)
		center := x - width/2 + (float64(g.drawn)+.5)*slot
		g.drawn++
		half := slot * float64(t.BarFill) / 2
		l, r := clamp(center-half, d.w), clamp(center+half, d.w)
		y = clamp(y, d.h)
		if r > l && base != y {
			d.DrawRectangle(l, min(y, base), r-l, math.Abs(base-y))
		}
	}
	if t.Mode&Bars != 0 {
		d.fill(t.Color, edge, bw)
	}
	if t.Mode&(Points|connections) == 0 {
		return
	}
	pts := t.points
	if t.curves == nil && len(pts) > int(a.width)*4 {
		pts = reduce(pts)
	}
	if t.Mode&connections != 0 {
		path := tracePath{painter: d}
		for i := 1; i < len(pts); i++ {
			if t.curves != nil && t.curves[i-1].curved {
				c := t.curves[i-1]
				path.cubic(pts[i-1], ypos(c.a), ypos(c.b), pts[i], 0)
			} else {
				path.line(pts[i-1], pts[i])
			}
		}
		d.stroke(t.Color, float64(t.LineWidth)*d.scale, edge, bw)
	}
	markers := false
	for i, q := range pts {
		if !q.valid() || q.x < -d.w || q.x > 2*d.w || q.y < -d.h || q.y > 2*d.h {
			continue
		}
		isolated := (i == 0 || !pts[i-1].valid()) && (i+1 == len(pts) || !pts[i+1].valid())
		if t.Mode&Points != 0 || isolated {
			d.DrawCircle(q.x, q.y, float64(t.PointSize)*d.scale/2)
			markers = true
		}
	}
	if markers {
		d.fill(t.Color, edge, bw)
	}
}

type tracePath struct {
	painter
	end       point
	connected bool
}

func (p *tracePath) line(u, v point) {
	u, v, ok := clip(u, v, p.w, p.h)
	if !ok {
		p.connected = false
		return
	}
	if !p.connected || u != p.end {
		p.MoveTo(u.x, u.y)
	}
	p.LineTo(v.x, v.y)
	p.end, p.connected = v, true
}

// gg.CubicTo allocates by control polygon length, even outside the viewport.
// Subdivide at the midpoint instead and discard invisible hulls before drawing.
func (p *tracePath) cubic(u point, a, b float64, v point, depth int) {
	if !u.valid() || !v.valid() || !finite(a) || !finite(b) || v.x < 0 || u.x > p.w ||
		max(u.y, a, b, v.y) < 0 || min(u.y, a, b, v.y) > p.h {
		p.connected = false
		return
	}
	// The deviation from the chord is bounded by the handle deviations.
	dy := (v.y - u.y) / 3
	if depth >= 52 || max(math.Abs(a-u.y-dy), math.Abs(b-v.y+dy)) <= .2 {
		p.line(u, v)
		return
	}
	l, m, r := u.y/2+a/2, a/2+b/2, b/2+v.y/2
	la, rb := l/2+m/2, m/2+r/2
	mid := point{u.x/2 + v.x/2, la/2 + rb/2}
	p.cubic(u, l, la, mid, depth+1)
	p.cubic(mid, rb, r, v, depth+1)
}

// clip bounds coordinates before conversion to fixed point in the rasterizer.
// The exact plot rectangle is masked later, including stroke width and caps.
func clip(u, v point, w, h float64) (point, point, bool) {
	if !u.valid() || !v.valid() {
		return u, v, false
	}
	if min(u.x, v.x) >= 0 && max(u.x, v.x) <= w && min(u.y, v.y) >= 0 && max(u.y, v.y) <= h {
		return u, v, true
	}
	lo, hi := 0.0, 1.0
	axis := func(a, b, limit float64) bool {
		if a == b {
			return a >= 0 && a <= limit
		}
		left, right := -a/(b-a), (limit-a)/(b-a)
		lo, hi = max(lo, min(left, right)), min(hi, max(left, right))
		return lo <= hi
	}
	if !axis(u.x, v.x, w) || !axis(u.y, v.y, h) {
		return u, v, false
	}
	at := func(t float64) point { return point{u.x*(1-t) + v.x*t, u.y*(1-t) + v.y*t} }
	return at(lo), at(hi), true
}

// reduce keeps the first, last and both extrema of each consecutive pixel
// column in their original order. A gap always ends a column.
func reduce(pts []point) []point {
	out := pts[:0]
	for i := 0; i < len(pts); {
		if !pts[i].valid() {
			out = append(out, pts[i])
			i++
			continue
		}
		lo, hi, j := i, i, i+1
		for j < len(pts) && pts[j].valid() && math.Floor(pts[j].x) == math.Floor(pts[i].x) {
			if pts[j].y < pts[lo].y {
				lo = j
			}
			if pts[j].y > pts[hi].y {
				hi = j
			}
			j++
		}
		last := -1
		for _, k := range [...]int{i, min(lo, hi), max(lo, hi), j - 1} {
			if k != last {
				out = append(out, pts[k])
				last = k
			}
		}
		i = j
	}
	return out
}

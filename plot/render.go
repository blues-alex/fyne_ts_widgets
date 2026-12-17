package plot

import (
	"image"
	"image/color"
	"math"
	"sync"

	"fyne.io/fyne/v2/theme"
	"github.com/fogleman/gg"
	"golang.org/x/image/font/gofont/goregular"
	"golang.org/x/image/font/opentype"
)

var labelFont = sync.OnceValues(func() (*opentype.Font, error) { return opentype.Parse(goregular.TTF) })

type painter struct {
	*gg.Context
	w, h, scale  float64
	bg, fg, grid color.Color
}

type area struct{ left, top, width, height float64 }

func (p *Plot) render(w, h int, scale float64) (image.Image, error) {
	base := theme.ColorForWidget(theme.ColorNameBackground, p)
	bg := fallback(p.backgroundOverride, fallback(p.style.Background, base))
	d := painter{Context: gg.NewContext(w, h), w: float64(w), h: float64(h), scale: scale,
		bg: over(bg, base), fg: theme.ColorForWidget(theme.ColorNameForeground, p),
		grid: fallback(p.style.Grid, theme.ColorForWidget(theme.ColorNameSeparator, p))}
	d.SetColor(bg)
	d.Clear()
	if contrast, _ := (Outline{}).resolve(d.fg, d.bg, 4.5, scale); contrast != nil {
		d.fg = contrast
	}
	f, err := labelFont()
	if err != nil {
		return d.Image(), err
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: 13 * scale, DPI: 72})
	if err != nil {
		return d.Image(), err
	}
	defer face.Close()
	d.SetFontFace(face)
	c, err := p.snapshot()
	if err != nil || c.empty {
		d.SetColor(d.fg)
		msg := "Нет данных"
		if err != nil {
			msg = "Ошибка данных"
		}
		d.DrawStringAnchored(msg, d.w/2, d.h/2, .5, .3)
		return d.Image(), err
	}
	top := 0.0
	if p.legend {
		top = d.legend(p)
	}
	a := d.axes(p, c, top)
	if a.width > 0 && a.height > 0 {
		d.DrawRectangle(a.left, a.top, a.width, a.height)
		d.Clip()
		for _, t := range c.traces {
			d.series(t, c, a, p.y.Log)
		}
	}
	return d.Image(), nil
}

func (d painter) axes(p *Plot, c chart, top float64) area {
	s := d.scale
	top += 14 * s
	bottom := d.h - 28*s
	d.SetColor(d.fg)
	if p.y.Label != "" {
		d.DrawString(p.y.Label, 8*s, top+3*s)
		top += 18 * s
	}
	if p.x.Label != "" {
		d.DrawStringAnchored(p.x.Label, d.w/2, d.h-7*s, .5, 0)
		bottom -= 18 * s
	}
	yticks := ticks(p.y, c.y, int((bottom-top)/(32*s)))
	left := 32 * s
	for _, t := range yticks {
		width, _ := d.MeasureString(t.label)
		left = max(left, width+16*s)
	}
	right := d.w - 18*s
	a := area{left, top, right - left, bottom - top}
	if a.width <= 0 || a.height <= 0 {
		return a
	}
	tickY := bottom + 18*s
	last := -math.MaxFloat64
	for _, t := range ticks(p.x, c.x, int(a.width/(64*s))) {
		x := left + t.frac*a.width
		d.DrawLine(x, top, x, bottom)
		width, _ := d.MeasureString(t.label)
		at := max(0, min(d.w-width, x-width/2))
		if at >= last+6*s {
			d.DrawString(t.label, at, tickY)
			last = at + width
		}
	}
	last = math.MaxFloat64
	for _, t := range yticks {
		y := bottom - t.frac*a.height
		d.DrawLine(left, y, right, y)
		if last-y >= 16*s {
			d.DrawStringAnchored(t.label, left-8*s, y+4*s, 1, 0)
			last = y
		}
	}
	d.DrawRectangle(left, top, a.width, a.height)
	d.SetColor(d.grid)
	d.SetLineWidth(s)
	d.Stroke()
	return a
}

func (d painter) legend(p *Plot) float64 {
	s := d.scale
	bg := d.bg
	if p.style.LegendBackground != nil {
		bg = over(p.style.LegendBackground, bg)
	}
	x, y := 10*s, 0.0
	row := 28 * s
	for _, series := range p.series {
		if series.Name == "" {
			continue
		}
		w, _ := d.MeasureString(series.Name)
		if x > 10*s && x+w+40*s > d.w {
			y += row
			x = 10 * s
		}
		if y+row > d.h-70*s {
			return y
		}
		if x == 10*s && p.style.LegendBackground != nil {
			d.SetColor(p.style.LegendBackground)
			d.DrawRectangle(0, y, d.w, row)
			d.Fill()
		}
		mid := y + row/2
		border, bw := series.Outline.resolve(series.Color, bg, 3, s)
		if series.Mode&Bars != 0 {
			d.DrawRectangle(x+4*s, mid-5*s, 12*s, 10*s)
			d.fill(series.Color, border, bw)
		}
		if series.Mode&connections != 0 {
			d.DrawLine(x, mid, x+20*s, mid)
			d.stroke(series.Color, float64(series.LineWidth)*s, border, bw)
		}
		if series.Mode&Points != 0 {
			d.DrawCircle(x+10*s, mid, float64(series.PointSize)*s/2)
			d.fill(series.Color, border, bw)
		}
		x += 27 * s
		for i, r := range []rune(series.Name) {
			fg := fallback(p.style.LegendText, d.fg)
			if i < len(series.NameColors) {
				fg = fallback(series.NameColors[i], fg)
			}
			text := string(r)
			if edge, width := p.style.LegendOutline.resolve(fg, bg, 4.5, s); edge != nil {
				d.SetColor(edge)
				for j := range 8 {
					sin, cos := math.Sincos(float64(j) * math.Pi / 4)
					d.DrawString(text, x+cos*width, mid+4*s+sin*width)
				}
			}
			d.SetColor(fg)
			d.DrawString(text, x, mid+4*s)
			advance, _ := d.MeasureString(text)
			x += advance
		}
		x += 18 * s
	}
	if x == 10*s {
		return 0
	}
	return y + row
}

func (d painter) fill(ink, border color.Color, bw float64) {
	if border != nil {
		d.SetColor(border)
		d.SetLineWidth(2 * bw)
		d.StrokePreserve()
	}
	d.SetColor(ink)
	d.Fill()
}

func (d painter) stroke(ink color.Color, width float64, border color.Color, bw float64) {
	if border != nil {
		d.SetColor(border)
		d.SetLineWidth(width + 2*bw)
		d.StrokePreserve()
	}
	d.SetColor(ink)
	d.SetLineWidth(width)
	d.Stroke()
}

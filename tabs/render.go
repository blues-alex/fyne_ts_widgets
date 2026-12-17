package tabs

import (
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
)

type header struct {
	fill *canvas.Rectangle
	text *canvas.Text
	icon *canvas.Image
	size fyne.Size
}

type renderer struct {
	t            *Tabs
	page, marker *canvas.Rectangle
	headers      []header
	content      fyne.CanvasObject
	objects      []fyne.CanvasObject
	strip        fyne.Size
}

// Tapped routes clicks in the header strip through the same selection path as Select.
func (t *Tabs) Tapped(ev *fyne.PointEvent) {
	if t.renderer == nil {
		return
	}
	for i, h := range t.renderer.headers {
		p := ev.Position.Subtract(h.fill.Position())
		if p.X < 0 || p.Y < 0 || p.X >= h.fill.Size().Width || p.Y >= h.fill.Size().Height {
			continue
		}
		// Fyne clears the previous keyboard focus before dispatching Tapped.
		var err error
		if !t.Items[i].disabled && t.Items[i] != t.current {
			err = t.SelectIndex(i)
			if err == nil {
				return
			}
		}
		if t.grid != nil && t.current != nil {
			t.grid.Refocus()
		}
		if err != nil && t.OnError != nil {
			t.OnError(err)
		}
		return
	}
}

// CreateRenderer implements fyne.Widget.
func (t *Tabs) CreateRenderer() fyne.WidgetRenderer {
	r := &renderer{t: t, page: canvas.NewRectangle(color.Transparent), marker: canvas.NewRectangle(color.Transparent)}
	t.renderer = r
	r.rebuild()
	return r
}

func (r *renderer) Destroy() {
	if r.t.renderer == r {
		r.t.renderer = nil
	}
}

func (r *renderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *renderer) vertical() bool {
	return r.t.location == container.TabLocationLeading || r.t.location == container.TabLocationTrailing
}

// Choose black or white using the contrast of the composited header fill.
func foreground(fill, base color.Color) color.Color {
	r, g, b, a := fill.RGBA()
	x, y, z, _ := base.RGBA()
	linear := func(f, b uint32) float64 {
		v := (float64(f) + float64(b)*float64(65535-a)/65535) / 65535
		if v <= .04045 {
			return v / 12.92
		}
		return math.Pow((v+.055)/1.055, 2.4)
	}
	if .2126*linear(r, x)+.7152*linear(g, y)+.0722*linear(b, z) > .179 {
		return color.Black
	}
	return color.White
}

func (r *renderer) rebuild() {
	t := r.t
	base := theme.ColorForWidget(theme.ColorNameBackground, t)
	pad := t.Theme().Size(theme.SizeNameInnerPadding)
	iconSize := t.Theme().Size(theme.SizeNameInlineIcon)
	r.page.FillColor = base
	r.content = nil
	if t.current != nil {
		if t.current.Color != nil {
			r.page.FillColor = t.current.Color
		}
		r.content = t.shared
		if r.content == nil {
			r.content = t.current.Content
		}
	}
	r.objects = []fyne.CanvasObject{r.page}
	if r.content != nil {
		r.objects = append(r.objects, r.content)
	}
	r.strip = fyne.Size{}
	if len(r.headers) != len(t.Items) {
		r.headers = make([]header, len(t.Items))
		for i := range r.headers {
			h := &r.headers[i]
			h.fill = canvas.NewRectangle(base)
			h.text = canvas.NewText("", color.Black)
			h.text.Alignment = fyne.TextAlignCenter
		}
	}
	for i, it := range t.Items {
		h := &r.headers[i]
		fill := it.Color
		if fill == nil {
			fill = theme.ColorForWidget(theme.ColorNameButton, t)
		}
		h.fill.FillColor = fill
		h.text.Text = it.Text
		h.text.TextSize = t.Theme().Size(theme.SizeNameText)
		h.text.Color = foreground(fill, base)
		if it.disabled {
			f := color.NRGBAModel.Convert(h.text.Color).(color.NRGBA)
			f.A = 110
			h.text.Color = f
		}
		h.text.Refresh()
		h.fill.Refresh()
		h.size = h.text.MinSize().AddWidthHeight(4*pad, 2*pad)
		r.objects = append(r.objects, h.fill, h.text)
		if it.Icon != nil {
			if h.icon == nil || h.icon.Resource != it.Icon {
				h.icon = canvas.NewImageFromResource(it.Icon)
				h.icon.FillMode = canvas.ImageFillContain
			}
			h.icon.Resize(fyne.NewSize(iconSize, iconSize))
			h.size.Width += iconSize + pad
			h.size.Height = max(h.size.Height, iconSize+2*pad)
			r.objects = append(r.objects, h.icon)
		} else {
			h.icon = nil
		}
		if r.vertical() {
			r.strip.Width = max(r.strip.Width, h.size.Width)
			r.strip.Height += h.size.Height
		} else {
			r.strip.Width += h.size.Width
			r.strip.Height = max(r.strip.Height, h.size.Height)
		}
		if it == t.current {
			r.marker.FillColor = h.text.Color
		}
	}
	if t.current != nil {
		r.objects = append(r.objects, r.marker)
	}
	r.marker.Refresh()
	r.page.Refresh()
}

func (r *renderer) MinSize() fyne.Size {
	var size fyne.Size
	if r.t.shared != nil {
		size = r.t.shared.MinSize()
	} else {
		for _, it := range r.t.Items {
			size = size.Max(it.Content.MinSize())
		}
	}
	if r.vertical() {
		return fyne.NewSize(size.Width+r.strip.Width, max(size.Height, r.strip.Height))
	}
	return fyne.NewSize(max(size.Width, r.strip.Width), size.Height+r.strip.Height)
}

func (r *renderer) Refresh() {
	r.rebuild()
	r.Layout(r.t.Size())
	canvas.Refresh(r.t)
}

func (r *renderer) Layout(size fyne.Size) {
	t := r.t
	body := size
	var origin, pos fyne.Position
	if r.vertical() {
		body.Width = max(0, size.Width-r.strip.Width)
		if t.location == container.TabLocationLeading {
			origin.X = r.strip.Width
		} else {
			pos.X = body.Width
		}
	} else {
		body.Height = max(0, size.Height-r.strip.Height)
		if t.location == container.TabLocationBottom {
			pos.Y = body.Height
		} else {
			origin.Y = r.strip.Height
		}
	}
	r.page.Move(origin)
	r.page.Resize(body)
	if r.content != nil {
		r.content.Move(origin)
		r.content.Resize(body)
	}
	pad := t.Theme().Size(theme.SizeNameInnerPadding)
	for i, h := range r.headers {
		s := h.size
		if r.vertical() {
			s.Width = r.strip.Width
		} else {
			s.Height = r.strip.Height
		}
		h.fill.Move(pos)
		h.fill.Resize(s)
		var inset float32
		if h.icon != nil {
			inset = h.icon.Size().Width + pad
			h.icon.Move(pos.AddXY(pad, (s.Height-h.icon.Size().Height)/2))
		}
		h.text.Move(pos.AddXY(inset, 0))
		h.text.Resize(s.AddWidthHeight(-inset, 0))
		if t.Items[i] == t.current {
			mark := pos
			if r.vertical() {
				r.marker.Resize(fyne.NewSize(3, s.Height))
				if t.location == container.TabLocationLeading {
					mark.X += s.Width - 3
				}
			} else {
				r.marker.Resize(fyne.NewSize(s.Width, 3))
				if t.location == container.TabLocationTop {
					mark.Y += s.Height - 3
				}
			}
			r.marker.Move(mark)
		}
		if r.vertical() {
			pos.Y += s.Height
		} else {
			pos.X += s.Width
		}
	}
	if t.pendingFocus && t.Visible() && !body.IsZero() {
		t.pendingFocus = false
		if !t.grid.RestoreFocus(t.states[t.current]) {
			t.pendingFocus = true
		}
	}
}

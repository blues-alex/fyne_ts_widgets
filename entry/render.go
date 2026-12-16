package entry

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/theme"
)

// Fyne's native validation indicator is hidden while the field has focus.
// Outline a rejected submission until the next edit or loss of focus.
type renderer struct {
	fyne.WidgetRenderer
	field      *Entry
	border     *canvas.Rectangle
	background *canvas.Rectangle
}

// SetBackgroundTint blends tint over the input background, leaving text,
// selection and indicators unchanged. Pass nil to restore the theme color.
func (e *Entry) SetBackgroundTint(tint color.Color) {
	var next color.RGBA64
	if tint != nil {
		next = color.RGBA64Model.Convert(tint).(color.RGBA64)
	}
	if e.backgroundTint == next {
		return
	}
	e.backgroundTint = next
	e.Refresh()
}

// CreateRenderer extends the native editor with a focused validation outline.
func (e *Entry) CreateRenderer() fyne.WidgetRenderer {
	border := canvas.NewRectangle(color.Transparent)
	border.Hide()
	native := e.Entry.CreateRenderer()
	r := &renderer{WidgetRenderer: native, field: e, border: border}
	// Fyne 2.8's Entry renderer places its input background first.
	if objects := native.Objects(); len(objects) > 0 {
		r.background, _ = objects[0].(*canvas.Rectangle)
	}
	r.tintBackground()
	return r
}

func (r *renderer) Objects() []fyne.CanvasObject {
	objects := r.WidgetRenderer.Objects()
	return append(objects[:len(objects):len(objects)], r.border)
}

func (r *renderer) Layout(size fyne.Size) {
	r.WidgetRenderer.Layout(size)
	r.border.Resize(size)
}

func (r *renderer) Refresh() {
	r.WidgetRenderer.Refresh()
	r.tintBackground()
	if !r.field.focused || !r.field.invalid || r.field.Disabled() {
		r.border.Hide()
		return
	}
	th := r.field.Theme()
	r.border.StrokeColor = th.Color(theme.ColorNameError, fyne.CurrentApp().Settings().ThemeVariant())
	r.border.StrokeWidth = th.Size(theme.SizeNameInputBorder)
	r.border.CornerRadius = th.Size(theme.SizeNameInputRadius)
	r.border.Show()
	r.border.Refresh()
}

func (r *renderer) tintBackground() {
	if r.background == nil || r.field.backgroundTint.A == 0 {
		return
	}
	red, green, blue, alpha := r.field.backgroundTint.RGBA()
	br, bg, bb, ba := r.background.FillColor.RGBA()
	left := 65535 - alpha
	r.background.FillColor = color.RGBA64{
		R: uint16(red + br*left/65535), G: uint16(green + bg*left/65535),
		B: uint16(blue + bb*left/65535), A: uint16(alpha + ba*left/65535),
	}
	r.background.Refresh()
}

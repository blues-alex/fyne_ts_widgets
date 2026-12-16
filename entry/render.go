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
	field  *Entry
	border *canvas.Rectangle
}

// CreateRenderer extends the native editor with a focused validation outline.
func (e *Entry) CreateRenderer() fyne.WidgetRenderer {
	border := canvas.NewRectangle(color.Transparent)
	border.Hide()
	return &renderer{e.Entry.CreateRenderer(), e, border}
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

package table

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type renderer struct {
	t                *Table
	objects          []fyne.CanvasObject
	cells            []*container.ThemeOverride
	baseTheme        fyne.Theme
	measures         []*widget.Label
	rowMark, colMark *canvas.Rectangle
	unlisten         func()
}

// CreateRenderer builds a view without copying any of the grid's editors.
func (t *Table) CreateRenderer() fyne.WidgetRenderer {
	r := &renderer{
		t: t, baseTheme: t.Theme(),
		rowMark: canvas.NewRectangle(color.Transparent),
		colMark: canvas.NewRectangle(color.Transparent),
	}
	g := t.grid
	for i := range g.Rows() {
		for j := range g.Cols() {
			th := &cellTheme{Theme: r.baseTheme}
			r.cells = append(r.cells, container.NewThemeOverride(g.At(i, j), th))
		}
	}
	r.unlisten = g.AddFocusListener(func() {
		if t.follow {
			r.paint()
		}
	})
	r.rebuild()
	r.Layout(t.Size())
	return r
}

func (r *renderer) Destroy()                     { r.unlisten() }
func (r *renderer) Objects() []fyne.CanvasObject { return r.objects }

func (r *renderer) rebuild() {
	t := r.t
	r.objects = []fyne.CanvasObject{r.rowMark, r.colMark}
	if corner := t.visibleCorner(); corner != nil {
		r.objects = append(r.objects, corner)
	}
	for _, l := range t.ColumnLabels {
		r.objects = append(r.objects, l)
	}
	for _, l := range t.RowLabels {
		r.objects = append(r.objects, l)
	}
	for _, c := range r.cells {
		r.objects = append(r.objects, c)
	}
}

func (r *renderer) Refresh() {
	// Fyne refreshes children before their parent. Rebase the overrides and
	// invalidate cached editor and off-screen heading sizes before layout.
	if th := r.t.Theme(); th != r.baseTheme {
		r.baseTheme = th
		for _, cell := range r.cells {
			cell.Theme.(*cellTheme).Theme = th
			cell.Content.Refresh()
		}
		r.measures = nil
	}
	r.rebuild()
	r.Layout(r.t.Size())
	canvas.Refresh(r.t)
}

// Only tint the input background. An overlay above an editor would also tint
// its text, caret, selection, focus ring and validation indicator.
type cellTheme struct {
	fyne.Theme
	tint color.RGBA64
}

func (t *cellTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	base := t.Theme.Color(name, variant)
	if name != theme.ColorNameInputBackground || t.tint.A == 0 {
		return base
	}
	// color.Color.RGBA returns premultiplied components.
	r, g, b, a := base.RGBA()
	left := uint32(65535 - t.tint.A)
	return color.RGBA64{
		R: t.tint.R + uint16(r*left/65535), G: t.tint.G + uint16(g*left/65535),
		B: t.tint.B + uint16(b*left/65535), A: t.tint.A + uint16(a*left/65535),
	}
}

func (r *renderer) paint() {
	t := r.t
	row, col := t.row, t.col
	if t.follow {
		var ok bool
		row, col, ok = t.grid.Focused()
		if !ok {
			row, col = -1, -1
		}
	}
	primary := t.Theme().Color(theme.ColorNamePrimary, fyne.CurrentApp().Settings().ThemeVariant())
	resolve := func(c color.Color, alpha uint8) color.RGBA64 {
		if c == nil {
			p := color.NRGBAModel.Convert(primary).(color.NRGBA)
			p.A = alpha
			c = p
		}
		return color.RGBA64Model.Convert(c).(color.RGBA64)
	}
	rowColor, colColor := resolve(t.style.RowHighlight, 40), resolve(t.style.ColumnHighlight, 40)
	for i, cell := range r.cells {
		th := cell.Theme.(*cellTheme)
		var tint color.RGBA64
		switch {
		case i/t.grid.Cols() == row:
			tint = rowColor
		case i%t.grid.Cols() == col:
			tint = colColor
		}
		if th.tint != tint {
			th.tint = tint
			cell.Content.Refresh()
		}
	}
	if row >= 0 && len(t.RowLabels) > 0 {
		mark(r.rowMark, t.RowLabels[row], resolve(t.style.RowLabelHighlight, 96))
	} else {
		r.rowMark.Hide()
	}
	if col >= 0 && len(t.ColumnLabels) > 0 {
		mark(r.colMark, t.ColumnLabels[col], resolve(t.style.ColumnLabelHighlight, 96))
	} else {
		r.colMark.Hide()
	}
}

func mark(rect *canvas.Rectangle, label fyne.CanvasObject, c color.Color) {
	rect.FillColor = c
	rect.Move(label.Position())
	rect.Resize(label.Size())
	rect.Show()
	rect.Refresh()
}

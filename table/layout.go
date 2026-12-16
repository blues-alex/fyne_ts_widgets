package table

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/blues-alex/fyne_ts_widgets/entry"
)

type geometry struct {
	widths, heights []float32
	left, top, gap  float32
}

func (r *renderer) measure() geometry {
	t := r.t
	th := t.Theme()
	textSize := th.Size(theme.SizeNameText)
	digit := fyne.MeasureText("0", textSize, fyne.TextStyle{}).Width
	m := geometry{widths: make([]float32, t.grid.Cols()), heights: make([]float32, t.grid.Rows()), gap: max(th.Size(theme.SizeNamePadding), digit)}
	if corner := t.visibleCorner(); corner != nil {
		s := corner.MinSize()
		m.left, m.top = s.Width, s.Height
	}
	for i, l := range t.RowLabels {
		s := l.MinSize()
		m.left = max(m.left, s.Width)
		m.heights[i] = s.Height
	}
	for i, cell := range r.cells {
		row, col := i/len(m.widths), i%len(m.widths)
		minSize := cell.Content.MinSize()
		if e, ok := cell.Content.(*entry.Entry); ok {
			// Fyne reserves one 'M' plus padding and any icons for an Entry.
			// Replace only that glyph allowance, leaving all the insets intact.
			width := func(s string) float32 { return fyne.MeasureText(s, textSize, e.TextStyle).Width }
			minSize.Width += max(0, max(width("100.0"), width("100,0"))-width("M"))
		}
		m.widths[col] = max(m.widths[col], minSize.Width)
		m.heights[row] = max(m.heights[row], minSize.Height)
	}
	return m
}

func span(sizes []float32, gap float32) float32 {
	total := float32(len(sizes)-1) * gap
	for _, s := range sizes {
		total += s
	}
	return total
}

func (r *renderer) MinSize() fyne.Size {
	m := r.measure()
	width, height := span(m.widths, m.gap), span(m.heights, m.gap)
	if len(r.t.RowLabels) > 0 {
		width += m.left + m.gap
	}
	if len(r.t.ColumnLabels) > 0 {
		// Ask Fyne to wrap at each column's minimum without resizing the live
		// headers. MinSize may be queried even when the window is much wider.
		for i, l := range r.t.ColumnLabels {
			if i >= len(r.measures) {
				r.measures = append(r.measures, widget.NewLabel(""))
			}
			probe := r.measures[i]
			if probe.Text != l.Text || probe.TextStyle != l.TextStyle || probe.SizeName != l.SizeName || probe.Wrapping != l.Wrapping {
				probe.TextStyle, probe.SizeName, probe.Wrapping = l.TextStyle, l.SizeName, l.Wrapping
				probe.SetText(l.Text)
			}
			probe.Resize(fyne.NewSize(m.widths[i], 1))
			m.top = max(m.top, probe.MinSize().Height)
		}
		height += m.top + m.gap
	}
	return fyne.NewSize(width, height)
}

func place(o fyne.CanvasObject, x, y, w, h float32) {
	o.Move(fyne.NewPos(x, y))
	o.Resize(fyne.NewSize(w, h))
}

func (r *renderer) Layout(size fyne.Size) {
	t := r.t
	m := r.measure()
	cols := len(m.widths)
	free := size.Width - span(m.widths, m.gap)
	if len(t.RowLabels) > 0 {
		free -= m.left + m.gap
		cols++
	}
	extra := max(0, free/float32(cols))
	var left, top float32
	if len(t.RowLabels) > 0 {
		m.left += extra
		left = m.left + m.gap
	}
	for i := range m.widths {
		m.widths[i] += extra
	}
	if len(t.ColumnLabels) > 0 {
		for i, l := range t.ColumnLabels {
			l.Resize(fyne.NewSize(m.widths[i], l.Size().Height))
			m.top = max(m.top, l.MinSize().Height)
		}
		x := left
		for i, l := range t.ColumnLabels {
			place(l, x, 0, m.widths[i], m.top)
			x += m.widths[i] + m.gap
		}
		top = m.top + m.gap
	}
	if corner := t.visibleCorner(); corner != nil {
		place(corner, 0, 0, m.left, m.top)
	}
	extra = max(0, (size.Height-top-span(m.heights, m.gap))/float32(len(m.heights)))
	y := top
	for row, h := range m.heights {
		h += extra
		if len(t.RowLabels) > 0 {
			place(t.RowLabels[row], 0, y, m.left, h)
		}
		x := left
		for col, w := range m.widths {
			place(r.cells[row*len(m.widths)+col], x, y, w, h)
			x += w + m.gap
		}
		y += h + m.gap
	}
	r.paint()
}

// Package table lays out the original fields of an entry.Grid with optional
// headers, a corner control and focus or programmatic highlighting.
package table

import (
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
	"github.com/blues-alex/fyne_ts_widgets/entry"
)

// Table displays a fixed grid. Use SetText on individual labels followed by
// Refresh, or replace a complete set with SetRowLabels or SetColumnLabels.
type Table struct {
	widget.BaseWidget
	RowLabels, ColumnLabels []*widget.Label

	grid     *entry.Grid
	corner   fyne.CanvasObject
	style    Style
	follow   bool
	row, col int
}

// Style specifies translucent background colors. Nil colors follow the theme.
type Style struct {
	RowHighlight, ColumnHighlight           color.Color
	RowLabelHighlight, ColumnLabelHighlight color.Color
}

// New displays a grid created with entry.NewGrid. By default the crosshair
// follows keyboard focus and the table has no headers.
func New(grid *entry.Grid) *Table {
	if grid == nil || grid.Rows() == 0 || grid.Cols() == 0 {
		panic("table: expected a non-empty entry.Grid")
	}
	t := &Table{grid: grid, follow: true}
	t.ExtendBaseWidget(t)
	return t
}

// SetRowLabels sets all row labels. No arguments removes the label column.
func (t *Table) SetRowLabels(labels ...string) error {
	return t.setLabels(&t.RowLabels, labels, t.grid.Rows(), false)
}

// SetColumnLabels sets all column headings. No arguments removes the header row.
func (t *Table) SetColumnLabels(labels ...string) error {
	return t.setLabels(&t.ColumnLabels, labels, t.grid.Cols(), true)
}

func (t *Table) setLabels(dst *[]*widget.Label, texts []string, count int, wrap bool) error {
	if len(texts) != 0 && len(texts) != count {
		return fmt.Errorf("table: got %d labels, want %d", len(texts), count)
	}
	labels := make([]*widget.Label, len(texts))
	for i, s := range texts {
		l := widget.NewLabel(s)
		if wrap {
			l.Wrapping = fyne.TextWrapWord
			l.Alignment = fyne.TextAlignCenter
		}
		labels[i] = l
	}
	*dst = labels
	t.Refresh()
	return nil
}

// SetCorner installs an optional control where the two sets of labels meet.
// It is retained while either set is absent. Pass nil to remove it.
func (t *Table) SetCorner(obj fyne.CanvasObject) {
	t.corner = obj
	t.Refresh()
}

func (t *Table) visibleCorner() fyne.CanvasObject {
	if len(t.RowLabels) == 0 || len(t.ColumnLabels) == 0 || t.corner == nil || !t.corner.Visible() {
		return nil
	}
	return t.corner
}

// FollowFocus restores the crosshair at the currently focused cell, if any.
func (t *Table) FollowFocus() {
	t.follow = true
	t.Refresh()
}

// HighlightColumn replaces the crosshair with a zero-based column highlight.
func (t *Table) HighlightColumn(col int) error {
	if col < 0 || col >= t.grid.Cols() {
		return fmt.Errorf("table: column %d outside grid", col)
	}
	t.highlight(-1, col)
	return nil
}

// HighlightRow replaces the crosshair with a zero-based row highlight.
func (t *Table) HighlightRow(row int) error {
	if row < 0 || row >= t.grid.Rows() {
		return fmt.Errorf("table: row %d outside grid", row)
	}
	t.highlight(row, -1)
	return nil
}

// ClearHighlight turns off highlighting without moving keyboard focus.
func (t *Table) ClearHighlight() { t.highlight(-1, -1) }

func (t *Table) highlight(row, col int) {
	t.follow, t.row, t.col = false, row, col
	t.Refresh()
}

// SetStyle replaces the highlight colors. Style{} restores theme defaults.
func (t *Table) SetStyle(style Style) {
	t.style = style
	t.Refresh()
}

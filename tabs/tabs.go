// Package tabs provides colored Fyne tabs with independent content or a shared
// grid and plot. Like other Fyne widgets, Tabs is controlled on the UI thread.
package tabs

import (
	"errors"
	"fmt"
	"image/color"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/widget"
	"github.com/blues-alex/fyne_ts_widgets/entry"
	"github.com/blues-alex/fyne_ts_widgets/plot"
)

// TabItem describes one page. Use Content with New and Data with NewShared.
type TabItem struct {
	Text     string
	Icon     fyne.Resource
	Color    color.Color
	Content  fyne.CanvasObject
	Data     *Data
	disabled bool
}

// Disabled reports whether this page is unavailable for selection.
func (item *TabItem) Disabled() bool { return item.disabled }

// Data contains the row-major grid bindings and optional plot sources.
type Data struct {
	Cells  [][]binding.DataItem
	Series []plot.Series
}

// FloatRows shares each row's bindings between the grid and one plot series.
func FloatRows(rows ...[]binding.Float) *Data {
	d := &Data{Cells: make([][]binding.DataItem, len(rows)), Series: make([]plot.Series, len(rows))}
	for i, row := range rows {
		d.Cells[i] = make([]binding.DataItem, len(row))
		for j, b := range row {
			d.Cells[i][j] = b
		}
		d.Series[i].Y = plot.Cells(row...)
	}
	return d
}

// Hex parses a constant RRGGBB or RRGGBBAA color, with optional #.
// It panics on invalid input. Use ParseHex for user input.
func Hex(s string) color.NRGBA { return plot.Hex(s) }

// ParseHex accepts the same formats as Hex and reports invalid colors.
func ParseHex(s string) (color.NRGBA, error) { return plot.ParseHex(s) }

// Tabs displays a strip of page headers and the selected page. Change the
// order through SetItems; after editing Text or Icon call Refresh.
type Tabs struct {
	widget.BaseWidget
	Items                    []*TabItem
	OnSelected, OnUnselected func(*TabItem)
	OnError                  func(error)

	current                *TabItem
	location               container.TabLocation
	shared                 fyne.CanvasObject
	grid                   *entry.Grid
	chart                  *plot.Plot
	states                 map[*TabItem]entry.GridState
	plotTint, pendingFocus bool
	renderer               *renderer
}

// New creates a tab strip with separate content for each page.
func New(items ...*TabItem) (*Tabs, error) { return newTabs(&Tabs{}, items) }

// NewShared reuses content and its grid and optional chart for every page.
func NewShared(content fyne.CanvasObject, grid *entry.Grid, chart *plot.Plot, items ...*TabItem) (*Tabs, error) {
	if content == nil || grid == nil || grid.Rows() == 0 {
		return nil, errors.New("tabs: missing shared content or grid")
	}
	return newTabs(&Tabs{shared: content, grid: grid, chart: chart, states: make(map[*TabItem]entry.GridState)}, items)
}

func newTabs(t *Tabs, items []*TabItem) (*Tabs, error) {
	t.ExtendBaseWidget(t)
	if err := t.SetItems(items); err != nil {
		return nil, err
	}
	// There is no selection transition to detach pre-bound widgets when
	// the initial list is empty or every item is disabled.
	if t.current == nil {
		t.Unbind()
	}
	return t, nil
}

// Selected returns the active page, or nil if no page is enabled.
func (t *Tabs) Selected() *TabItem { return t.current }

// SelectedIndex returns the zero-based active index, or -1.
func (t *Tabs) SelectedIndex() int { return slices.Index(t.Items, t.current) }

// Select activates a page by identity, independent of its position.
func (t *Tabs) Select(item *TabItem) error { return t.SelectIndex(slices.Index(t.Items, item)) }

func (t *Tabs) item(i int) (*TabItem, error) {
	if i < 0 || i >= len(t.Items) {
		return nil, fmt.Errorf("tabs: invalid index %d", i)
	}
	return t.Items[i], nil
}

// SelectIndex synchronously switches the active data sources and page.
func (t *Tabs) SelectIndex(i int) error {
	item, err := t.item(i)
	if err != nil {
		return err
	}
	if item.disabled {
		return fmt.Errorf("tabs: disabled page %d", i)
	}
	if item == t.current {
		return nil
	}
	return t.activate(t.Items, item)
}

// Append adds a page, activating it if the strip had no available page.
func (t *Tabs) Append(item *TabItem) error {
	return t.SetItems(append(slices.Clip(t.Items), item))
}

// SetItems validates the entire replacement before switching. Reordering
// existing items preserves the selection and their saved editing state.
func (t *Tabs) SetItems(items []*TabItem) error {
	seen := make(map[*TabItem]bool, len(items))
	var next *TabItem
	for i, it := range items {
		if it == nil || seen[it] {
			return fmt.Errorf("tabs: nil or duplicate page %d", i)
		}
		seen[it] = true
		if t.grid == nil {
			if it.Content == nil {
				return fmt.Errorf("tabs: page %d has no content", i)
			}
		} else {
			if it.Data == nil {
				return fmt.Errorf("tabs: page %d has no data", i)
			}
			if err := t.grid.CheckBindings(it.Data.Cells); err != nil {
				return fmt.Errorf("tabs: page %d: %w", i, err)
			}
		}
		if !it.disabled && (next == nil || it == t.current) {
			next = it
		}
	}
	if err := t.activate(slices.Clone(items), next); err != nil {
		return err
	}
	for it := range t.states {
		if !seen[it] {
			delete(t.states, it)
		}
	}
	return nil
}

// Remove drops a page and its editing state, leaving application data intact.
func (t *Tabs) Remove(item *TabItem) error { return t.RemoveIndex(slices.Index(t.Items, item)) }

// RemoveIndex prefers the next available page, then the preceding one.
func (t *Tabs) RemoveIndex(i int) error {
	item, err := t.item(i)
	if err != nil {
		return err
	}
	items := slices.Delete(slices.Clone(t.Items), i, i+1)
	next := t.current
	if item == next {
		next = nil
		for j, it := range items {
			if !it.disabled {
				next = it
				if j >= i {
					break
				}
			}
		}
	}
	if err := t.activate(items, next); err != nil {
		return err
	}
	delete(t.states, item)
	return nil
}

// EnableItem makes a page available again.
func (t *Tabs) EnableItem(item *TabItem) error { return t.EnableIndex(slices.Index(t.Items, item)) }

// EnableIndex enables a page by position.
func (t *Tabs) EnableIndex(i int) error { return t.setDisabled(i, false) }

// DisableItem disables a page while preserving its drafts.
func (t *Tabs) DisableItem(item *TabItem) error { return t.DisableIndex(slices.Index(t.Items, item)) }

// DisableIndex disables a page by position.
func (t *Tabs) DisableIndex(i int) error { return t.setDisabled(i, true) }

func (t *Tabs) setDisabled(i int, disabled bool) error {
	it, err := t.item(i)
	if err != nil || it.disabled == disabled {
		return err
	}
	it.disabled = disabled
	if err := t.SetItems(t.Items); err != nil {
		it.disabled = !disabled
		return err
	}
	return nil
}

func (t *Tabs) activate(items []*TabItem, next *TabItem) error {
	previous := t.current
	if previous != next && t.grid != nil {
		var cells [][]binding.DataItem
		var series []plot.Series
		if next != nil {
			cells, series = next.Data.Cells, next.Data.Series
		}
		old, err := t.grid.SwitchBindings(cells, t.states[next])
		if err != nil {
			return fmt.Errorf("tabs: page %d: %w", slices.Index(items, next), err)
		}
		if previous != nil {
			t.states[previous] = old
		}
		if t.chart != nil {
			t.chart.SetSeries(series...)
		}
		t.pendingFocus = next != nil
	}
	t.Items, t.current = items, next
	if t.plotTint {
		t.updatePlotBackground()
	}
	if t.renderer != nil {
		t.Refresh()
	}
	if previous != next {
		if previous != nil && t.OnUnselected != nil {
			t.OnUnselected(previous)
		}
		if next != nil && t.OnSelected != nil {
			t.OnSelected(next)
		}
	}
	return nil
}

// SetTabLocation puts the strip above, below, to the left or to the right.
func (t *Tabs) SetTabLocation(location container.TabLocation) {
	t.location = location
	t.Refresh()
}

// SetColor changes the page and header fill. Nil restores theme colors.
func (t *Tabs) SetColor(index int, c color.Color) error {
	it, err := t.item(index)
	if err != nil {
		return err
	}
	it.Color = c
	if it == t.current && t.plotTint {
		t.updatePlotBackground()
	}
	t.Refresh()
	return nil
}

// SetPlotBackgroundFromTab opts into using the selected color behind the plot.
func (t *Tabs) SetPlotBackgroundFromTab(enabled bool) {
	t.plotTint = enabled
	t.updatePlotBackground()
}

func (t *Tabs) updatePlotBackground() {
	if t.chart == nil {
		return
	}
	var c color.Color
	if t.plotTint && t.current != nil {
		c = t.current.Color
	}
	t.chart.SetBackgroundOverride(c)
}

// Unbind releases all shared sources when the view is permanently removed.
func (t *Tabs) Unbind() {
	if t.grid == nil {
		return
	}
	t.pendingFocus = false
	t.grid.Unbind()
	clear(t.states)
	if t.chart != nil {
		t.chart.SetSeries()
		if t.plotTint {
			t.SetPlotBackgroundFromTab(false)
		}
	}
}

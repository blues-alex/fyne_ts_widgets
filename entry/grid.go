package entry

import (
	"errors"
	"fmt"

	"fyne.io/fyne/v2"
)

// TabOrder defines traversal without changing cell indices.
type TabOrder uint8

const (
	ByRow    TabOrder = iota // Left to right, then down.
	ByColumn                 // Top to bottom, then right.
)

type cell interface {
	Field
	prepare(any) (func() error, error)
	editors() []*Entry
}

func (e *Entry) editors() []*Entry { return []*Entry{e} }

// Grid manages addresses and keyboard focus independently of visual layout.
type Grid struct {
	// OnFocusChanged runs after a different logical cell becomes current.
	OnFocusChanged func(row, col int)
	rows, cols     int
	fields         []cell
	current        int
	currentPart    int
	order          TabOrder
	focusListeners map[*func()]struct{}
}

// NewGrid registers rows*cols distinct fields in row-major order.
func NewGrid(rows, cols int, fields ...Field) (*Grid, error) {
	if rows < 1 || cols < 1 || len(fields)/cols != rows || len(fields)%cols != 0 {
		return nil, errors.New("entry: invalid grid dimensions or field count")
	}
	g := &Grid{rows: rows, cols: cols, current: -1}
	seen := make(map[Field]bool, len(fields))
	for i, f := range fields {
		field, ok := f.(cell)
		if !ok || field == (*Entry)(nil) || field == (*IPv4)(nil) || seen[field] {
			return nil, fmt.Errorf("entry: invalid or duplicate field %d", i)
		}
		for _, e := range field.editors() {
			if e.grid != nil {
				return nil, fmt.Errorf("entry: field %d already belongs to a grid", i)
			}
		}
		seen[field] = true
		g.fields = append(g.fields, field)
	}
	for i, f := range g.fields {
		for _, e := range f.editors() {
			e.grid = g
			e.index = i
		}
	}
	return g, nil
}

// Rows returns the number of rows.
func (g *Grid) Rows() int { return g.rows }

// Cols returns the number of columns.
func (g *Grid) Cols() int { return g.cols }

// At returns the original field, or nil outside the grid.
func (g *Grid) At(row, col int) Field {
	if row < 0 || row >= g.rows || col < 0 || col >= g.cols {
		return nil
	}
	return g.fields[row*g.cols+col]
}

// SetColumn checks every non-nil value before writing in row order. A failed
// binding write is reported with coordinates and does not undo earlier writes.
func (g *Grid) SetColumn(col int, values ...any) error {
	if col < 0 || col >= g.cols || len(values) != g.rows {
		return errors.New("entry: invalid column or value count")
	}
	writes := make([]func() error, g.rows)
	for r, v := range values {
		if v == nil {
			continue
		}
		write, err := g.fields[r*g.cols+col].prepare(v)
		if err != nil {
			return fmt.Errorf("entry: cell (%d, %d): %w", r, col, err)
		}
		writes[r] = write
	}
	for r, write := range writes {
		if write == nil {
			continue
		}
		if err := write(); err != nil {
			return fmt.Errorf("entry: cell (%d, %d): %w", r, col, err)
		}
	}
	return nil
}

// Current returns the most recently focused address, even after leaving the grid.
func (g *Grid) Current() (row, col int, ok bool) {
	if g.current < 0 {
		return 0, 0, false
	}
	return g.current / g.cols, g.current % g.cols, true
}

// Index returns the most recently focused row-major index.
func (g *Grid) Index() (int, bool) { return g.current, g.current >= 0 }

// Focused reports an address only while the grid actually has keyboard focus.
func (g *Grid) Focused() (row, col int, ok bool) {
	if g.current >= 0 {
		for _, e := range g.fields[g.current].editors() {
			if e.focused {
				return g.Current()
			}
		}
	}
	return 0, 0, false
}

// AddFocusListener observes editor focus gains and losses, including re-entry
// into the current cell. Read Focused in fn. Call the returned function to stop.
func (g *Grid) AddFocusListener(fn func()) func() {
	if g.focusListeners == nil {
		g.focusListeners = make(map[*func()]struct{})
	}
	g.focusListeners[&fn] = struct{}{}
	return func() { delete(g.focusListeners, &fn) }
}

func (g *Grid) notifyFocus() {
	for fn := range g.focusListeners {
		(*fn)()
	}
}

func (g *Grid) selectCell(i int) {
	if g.current == i {
		return
	}
	g.current = i
	if g.OnFocusChanged != nil {
		g.OnFocusChanged(i/g.cols, i%g.cols)
	}
}

// Focus selects the field at a zero-based address.
func (g *Grid) Focus(row, col int) error {
	if g.At(row, col) == nil {
		return errors.New("entry: address outside grid")
	}
	return g.FocusIndex(row*g.cols + col)
}

// FocusIndex selects a field by row-major index, committing the previous cell.
func (g *Grid) FocusIndex(index int) error {
	if index < 0 || index >= len(g.fields) {
		return errors.New("entry: index outside grid")
	}
	if _, _, ok := g.Focused(); ok && g.current != index {
		if err := g.fields[g.current].Commit(); err != nil {
			return err
		}
	}
	if !g.focus(index, false) {
		return errors.New("entry: cell unavailable")
	}
	return nil
}

func (g *Grid) focus(i int, back bool) bool {
	f := g.fields[i]
	if !f.Visible() {
		return false
	}
	editors := f.editors()
	if back {
		return editors[len(editors)-1].focus()
	}
	return editors[0].focus()
}

// SetTabOrder chooses the order used by Tab and Shift+Tab. Default: ByRow.
func (g *Grid) SetTabOrder(order TabOrder) { g.order = order }

func (g *Grid) move(i int, back bool) bool {
	step := 1
	if back {
		step = -1
	}
	if g.order == ByColumn {
		i = i%g.cols*g.rows + i/g.cols
	}
	for i += step; i >= 0 && i < len(g.fields); i += step {
		target := i
		if g.order == ByColumn {
			target = i%g.rows*g.cols + i/g.rows
		}
		if g.focus(target, back) {
			return true
		}
	}
	return false
}

func (e *Entry) canvas() fyne.Canvas { return fyne.CurrentApp().Driver().CanvasForObject(e) }

func (e *Entry) focus() bool {
	if e.Disabled() || !e.Visible() {
		return false
	}
	c := e.canvas()
	if c == nil {
		return false
	}
	if c.Focused() == e {
		e.selectAll()
	} else {
		c.Focus(e)
	}
	return c.Focused() == e
}

func (e *Entry) leave(back bool) {
	if e.grid != nil && e.grid.move(e.index, back) {
		return
	}
	if c := e.canvas(); c != nil {
		if back {
			c.FocusPrevious()
		} else {
			c.FocusNext()
		}
	}
}

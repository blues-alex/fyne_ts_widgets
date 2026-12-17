package entry

import (
	"fmt"
	"reflect"
	"strings"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/driver/desktop"
)

// GridState holds the editing state of one data set, not a copy of its values.
// Its zero value represents a first visit.
type GridState struct {
	grid                       *Grid
	index, part, caret, anchor int
	edits                      map[int]edit
}

type edit struct {
	text, saved string
	draft       bool
}

// CheckBindings validates the shape and types of a matrix without subscribing.
func (g *Grid) CheckBindings(data [][]binding.DataItem) error {
	if len(data) != g.rows {
		return fmt.Errorf("entry: got %d rows, want %d", len(data), g.rows)
	}
	for r, row := range data {
		if len(row) != g.cols {
			return fmt.Errorf("entry: row %d has %d columns, want %d", r, len(row), g.cols)
		}
		for c, b := range row {
			var ok bool
			switch g.fields[r*g.cols+c].editors()[0].kind {
			case text, octet:
				_, ok = b.(binding.String)
			case integer:
				_, ok = b.(binding.Int)
			case decimal:
				_, ok = b.(binding.Float)
			}
			if !ok || (reflect.ValueOf(b).Kind() == reflect.Pointer && reflect.ValueOf(b).IsNil()) {
				return fmt.Errorf("entry: incompatible binding %T at (%d, %d)", b, r, c)
			}
		}
	}
	return nil
}

// SwitchBindings reads the entire matrix before replacing any binding. It returns
// the outgoing state for a later visit. Pass nil data to detach all fields.
// Call RestoreFocus once the incoming page is on a canvas.
func (g *Grid) SwitchBindings(data [][]binding.DataItem, state GridState) (GridState, error) {
	if state.grid != nil && state.grid != g {
		return GridState{}, fmt.Errorf("entry: state belongs to another grid")
	}
	var values []string
	if data != nil {
		if err := g.CheckBindings(data); err != nil {
			return GridState{}, err
		}
		values = make([]string, len(g.fields))
		for r, row := range data {
			for c, b := range row {
				s, err := readBinding(b)
				if err != nil {
					return GridState{}, fmt.Errorf("entry: read (%d, %d): %w", r, c, err)
				}
				values[r*g.cols+c] = s
			}
		}
	}
	old := g.snapshot()
	g.Unbind()
	if data == nil {
		return old, nil
	}
	for i, f := range g.fields {
		v := valueOf(f)
		v.saved = values[i]
		s := v.saved
		if prev, ok := state.edits[i]; ok && (prev.draft || prev.saved == s) {
			s = prev.text
		}
		b := data[i/g.cols][i%g.cols]
		switch e := f.(type) {
		case *Entry:
			e.load(s)
			v.subscribe(b, e.display)
		case *IPv4:
			e.auto = false
			parts := strings.Split(s, ".")
			if len(parts) != 4 || (s == v.saved && address(s) != nil) {
				parts = []string{"", "", "", ""}
			}
			for j, part := range e.parts {
				part.load(parts[j])
			}
			v.subscribe(b, e.display)
		}
	}
	return old, nil
}

func valueOf(f cell) *storedValue {
	if ip, ok := f.(*IPv4); ok {
		return &ip.value
	}
	return &f.(*Entry).value
}

// Unbind disconnects all fields without changing their displayed values.
func (g *Grid) Unbind() {
	for _, f := range g.fields {
		valueOf(f).unbind()
	}
}

func (g *Grid) snapshot() GridState {
	s := GridState{grid: g, index: g.current, part: g.currentPart, edits: make(map[int]edit)}
	for i, f := range g.fields {
		saved := valueOf(f).saved
		switch e := f.(type) {
		case *Entry:
			if e.Text != saved {
				s.edits[i] = edit{e.Text, saved, e.check(e.Text) != nil || e.canonical(e.Text) != saved}
			}
		case *IPv4:
			if text := e.Text(); text != saved && !(text == "..." && saved == "") {
				s.edits[i] = edit{text, saved, true}
			}
		}
	}
	if s.index >= 0 {
		e := g.fields[s.index].editors()[s.part]
		if c := e.canvas(); c != nil && c.Focused() == e {
			c.Unfocus()
		}
		s.anchor, s.caret = e.takeSelection()
	}
	return s
}

// Refocus returns to the last editor after a click outside the grid, keeping
// its selection instead of selecting the entire value as Focus normally does.
func (g *Grid) Refocus() {
	if g.current < 0 || !g.fields[g.current].Visible() {
		return
	}
	e := g.fields[g.current].editors()[g.currentPart]
	if e.focused || e.Disabled() || !e.Visible() {
		return
	}
	anchor, caret := e.takeSelection()
	if e.focus() {
		e.restoreSelection(anchor, caret)
	}
}

func (e *Entry) takeSelection() (anchor, caret int) {
	anchor, caret = e.CursorColumn, e.CursorColumn
	if n := utf8.RuneCountInString(e.SelectedText()); n > 0 {
		// Collapse to the left edge to distinguish forward and backward
		// selections even when the same substring occurs twice.
		e.Entry.TypedKey(&fyne.KeyEvent{Name: fyne.KeyLeft})
		anchor = e.CursorColumn
		if anchor == caret {
			anchor += n
		}
	}
	return anchor, caret
}

func (e *Entry) load(text string) {
	// SetText resets undo even when both data sets contain identical text.
	e.updating = true
	e.invalid = false
	e.Entry.SetText(text)
	e.updating = false
}

// RestoreFocus selects the remembered editor, or the first available editor.
// It returns false if the canvas is not yet ready for focus.
func (g *Grid) RestoreFocus(state GridState) bool {
	if state.grid == g && state.index >= 0 {
		f := g.fields[state.index]
		e := f.editors()[state.part]
		if f.Visible() && e.focus() {
			e.restoreSelection(state.anchor, state.caret)
			return true
		}
	}
	for _, f := range g.fields {
		e := f.editors()[0]
		if f.Visible() && e.Visible() && !e.Disabled() {
			return e.focus()
		}
	}
	return true // no eligible editor; do not claim focus on a later resize
}

func (e *Entry) restoreSelection(anchor, caret int) {
	n := utf8.RuneCountInString(e.Text)
	anchor, caret = min(anchor, n), min(caret, n)
	if anchor == 0 && caret == n {
		return // focus already selected all
	}
	e.Entry.TypedKey(&fyne.KeyEvent{Name: fyne.KeyHome})
	// One arrow event synchronizes Fyne's internal cursor with CursorColumn.
	move := func(pos int) {
		if pos == 0 {
			e.CursorColumn = 1
			e.Entry.TypedKey(&fyne.KeyEvent{Name: fyne.KeyLeft})
		} else {
			e.CursorColumn = pos - 1
			e.Entry.TypedKey(&fyne.KeyEvent{Name: fyne.KeyRight})
		}
	}
	move(anchor)
	if caret != anchor {
		shift := &fyne.KeyEvent{Name: desktop.KeyShiftLeft}
		e.Entry.KeyDown(shift)
		move(caret)
		e.Entry.KeyUp(shift)
	}
}

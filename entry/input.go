package entry

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/driver/mobile"
)

func (e *Entry) selectAll() { e.Entry.TypedShortcut(&fyne.ShortcutSelectAll{}) }

// FocusGained selects the entire value for immediate replacement.
func (e *Entry) FocusGained() {
	e.focused = true
	e.Entry.FocusGained()
	e.selectAll()
	if e.grid != nil {
		e.grid.currentPart = e.part
		e.grid.selectCell(e.index)
		e.grid.notifyFocus()
	}
}

// FocusLost preserves drafts, including their validation status.
func (e *Entry) FocusLost() {
	e.focused = false
	e.shift = false
	if e.ip != nil {
		e.ip.auto = false
	}
	e.Entry.FocusLost()
	if e.grid != nil {
		e.grid.notifyFocus()
	}
}

// MouseDown preserves select-all on the first click, then allows normal editing.
func (e *Entry) MouseDown(m *desktop.MouseEvent) {
	if !e.focused && !e.Disabled() && m.Button == desktop.MouseButtonPrimary && e.focus() {
		return
	}
	e.Entry.MouseDown(m)
}

// TouchDown implements the same first-tap behaviour on touch devices.
func (e *Entry) TouchDown(ev *mobile.TouchEvent) {
	if !e.focused && e.focus() {
		return
	}
	e.Entry.TouchDown(ev)
}

// AcceptsTab lets the field validate before advancing the keyboard focus.
func (e *Entry) AcceptsTab() bool { return true }

// KeyDown tracks Shift for drivers without CurrentKeyModifiers.
func (e *Entry) KeyDown(k *fyne.KeyEvent) {
	if k.Name == desktop.KeyShiftLeft || k.Name == desktop.KeyShiftRight {
		e.shift = true
	}
	e.Entry.KeyDown(k)
}

// KeyUp releases the Shift modifier.
func (e *Entry) KeyUp(k *fyne.KeyEvent) {
	if k.Name == desktop.KeyShiftLeft || k.Name == desktop.KeyShiftRight {
		e.shift = false
	}
	e.Entry.KeyUp(k)
}

// TypedKey handles validation, navigation and restoring the saved value.
func (e *Entry) TypedKey(k *fyne.KeyEvent) {
	if e.Disabled() {
		return
	}
	switch k.Name {
	case fyne.KeyEscape:
		e.Revert()
		e.selectAll()
		return
	case fyne.KeyTab:
		back := e.shift
		if d, ok := fyne.CurrentApp().Driver().(desktop.Driver); ok {
			back = back || d.CurrentKeyModifiers()&fyne.KeyModifierShift != 0
		}
		if e.ip != nil {
			e.ip.advance(e, back, false)
		} else if e.Commit() == nil {
			e.leave(back)
		}
		return
	case fyne.KeyEnter, fyne.KeyReturn:
		if e.Commit() != nil {
			return
		}
	case fyne.KeyLeft, fyne.KeyRight, fyne.KeyHome, fyne.KeyEnd, fyne.KeyDelete, fyne.KeyBackspace:
		// Printable keys also arrive here before TypedRune. A separator must
		// still know whether the previous octet already advanced focus.
		if e.ip != nil {
			e.ip.auto = false
		}
	}
	e.Entry.TypedKey(k)
}

// TypedRune filters input before Fyne replaces the current selection.
func (e *Entry) TypedRune(r rune) {
	if e.Disabled() {
		return
	}
	if e.ip != nil && (r == '.' || r == ',') {
		e.ip.advance(e, false, true)
		return
	}
	if !e.canInsert(string(r)) {
		return
	}
	e.Entry.TypedRune(r)
	if e.ip != nil && len(e.Text) == 3 && e.part < 3 {
		e.ip.auto = e.ip.parts[e.part+1].focus()
	}
}

// TypedShortcut validates the entire paste, including the surrounding text.
func (e *Entry) TypedShortcut(s fyne.Shortcut) {
	if p, ok := s.(*fyne.ShortcutPaste); ok {
		if e.Disabled() {
			return
		}
		value := p.Clipboard.Content()
		if e.ip != nil && strings.ContainsAny(value, ".,") {
			_ = e.ip.SetText(strings.ReplaceAll(value, ",", "."))
			return
		}
		if !e.canInsert(value) {
			return
		}
	}
	e.Entry.TypedShortcut(s)
}

func (e *Entry) canInsert(value string) bool {
	if e.kind == text {
		return e.allowed(value)
	}
	// Numeric fields are ASCII. Determine which end of the selection the
	// caret occupies; Fyne exposes its text but not the anchor position.
	pos := e.CursorColumn
	if pos < 0 || pos > len(e.Text) {
		return false
	}
	selected := e.SelectedText()
	if pos >= len(selected) && e.Text[pos-len(selected):pos] == selected {
		pos -= len(selected)
	}
	end := pos + len(selected)
	return end <= len(e.Text) && e.allowed(e.Text[:pos]+value+e.Text[end:])
}

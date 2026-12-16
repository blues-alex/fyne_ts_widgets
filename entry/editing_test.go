package entry_test

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"github.com/blues-alex/fyne_ts_widgets/entry"
)

// Use real cursor and selection events, including right-to-left selection.
func selectDigits(e *entry.Entry, start, count int) {
	key(e, fyne.KeyHome)
	for range start {
		key(e, fyne.KeyRight)
	}
	shift := &fyne.KeyEvent{Name: desktop.KeyShiftLeft}
	e.KeyDown(shift)
	direction := fyne.KeyRight
	if count < 0 {
		direction = fyne.KeyLeft
		count = -count
	}
	for range count {
		key(e, direction)
	}
	e.KeyUp(shift)
}

func TestReplacePartialSelection(t *testing.T) {
	v := binding.NewFloat()
	e := entry.NewFloat(v)
	c := window(t, e)
	c.Focus(e)
	for _, span := range [][2]int{{1, 2}, {3, -2}} {
		e.SetText("123.45")
		selectDigits(e, span[0], span[1])
		paste(e, "6,7") // a second separator would invalidate the whole number
		if e.Text != "123.45" || e.SelectedText() != "23" {
			t.Fatalf("rejected paste changed %q or selection %q", e.Text, e.SelectedText())
		}
		e.TypedRune('8')
		if got, err := v.Get(); err != nil || got != 18.45 || e.Text != "18.45" || e.CursorColumn != 2 {
			t.Fatalf("span %v: %q, value %v (%v)", span, e.Text, got, err)
		}
	}
}

func TestDeleteMiddleOfNumber(t *testing.T) {
	v := binding.NewFloat()
	e := entry.NewFloat(v)
	c := window(t, e)
	e.SetText("-123,45")
	c.Focus(e)
	key(e, fyne.KeyHome)
	for range 3 {
		key(e, fyne.KeyRight)
	}
	for _, step := range []struct {
		key   fyne.KeyName
		text  string
		value float64
		caret int
	}{
		{fyne.KeyBackspace, "-13,45", -13.45, 2},
		{fyne.KeyDelete, "-1,45", -1.45, 2},
		{fyne.KeyDelete, "-145", -145, 2},
	} {
		key(e, step.key)
		if got, err := v.Get(); err != nil || got != step.value || e.Text != step.text || e.CursorColumn != step.caret {
			t.Fatalf("%s: %q, value %v (%v), caret %d", step.key, e.Text, got, err, e.CursorColumn)
		}
	}
}

func TestClipboardAndUndoValidation(t *testing.T) {
	v := binding.NewFloat()
	e := entry.NewFloat(v)
	c := window(t, e)
	e.SetText("12.34")
	c.Focus(e)
	check := func(want string, value float64, valid bool) {
		t.Helper()
		got, err := v.Get()
		if err != nil || got != value || e.Text != want || (e.Validate() == nil) != valid {
			t.Fatalf("want %q / %v (valid=%t), got %q / %v (%v)", want, value, valid, e.Text, got, err)
		}
	}
	selectDigits(e, 3, 2)
	clip := test.NewClipboard()
	e.TypedShortcut(&fyne.ShortcutCut{Clipboard: clip})
	if clip.Content() != "34" {
		t.Fatal(clip.Content())
	}
	check("12.", 12.34, false)
	e.TypedShortcut(&fyne.ShortcutUndo{})
	check("12.34", 12.34, true)
	e.TypedShortcut(&fyne.ShortcutRedo{})
	check("12.", 12.34, false)
	paste(e, "5,6")
	check("12.", 12.34, false)
	paste(e, "50")
	check("12.50", 12.5, true)
	e.TypedShortcut(&fyne.ShortcutUndo{})
	check("12.", 12.5, false)
	e.TypedShortcut(&fyne.ShortcutUndo{})
	check("12.34", 12.34, true)
	e.TypedShortcut(&fyne.ShortcutRedo{})
	e.TypedShortcut(&fyne.ShortcutRedo{})
	check("12.50", 12.5, true)
}

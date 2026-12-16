package entry_test

import (
	"strconv"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"github.com/blues-alex/fyne_ts_widgets/entry"
)

const rows, cols = 5, 11

type matrix struct {
	*entry.Grid
	data          [rows][cols]binding.Float
	cells         [rows][cols]*entry.Entry
	canvas        fyne.Canvas
	before, after *entry.Entry
}

func newMatrix(t *testing.T) *matrix {
	t.Helper()
	m := &matrix{before: entry.NewString(), after: entry.NewString()}
	view := container.NewGridWithColumns(cols)
	var fields []entry.Field
	for r := range rows {
		for c := range cols {
			v := binding.NewFloat()
			e := entry.NewFloat(v)
			m.data[r][c], m.cells[r][c] = v, e
			fields = append(fields, e)
			view.Add(e)
		}
	}
	m.Grid = newGrid(t, rows, cols, fields...)
	m.canvas = window(t, m.before, view, m.after)
	return m
}

func TestRepeatedColumnWrites(t *testing.T) {
	m := newMatrix(t)
	var want [rows][cols]float64
	for pass := range 10 {
		for c := range cols {
			var values [rows]any
			for r := range rows {
				if pass%2 == 1 && (r+c)%2 == 0 {
					continue
				} // leave alternating cells intact
				want[r][c] = float64(pass*100+r*cols+c) + 0.25
				values[r] = want[r][c]
			}
			if err := m.SetColumn(c, values[:]...); err != nil {
				t.Fatal(err)
			}
		}
		for r := range rows {
			for c := range cols {
				v, err := m.data[r][c].Get()
				text := m.cells[r][c].Text
				if err != nil || v != want[r][c] || text != strconv.FormatFloat(want[r][c], 'f', -1, 64) {
					t.Fatalf("pass %d, (%d,%d): want %v, got %q / %v (%v)", pass, r, c, want[r][c], text, v, err)
				}
			}
		}
	}
}

func TestFullGridTraversal(t *testing.T) {
	for _, tc := range []struct {
		name  string
		order entry.TabOrder
	}{
		{"ByRow", entry.ByRow}, {"ByColumn", entry.ByColumn},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := newMatrix(t)
			m.SetTabOrder(tc.order)
			var path [][2]int
			if tc.order == entry.ByRow {
				for r := range rows {
					for c := range cols {
						path = append(path, [2]int{r, c})
					}
				}
			} else {
				for c := range cols {
					for r := range rows {
						path = append(path, [2]int{r, c})
					}
				}
			}
			for _, back := range []bool{false, true} {
				for i := range path {
					pos := i
					if back {
						pos = len(path) - 1 - i
					}
					r, c := path[pos][0], path[pos][1]
					if i == 0 {
						if err := m.Focus(r, c); err != nil {
							t.Fatal(err)
						}
					} else {
						tab(m.canvas, back)
					}
					row, col, focused := m.Focused()
					index, ok := m.Index()
					e := m.cells[r][c]
					if !focused || row != r || col != c || !ok || index != r*cols+c || m.canvas.Focused() != e || e.SelectedText() != "0" {
						t.Fatalf("back=%t step=%d: want (%d,%d) selected, got (%d,%d), index=%d, selection=%q", back, i, r, c, row, col, index, e.SelectedText())
					}
				}
				tab(m.canvas, back)
				outside := m.after
				if back {
					outside = m.before
				}
				if m.canvas.Focused() != outside {
					t.Fatalf("failed to leave grid, back=%t", back)
				}
			}
		})
	}
}

func TestNeighborUpdatesPreserveEditing(t *testing.T) {
	m := newMatrix(t)
	e := m.cells[2][4]
	e.SetText("123.45")
	changes := 0
	m.OnFocusChanged = func(int, int) { changes++ }
	if err := m.Focus(2, 4); err != nil {
		t.Fatal(err)
	}
	selectDigits(e, 1, 2)
	if err := m.SetColumn(4, 10, 20, nil, 40, 50); err != nil {
		t.Fatal(err)
	}
	if err := m.data[2][5].Set(99); err != nil {
		t.Fatal(err)
	}
	if m.cells[2][5].Text != "99" || m.cells[3][4].Text != "40" {
		t.Fatal("neighbor updates missing")
	}
	if changes != 1 || m.canvas.Focused() != e || e.SelectedText() != "23" || e.CursorColumn != 3 {
		t.Fatal("neighbor update disturbed focus, selection or caret")
	}
	e.TypedRune('7')
	if got, err := m.data[2][4].Get(); err != nil || got != 17.45 {
		t.Fatalf("edit after updates: %v, %v", got, err)
	}
}

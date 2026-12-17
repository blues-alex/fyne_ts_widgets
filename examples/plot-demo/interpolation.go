package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
	"github.com/blues-alex/fyne_ts_widgets/plot"
)

type interpolation struct {
	channel, kind     *widget.Select
	points, monotonic *widget.Check
	series            []plot.Series
}

var modes = [...]plot.Mode{plot.Lines, plot.Spline, plot.Hermite}

func newInterpolation(names []string, redraw func()) *interpolation {
	u := &interpolation{
		channel:   &widget.Select{Options: append([]string{"Все каналы"}, names...), Selected: "Все каналы", PlaceHolder: "Все каналы"},
		kind:      &widget.Select{Options: []string{"Линия", "Кубический сплайн", "Сплайн Эрмита"}, PlaceHolder: "Разные типы кривых"},
		points:    widget.NewCheck("Показывать точки", nil),
		monotonic: widget.NewCheck("Монотонизация", nil),
	}
	u.channel.ExtendBaseWidget(u.channel)
	u.kind.ExtendBaseWidget(u.kind)
	u.channel.OnChanged = func(string) { u.show(u.series) }
	apply := func(change func(*plot.Series)) {
		rows := u.selected()
		for i := range rows {
			change(&rows[i])
		}
		u.show(u.series)
		redraw()
	}
	u.kind.OnChanged = func(string) {
		mode := modes[u.kind.SelectedIndex()]
		apply(func(s *plot.Series) { s.Mode = s.Mode&plot.Points | mode })
	}
	u.points.OnChanged = func(on bool) {
		apply(func(s *plot.Series) {
			s.Mode &^= plot.Points
			if on {
				s.Mode |= plot.Points
			}
		})
	}
	u.monotonic.OnChanged = func(on bool) {
		apply(func(s *plot.Series) { s.SplineOptions = &plot.SplineOptions{Monotonic: on} })
	}
	return u
}

func (u *interpolation) selected() []plot.Series {
	if i := u.channel.SelectedIndex() - 1; i >= 0 {
		return u.series[i : i+1]
	}
	return u.series
}

// Refresh the controls without firing change handlers on a tab switch.
func (u *interpolation) show(series []plot.Series) {
	u.series = series
	rows := u.selected()
	mode := rows[0].Mode &^ plot.Points
	points, mono := 0, 0
	for _, s := range rows {
		if s.Mode&^plot.Points != mode {
			mode = 0
		}
		if s.Mode&plot.Points != 0 {
			points++
		}
		if s.SplineOptions != nil && s.SplineOptions.Monotonic {
			mono++
		}
	}
	u.kind.Selected = ""
	for i, m := range modes {
		if m == mode {
			u.kind.Selected = u.kind.Options[i]
		}
	}
	u.kind.Refresh()
	update := func(c *widget.Check, n int) {
		c.Checked = n == len(rows)
		c.Partial = n > 0 && !c.Checked
		c.Refresh()
	}
	update(u.points, points)
	update(u.monotonic, mono)
	if mode == plot.Lines {
		u.monotonic.Disable()
	} else {
		u.monotonic.Enable()
	}
}

func (u *interpolation) toolbar() *fyne.Container {
	return container.NewHBox(widget.NewLabel("Интерполяция"), u.channel, u.kind, u.points, u.monotonic)
}

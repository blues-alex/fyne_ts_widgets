package main

import (
	"testing"

	_ "fyne.io/fyne/v2/test"
	"github.com/blues-alex/fyne_ts_widgets/plot"
)

func TestInterpolationSelection(t *testing.T) {
	const lines = plot.Lines | plot.Points
	first := []plot.Series{{Mode: lines}, {Mode: lines}, {Mode: lines}}
	second := []plot.Series{{Mode: lines}, {Mode: lines}, {Mode: lines}}
	var redraws int
	ui := newInterpolation([]string{"A", "B", "C"}, func() { redraws++ })
	ui.show(first)
	if ui.kind.Selected != "Линия" || !ui.points.Checked || !ui.monotonic.Disabled() {
		t.Fatal("initial mode")
	}
	ui.kind.SetSelected("Кубический сплайн")
	ui.monotonic.SetChecked(true)
	ui.channel.SetSelected("B")
	ui.kind.SetSelected("Сплайн Эрмита")
	ui.points.SetChecked(false)
	ui.monotonic.SetChecked(false)
	ui.show(second)
	if ui.kind.Selected != "Линия" || !ui.points.Checked {
		t.Fatal("settings leaked to another tab")
	}
	ui.show(first)
	if ui.kind.Selected != "Сплайн Эрмита" || ui.points.Checked || ui.monotonic.Checked {
		t.Fatal("channel not restored")
	}
	ui.channel.SetSelectedIndex(0)
	if ui.kind.SelectedIndex() != -1 || !ui.points.Partial || !ui.monotonic.Partial {
		t.Fatal("mixed selection not reflected")
	}
	for _, i := range []int{0, 2} {
		if first[i].Mode != plot.Spline|plot.Points || !first[i].SplineOptions.Monotonic {
			t.Fatal("other channels modified")
		}
	}
	if redraws != 5 {
		t.Fatalf("unexpected redraws: %d", redraws)
	}
	ui.kind.SetSelected("Линия")
	if first[1].Mode != plot.Lines || first[0].Mode != lines || !ui.monotonic.Disabled() {
		t.Fatal("bulk edit changed unrelated options")
	}
}

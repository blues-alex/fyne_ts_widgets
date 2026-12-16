package main

import (
	"fmt"
	"image/color"
	"math"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/blues-alex/fyne_ts_widgets/entry"
	"github.com/blues-alex/fyne_ts_widgets/plot"
	"github.com/blues-alex/fyne_ts_widgets/table"
)

var initial = [3][10]float64{
	{4.1, 5.6, 5.2, 7.8, 6.6, 7.1, 8.9, 8.1, 9.2, 8.4},
	{7.3, 6.8, 7.5, 5.9, 4.3, 5.6, 4.7, 6.2, 5.4, 6.9},
	{2.1, 3.3, 2.8, 3.9, 5.1, 3.7, 2.2, 3.8, 3.2, 4.5},
}

func number(v float64) string { return strconv.FormatFloat(v, 'g', -1, 64) }

func main() {
	a := app.NewWithID("io.blues.plotdemo")
	a.Settings().SetTheme(theme.DarkTheme())
	w := a.NewWindow("График измерений")
	p := plot.New()
	p.SetAxes(plot.Axis{Label: "Номер замера"}, plot.Axis{Label: "Напряжение, В"})
	x := binding.NewFloatList()
	_ = x.Set([]float64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10})
	names := [...]string{"Канал A", "Канал B", "Канал C", "Сетка", "Фон"}
	defaults := [...]color.Color{plot.Hex("#59CFFF"), plot.Hex("#FFB45B"), plot.Hex("#64E3AA"), plot.Hex("#35435A"), plot.Hex("#101827")}
	colors := defaults
	var swatches [5]*canvas.Circle
	var data [3][10]binding.Float
	var fields []entry.Field
	var series [3]plot.Series
	selected := len(data[0]) - 1
	for i := range data {
		for j := range data[i] {
			data[i][j] = binding.NewFloat()
			_ = data[i][j].Set(initial[i][j])
		}
		series[i] = plot.Series{X: x, Y: plot.Cells(data[i][:]...), Mode: plot.Lines | plot.Points, LineWidth: 2.5, PointSize: 8}
	}

	updateLegend := func() {
		for i := range series {
			v, _ := data[i][selected].Get()
			text := number(v) + " В"
			if math.IsNaN(v) {
				text = "—"
			}
			series[i].Name = names[i] + ": " + text
			series[i].Color = colors[i]
			series[i].NameColors = []color.Color{nil, nil, nil, nil, nil, nil, colors[i]}
		}
		p.SetSeries(series[:]...)
	}
	applyColors := func() {
		for i, dot := range swatches {
			dot.FillColor = colors[i]
			dot.Refresh()
		}
		p.SetStyle(plot.Style{Background: colors[4], Grid: colors[3]})
		updateLegend()
	}
	toolbar := container.NewHBox()
	for i, name := range names {
		dot := canvas.NewCircle(colors[i])
		dot.StrokeColor, dot.StrokeWidth = plot.Hex("#FFFFFF80"), 1
		swatches[i] = dot
		button := widget.NewButton(name, func() {
			picker := dialog.NewColorPicker("Цвет: "+name, "", func(c color.Color) {
				colors[i] = c
				applyColors()
			}, w)
			picker.Advanced = true
			picker.Show()
			picker.SetColor(colors[i])
		})
		toolbar.Add(container.NewCenter(container.NewGridWrap(fyne.NewSize(16, 16), dot)))
		toolbar.Add(button)
	}
	applyColors()

	resetting := false
	for i := range data {
		for j := range data[i] {
			e := entry.NewFloat(data[i][j])
			e.OnChanged = func(string) {
				if !resetting && j == selected {
					updateLegend()
				}
			}
			fields = append(fields, e)
		}
	}
	grid, err := entry.NewGrid(len(data), len(data[0]), fields...)
	if err != nil {
		panic(err)
	}
	grid.SetTabOrder(entry.ByColumn)
	view := table.New(grid)
	if err := view.SetRowLabels(names[:grid.Rows()]...); err != nil {
		panic(err)
	}
	columns := make([]string, grid.Cols())
	for j := range columns {
		columns[j] = strconv.Itoa(j + 1)
	}
	if err := view.SetColumnLabels(columns...); err != nil {
		panic(err)
	}

	caption := widget.NewLabel("")
	selectColumn := func(j int) {
		selected = j
		caption.SetText(fmt.Sprintf("В легенде: замер № %d", j+1))
		updateLegend()
	}
	mode := &widget.Select{Options: append([]string{"Фокус"}, columns...), PlaceHolder: "Фокус"}
	mode.ExtendBaseWidget(mode)
	mode.OnChanged = func(string) {
		if j := mode.SelectedIndex() - 1; j >= 0 {
			if err := view.HighlightColumn(j); err != nil {
				dialog.ShowError(err, w)
				return
			}
			selectColumn(j)
			return
		}
		view.FollowFocus()
		if _, col, ok := grid.Current(); ok {
			selectColumn(col)
		} else {
			selectColumn(grid.Cols() - 1)
		}
	}
	grid.OnFocusChanged = func(_, col int) {
		if mode.SelectedIndex() == 0 {
			selectColumn(col)
		}
	}
	mode.SetSelectedIndex(0)
	view.SetCorner(mode)
	toolbar.Add(layout.NewSpacer())
	toolbar.Add(widget.NewButtonWithIcon("Сбросить", theme.ViewRefreshIcon(), func() {
		resetting = true
		defer func() { resetting = false }()
		for j := range columns {
			if err := grid.SetColumn(j, initial[0][j], initial[1][j], initial[2][j]); err != nil {
				dialog.ShowError(err, w)
				return
			}
		}
		colors = defaults
		applyColors()
		mode.SetSelectedIndex(0)
	}))
	footer := container.NewVBox(container.NewHBox(widget.NewLabel("Tab — вниз по столбцу · Shift+Tab — назад · Esc — отменить черновик"), layout.NewSpacer(), caption), view)
	w.SetContent(container.NewPadded(container.NewBorder(container.NewVBox(toolbar, widget.NewSeparator()), footer, nil, nil, p)))
	w.Resize(fyne.NewSize(1060, 690))
	w.CenterOnScreen()
	w.ShowAndRun()
}

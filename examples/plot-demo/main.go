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
	"github.com/blues-alex/fyne_ts_widgets/tabs"
)

var initial = [...][3][10]float64{
	{
		{4.1, 5.6, 5.2, 7.8, 6.6, 7.1, 8.9, 8.1, 9.2, 8.4},
		{7.3, 6.8, 7.5, 5.9, 4.3, 5.6, 4.7, 6.2, 5.4, 6.9},
		{2.1, 3.3, 2.8, 3.9, 5.1, 3.7, 2.2, 3.8, 3.2, 4.5},
	},
	{
		{1.2, 1.7, 3.1, 6.4, 9.5, 8.7, 5.3, 2.6, 1.5, 1.1},
		{8.6, 8.2, 7.1, 4.8, 2.5, 1.9, 3.6, 6.1, 7.9, 8.5},
		{3.4, 3.5, 3.6, 3.7, 4.2, 6.8, 7.6, 7.7, 7.8, 7.9},
	},
	{
		{12.5, 11.3, 9.1, 5.8, 2.4, -0.6, -2.9, -4.1, -4.7, -5.2},
		{-6.2, -5.8, -4.6, -2.3, 1.4, 5.7, 8.3, 9.6, 10.2, 10.5},
		{0.0, 4.6, 6.2, 3.1, -1.8, -5.3, -4.4, 0.5, 5.2, 6.1},
	},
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
	defaults := [3][5]color.Color{
		{plot.Hex("#59CFFF"), plot.Hex("#FFB45B"), plot.Hex("#64E3AA"), plot.Hex("#35435A"), plot.Hex("#101827")},
		{plot.Hex("#72EEA6"), plot.Hex("#F69DB0"), plot.Hex("#9BBFFF"), plot.Hex("#35435A"), plot.Hex("#101827")},
		{plot.Hex("#E8A4FF"), plot.Hex("#79DBFF"), plot.Hex("#FFE46B"), plot.Hex("#35435A"), plot.Hex("#101827")},
	}
	colors := defaults
	var swatches [5]*canvas.Circle
	var pages *tabs.Tabs
	var items []*tabs.TabItem
	fills := []color.Color{tabs.Hex("#245889"), tabs.Hex("#226343"), tabs.Hex("#683875")}
	for k, fill := range fills {
		var rows [3][]binding.Float
		for i := range rows {
			for _, v := range initial[k][i] {
				b := binding.NewFloat()
				_ = b.Set(v)
				rows[i] = append(rows[i], b)
			}
		}
		d := tabs.FloatRows(rows[:]...)
		for i := range d.Series {
			s := &d.Series[i]
			s.X, s.Mode, s.LineWidth, s.PointSize = x, plot.Lines|plot.Points, 2.5, 8
			s.Color = colors[k][i]
		}
		items = append(items, &tabs.TabItem{Text: fmt.Sprintf("Набор %d", k+1), Color: fill, Data: d})
	}
	var fields []entry.Field
	selected := len(initial[0][0]) - 1

	updateLegend := func() {
		if pages == nil {
			return
		}
		d := pages.Selected().Data
		palette := colors[pages.SelectedIndex()]
		for i := range d.Series {
			v, _ := d.Cells[i][selected].(binding.Float).Get()
			text := number(v) + " В"
			if math.IsNaN(v) {
				text = "—"
			}
			d.Series[i].Name = names[i] + ": " + text
			d.Series[i].Color = palette[i]
			d.Series[i].NameColors = []color.Color{nil, nil, nil, nil, nil, nil, palette[i]}
		}
		p.SetSeries(d.Series...)
	}
	applyColors := func() {
		palette := colors[pages.SelectedIndex()]
		for i, dot := range swatches {
			dot.FillColor = palette[i]
			dot.Refresh()
		}
		p.SetStyle(plot.Style{Background: palette[4], Grid: palette[3]})
		updateLegend()
	}
	toolbar := container.NewHBox()
	for i, name := range names {
		dot := canvas.NewCircle(colors[0][i])
		dot.StrokeColor, dot.StrokeWidth = plot.Hex("#FFFFFF80"), 1
		swatches[i] = dot
		button := widget.NewButton(name, func() {
			k := pages.SelectedIndex()
			picker := dialog.NewColorPicker("Цвет: "+name, "", func(c color.Color) {
				colors[k][i] = c
				applyColors()
			}, w)
			picker.Advanced = true
			picker.Show()
			picker.SetColor(colors[k][i])
		})
		toolbar.Add(container.NewCenter(container.NewGridWrap(fyne.NewSize(16, 16), dot)))
		toolbar.Add(button)
	}
	resetting := false
	for i := range initial[0] {
		for j := range initial[0][i] {
			e := entry.NewFloat()
			e.OnChanged = func(string) {
				if !resetting && j == selected {
					updateLegend()
				}
			}
			fields = append(fields, e)
		}
	}
	grid, err := entry.NewGrid(len(initial[0]), len(initial[0][0]), fields...)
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
	curves := newInterpolation(names[:grid.Rows()], updateLegend)
	toolbar.Add(layout.NewSpacer())
	toolbar.Add(widget.NewButtonWithIcon("Сбросить", theme.ViewRefreshIcon(), func() {
		resetting = true
		defer func() { resetting = false }()
		k := pages.SelectedIndex()
		data := &initial[k]
		for j := range columns {
			if err := grid.SetColumn(j, data[0][j], data[1][j], data[2][j]); err != nil {
				dialog.ShowError(err, w)
				return
			}
		}
		colors[k] = defaults[k]
		series := pages.Selected().Data.Series
		for i := range series {
			series[i].Mode = plot.Lines | plot.Points
			series[i].SplineOptions = nil
		}
		curves.show(series)
		applyColors()
		mode.SetSelectedIndex(0)
	}))
	footer := container.NewVBox(container.NewHBox(widget.NewLabel("Tab — вниз по столбцу · Shift+Tab — назад · Esc — отменить черновик"), layout.NewSpacer(), caption), view)
	location := &widget.Select{Options: []string{"Сверху", "Слева", "Снизу", "Справа"}, Selected: "Сверху", PlaceHolder: "Сверху"}
	location.ExtendBaseWidget(location)
	locations := [...]container.TabLocation{container.TabLocationTop, container.TabLocationLeading, container.TabLocationBottom, container.TabLocationTrailing}
	location.OnChanged = func(string) { pages.SetTabLocation(locations[location.SelectedIndex()]) }
	background := widget.NewCheck("Фон графика в цвет вкладки", func(on bool) { pages.SetPlotBackgroundFromTab(on) })
	step := func(delta int) {
		if err := pages.SelectIndex(pages.SelectedIndex() + delta); err != nil {
			dialog.ShowError(err, w)
		}
	}
	prev := widget.NewButtonWithIcon("Назад", theme.NavigateBackIcon(), func() { step(-1) })
	next := widget.NewButtonWithIcon("Далее", theme.NavigateNextIcon(), func() { step(1) })
	controls := container.NewHBox(widget.NewLabel("Вкладки"), location, background, layout.NewSpacer(), prev, next)
	content := container.NewPadded(container.NewBorder(container.NewVBox(controls, toolbar, curves.toolbar()), footer, nil, nil, p))
	pages, err = tabs.NewShared(content, grid, p, items...)
	if err != nil {
		panic(err)
	}
	pages.OnError = func(err error) { dialog.ShowError(err, w) }
	pages.OnSelected = func(item *tabs.TabItem) {
		curves.show(item.Data.Series)
		prev.Enable()
		next.Enable()
		if pages.SelectedIndex() == 0 {
			prev.Disable()
		}
		if pages.SelectedIndex() == len(pages.Items)-1 {
			next.Disable()
		}
		applyColors()
	}
	pages.OnSelected(pages.Selected())
	w.SetOnClosed(pages.Unbind)
	w.SetPadded(false)
	w.SetContent(pages)
	w.Resize(fyne.NewSize(1060, 760))
	w.CenterOnScreen()
	w.ShowAndRun()
}

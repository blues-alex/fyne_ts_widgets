# plot — график измерений для Fyne

График читает `binding.Float` и `binding.FloatList` из `fyne.io/fyne/v2/data/binding`.
Изменение значения обновляет график без ручного `Refresh()`.
[Интерактивный пример](../examples/plot-demo/main.go) показывает три канала по десять замеров.

## Таблица и график на общих данных

В приложении Fyne импортируйте `github.com/blues-alex/fyne_ts_widgets/plot`.
Каждая строка таблицы задаёт один ряд. Если `X` не указан, точки нумеруются с нуля.

```go
var data [3][10]binding.Float
table := container.NewGridWithColumns(10)
var series []plot.Series
for r, name := range []string{"A", "B", "C"} {
    for c := range data[r] {
        v := binding.NewFloat()
        _ = v.Set(math.NaN()) // ещё нет измерения; ноль — допустимое значение
        data[r][c] = v
        table.Add(widget.NewEntryWithData(binding.FloatToString(v)))
    }
    series = append(series, plot.Series{
        Name: name, Y: plot.Cells(data[r][:]...), Mode: plot.Lines | plot.Points,
    })
}
p := plot.New(series...)
p.SetAxes(plot.Axis{Label: "Замер"}, plot.Axis{Label: "Напряжение, В"})
w.SetContent(container.NewBorder(nil, table, nil, nil, p)) // w — fyne.Window
_ = data[1][4].Set(2.73) // меняются ячейка и точка канала B при X = 4
```

`plot.Cells` связывает фиксированный набор ячеек. Стандартный `FloatToString`
показывает пропуск как `NaN`. В демо [entry.NewFloat](../entry/README.md)
показывает `NaN` как пустое поле, принимает точку и запятую и сохраняет на графике
последнее корректное значение, пока пользователь вводит число.

## Измерения с произвольным шагом

Для растущего ряда используйте `binding.FloatList`. График считывает пары до конца
более короткого списка и соединяет точки в порядке поступления.

```go
hz, db := binding.NewFloatList(), binding.NewFloatList()
p := plot.New(plot.Series{Name: "АЧХ", X: hz, Y: db})
p.SetAxes(plot.Axis{Label: "Гц", Log: true, Limits: &plot.Range{Min: 20, Max: 20000}},
    plot.Axis{Label: "дБ"})

// Из горутины измерений:
fyne.Do(func() {
    _ = hz.Append(1000)
    _ = db.Append(-3.2)
})
```

Отдельные `binding.Float` можно менять из рабочей горутины. Изменения списков
и вызовы методов виджета передавайте в поток интерфейса через `fyne.Do`.
График объединяет уведомления от данных до 30 обновлений в секунду.
`p.SetSeries(series...)` заменяет все ряды и подписки, `p.SetSeries()` очищает график.

## Отрисовка и шкалы

Режимы `Series.Mode` совмещаются через `|`. Размеры заданы в логических единицах Fyne.

| Режим | Настройка | По умолчанию |
|---|---|---|
| `plot.Lines` (также при `Mode: 0`) | `LineWidth` — толщина линии | 2 |
| `plot.Spline` — кубический сплайн | `LineWidth` | 2 |
| `plot.Hermite` — кубический сплайн Эрмита | `LineWidth` | 2 |
| `plot.Points` | `PointSize` — диаметр точки | 6 |
| `plot.Bars` | `BarFill` — доля доступной ширины от 0 до 1 | 0.8 |

- **Столбцы.** Ширина зависит от расстояния до ближайшего X, а для одного X — от
  ширины области. Столбцы при одинаковом X делят место поровну. Основание — ноль,
  на логарифмической оси — нижняя граница. `BarFill: 0` выбирает значение по умолчанию.
- **Автомасштаб.** Оси общие для всех рядов. Без `Limits` диапазон следует за данными
  с запасом 5% с обеих сторон. Для одного значения диапазон составляет ±1 или
  одну декаду в каждую сторону. При изменении размера окна сетка и подписи пересчитываются.
- **Ограничения.** Для фиксированной оси требуется `Min < Max`, для `Log: true` ещё
  и `Min > 0`. `Axis.Format` получает исходное значение, а не его логарифм.
  `NaN`, бесконечности и недопустимые для логарифма значения разрывают линию
  и не участвуют в расчёте масштаба. Одиночная точка видна даже в режиме `Lines`.

## Интерполяция

Выберите способ соединения точек для каждого ряда. `Points` отмечает только
исходные точки. `Bars` можно добавить к любому режиму. Если указаны сразу
несколько способов соединения, приоритет такой: `Hermite`, `Spline`, `Lines`.

```go
// series — ряды из первого примера. Третий останется ломаной.
series[0].Mode = plot.Spline | plot.Points
series[1].Mode = plot.Hermite | plot.Points
series[1].SplineOptions = &plot.SplineOptions{
    Monotonic: true, Left: plot.FirstDeriv, LeftValue: 0,
}
p.SetSeries(series...)
```

```go
// Поле Series.SplineOptions имеет тип *SplineOptions.
type SplineOptions struct {
    Monotonic bool
    Left, Right Boundary
    LeftValue, RightValue float64
}
```

`nil` или нулевые настройки задают естественный сплайн. `plot.Natural` — нулевая
вторая производная, `plot.FirstDeriv` и `plot.SecondDeriv` задают производную
через соответствующий `LeftValue` или `RightValue`. `plot.NotAKnot` требует
четырёх точек; для трёх применяется естественный сплайн с обоих концов.
`Monotonic` ограничивает наклоны, но может изменить граничные производные
и не гарантирует отсутствие выбросов возле экстремумов.

- Сплайн строится в координатах осей (для `Log` — после `log10`). Производные
  задаются в тех же координатах. Автомасштаб учитывает экстремумы между точками.
- Каждый непрерывный участок строится отдельно, без продолжения за крайние точки.
  Одна точка даёт маркер, две — отрезок. Для трёх и более нужны строго возрастающие X.
  Если X повторяется, убывает или построение не удалось, весь этот участок
  отображается ломаной в исходном порядке.
- На экране и в PNG используется одна кривая. Значения в `binding` не меняются.
  Для изменения настроек передайте ряды в `SetSeries` повторно.

## Цвета, легенда и контраст

```go
p.SetSeries(plot.Series{
    Name: "АЧХ", X: hz, Y: db, Mode: plot.Lines | plot.Points,
    LineWidth: 3, PointSize: 7, Color: color.RGBA{A: 255},
    NameColors: []color.Color{plot.Hex("#FF8050"), nil, plot.Hex("80CCFFFF")},
})
p.SetStyle(plot.Style{
    Background: color.Black, Grid: plot.Hex("#FFFFFF30"),
    LegendBackground: plot.Hex("#181818"), LegendText: color.White,
})
```

Все цвета принимают `color.Color`. `plot.Hex` разбирает `RRGGBB` и `RRGGBBAA`
с необязательным `#` и вызывает `panic` при ошибке. Для пользовательского ввода
используйте `plot.ParseHex`, который возвращает цвет и ошибку.

По умолчанию фон, сетка и текст зависят от темы Fyne, цвета рядов — от их порядка.
`p.SetBackgroundOverride(c)` временно заменяет фон на экране и в PNG, а
`p.SetBackgroundOverride(nil)` возвращает фон текущего стиля. Этим пользуются
[вкладки](../tabs/README.md) в режиме `SetPlotBackgroundFromTab(true)`.

Легенда показывает образец и `Series.Name`. `NameColors` задаёт цвета по индексам
`[]rune(Name)`; для `nil` и пропущенных символов действует `LegendText`.
Чтобы изменить подпись, передайте обновлённые ряды в `SetSeries`. `p.ShowLegend(false)` скрывает легенду.

`Series.Outline` управляет каймой элементов и образцов, `Style.LegendOutline` — текста.
В режиме `plot.Auto` чёрная или белая кайма появляется при контрасте ниже 3:1
для графики и 4.5:1 для текста. Для постоянной каймы задайте, например,
`plot.Outline{Mode: plot.Always, Color: color.White, Width: 2}`. `plot.Off` отключает кайму.

## Экспорт PNG

`p.SavePNG("measurements.png", 1600, 900)` сохраняет файл, а `p.WritePNG(w, 1600, 900)`
пишет в `io.Writer`, не закрывая его. Оба метода синхронно строят график по текущим
данным и возвращают `error`. Размеры положительные, в пикселях, до 2²⁶ пикселей
суммарно. Размер виджета не меняется.

Все сигнатуры и значения по умолчанию: `go doc -all ./plot` из корня репозитория.

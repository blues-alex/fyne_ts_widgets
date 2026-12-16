# plot — график измерений для Fyne

**API, версия 0.3.** Таблица и график используют одни и те же данные из
`fyne.io/fyne/v2/data/binding`. Ввод в ячейку перемещает точку, а новый замер
обновляет и ячейку, и график. Вызывать `Refresh()` вручную не нужно.

## Пример: три канала по десять замеров

Строка таблицы — кривая, столбец — номер замера. Пока замера нет, храним `NaN`:
так график отличает пропуск от измеренного нуля.

```go
var data [3][10]binding.Float
var entries [3][10]*widget.Entry
var curves []plot.Series
for r, name := range []string{"A", "B", "C"} {
    for c := range data[r] {
        v := binding.NewFloat()
        _ = v.Set(math.NaN())
        data[r][c] = v
        entries[r][c] = widget.NewEntryWithData(binding.FloatToString(v))
    }
    curves = append(curves, plot.Series{Name: name, Y: plot.Cells(data[r][:]...)})
}

p := plot.New(curves...)
p.SetAxes(plot.Axis{Label: "Замер"}, plot.Axis{Label: "Напряжение, В"})
_ = data[1][4].Set(2.73) // канал B, X = 4; меняются точка и Entry
```

Вместо `widget.Entry` можно подключить любой редактор к тому же `binding.Float`.
Стандартный адаптер показывает `NaN` как текст; для пустой ячейки нужен свой форматтер.

## API пакета `plot`

```go
type Plot struct { widget.BaseWidget /* внутреннее состояние */ }
type Mode uint8
const (
    Lines Mode = 1 << iota
    Points
    Bars
)
type Series struct {
    Name       string
    X, Y       Source        // Y обязателен; X == nil означает 0, 1, 2, …
    Mode       Mode          // 0 — Lines; режимы можно совмещать через |
    PointSize  float32       // диаметр, по умолчанию 6
    LineWidth  float32       // толщина, по умолчанию 2
    BarFill    float32       // доля места (0, 1]; 0 — по умолчанию 0.8
    Color      color.Color   // nil — из палитры
    Outline    Outline
    NameColors []color.Color // цвета символов Name в легенде
}
type Style struct {
    Background, Grid             color.Color
    LegendBackground, LegendText color.Color
    LegendOutline                Outline // кайма текста
}
type Outline struct {
    Mode  Contrast
    Color color.Color // nil — автоматически
    Width float32     // по умолчанию 1
}
type Contrast uint8
const (
    Auto Contrast = iota
    Always
    Off
)

type Source interface {
    binding.DataItem
    Get() ([]float64, error)
}
type Range struct { Min, Max float64 }
type Axis struct {
    Label  string
    Log    bool               // основание 10
    Limits *Range             // nil — автомасштаб
    Format func(float64) string // nil — автоматическая точность
}

func Cells(values ...binding.Float) Source
func ParseHex(s string) (color.NRGBA, error)
func Hex(s string) color.NRGBA // для констант; panic при неверном формате
func New(series ...Series) *Plot
func (p *Plot) SetSeries(series ...Series)
func (p *Plot) SetAxes(x, y Axis)
func (p *Plot) SetStyle(style Style)
func (p *Plot) ShowLegend(show bool)
func (p *Plot) SavePNG(path string, width, height int) error
func (p *Plot) WritePNG(w io.Writer, width, height int) error
```

`Cells` объединяет отдельные значения в ряд фиксированной длины. Для растущего
ряда подходит `binding.FloatList`. График отслеживает и состав списка, и значения
его элементов. `SetSeries` заменяет все ряды и снимает прежние подписки;
`p.SetSeries()` очищает график и освобождает источники.

### Пример: частотный прогон

```go
hz, db := binding.NewFloatList(), binding.NewFloatList()
p := plot.New(plot.Series{Name: "АЧХ", X: hz, Y: db})
p.SetAxes(plot.Axis{Label: "Гц", Log: true, Limits: &plot.Range{Min: 20, Max: 20000}},
    plot.Axis{Label: "дБ"})
_ = hz.Append(1000)
_ = db.Append(-3.2) // пара готова — появляется точка
```

## Отрисовка и масштаб

- **Точки и линии.** `Points` рисует круги, `Lines` соединяет пары X/Y по порядку
  до конца более короткого ряда. Изолированную точку показываем маркером. Размеры
  и толщины задаются в логических единицах Fyne. Ноль выбирает значение по умолчанию.
- **Столбцы.** Доступная ширина — расстояние до ближайшего соседнего X на экране
  (для одного X — ширина области). При общем X делим её поровну между рядами
  столбцов. Каждый столбец занимает `BarFill` своей доли, по умолчанию 80%.
  Ширина пересчитывается при изменении данных и размера окна. Автоось X учитывает
  края столбцов. Основание — ноль (входит в автомасштаб Y), на логарифмической
  шкале — нижняя граница области.
- **Пропуски.** `NaN`, бесконечность и неположительные значения на логарифмической
  оси не рисуются, разрывают линию и не влияют на масштаб.
- **Масштаб.** У всех рядов общие оси. Каждая автоось расширяется и сужается по
  текущим данным с запасом 5% с каждой стороны в координатах шкалы. Для одного
  значения берём ±1 на линейной шкале или ×/÷10 на логарифмической. Без данных
  показываем «Нет данных». Фиксированные пределы обрезают рисунок; требуется
  `Min < Max`, а для логарифма ещё и `Min > 0`.
- **Размер.** График занимает доступное место в контейнере. При изменении размера
  пересчитываем область построения, сетку и частоту подписей без наложений.
  Шаг линейной шкалы — 1, 2 или 5 × 10ⁿ, логарифмической — по декадам.

## Цвета, легенда и контраст

Любое поле цвета принимает `color.RGBA` или результат `Hex`. Форматы HEX:
`RRGGBB` и `RRGGBBAA` с необязательным `#`; `AA` — от `00` (прозрачно) до `FF`
(непрозрачно, по умолчанию). Для ввода пользователя есть `ParseHex`.

При `nil` фон, сетка и текст следуют теме Fyne, фон легенды совпадает с фоном графика.
Ряды получают по порядку `#0072B2`, `#E69F00`, `#009E73`, `#CC79A7`, затем цвета
повторяются. Легенда сверху показывает образец ряда и его имя. `NameColors[i]`
задаёт цвет i-го символа `[]rune(Name)`; для `nil` и недостающих цветов берётся `LegendText`.

`Series.Outline` применяется к точкам, линиям, столбцам и их образцам в легенде.
По умолчанию `Auto` добавляет внешнюю кайму, если контраст с фоном с учётом прозрачности ниже
3:1 для графики или 4.5:1 для текста легенды. `Always` рисует кайму всегда, `Off` —
никогда. Цвет каймы можно задать явно; иначе выбирается чёрный или белый с бо́льшим
контрастом к фону. Основной цвет сохраняется.

```go
// Чёрная линия с белой автокаймой; буквы А, Ч и Х разных цветов.
p := plot.New(plot.Series{
    Name: "АЧХ", X: hz, Y: db, Mode: plot.Lines | plot.Points,
    LineWidth: 3, PointSize: 7, Color: color.RGBA{A: 255},
    NameColors: []color.Color{plot.Hex("#FF8050"), plot.Hex("FFFFFFFF"), plot.Hex("#80CCFF")},
})
p.SetStyle(plot.Style{
    Background: plot.Hex("#000000"), Grid: plot.Hex("#FFFFFF30"),
    LegendBackground: plot.Hex("#181818"), LegendText: color.White,
})

// Столбцы с заполнением 90% и явно заданной каймой.
bars := plot.New(plot.Series{Name: "Уровень", Y: db, Mode: plot.Bars, BarFill: 0.9,
    Outline: plot.Outline{Mode: plot.Always, Color: plot.Hex("#FFFFFF"), Width: 1},
})
```

## Сохранение PNG

```go
if err := p.SavePNG("measurements.png", 1600, 900); err != nil {
    return err
}
```

Экспорт заново строит график по текущим значениям, даже до первого показа окна.
Размеры задаются в пикселях и должны быть положительными (до 2²⁶ пикселей всего). Оформление, шкалы и
видимость легенды сохраняются; размер виджета не меняется. `WritePNG` пишет в
`io.Writer` (например, `bytes.Buffer`) и не закрывает его. Оба метода синхронные,
вызываются из потока интерфейса и возвращают ошибки чтения данных и записи.

## Обновление в реальном времени

Из рабочей горутины записывайте замеры в `binding.Float` напрямую, а изменения
`FloatList` передавайте через `fyne.Do`, чтобы не менять список во время чтения.
Виджет объединяет уведомления, читает последние значения и обновляет интерфейс через
`fyne.Do` не чаще 30 раз в секунду. После последнего изменения обязательно рисуется
итоговое состояние. Для плотных кривых с монотонным X сохраняем минимум и максимум
в каждом столбце пикселей, чтобы не потерять короткие пики.

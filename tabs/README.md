# tabs — цветные вкладки Fyne

Пакет `github.com/blues-alex/fyne_ts_widgets/tabs`.
[Интерактивный пример](../examples/plot-demo/main.go) переключает три набора данных.

У каждой вкладки свой цвет. Он виден на её заголовке всегда, а на фоне рабочей
области — пока вкладка выбрана.

- `New` — у каждой вкладки своё содержимое, как у `container.AppTabs`.
- `NewShared` — одно содержимое на все вкладки. При выборе вкладки меняются
  привязки [таблицы](../table/README.md) и источники [графика](../plot/README.md).

## Одна таблица и один график на все вкладки

В примере `w` — `fyne.Window`. `binding` и `container` — пакеты Fyne,
`color` — стандартный пакет `image/color`. `entry`, `table`, `plot` и `tabs`
импортируются из `github.com/blues-alex/fyne_ts_widgets`.

```go
// Каждая вкладка владеет своим набором данных размером 1×2.
a := []binding.Float{binding.NewFloat(), binding.NewFloat()}
b := []binding.Float{binding.NewFloat(), binding.NewFloat()}
if err := a[0].Set(1.5); err != nil { return err }
if err := b[0].Set(8); err != nil { return err }

// Виджеты и раскладка создаются один раз.
grid, err := entry.NewGrid(1, 2, entry.NewFloat(), entry.NewFloat())
if err != nil { return err }
view := table.New(grid)
chart := plot.New()
content := container.NewBorder(nil, view, nil, nil, chart)

dataA, dataB := tabs.FloatRows(a), tabs.FloatRows(b)
dataA.Series[0].Color = tabs.Hex("#246BB8")
dataB.Series[0].Color = tabs.Hex("#198754")
pages, err := tabs.NewShared(content, grid, chart,
    &tabs.TabItem{Text: "A", Color: tabs.Hex("#4A90E240"), Data: dataA},
    &tabs.TabItem{Text: "B", Color: color.NRGBA{R: 60, G: 180, B: 90, A: 64}, Data: dataB},
)
if err != nil { return err }
pages.SetTabLocation(container.TabLocationTop)
w.SetPadded(false) // фон до краёв клиентской области окна
w.SetContent(pages)
```

| Действие | Первая ячейка и первая точка | Данные A / B |
|---|---|---|
| Открыть окно | `1.5`, голубой фон страницы | `1.5` / `8` |
| Выбрать B | `8`, зелёный фон страницы | `1.5` / `8` |
| Заменить `8` на `9,5` | В поле `9,5`, на графике `9.5` | `1.5` / `9.5` |
| Вызвать `a[0].Set(3)` | На B по-прежнему `9.5` | `3` / `9.5` |
| Вызвать `pages.SelectIndex(0)` | `3`, голубой фон страницы | `3` / `9.5` |

## Программное переключение

Из обработчика Fyne вызывайте `pages.SelectIndex(1)` для перехода на вторую
вкладку или `pages.Select(item)` для выбора конкретной вкладки даже после
перестановки. При успешном возврате из метода таблица и график уже подключены
к выбранным данным. Можно сразу вызвать `grid.SetColumn`.

Вариант для фоновой горутины: по завершении очередного этапа перейти на следующую
доступную вкладку. `finished` — вкладка завершённого этапа. Если пользователь
уже переключился вручную, запоздалое событие не сдвинет выбор ещё раз.

```go
func advance(pages *tabs.Tabs, finished *tabs.TabItem) (moved bool, err error) {
    fyne.DoAndWait(func() {
        if finished == nil || pages.Selected() != finished { return }
        for i := pages.SelectedIndex() + 1; i < len(pages.Items); i++ {
            if pages.Items[i].Disabled() { continue }
            err = pages.SelectIndex(i)
            moved = err == nil
            return
        }
    })
    return moved, err
}
```

Для A, B, C последовательные вызовы с `finished` равным A, B, C дадут переходы
A → B → C. На последней вкладке `advance` вернёт `false, nil` и оставит C открытой.

## API

```go
type TabItem struct {
    Text    string
    Icon    fyne.Resource
    Color   color.Color
    Content fyne.CanvasObject // для New
    Data    *Data             // для NewShared
}

type Tabs struct {
    Items        []*TabItem
    OnSelected   func(*TabItem)
    OnUnselected func(*TabItem)
    OnError      func(error)
    // ...
}

type Data struct {
    Cells  [][]binding.DataItem // [строка][столбец]
    Series []plot.Series
}

func FloatRows(rows ...[]binding.Float) *Data
func New(items ...*TabItem) (*Tabs, error)
func NewShared(content fyne.CanvasObject, grid *entry.Grid, chart *plot.Plot, items ...*TabItem) (*Tabs, error)

func (t *Tabs) Selected() *TabItem
func (t *Tabs) SelectedIndex() int
func (t *Tabs) Select(item *TabItem) error
func (t *Tabs) SelectIndex(index int) error
func (t *Tabs) SetTabLocation(location container.TabLocation)
func (t *Tabs) SetColor(index int, c color.Color) error
func (t *Tabs) SetPlotBackgroundFromTab(enabled bool)
func (t *Tabs) MinSize() fyne.Size
func (t *Tabs) Unbind()

func Hex(s string) color.NRGBA
func ParseHex(s string) (color.NRGBA, error)
```

### Цвет и расположение

```go
pages, err := tabs.New(
    &tabs.TabItem{Text: "Обзор", Color: color.RGBA{R: 24, G: 80, B: 110, A: 255}, Content: overview},
    &tabs.TabItem{Text: "Настройки", Color: tabs.Hex("#E6A340"), Content: settings},
)
if err != nil { return err }
pages.SetTabLocation(container.TabLocationLeading)
if err := pages.SetColor(1, tabs.Hex("E6A34060")); err != nil { return err }
```

Слева появится столбец из двух вкладок. При выборе «Настройки» фон страницы
станет полупрозрачным оранжевым. `overview` и `settings` — любые объекты Fyne.

| `container.TabLocation…` | Расположение заголовков |
|---|---|
| `TabLocationTop` | Строка сверху, по умолчанию |
| `TabLocationBottom` | Строка снизу |
| `TabLocationLeading` | Столбец слева |
| `TabLocationTrailing` | Столбец справа |

- В боковых панелях текст остаётся горизонтальным. Выбранную вкладку отличает
  контрастный индикатор, даже если цвета совпадают. Цвет текста подбирается по фону.
- `color.RGBA` задаёт цвет, `color.NRGBA` удобно использовать для полупрозрачной
  заливки. HEX допускает `RRGGBB` и `RRGGBBAA`, с `#` или без него. `Hex` вызывает
  `panic` при ошибке, `ParseHex` возвращает ошибку. `nil` возвращает цвета темы.
- Цвет наносится под содержимым страницы. Непрозрачные поля, график и другие
  виджеты сохраняют собственный фон. За пределами `Tabs` цвет окна не меняется.
- `SetColor` сразу обновляет заголовок, а для активной вкладки — и фон страницы.
  Смена цвета, темы, расположения и размера сохраняет фокус, текст и выделение.
  `MinSize()` учитывает полосу заголовков и минимум общего содержимого либо
  наибольшую ширину и высоту отдельных страниц.

### Цвета графика

В примере выше линия на A синяя, на B зелёная. Её цвет задаёт `plot.Series.Color`.
По умолчанию фон графика на обеих вкладках определяется стилем `chart`.

```go
pages.SetPlotBackgroundFromTab(true)  // фон графика следует за цветом вкладки
pages.SetPlotBackgroundFromTab(false) // снова используется фон из стиля графика
```

В режиме `true` выбор вкладки и `SetColor` сразу меняют фон общего графика.
При `Color == nil` используется фон из стиля графика. Цвета рядов, сетки и
легенды от этой настройки не зависят. Без общего графика метод ничего не меняет.

### Данные общей страницы

`FloatRows(rowA, rowB)` создаёт описание двух строк. Для каждой строки формируется
один ряд `plot.Cells` с X от нуля. Ячейки и точки используют те же `binding.Float`.
`math.NaN()` означает пустую ячейку и пропуск точки, `0` — число.

Для смешанных полей или собственной настройки рядов задайте `Data` явно.

```go
// Сетка 1×3 из NewString(), NewFloat(), NewFloat().
name, x, y := binding.NewString(), binding.NewFloat(), binding.NewFloat()
data := &tabs.Data{
    Cells: [][]binding.DataItem{{name, x, y}},
    Series: []plot.Series{{Name: "XY", X: plot.Cells(x), Y: plot.Cells(y), Mode: plot.Points}},
}
```

В график попадёт одна точка с координатами из двух числовых полей.
`String` и `IPv4` требуют `binding.String`, `Int` — `binding.Int`, `Float` —
`binding.Float`. Для таблицы без графика передайте `chart == nil`.

## Фокус, подсветка и черновики в `NewShared`

При первом показе вкладки фокус получает ячейка `(0, 0)`, её текст выделяется.
При возврате восстанавливаются последняя активная ячейка, позиция курсора,
выделение и для IPv4 активный октет. Если ячейка скрыта или отключена, фокус
получает первая доступная. Если таких ячеек нет, таблица остаётся без фокуса.

В `table.New` перекрёстная подсветка по умолчанию следует за фактическим фокусом.
Хранить строку и столбец подсветки для каждой вкладки не требуется. Если программа
включила ручную подсветку, вернуться к автоматической можно через `view.FollowFocus()`.

Незавершённый ввод не мешает переключению. Каждая вкладка хранит черновики всех
своих полей. При возврате они восстанавливаются без записи в привязки. Для полей
без черновика показываются актуальные данные. Если текст стал короче, позиции
курсора и границ выделения ограничиваются его длиной.

| Действие | Результат |
|---|---|
| На A ввести `12`, затем запятую | В поле `12,`, в привязке и на графике `12` |
| Впервые открыть B | Фокус и подсветка на `(0, 0)`, видны данные B |
| Пока открыта B, записать `15` в ту же привязку A | На B ничего не меняется |
| Вернуться на A | В поле `12,`, курсор после запятой, на графике `15` |
| Нажать `Esc` | Поле показывает `15` |

Если вместо `Esc` дописать `5`, в привязку A попадёт `12.5`. История `Undo`
между вкладками не переносится.

## Управление вкладками

```go
func (t *Tabs) Append(item *TabItem) error
func (t *Tabs) SetItems(items []*TabItem) error
func (t *Tabs) Remove(item *TabItem) error
func (t *Tabs) RemoveIndex(index int) error
func (t *Tabs) DisableItem(item *TabItem) error
func (t *Tabs) DisableIndex(index int) error
func (t *Tabs) EnableItem(item *TabItem) error
func (t *Tabs) EnableIndex(index int) error
func (item *TabItem) Disabled() bool
```

Как в `container.AppTabs`, для переименования измените `Text` и вызовите
`Refresh()`. Так же можно заменить `Icon`. Состав и порядок меняйте через методы
`Tabs`. Индексы начинаются с нуля.

```go
pages.Items[0].Text = "Основная"
pages.Refresh()
if err := pages.DisableIndex(1); err != nil { return err }
if err := pages.EnableIndex(1); err != nil { return err }
```

- При создании выбирается первая доступная вкладка. При блокировке активной
  выбирается первая доступная из оставшихся, при удалении — следующая доступная
  или, если её нет, предыдущая.
- Если список пуст или все вкладки отключены, `Selected()` возвращает `nil`,
  `SelectedIndex()` возвращает `-1`. Содержимое скрыто, общие привязки отключены.
  При появлении первой доступной вкладки она выбирается автоматически.
- Состояние связано с `*TabItem`. Переименование, блокировка и перестановка через
  `SetItems` сохраняют черновики и курсор. Удаление освобождает это состояние.
  Значения в привязках сохраняются.

## Переключение и подписки

- `NewShared`, `Append` и `SetItems` проверяют размеры матриц и типы привязок
  относительно `grid`. При ошибке в ячейке указываются вкладка, строка и столбец.
- Щелчок, `Select` и `SelectIndex` переключают поля и график вместе. Сохраняются
  виджеты, валидаторы, порядок обхода, подписи и настройки осей. Повторный выбор
  активной вкладки ничего не меняет.
- При смене вкладки вызываются `OnUnselected` для прежней и `OnSelected` для
  новой, по одному разу при наличии соответствующей вкладки. В `OnSelected`
  уже доступны новые данные. При ошибке выбора оба обработчика пропускаются.
- Неверный индекс, чужая или отключённая вкладка и ошибка чтения новых ячеек
  сохраняют прежний выбор, данные, черновики и фон. Программные методы возвращают
  ошибку. Об ошибке чтения при выборе мышью сообщает `OnError`.
- `grid.SetColumn` пишет в активный набор. Для обновления конкретной вкладки
  меняйте её привязки напрямую. Подписки на прежний набор снимаются, запоздалые
  уведомления не меняют текущие поля.
- Методы виджетов из рабочих горутин вызывайте через `fyne.Do`. При окончательном
  закрытии общей страницы `pages.Unbind()` отключает поля и график от источников.

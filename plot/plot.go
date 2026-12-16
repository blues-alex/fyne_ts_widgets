package plot

import (
	"image/color"
	"slices"

	"fyne.io/fyne/v2/data/binding"
	"fyne.io/fyne/v2/widget"
)

// Mode selects one or more layers of a series. Zero means Lines.
type Mode uint8

const (
	Lines Mode = 1 << iota
	Points
	Bars
)

// Series describes one trace. Sizes use logical Fyne units.
type Series struct {
	Name                          string
	X, Y                          Source
	Mode                          Mode
	PointSize, LineWidth, BarFill float32
	Color                         color.Color
	Outline                       Outline
	NameColors                    []color.Color
}

// Style overrides theme defaults for the plot and legend.
type Style struct {
	Background, Grid             color.Color
	LegendBackground, LegendText color.Color
	LegendOutline                Outline
}

type Outline struct {
	Mode  Contrast
	Color color.Color
	Width float32
}

type Contrast uint8

const (
	Auto Contrast = iota
	Always
	Off
)

// Source supplies a numeric sequence, e.g. binding.FloatList or Cells.
type Source interface {
	binding.DataItem
	Get() ([]float64, error)
}

type Range struct{ Min, Max float64 }

// Axis uses automatic limits when Limits is nil. Format receives unscaled values.
type Axis struct {
	Label  string
	Log    bool
	Limits *Range
	Format func(float64) string
}

// Plot draws bound series on shared axes. Configure it on the Fyne UI thread.
type Plot struct {
	widget.BaseWidget
	series   []Series
	x, y     Axis
	style    Style
	legend   bool
	renderer *renderer
}

// New creates a plot with automatic axes and a visible legend.
func New(series ...Series) *Plot {
	p := &Plot{legend: true}
	p.ExtendBaseWidget(p)
	p.SetSeries(series...)
	return p
}

// SetSeries replaces the data sources. With no arguments it detaches all sources.
func (p *Plot) SetSeries(series ...Series) {
	p.series = slices.Clone(series)
	for i := range p.series {
		s := &p.series[i]
		s.NameColors = slices.Clone(s.NameColors)
		if s.Mode == 0 {
			s.Mode = Lines
		}
		if !(s.PointSize > 0) {
			s.PointSize = 6
		}
		if !(s.LineWidth > 0) {
			s.LineWidth = 2
		}
		if !(s.BarFill > 0 && s.BarFill <= 1) {
			s.BarFill = .8
		}
		if s.Color == nil {
			s.Color = palette[i%len(palette)]
		}
	}
	if p.renderer != nil {
		p.renderer.bind()
		p.renderer.Refresh()
	}
}

func (p *Plot) SetAxes(x, y Axis) {
	p.x, p.y = x, y
	p.redraw()
}

func (p *Plot) SetStyle(style Style) {
	p.style = style
	p.redraw()
}

func (p *Plot) ShowLegend(show bool) {
	p.legend = show
	p.redraw()
}

func (p *Plot) redraw() {
	if p.renderer != nil {
		p.renderer.Refresh()
	}
}

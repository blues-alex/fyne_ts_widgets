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
	Lines   Mode = 1 << iota // Connect samples in source order, marking isolated points.
	Points                   // Draw circular markers.
	Bars                     // Group bars sharing the same X side by side.
	Spline                   // Connect samples with a classical cubic spline.
	Hermite                  // Connect samples with a cubic Hermite spline.
)

const connections = Lines | Spline | Hermite

// Series describes one trace. Combine modes with |. Hermite takes precedence
// over Spline, and either overrides Lines. Sizes use logical Fyne units.
// Explicit X and Y are paired up to the shorter length. Non-finite coordinates
// and nonpositive values on log axes create gaps and do not affect autoscaling.
type Series struct {
	Name          string // Empty names are omitted from the legend.
	X             Source // Optional; defaults to 0, 1, 2, ...
	Y             Source // Required.
	Mode          Mode
	PointSize     float32        // Diameter; default 6.
	LineWidth     float32        // Stroke width; default 2.
	BarFill       float32        // Fraction of the available slot in (0, 1]; default 0.8.
	Color         color.Color    // Nil selects a color by series index.
	Outline       Outline        // Applies to the trace and its legend sample.
	NameColors    []color.Color  // Per rune in Name; missing or nil entries use LegendText.
	SplineOptions *SplineOptions // Nil uses natural boundaries without slope limiting.
}

// Style overrides theme defaults for the plot and legend.
type Style struct {
	Background, Grid             color.Color
	LegendBackground, LegendText color.Color
	LegendOutline                Outline // Applies to legend text only.
}

// Outline adds a contrasting edge without replacing the foreground color.
type Outline struct {
	Mode  Contrast
	Color color.Color // Nil selects black or white against the background.
	Width float32     // Logical units; default 1.
}

// Contrast controls when an outline is drawn.
type Contrast uint8

const (
	Auto Contrast = iota // Below 3:1 contrast for graphics or 4.5:1 for text.
	Always
	Off
)

// Source supplies a numeric sequence, e.g. binding.FloatList or Cells.
type Source interface {
	binding.DataItem
	Get() ([]float64, error)
}

// Range defines finite axis limits in data units. Min must be less than Max.
type Range struct{ Min, Max float64 }

// Axis uses automatic limits when Limits is nil. Format receives unscaled values.
type Axis struct {
	Label  string
	Log    bool // Base 10; requires positive limits.
	Limits *Range
	Format func(float64) string
}

// Plot draws bound series on shared axes. Configure it on the Fyne UI thread.
type Plot struct {
	widget.BaseWidget
	series             []Series
	x, y               Axis
	style              Style
	backgroundOverride color.Color
	legend             bool
	renderer           *renderer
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
		if s.SplineOptions != nil {
			options := *s.SplineOptions
			s.SplineOptions = &options
		}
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

// SetAxes replaces both axis configurations. Use Axis{} to restore linear autoscaling.
func (p *Plot) SetAxes(x, y Axis) {
	p.x, p.y = x, y
	p.redraw()
}

// SetStyle replaces all plot and legend overrides. Style{} restores the defaults.
func (p *Plot) SetStyle(style Style) {
	p.style = style
	p.redraw()
}

// SetBackgroundOverride temporarily replaces the plot background without
// changing its style. Pass nil to return to the current style.
func (p *Plot) SetBackgroundOverride(c color.Color) {
	p.backgroundOverride = c
	p.redraw()
}

// ShowLegend controls legend visibility on screen and in PNG exports.
func (p *Plot) ShowLegend(show bool) {
	p.legend = show
	p.redraw()
}

func (p *Plot) redraw() {
	if p.renderer != nil {
		p.renderer.Refresh()
	}
}

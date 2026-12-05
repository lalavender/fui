package fui

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
)

// ChartKind is the kind of chart a Chart draws.
type ChartKind int

const (
	// ChartLine joins the values of each series with a polyline.
	ChartLine ChartKind = iota
	// ChartBar draws the values of each series as bars, grouped by label.
	ChartBar
	// ChartPie draws the values of the first series as slices of a circle.
	ChartPie
)

// ChartSeries is one series of a chart: its name and its values, one per
// label of the chart.
type ChartSeries struct {
	Name   string
	Values []float64
}

// ChartData is what a chart shows: the labels of its categories and its
// series.
type ChartData struct {
	Labels []string
	Series []ChartSeries
}

// ChartProps change how a chart looks. The zero value is 320 by 200 DIPs,
// without a legend or a grid.
type ChartProps struct {
	// Width is the width of the chart in DIPs, 0 for 320.
	Width float32
	// Height is its height in DIPs, 0 for 200.
	Height float32
	// Legend draws the names of the series, or of the slices, in a legend
	// at the right.
	Legend bool
	// ShowGrid draws horizontal grid lines in NeutralStroke3, with their
	// values.
	ShowGrid bool
}

// Chart draws data as a line, bar or pie chart in one painter callback,
// named for assistive technology, so it animates by rebuilding the data.
//
// Line and bar series take BrandForeground1, BrandForeground2,
// SuccessForeground and WarningForeground, in order, and the slices of a
// pie take those and the tones after them. Empty data draws the grid
// alone, with ShowGrid.
func Chart(c *Context, kind ChartKind, data ChartData, p ...ChartProps) ui.Element {
	props := firstProp(p)
	t := c.Theme
	width, height := props.Width, props.Height
	if width <= 0 {
		width = 320
	}
	if height <= 0 {
		height = 200
	}
	e := ui.Box(c.Context).Size(width, height).Role(ui.RoleImage).Label(chartLabel(kind, data))
	e.Draw(func(p *ui.Painter, r ui.Rect) {
		switch kind {
		case ChartBar:
			drawBarChart(p, r, t, data, props)
		case ChartPie:
			drawPieChart(p, r, t, data, props)
		default:
			drawLineChart(p, r, t, data, props)
		}
	})
	return e
}

// chartLabel names a chart for assistive technology, after its kind and
// its series.
func chartLabel(kind ChartKind, data ChartData) string {
	name := "Line chart"
	switch kind {
	case ChartBar:
		name = "Bar chart"
	case ChartPie:
		name = "Pie chart"
	}
	var names []string
	for _, s := range data.Series {
		if s.Name != "" {
			names = append(names, s.Name)
		}
	}
	if len(names) > 0 {
		name += ": " + strings.Join(names, ", ")
	}
	return name
}

// chartSeriesColor returns the color of series (or slice) i.
func chartSeriesColor(t *Theme, i int) ui.Color {
	colors := [...]ui.Color{
		t.C.BrandForeground1,
		t.C.BrandForeground2,
		t.C.SuccessForeground,
		t.C.WarningForeground,
		t.C.DangerForeground,
		t.C.InfoForeground,
		t.C.NeutralForeground3,
		t.C.BrandStroke1,
	}
	return colors[i%len(colors)]
}

// chartPlotRect returns the room the series of a chart draw in, inside r,
// leaving room for the axis labels and, when asked, the legend.
func chartPlotRect(r ui.Rect, pie, legend bool) ui.Rect {
	left, bottom := float32(40), float32(20)
	if pie {
		left, bottom = 8, 8
	}
	plot := ui.Rect{X: r.X + left, Y: r.Y + 8, W: r.W - left - 8, H: r.H - 8 - bottom}
	if legend {
		plot.W -= 96
	}
	if plot.W < 8 || plot.H < 8 {
		return ui.Rect{}
	}
	return plot
}

// chartRange returns the low and high values a chart spans, over every
// series of data. A bar chart starts at zero.
func chartRange(data ChartData, fromZero bool) (lo, hi float64) {
	first := true
	for _, s := range data.Series {
		for _, v := range s.Values {
			if math.IsNaN(v) || math.IsInf(v, 0) {
				continue
			}
			if first {
				lo, hi, first = v, v, false
				continue
			}
			lo, hi = math.Min(lo, v), math.Max(hi, v)
		}
	}
	if first {
		return 0, 1
	}
	if fromZero {
		lo, hi = math.Min(lo, 0), math.Max(hi, 0)
	}
	if hi == lo {
		if hi == 0 {
			hi = 1
		} else {
			hi = lo + math.Abs(lo)*0.1
			if hi == lo {
				hi = lo + 1
			}
		}
	}
	return lo, hi
}

// chartValueLabel returns a value as an axis label, short enough for the
// margin.
func chartValueLabel(v float64) string {
	abs := math.Abs(v)
	switch {
	case abs >= 1000000:
		return strconv.FormatFloat(v/1000000, 'f', 1, 64) + "M"
	case abs >= 1000:
		return strconv.FormatFloat(v/1000, 'f', 1, 64) + "k"
	case abs >= 10 || v == math.Trunc(v):
		return strconv.FormatFloat(v, 'f', 0, 64)
	}
	return strconv.FormatFloat(v, 'f', 1, 64)
}

// chartTextWidth estimates the width of a caption of size, for placing
// labels the painter draws.
func chartTextWidth(s string, size float32) float32 {
	return float32(utf8.RuneCountInString(s)) * size * 0.58
}

// chartGrid draws the horizontal lines of a chart and the values on them.
func chartGrid(p *ui.Painter, plot ui.Rect, t *Theme, lo, hi float64) {
	for i := 0; i <= 4; i++ {
		f := float32(i) / 4
		y := plot.Y + plot.H*f
		p.Fill(ui.Rect{X: plot.X, Y: y, W: plot.W, H: 1}, t.C.NeutralStroke3, 0)
		label := chartValueLabel(hi - (hi-lo)*float64(f))
		p.Text(plot.X-chartTextWidth(label, t.T.Caption1.Size)-6, y-t.T.Caption1.Size*0.6,
			label, t.T.Caption1.Size, t.C.NeutralForeground3)
	}
}

// chartCategoryLabels writes every category label that fits under the
// plot.
func chartCategoryLabels(p *ui.Painter, plot ui.Rect, t *Theme, labels []string) {
	if len(labels) == 0 || plot.W <= 0 {
		return
	}
	size := t.T.Caption1.Size
	width := float32(0)
	for _, label := range labels {
		width = max(width, chartTextWidth(label, size))
	}
	single := plot.W / float32(len(labels))
	step := 1
	if single > 0 && width+8 > single {
		step = int(math.Ceil(float64((width + 8) / single)))
	}
	for i := 0; i < len(labels); i += step {
		label := labels[i]
		x := plot.X + single*float32(i) + single/2 - chartTextWidth(label, size)/2
		x = max(plot.X, min(x, plot.X+plot.W-chartTextWidth(label, size)))
		p.Text(x, plot.Y+plot.H+5, label, size, t.C.NeutralForeground3)
	}
}

// drawLineChart draws the series of data as polylines with a dot on each
// value.
func drawLineChart(p *ui.Painter, r ui.Rect, t *Theme, data ChartData, props ChartProps) {
	plot := chartPlotRect(r, false, props.Legend)
	if plot.W <= 0 {
		return
	}
	lo, hi := chartRange(data, false)
	if props.ShowGrid {
		chartGrid(p, plot, t, lo, hi)
	}
	chartCategoryLabels(p, plot, t, data.Labels)
	if len(data.Series) == 0 {
		return
	}
	points := 0
	for _, s := range data.Series {
		points = max(points, len(s.Values))
	}
	xAt := func(i int) float32 {
		if points <= 1 {
			return plot.X + plot.W/2
		}
		return plot.X + plot.W*float32(i)/float32(points-1)
	}
	yAt := func(v float64) float32 {
		return plot.Y + plot.H - plot.H*float32((v-lo)/(hi-lo))
	}
	for si, series := range data.Series {
		color := chartSeriesColor(t, si)
		line := make([][2]float32, 0, len(series.Values))
		for i, v := range series.Values {
			line = append(line, [2]float32{xAt(i), yAt(v)})
		}
		if len(line) > 1 {
			p.StrokePolyline(line, 2, color)
		}
		for _, pt := range line {
			p.Fill(ui.Rect{X: pt[0] - 3, Y: pt[1] - 3, W: 6, H: 6}, color, 3)
		}
	}
	if props.Legend {
		drawChartLegend(p, r, t, chartLegendEntries(data, t))
	}
}

// drawBarChart draws the series of data as bars, grouped by category.
func drawBarChart(p *ui.Painter, r ui.Rect, t *Theme, data ChartData, props ChartProps) {
	plot := chartPlotRect(r, false, props.Legend)
	if plot.W <= 0 {
		return
	}
	lo, hi := chartRange(data, true)
	if props.ShowGrid {
		chartGrid(p, plot, t, lo, hi)
	}
	chartCategoryLabels(p, plot, t, data.Labels)
	if len(data.Series) == 0 {
		return
	}
	count := len(data.Labels)
	for _, s := range data.Series {
		count = max(count, len(s.Values))
	}
	if count == 0 {
		return
	}
	yAt := func(v float64) float32 {
		return plot.Y + plot.H - plot.H*float32((v-lo)/(hi-lo))
	}
	baseline := yAt(0)
	groupW := plot.W / float32(count)
	series := len(data.Series)
	// A group leaves a fifth of itself as the gap to the next one.
	barW := groupW * 0.8 / float32(series)
	for si, s := range data.Series {
		color := chartSeriesColor(t, si)
		for i, v := range s.Values {
			top, bottom := yAt(v), baseline
			if top > bottom {
				top, bottom = bottom, top
			}
			if bottom-top < 1 {
				bottom = top + 1
			}
			x := plot.X + groupW*float32(i) + groupW*0.1 + barW*float32(si)
			p.Fill(ui.Rect{X: x, Y: top, W: barW * 0.9, H: bottom - top}, color, 2)
		}
	}
	if props.Legend {
		drawChartLegend(p, r, t, chartLegendEntries(data, t))
	}
}

// drawPieChart draws the values of the first series as slices of a circle.
func drawPieChart(p *ui.Painter, r ui.Rect, t *Theme, data ChartData, props ChartProps) {
	plot := chartPlotRect(r, true, props.Legend)
	if plot.W <= 0 {
		return
	}
	if len(data.Series) == 0 {
		return
	}
	values := data.Series[0].Values
	sum := 0.0
	for _, v := range values {
		if v > 0 && !math.IsNaN(v) && !math.IsInf(v, 0) {
			sum += v
		}
	}
	if sum > 0 {
		cx, cy := plot.X+plot.W/2, plot.Y+plot.H/2
		radius := min(plot.W, plot.H)/2 - 4
		angle := -math.Pi / 2
		for i, v := range values {
			if v <= 0 || math.IsNaN(v) || math.IsInf(v, 0) {
				continue
			}
			sweep := 2 * math.Pi * v / sum
			var slice ui.Path
			slice.MoveTo(cx, cy)
			steps := max(2, int(math.Ceil(sweep/(math.Pi/90))))
			for s := 0; s <= steps; s++ {
				a := angle + sweep*float64(s)/float64(steps)
				slice.LineTo(cx+radius*float32(math.Cos(a)), cy+radius*float32(math.Sin(a)))
			}
			slice.Close()
			p.FillPath(&slice, chartSeriesColor(t, i))
			angle += sweep
		}
	}
	if props.Legend {
		drawChartLegend(p, r, t, chartLegendEntries(data, t))
	}
}

// chartLegendEntry is one line of a chart's legend.
type chartLegendEntry struct {
	name  string
	color ui.Color
}

// chartLegendEntries returns the lines of the legend of a chart: the series
// names, or the category labels of a pie's slices.
func chartLegendEntries(data ChartData, t *Theme) []chartLegendEntry {
	if len(data.Series) == 0 {
		return nil
	}
	entries := make([]chartLegendEntry, 0, len(data.Series))
	pie := len(data.Series) == 1 && len(data.Labels) > 1
	if pie {
		for i, label := range data.Labels {
			entries = append(entries, chartLegendEntry{name: label, color: chartSeriesColor(t, i)})
		}
		return entries
	}
	for i, s := range data.Series {
		name := s.Name
		if name == "" {
			name = "Series " + strconv.Itoa(i+1)
		}
		entries = append(entries, chartLegendEntry{name: name, color: chartSeriesColor(t, i)})
	}
	return entries
}

// drawChartLegend draws the legend of a chart down the right of r.
func drawChartLegend(p *ui.Painter, r ui.Rect, t *Theme, entries []chartLegendEntry) {
	if len(entries) == 0 {
		return
	}
	size := t.T.Caption1.Size
	x := r.X + r.W - 92
	y := r.Y + 10
	for _, entry := range entries {
		if y+18 > r.Y+r.H {
			break
		}
		p.Fill(ui.Rect{X: x, Y: y + size*0.5 - 3, W: 6, H: 6}, entry.color, 3)
		label := []rune(entry.name)
		for len(label) > 0 && chartTextWidth(string(label), size) > 78 {
			label = label[:len(label)-1]
		}
		p.Text(x+10, y, string(label), size, t.C.NeutralForeground2)
		y += 18
	}
}

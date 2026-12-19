package blocks

import (
	"math"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	ui "github.com/roborobs1023/ui-library"
)

// Chart renders a server-rendered SVG chart with an accessible data table. The
// zero Variant renders an area chart.
func Chart(p ChartProps) templ.Component {
	return chartView(buildChart(p))
}

type chartBarData struct {
	x      string
	y      string
	width  string
	height string
}

type chartSeriesData struct {
	name string
	path string
	bars []chartBarData
}

type chartViewData struct {
	variant     ChartVariant
	title       string
	description string
	ariaLabel   string
	gridY       []string
	ticks       []string
	series      []chartSeriesData
	tableHead   []string
	tableRows   [][]templ.Component
	caption     string
	empty       bool
	attrs       templ.Attributes
}

func normalizeChartVariant(v ChartVariant) ChartVariant {
	switch v {
	case ChartArea, ChartLine, ChartBar:
		return v
	default:
		return ChartArea
	}
}

func chartAriaLabel(p ChartProps) string {
	title := strings.TrimSpace(p.Title)
	description := strings.TrimSpace(p.Description)
	switch {
	case title != "" && description != "":
		return title + ": " + description
	case title != "":
		return title
	case description != "":
		return description
	default:
		return "Chart"
	}
}

func formatChartFloat(v float64) string {
	return strconv.FormatFloat(v, 'f', 1, 64)
}

func formatChartValue(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func buildChart(p ChartProps) chartViewData {
	variant := normalizeChartVariant(p.Variant)
	d := chartViewData{
		variant:     variant,
		title:       p.Title,
		description: p.Description,
		ariaLabel:   chartAriaLabel(p),
		attrs:       p.Attrs,
	}
	n := len(p.Labels)
	if n == 0 || len(p.Series) == 0 {
		d.empty = true
		return d
	}

	values := make([][]float64, len(p.Series))
	maxVal := 0.0
	sums := make([]float64, n)
	for si, s := range p.Series {
		vals := make([]float64, n)
		for i := 0; i < n && i < len(s.Values); i++ {
			v := s.Values[i]
			if v < 0 {
				v = 0
			}
			vals[i] = v
			if variant == ChartArea {
				sums[i] += v
			} else if v > maxVal {
				maxVal = v
			}
		}
		values[si] = vals
	}
	if variant == ChartArea {
		for _, sum := range sums {
			if sum > maxVal {
				maxVal = sum
			}
		}
	}
	if maxVal <= 0 {
		maxVal = 1
	}

	const (
		width   = 600.0
		height  = 220.0
		left    = 10.0
		top     = 16.0
		plotW   = width - left - 10.0
		plotH   = height - top - 8.0
		bottomY = top + plotH
	)
	xAt := func(i int) float64 {
		if n == 1 {
			return left + plotW/2
		}
		return left + plotW*float64(i)/float64(n-1)
	}
	yAt := func(v float64) float64 {
		return top + plotH*(1-v/maxVal)
	}

	for _, fraction := range []float64{0, 1.0 / 3.0, 2.0 / 3.0, 1} {
		d.gridY = append(d.gridY, formatChartFloat(top+plotH*(1-fraction)))
	}

	tickCount := 6
	if n < tickCount {
		tickCount = n
	}
	seen := map[int]bool{}
	for k := 0; k < tickCount; k++ {
		idx := 0
		if tickCount > 1 {
			idx = int(math.Round(float64(k) * float64(n-1) / float64(tickCount-1)))
		}
		if seen[idx] {
			continue
		}
		seen[idx] = true
		d.ticks = append(d.ticks, p.Labels[idx])
	}

	stacked := make([]float64, n)
	for si, s := range p.Series {
		vals := values[si]
		sd := chartSeriesData{name: s.Name}
		if sd.name == "" {
			sd.name = "Series " + strconv.Itoa(si+1)
		}
		switch variant {
		case ChartArea:
			base := make([]float64, n)
			topLine := make([]float64, n)
			for i := 0; i < n; i++ {
				base[i] = stacked[i]
				topLine[i] = stacked[i] + vals[i]
			}
			var b strings.Builder
			for i := 0; i < n; i++ {
				if i == 0 {
					b.WriteString("M")
				} else {
					b.WriteString(" L")
				}
				b.WriteString(formatChartFloat(xAt(i)))
				b.WriteString(" ")
				b.WriteString(formatChartFloat(yAt(topLine[i])))
			}
			for i := n - 1; i >= 0; i-- {
				b.WriteString(" L")
				b.WriteString(formatChartFloat(xAt(i)))
				b.WriteString(" ")
				b.WriteString(formatChartFloat(yAt(base[i])))
			}
			b.WriteString(" Z")
			sd.path = b.String()
			for i := 0; i < n; i++ {
				stacked[i] += vals[i]
			}
		case ChartLine:
			var b strings.Builder
			for i := 0; i < n; i++ {
				if i == 0 {
					b.WriteString("M")
				} else {
					b.WriteString(" L")
				}
				b.WriteString(formatChartFloat(xAt(i)))
				b.WriteString(" ")
				b.WriteString(formatChartFloat(yAt(vals[i])))
			}
			sd.path = b.String()
		default:
			groupW := plotW / float64(n)
			slot := groupW * 0.72 / float64(len(p.Series))
			barWidth := math.Max(1, slot*0.88)
			for i := 0; i < n; i++ {
				x := left + groupW*float64(i) + groupW*0.14 + slot*float64(si) + (slot-barWidth)/2
				y := yAt(vals[i])
				barHeight := bottomY - y
				if barHeight < 0 {
					barHeight = 0
				}
				sd.bars = append(sd.bars, chartBarData{
					x:      formatChartFloat(x),
					y:      formatChartFloat(y),
					width:  formatChartFloat(barWidth),
					height: formatChartFloat(barHeight),
				})
			}
		}
		d.series = append(d.series, sd)
	}

	labelHeader := p.LabelHeader
	if labelHeader == "" {
		labelHeader = "Label"
	}
	d.caption = p.Caption
	if d.caption == "" {
		d.caption = p.Title
	}
	if d.caption == "" {
		d.caption = "Chart data"
	}
	d.tableHead = []string{labelHeader}
	for _, s := range d.series {
		d.tableHead = append(d.tableHead, s.name)
	}
	for i := 0; i < n; i++ {
		row := []templ.Component{ui.Text(p.Labels[i])}
		for si := range p.Series {
			row = append(row, ui.Text(formatChartValue(values[si][i])))
		}
		d.tableRows = append(d.tableRows, row)
	}
	return d
}

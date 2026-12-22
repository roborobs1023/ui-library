package blocks

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	ui "github.com/roborobs1023/ui-library"
)

// Chart renders a Chart.js chart on a canvas with an accessible data table.
// The zero Variant renders an area chart. The page must load chart.umd.min.js
// and chartjs.js from the library assets so Chart.js can draw the plot.
func Chart(p ChartProps) templ.Component {
	return chartView(buildChart(p))
}

type chartSeriesData struct {
	Name   string    `json:"name"`
	Color  string    `json:"color,omitempty"`
	Colors []string  `json:"colors,omitempty"`
	Values []float64 `json:"values"`
}

type chartData struct {
	Kind   string            `json:"kind"`
	Labels []string          `json:"labels"`
	Series []chartSeriesData `json:"series"`
}

type chartViewData struct {
	data        string
	title       string
	description string
	ariaLabel   string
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

func formatChartValue(v float64) string {
	return strconv.FormatFloat(v, 'f', -1, 64)
}

func trimChartColors(colors []string, n int) []string {
	if len(colors) == 0 || n == 0 {
		return nil
	}
	trimmed := make([]string, min(len(colors), n))
	hasColor := false
	for i := range trimmed {
		trimmed[i] = strings.TrimSpace(colors[i])
		if trimmed[i] != "" {
			hasColor = true
		}
	}
	if !hasColor {
		return nil
	}
	return trimmed
}

func buildChart(p ChartProps) chartViewData {
	variant := normalizeChartVariant(p.Variant)
	d := chartViewData{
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

	series := make([]chartSeriesData, len(p.Series))
	for si, s := range p.Series {
		vals := make([]float64, n)
		for i := 0; i < n && i < len(s.Values); i++ {
			v := s.Values[i]
			if v < 0 {
				v = 0
			}
			vals[i] = v
		}
		name := s.Name
		if name == "" {
			name = "Series " + strconv.Itoa(si+1)
		}
		series[si] = chartSeriesData{
			Name:   name,
			Color:  strings.TrimSpace(s.Color),
			Colors: trimChartColors(s.Colors, n),
			Values: vals,
		}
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
	for _, s := range series {
		d.tableHead = append(d.tableHead, s.Name)
	}
	for i := 0; i < n; i++ {
		row := []templ.Component{ui.Text(p.Labels[i])}
		for _, s := range series {
			row = append(row, ui.Text(formatChartValue(s.Values[i])))
		}
		d.tableRows = append(d.tableRows, row)
	}

	raw := chartData{
		Kind:   string(variant),
		Labels: p.Labels,
		Series: series,
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		d.empty = true
		return d
	}
	d.data = string(encoded)
	return d
}

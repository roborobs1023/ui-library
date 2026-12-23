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
	Name     string    `json:"name"`
	Color    string    `json:"color,omitempty"`
	Colors   []string  `json:"colors,omitempty"`
	Pattern  string    `json:"pattern,omitempty"`
	Patterns []string  `json:"patterns,omitempty"`
	Values   []float64 `json:"values"`
}

type chartData struct {
	Kind           string            `json:"kind"`
	Labels         []string          `json:"labels"`
	Series         []chartSeriesData `json:"series"`
	Stacked        bool              `json:"stacked,omitempty"`
	Horizontal     bool              `json:"horizontal,omitempty"`
	TickFormat     string            `json:"tickFormat,omitempty"`
	TickPrefix     string            `json:"tickPrefix,omitempty"`
	TickSuffix     string            `json:"tickSuffix,omitempty"`
	LegendPosition string            `json:"legendPosition,omitempty"`
}

type chartViewData struct {
	data        string
	title       string
	description string
	ariaLabel   string
	tableID     string
	tableHead   []string
	tableRows   [][]templ.Component
	caption     string
	empty       bool
	emptyText   string
	loading     bool
	loadingText string
	error       bool
	errorText   string
	retry       templ.Component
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

func normalizeChartPattern(v ChartPattern) string {
	switch v {
	case ChartPatternStripes, ChartPatternDots:
		return string(v)
	default:
		return ""
	}
}

func normalizeChartTickFormat(v ChartTickFormat) string {
	switch v {
	case ChartTickCompact, ChartTickPercent:
		return string(v)
	default:
		return ""
	}
}

func normalizeChartLegendPosition(v ChartLegendPosition) string {
	switch v {
	case ChartLegendBottom, ChartLegendTop, ChartLegendLeft, ChartLegendRight:
		return string(v)
	default:
		return ""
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

// chartPatternSummary describes the fill patterns in the hidden data table
// caption so screen reader users can tell how the series are marked.
func chartPatternSummary(series []chartSeriesData, labels []string) string {
	parts := make([]string, 0, len(series))
	for _, s := range series {
		if len(s.Patterns) == 0 {
			if s.Pattern != "" {
				parts = append(parts, s.Name+": "+s.Pattern)
			}
			continue
		}
		points := make([]string, 0, len(s.Patterns))
		for i, pattern := range s.Patterns {
			if pattern == "" {
				pattern = s.Pattern
			}
			if pattern == "" {
				continue
			}
			if i < len(labels) {
				points = append(points, labels[i]+" "+pattern)
			} else {
				points = append(points, pattern)
			}
		}
		if len(points) > 0 {
			parts = append(parts, s.Name+": "+strings.Join(points, ", "))
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return "Patterns: " + strings.Join(parts, "; ")
}

func cleanChartList[S ~string](items []S, n int, clean func(S) string) []string {
	if len(items) == 0 || n == 0 {
		return nil
	}
	cleaned := make([]string, min(len(items), n))
	hasValue := false
	for i := range cleaned {
		cleaned[i] = clean(items[i])
		if cleaned[i] != "" {
			hasValue = true
		}
	}
	if !hasValue {
		return nil
	}
	return cleaned
}

func buildChart(p ChartProps) chartViewData {
	variant := normalizeChartVariant(p.Variant)
	d := chartViewData{
		title:       p.Title,
		description: p.Description,
		ariaLabel:   chartAriaLabel(p),
		loading:     p.Loading,
		loadingText: p.LoadingText,
		error:       p.Error,
		errorText:   p.ErrorText,
		retry:       p.Retry,
		emptyText:   p.EmptyText,
		attrs:       p.Attrs,
	}
	if strings.TrimSpace(d.loadingText) == "" {
		d.loadingText = "Loading chart…"
	}
	if strings.TrimSpace(d.errorText) == "" {
		d.errorText = "Could not load chart data."
	}
	if strings.TrimSpace(d.emptyText) == "" {
		d.emptyText = "No chart data."
	}
	if p.Loading {
		return d
	}
	if p.Error {
		return d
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
			if v < 0 && !p.AllowNegative {
				v = 0
			}
			vals[i] = v
		}
		name := s.Name
		if name == "" {
			name = "Series " + strconv.Itoa(si+1)
		}
		series[si] = chartSeriesData{
			Name:     name,
			Color:    strings.TrimSpace(s.Color),
			Colors:   cleanChartList(s.Colors, n, strings.TrimSpace),
			Pattern:  normalizeChartPattern(s.Pattern),
			Patterns: cleanChartList(s.Patterns, n, normalizeChartPattern),
			Values:   vals,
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
	if summary := chartPatternSummary(series, p.Labels); summary != "" {
		d.caption = strings.TrimSuffix(d.caption, ".") + ". " + summary + "."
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
		Kind:           string(variant),
		Labels:         p.Labels,
		Series:         series,
		Stacked:        p.Stacked,
		Horizontal:     p.Horizontal && variant == ChartBar,
		TickFormat:     normalizeChartTickFormat(p.TickFormat),
		TickPrefix:     p.TickPrefix,
		TickSuffix:     p.TickSuffix,
		LegendPosition: normalizeChartLegendPosition(p.LegendPosition),
	}
	encoded, err := json.Marshal(raw)
	if err != nil {
		d.empty = true
		return d
	}
	d.data = string(encoded)
	d.tableID = ui.NextID("ui-block-chart-table")
	return d
}

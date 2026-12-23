package blocks

import (
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/a-h/templ"
	ui "github.com/roborobs1023/ui-library"
)

// Dashboard renders the official dashboard block. The zero Variant renders
// dashboard-01.
func Dashboard(p DashboardProps) templ.Component {
	return dashboardBlock(buildDashboardData(p))
}

type dashboardRangeLink struct {
	label  string
	href   string
	active bool
}

type dashboardDetailRow struct {
	label string
	value string
	chip  bool
}

type dashboardDrawer struct {
	id    string
	title string
	rows  []dashboardDetailRow
}

type dashboardData struct {
	brand         string
	brandHref     string
	navMain       []NavItem
	navDocs       []NavItem
	navSecondary  []NavItem
	stats         []StatCardProps
	chart         ChartProps
	chartSubtitle string
	ranges        []dashboardRangeLink
	views         []ui.TabItem
	drawers       []dashboardDrawer
	addSection    templ.Component
	attrs         templ.Attributes
}

func normalizeDashboardRange(value string) string {
	switch value {
	case "30d", "7d":
		return value
	default:
		return "90d"
	}
}

func dashboardRangeSubtitle(rangeKey string) string {
	switch rangeKey {
	case "30d":
		return "Total for the last 30 days"
	case "7d":
		return "Total for the last 7 days"
	default:
		return "Total for the last 3 months"
	}
}

func dashboardChartRange(rangeKey string) ([]string, []ChartSeries) {
	start := ""
	switch rangeKey {
	case "30d":
		start = "2024-06-01"
	case "7d":
		start = "2024-06-24"
	}
	var labels []string
	var desktop, mobile []float64
	for _, point := range dashboardChartPoints() {
		if start != "" && point.date < start {
			continue
		}
		label := point.date
		if parsed, err := time.Parse("2006-01-02", point.date); err == nil {
			label = parsed.Format("Jan 2")
		}
		labels = append(labels, label)
		desktop = append(desktop, point.desktop)
		mobile = append(mobile, point.mobile)
	}
	return labels, []ChartSeries{
		{Name: "Desktop", Values: desktop},
		{Name: "Mobile", Values: mobile},
	}
}

func dashboardRangeLinks(p DashboardProps, active string) []dashboardRangeLink {
	defs := []struct {
		key   string
		label string
	}{
		{"90d", "Last 3 months"},
		{"30d", "Last 30 days"},
		{"7d", "Last 7 days"},
	}
	out := make([]dashboardRangeLink, 0, len(defs))
	for _, def := range defs {
		changes := map[string]string{
			"range":    def.key,
			"q":        p.SearchValue,
			"sort":     p.Sort,
			"dir":      "",
			"per_page": "",
			"page":     "",
		}
		if p.Sort != "" {
			if strings.EqualFold(p.SortDir, "desc") {
				changes["dir"] = "desc"
			} else {
				changes["dir"] = "asc"
			}
		}
		if p.PageSize > 0 {
			changes["per_page"] = strconv.Itoa(p.PageSize)
		}
		if p.Page > 1 {
			changes["page"] = strconv.Itoa(p.Page)
		}
		out = append(out, dashboardRangeLink{
			label:  def.label,
			href:   tableURL(p.BaseURL, changes),
			active: def.key == active,
		})
	}
	return out
}

func dashboardFilterTasks(tasks []DashboardTask, query string) []DashboardTask {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return tasks
	}
	out := make([]DashboardTask, 0, len(tasks))
	for _, task := range tasks {
		haystack := strings.ToLower(strings.Join([]string{
			task.Header, task.Type, task.Status, task.Target, task.Limit, task.Reviewer,
		}, "\n"))
		if strings.Contains(haystack, query) {
			out = append(out, task)
		}
	}
	return out
}

func dashboardTaskField(task DashboardTask, key string) string {
	switch key {
	case "header":
		return task.Header
	case "type":
		return task.Type
	case "status":
		return task.Status
	case "target":
		return task.Target
	case "limit":
		return task.Limit
	case "reviewer":
		return task.Reviewer
	default:
		return ""
	}
}

func dashboardSortTasks(tasks []DashboardTask, key, dir string) []DashboardTask {
	switch key {
	case "header", "type", "status", "target", "limit", "reviewer":
	default:
		return tasks
	}
	out := append([]DashboardTask(nil), tasks...)
	numeric := key == "target" || key == "limit"
	less := func(a, b DashboardTask) bool {
		av, bv := dashboardTaskField(a, key), dashboardTaskField(b, key)
		if numeric {
			ai, aerr := strconv.Atoi(av)
			bi, berr := strconv.Atoi(bv)
			if aerr == nil && berr == nil {
				return ai < bi
			}
		}
		return strings.ToLower(av) < strings.ToLower(bv)
	}
	desc := strings.EqualFold(dir, "desc")
	sort.SliceStable(out, func(i, j int) bool {
		if desc {
			return less(out[j], out[i])
		}
		return less(out[i], out[j])
	})
	return out
}

func dashboardColumns() []DataColumn {
	return []DataColumn{
		{Key: "header", Label: "Header", Sortable: true},
		{Key: "type", Label: "Section Type", Sortable: true},
		{Key: "status", Label: "Status", Sortable: true},
		{Key: "target", Label: "Target", Sortable: true, AlignEnd: true},
		{Key: "limit", Label: "Limit", Sortable: true, AlignEnd: true},
		{Key: "reviewer", Label: "Reviewer", Sortable: true},
	}
}

// dashboardDefaultRowActions returns the row actions used when RowActions is
// nil: an Edit link and Make a copy and Delete forms.
func dashboardDefaultRowActions(p DashboardProps, rowID string) []DataTableRowAction {
	return []DataTableRowAction{
		{Label: "Edit", Href: tableURL(p.BaseURL, map[string]string{"edit": rowID})},
		{Label: "Make a copy", Action: tableFormAction(p.BaseURL), Name: "copy", Value: rowID},
		{Label: "Delete", Action: tableFormAction(p.BaseURL), Name: "delete", Value: rowID, Destructive: true},
	}
}

// dashboardRowActions resolves the row actions for one row. {id} in Href,
// Action and Value is replaced with the row id.
func dashboardRowActions(p DashboardProps, rowID string) []DataTableRowAction {
	if p.RowActions == nil {
		return dashboardDefaultRowActions(p, rowID)
	}
	actions := p.RowActions
	out := make([]DataTableRowAction, 0, len(actions))
	for _, action := range actions {
		action.Href = strings.ReplaceAll(action.Href, "{id}", rowID)
		action.Action = strings.ReplaceAll(action.Action, "{id}", rowID)
		action.Value = strings.ReplaceAll(action.Value, "{id}", rowID)
		out = append(out, action)
	}
	return out
}

func dashboardTaskRows(p DashboardProps, tasks []DashboardTask, pageStart, pageEnd int) ([]DataRow, []dashboardDrawer) {
	rows := make([]DataRow, len(tasks))
	var drawers []dashboardDrawer
	for i, task := range tasks {
		id := task.ID
		if id <= 0 {
			id = i + 1
		}
		key := strconv.Itoa(id)
		drawerID := resourceDetailID("ui-block-dashboard-table", key)
		var reviewer templ.Component
		if task.Reviewer == "" || task.Reviewer == "Assign reviewer" {
			reviewer = dashboardReviewerField("reviewer-" + key)
		} else {
			reviewer = ui.Text(task.Reviewer)
		}
		rows[i] = DataRow{
			ID: key,
			Cells: map[string]templ.Component{
				"header":   dashboardTaskTitle(task.Header, drawerID),
				"type":     ui.Chip(ui.ChipProps{Label: task.Type, Variant: ui.VariantOutlined, Size: ui.SizeSmall}),
				"status":   ui.Chip(ui.ChipProps{Label: task.Status, Variant: ui.VariantOutlined, Size: ui.SizeSmall, Start: dashboardStatusIcon(task.Status == "Done")}),
				"target":   dashboardCellField("Target", "target-"+key, task.Target),
				"limit":    dashboardCellField("Limit", "limit-"+key, task.Limit),
				"reviewer": reviewer,
			},
			Actions: dashboardRowActions(p, key),
		}
		if i >= pageStart && i < pageEnd {
			drawers = append(drawers, dashboardDrawer{
				id:    drawerID,
				title: task.Header,
				rows: []dashboardDetailRow{
					{label: "Type", value: task.Type},
					{label: "Status", value: task.Status, chip: true},
					{label: "Target", value: task.Target},
					{label: "Limit", value: task.Limit},
					{label: "Reviewer", value: task.Reviewer},
					{label: "ID", value: key},
				},
			})
		}
	}
	return rows, drawers
}

func dashboardViews(table DataTableProps) []ui.TabItem {
	return []ui.TabItem{
		{Label: "Outline", Content: dashboardTableView(table)},
		{Label: "Past Performance", Content: dashboardViewPlaceholder()},
		{Label: "Key Personnel", Content: dashboardViewPlaceholder()},
		{Label: "Focus Documents", Content: dashboardViewPlaceholder()},
	}
}

func buildDashboardData(p DashboardProps) dashboardData {
	brand := p.Brand
	if brand == "" {
		brand = "Acme Inc."
	}
	brandHref := p.BrandHref
	if brandHref == "" {
		brandHref = "#"
	}
	stats := p.Stats
	if stats == nil {
		stats = dashboardDefaultStats()
	}

	rangeKey := normalizeDashboardRange(p.Range)
	chart := p.Chart
	if len(chart.Series) == 0 && len(chart.Labels) == 0 {
		labels, series := dashboardChartRange(rangeKey)
		chart = ChartProps{
			Variant:     ChartArea,
			Caption:     "Total visitors",
			LabelHeader: "Date",
			Labels:      labels,
			Series:      series,
		}
	}

	tasks := p.Tasks
	if tasks == nil {
		tasks = dashboardDefaultTasks()
	}
	tasks = dashboardFilterTasks(tasks, p.SearchValue)
	tasks = dashboardSortTasks(tasks, p.Sort, p.SortDir)
	// Drawers exist only for rows on the current DataTable page.
	_, _, pageStart, pageEnd := tablePageRange(len(tasks), p.Page, p.PageSize)
	rows, drawers := dashboardTaskRows(p, tasks, pageStart, pageEnd)

	selectionAction := p.SelectionAction
	if selectionAction == "" {
		selectionAction = tableFormAction(p.BaseURL)
	}
	selectionLabel := p.SelectionLabel
	if selectionLabel == "" {
		selectionLabel = "Save selection"
	}

	table := DataTableProps{
		Caption: "Documents",
		Columns: dashboardColumns(),
		Rows:    rows,
		SelectionForm: &DataTableSelectionForm{
			ID:          "ui-block-dashboard-table-selection",
			Action:      selectionAction,
			Method:      "post",
			Name:        "selected",
			SubmitLabel: selectionLabel,
		},
		ColumnVisibility:  true,
		HiddenColumns:     p.HiddenColumns,
		Search:            true,
		SearchName:        "q",
		SearchValue:       p.SearchValue,
		SearchPlaceholder: "Search documents...",
		BaseURL:           p.BaseURL,
		Sort:              p.Sort,
		SortDir:           p.SortDir,
		Page:              p.Page,
		PageSize:          p.PageSize,
		EmptyText:         "No results.",
		Attrs: templ.Attributes{
			"id": "ui-block-dashboard-table",
		},
	}

	var addSection templ.Component
	if !p.NoAddSection {
		addSection = p.AddSection
		if addSection == nil {
			addSection = dashboardAddSectionButton()
		}
	}

	return dashboardData{
		brand:         brand,
		brandHref:     brandHref,
		navMain:       dashboardDefaultNavMain(),
		navDocs:       dashboardDefaultNavDocs(),
		navSecondary:  dashboardDefaultNavSecondary(),
		stats:         stats,
		chart:         chart,
		chartSubtitle: dashboardRangeSubtitle(rangeKey),
		ranges:        dashboardRangeLinks(p, rangeKey),
		views:         dashboardViews(table),
		drawers:       drawers,
		addSection:    addSection,
		attrs:         p.Attrs,
	}
}

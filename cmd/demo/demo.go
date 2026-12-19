package main

import (
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	ui "github.com/roborobs1023/ui-library"
	blocks "github.com/roborobs1023/ui-library/blocks"
)

// idAttr is used where an attribute expression cannot be spread-held, e.g. on
// an element that also has a spread that templ evaluates only in code.
func idAttr(id string) templ.Attributes {
	return templ.Attributes{"id": id}
}

func tableRows() [][]templ.Component {
	return [][]templ.Component{
		{ui.Text("Ada Lovelace"), ui.Text("36"), ui.Text("London")},
		{ui.Text("Grace Hopper"), ui.Text("85"), ui.Text("New York")},
		{ui.Text("Katherine Johnson"), ui.Text("101"), ui.Text("White Sulphur Springs")},
	}
}

// xclick returns an Alpine event handler. templ treats on*/hx-on* as script
// attributes and replaces string values inside a templ.Attributes spread with
// a failed-sanitization comment, so a ComponentScript is required. Note that
// templ does not emit the <script> block for a ComponentScript held in a
// spread, so only JSFuncCall is usable there: it calls a function that must be
// defined by your page or by a loaded script. Script templates declared in
// .templ files are only emitted for constant on* attributes.
func xclick(fn templ.ComponentScript) templ.Attributes {
	return templ.Attributes{"@click": fn}
}

func dialogActions(id string) []templ.Component {
	return []templ.Component{
		ui.Button(ui.ButtonProps{Label: "Cancel", Attrs: ui.DialogClose(id)}),
		ui.Button(ui.ButtonProps{
			Label:   "Delete",
			Variant: ui.VariantFilled,
			Color:   ui.ColorCritical,
			Attrs:   ui.DialogClose(id),
		}),
	}
}

func drawerActions(id string) []templ.Component {
	return []templ.Component{
		ui.Button(ui.ButtonProps{Label: "Close", Variant: ui.VariantOutlined, Attrs: ui.DialogClose(id)}),
		ui.Button(ui.ButtonProps{Label: "Apply filters", Variant: ui.VariantFilled, Color: ui.ColorPrimary, Attrs: ui.DialogClose(id)}),
	}
}

func cardActions() []templ.Component {
	return []templ.Component{
		ui.Button(ui.ButtonProps{Label: "Share", Variant: ui.VariantOutlined}),
		ui.Button(ui.ButtonProps{Label: "Learn more", Variant: ui.VariantFilled}),
	}
}

func accordionActions() []templ.Component {
	return []templ.Component{
		ui.Button(ui.ButtonProps{Label: "Dismiss", Variant: ui.VariantTonal, Size: ui.SizeSmall}),
	}
}

func selectOptions() []ui.SelectOption {
	return []ui.SelectOption{
		{Value: "go", Label: "Go"},
		{Value: "templ", Label: "templ"},
		{Value: "css", Label: "Open Props UI"},
		{Value: "htmx", Label: "htmx 4", Disabled: true},
	}
}

func atoiDefault(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

// demoDashboardProps maps the query string of /blocks to dashboard-01 state,
// so the range links, table sorting, search and paging work without scripts.
func demoDashboardProps(r *http.Request) blocks.DashboardProps {
	q := r.URL.Query()
	baseURL := "/blocks#blocks-dashboard"
	if rng := q.Get("range"); rng != "" {
		baseURL = "/blocks?range=" + url.QueryEscape(rng) + "#blocks-dashboard"
	}
	return blocks.DashboardProps{
		Range:       q.Get("range"),
		SearchValue: q.Get("q"),
		Sort:        q.Get("sort"),
		SortDir:     q.Get("dir"),
		Page:        atoiDefault(q.Get("page")),
		PageSize:    atoiDefault(q.Get("per_page")),
		BaseURL:     baseURL,
	}
}

type demoMember struct {
	name   string
	role   string
	status string
}

var demoMembers = []demoMember{
	{"Ada Lovelace", "Engineer", "Active"},
	{"Grace Hopper", "Admiral", "Active"},
	{"Katherine Johnson", "Analyst", "Away"},
	{"Linus Torvalds", "Maintainer", "Active"},
	{"Margaret Hamilton", "Lead", "Active"},
	{"Alan Turing", "Researcher", "Away"},
}

// demoDataTableProps drives the standalone DataTable demo. It uses the t_
// parameter prefix so its state does not collide with the dashboard table.
func demoDataTableProps(r *http.Request) blocks.DataTableProps {
	q := r.URL.Query()
	search := q.Get("t_q")
	sortKey := q.Get("t_sort")
	sortDir := q.Get("t_dir")
	page := atoiDefault(q.Get("t_page"))
	pageSize := atoiDefault(q.Get("t_per_page"))

	members := append([]demoMember(nil), demoMembers...)
	if search != "" {
		needle := strings.ToLower(strings.TrimSpace(search))
		filtered := members[:0]
		for _, m := range members {
			haystack := strings.ToLower(m.name + "\n" + m.role + "\n" + m.status)
			if strings.Contains(haystack, needle) {
				filtered = append(filtered, m)
			}
		}
		members = filtered
	}
	field := func(m demoMember, key string) string {
		switch key {
		case "name":
			return m.name
		case "role":
			return m.role
		case "status":
			return m.status
		default:
			return ""
		}
	}
	if sortKey == "name" || sortKey == "role" || sortKey == "status" {
		desc := strings.EqualFold(sortDir, "desc")
		sort.SliceStable(members, func(i, j int) bool {
			a := strings.ToLower(field(members[i], sortKey))
			b := strings.ToLower(field(members[j], sortKey))
			if desc {
				return a > b
			}
			return a < b
		})
	}
	rows := make([]blocks.DataRow, len(members))
	for i, m := range members {
		rows[i] = blocks.DataRow{
			ID: strconv.Itoa(i + 1),
			Cells: map[string]templ.Component{
				"name":   ui.Text(m.name),
				"role":   ui.Text(m.role),
				"status": ui.Chip(ui.ChipProps{Label: m.status, Variant: ui.VariantOutlined, Size: ui.SizeSmall}),
			},
		}
	}
	return blocks.DataTableProps{
		Caption: "Team members",
		Columns: []blocks.DataColumn{
			{Key: "name", Label: "Name", Sortable: true},
			{Key: "role", Label: "Role", Sortable: true},
			{Key: "status", Label: "Status", Sortable: true},
		},
		Rows:              rows,
		Toolbar:           ui.Chip(ui.ChipProps{Label: "All members", Variant: ui.VariantTonal, Size: ui.SizeSmall}),
		Selectable:        true,
		Search:            true,
		SearchValue:       search,
		SearchPlaceholder: "Search members...",
		BaseURL:           "/blocks#blocks-table",
		ParamPrefix:       "t_",
		Sort:              sortKey,
		SortDir:           sortDir,
		Page:              page,
		PageSize:          pageSize,
		PageSizes:         []int{2, 4, 10},
		EmptyText:         "No members found.",
		Attrs:             templ.Attributes{"id": "blocks-table-demo"},
	}
}

func tabItems() []ui.TabItem {
	return []ui.TabItem{
		{Label: "templ", Content: ui.CodeBlock(`templ Page(title string) {
  @ui.Card(ui.CardProps{Title: title}) {
    @ui.Button(ui.ButtonProps{Label: "Save"})
  }
}`)},
		{Label: "htmx", Content: ui.Paragraph(ui.ParagraphProps{
			Text: "Attributes set in Attrs are rendered last, so hx-* wins over a component default.",
		})},
		{Label: "Alpine", Content: ui.Paragraph(ui.ParagraphProps{
			Text: "x-data, @click and :class pass through the same Attrs field.",
		})},
	}
}

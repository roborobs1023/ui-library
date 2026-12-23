// Command fixture serves a small page for the browser tests. It renders real
// DataTable and sidebar blocks in regions that htmx replaces with innerHTML
// swaps, and serves the library assets from /ui/. htmx.min.js is the pinned
// htmx 4.0.0 build from DefaultHTMXURL, embedded so the tests need no network.
package main

import (
	"context"
	_ "embed"
	"fmt"
	"log"
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	ui "github.com/roborobs1023/ui-library"
	blocks "github.com/roborobs1023/ui-library/blocks"
)

//go:embed htmx.min.js
var htmxJS []byte

func main() {
	mux := http.NewServeMux()
	mux.Handle("GET /ui/", http.StripPrefix("/ui/", ui.Handler()))
	mux.HandleFunc("GET /htmx.min.js", htmxHandler)
	mux.HandleFunc("GET /{$}", pageHandler)
	mux.HandleFunc("GET /empty-base", pageHandler)
	mux.HandleFunc("GET /table", tableHandler)
	mux.HandleFunc("GET /rail", railHandler)
	mux.HandleFunc("GET /popover", popoverHandler)
	mux.HandleFunc("GET /dropdown", dropdownHandler)
	mux.HandleFunc("GET /shell", shellHandler)
	mux.HandleFunc("GET /dialog", dialogHandler)
	mux.HandleFunc("GET /filetree", fileTreeHandler)
	mux.HandleFunc("GET /calendar", calendarHandler)
	mux.HandleFunc("GET /tabs", tabsHandler)
	mux.HandleFunc("GET /theme", themeHandler)
	mux.HandleFunc("GET /primitives", primitivesPageHandler)
	mux.HandleFunc("GET /primitives-swap", primitivesSwapHandler)
	mux.HandleFunc("GET /charts", chartsPageHandler)
	mux.HandleFunc("GET /charts-error", chartsErrorHandler)
	mux.HandleFunc("GET /charts-retry", chartsRetryHandler)

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("LISTENING http://" + ln.Addr().String())
	log.Fatal(http.Serve(ln, mux))
}

func chartsPageHandler(w http.ResponseWriter, r *http.Request) {
	cases := []blocks.ChartProps{
		fixtureNegativeChart("chart-neg-area", blocks.ChartArea, false, false),
		fixtureNegativeChart("chart-neg-line", blocks.ChartLine, false, false),
		fixtureNegativeChart("chart-neg-line-stacked", blocks.ChartLine, true, false),
		fixtureNegativeChart("chart-neg-bar", blocks.ChartBar, false, false),
		fixtureNegativeChart("chart-neg-bar-stacked", blocks.ChartBar, true, false),
		fixtureNegativeChart("chart-neg-bar-horizontal", blocks.ChartBar, false, true),
		fixtureNegativeChart("chart-neg-bar-horizontal-stacked", blocks.ChartBar, true, true),
	}
	var body strings.Builder
	body.WriteString(`<main class="fixture fixture-charts">`)
	for _, p := range cases {
		body.WriteString(mustRender(blocks.Chart(p)))
	}
	body.WriteString(mustRender(blocks.Chart(blocks.ChartProps{
		Title:   "Loading chart",
		Loading: true,
		Attrs:   templ.Attributes{"id": "chart-error-swap-demo"},
	})))
	body.WriteString(`<button id="chart-error-load-btn" type="button" class="ui-button ui-outlined ui-small" hx-get="/charts-error" hx-target="#chart-error-swap-demo" hx-swap="outerHTML">Load chart with error</button>`)
	body.WriteString(`</main>`)
	head := `<style>
		body { margin: 0; padding: 1rem; }
		.fixture-charts { display: grid; gap: 1rem; grid-template-columns: repeat(auto-fit, minmax(18rem, 1fr)); }
		.fixture-charts > * { min-inline-size: 0; }
	</style>` + mustRender(ui.HTMX("/htmx.min.js"))
	doc := ui.Document(ui.DocumentProps{
		Lang:   "en",
		Title:  "Negative chart fixture",
		Head:   templ.Raw(head),
		Assets: ui.AssetOptions{Path: "/ui/", Charts: true},
	})
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := doc.Render(templ.WithChildren(r.Context(), templ.Raw(body.String())), w); err != nil {
		log.Printf("render charts page: %v", err)
	}
}

func chartsErrorHandler(w http.ResponseWriter, r *http.Request) {
	renderPartial(w, r, blocks.Chart(blocks.ChartProps{
		Variant:     blocks.ChartBar,
		Title:       "Chart failed to load",
		Description: "The chart request failed.",
		Error:       true,
		Retry: ui.Button(ui.ButtonProps{
			Label:   "Try again",
			Variant: ui.VariantOutlined,
			Size:    ui.SizeSmall,
			Attrs: templ.Attributes{
				"id":        "chart-retry-btn",
				"hx-get":    "/charts-retry",
				"hx-target": "#chart-error-swap-demo",
				"hx-swap":   "outerHTML",
			},
		}),
		Attrs: templ.Attributes{"id": "chart-error-swap-demo"},
	}))
}

func chartsRetryHandler(w http.ResponseWriter, r *http.Request) {
	renderPartial(w, r, blocks.Chart(blocks.ChartProps{
		Variant: blocks.ChartBar,
		Title:   "Recovered chart",
		Labels:  []string{"Q1", "Q2"},
		Series:  []blocks.ChartSeries{{Name: "Load", Values: []float64{3, 5}}},
		Attrs:   templ.Attributes{"id": "chart-error-swap-demo"},
	}))
}

func fixtureNegativeChart(id string, variant blocks.ChartVariant, stacked, horizontal bool) blocks.ChartProps {
	return blocks.ChartProps{
		Variant:       variant,
		Title:         "Negative " + id,
		AllowNegative: true,
		Stacked:       stacked,
		Horizontal:    horizontal,
		Labels:        []string{"Jan", "Feb", "Mar"},
		Series: []blocks.ChartSeries{
			{Name: "A", Color: "var(--primary)", Values: []float64{6, -4, 5}},
			{Name: "B", Color: "var(--warning)", Values: []float64{2, 3, -1}},
		},
		Attrs: templ.Attributes{"id": id},
	}
}

func primitivesPageHandler(w http.ResponseWriter, r *http.Request) {
	body := `<main class="fixture">
		<div class="fixture-controls">
			<button id="swap-primitives-btn" type="button" class="ui-button ui-outlined ui-small" hx-get="/primitives-swap?v=2" hx-target="#primitives-region" hx-swap="innerHTML">Swap primitives</button>
		</div>
		<section id="primitives-region" class="fixture-region">` + mustRender(fixturePrimitives(1)) + `</section>
	</main>`
	head := `<style>
		body { margin: 0; padding: 1rem; }
		.fixture { display: grid; gap: 1rem; }
		.fixture-controls { display: flex; flex-wrap: wrap; gap: 0.5rem; }
		.fixture-region { border: 1px solid var(--border-color); border-radius: var(--radius-3); min-inline-size: 0; padding: 0.5rem; }
		.fixture-stack { align-items: center; display: flex; flex-wrap: wrap; gap: 1rem; }
	</style>` + mustRender(ui.HTMX("/htmx.min.js"))
	doc := ui.Document(ui.DocumentProps{
		Lang:   "en",
		Title:  "Primitives fixture",
		Head:   templ.Raw(head),
		Assets: ui.AssetOptions{Path: "/ui/"},
	})
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := doc.Render(templ.WithChildren(r.Context(), templ.Raw(body)), w); err != nil {
		log.Printf("render primitives page: %v", err)
	}
}

func primitivesSwapHandler(w http.ResponseWriter, r *http.Request) {
	renderPartial(w, r, fixturePrimitives(queryVersion(r)))
}

func fixturePrimitives(version int) templ.Component {
	body := strings.Join([]string{
		mustRender(ui.Breadcrumb(ui.BreadcrumbProps{Items: []ui.BreadcrumbItem{
			{Label: "Home", Href: "/"},
			{Label: "Library", Href: "/library"},
			{Label: "Primitives", Current: true},
		}})),
		mustRender(ui.Pagination(ui.PaginationProps{Items: []ui.PaginationItem{
			{Kind: ui.PaginationPrevious, Href: "/primitives?page=1", Disabled: true},
			{Label: "1", Href: "/primitives?page=1"},
			{Label: "2", Current: true},
			{Kind: ui.PaginationEllipsis},
			{Label: "4", Href: "/primitives?page=4"},
			{Kind: ui.PaginationNext, Href: "/primitives?page=3"},
		}})),
		mustRender(ui.Popover(ui.PopoverProps{
			ID:      "fixture-popover",
			Label:   "Share options",
			Trigger: ui.Button(ui.ButtonProps{Label: "Share", Attrs: ui.PopoverTrigger("fixture-popover")}),
		},
			ui.Paragraph(ui.ParagraphProps{Text: "Share this page."}),
			ui.Button(ui.ButtonProps{Label: "Close popover", Attrs: ui.PopoverClose("fixture-popover")}),
		)),
		mustRender(ui.DropdownMenu(ui.DropdownMenuProps{
			ID:      "fixture-menu",
			Label:   "Row actions",
			Trigger: ui.Button(ui.ButtonProps{Label: "Row actions", Attrs: ui.DropdownMenuTrigger("fixture-menu")}),
			Items: []ui.DropdownMenuItem{
				{Label: "Edit profile", Href: "#edit"},
				{Label: "Duplicate", Shortcut: "Ctrl+D"},
				{Separator: true},
				{Label: "Archive", Disabled: true},
				{Label: "Delete", Danger: true},
			},
		})),
		mustRender(ui.DropdownMenu(ui.DropdownMenuProps{
			ID:      "fixture-menu-advanced",
			Label:   "View options",
			Trigger: ui.Button(ui.ButtonProps{Label: "View options", Attrs: ui.DropdownMenuTrigger("fixture-menu-advanced")}),
			Items: []ui.DropdownMenuItem{
				{Label: "Show grid", Checkbox: true, Checked: true},
				{Label: "Show list", Checkbox: true},
				{Label: "Share", Submenu: []ui.DropdownMenuItem{
					{Label: "Copy link"},
					{Label: "Email link"},
				}},
				{Separator: true},
				{Label: "Sort by", Group: "Sort", Radio: true, Checked: true},
				{Label: "Name", Group: "Sort", Radio: true},
				{Label: "Date", Group: "Sort", Radio: true},
			},
		})),
		mustRender(ui.Kbd(ui.KbdProps{Text: "K"})),
		mustRender(ui.Skeleton(ui.SkeletonProps{Attrs: templ.Attributes{"style": "inline-size: 6rem; block-size: 1rem"}})),
		mustRender(ui.Skeleton(ui.SkeletonProps{Circle: true, Attrs: templ.Attributes{"id": "fixture-skeleton-circle"}})),
		mustRender(ui.Collapsible(ui.CollapsibleProps{
			Summary: "Fixture details",
			Attrs:   templ.Attributes{"id": "fixture-collapsible"},
		}, ui.Paragraph(ui.ParagraphProps{Text: fmt.Sprintf("Collapsible body v%d", version)}))),
		mustRender(ui.Combobox(ui.ComboboxProps{
			ID:                "fixture-combobox",
			Label:             "Framework",
			Name:              "framework",
			Selected:          "go",
			Placeholder:       "Select framework",
			SearchPlaceholder: "Search frameworks",
			EmptyText:         "No frameworks.",
			Attrs:             templ.Attributes{"id": "fixture-combobox"},
			Options: []ui.ComboboxOption{
				{Value: "go", Label: "Go"},
				{Value: "templ", Label: "templ"},
				{Value: "rust", Label: "Rust", Disabled: true},
			},
		})),
		mustRender(ui.ScrollArea(ui.ScrollAreaProps{
			Label: "Fixture scroll area",
			Attrs: templ.Attributes{"id": "fixture-scroll", "style": "block-size: 5rem; inline-size: 12rem;"},
		}, fixtureScrollLines()...)),
		mustRender(ui.Resizable(ui.ResizableProps{
			Attrs: templ.Attributes{"id": "fixture-resizable", "style": "block-size: 6rem; inline-size: 20rem;"},
			Panels: []ui.ResizablePanel{
				{Size: 50, MinSize: 20, Content: ui.Paragraph(ui.ParagraphProps{Text: "First panel"})},
				{Size: 50, MinSize: 20, Content: ui.Paragraph(ui.ParagraphProps{Text: "Second panel"})},
			},
		})),
		mustRender(ui.Calendar(ui.CalendarProps{
			ID:       "fixture-calendar",
			Label:    "Fixture calendar",
			Month:    "2026-12",
			Selected: "2026-12-18",
			Today:    "2026-12-18",
			Name:     "fixture-calendar-date",
		})),
		mustRender(ui.DatePicker(ui.DatePickerProps{
			ID:          "fixture-datepicker",
			Label:       "Fixture date",
			Name:        "fixture-date",
			Value:       "2026-12-18",
			Placeholder: "Pick a date",
		})),
		mustRender(ui.ContextMenu(ui.ContextMenuProps{
			ID:    "fixture-context-menu",
			Label: "Fixture actions",
			Items: []ui.DropdownMenuItem{
				{Label: "Duplicate", Shortcut: "Ctrl+D"},
				{Label: "Archive"},
				{Separator: true},
				{Label: "Delete", Danger: true},
			},
		}, ui.Paragraph(ui.ParagraphProps{Text: "Right-click area"}))),
		mustRender(ui.ContextMenu(ui.ContextMenuProps{
			ID:    "fixture-context-menu-2",
			Label: "Fixture secondary actions",
			Attrs: templ.Attributes{"tabindex": "-1"},
			Items: []ui.DropdownMenuItem{
				{Label: "Pin"},
			},
		}, ui.Paragraph(ui.ParagraphProps{Text: "Second right-click area"}))),
	}, "")
	return templ.Raw(fmt.Sprintf(`<div class="fixture-stack" data-swap-version="%d">%s</div>`, version, body))
}

func fixtureScrollLines() []templ.Component {
	lines := make([]templ.Component, 0, 12)
	for i := 1; i <= 12; i++ {
		lines = append(lines, ui.Paragraph(ui.ParagraphProps{Text: fmt.Sprintf("Scroll line %d", i)}))
	}
	return lines
}

func pageHandler(w http.ResponseWriter, r *http.Request) {
	body := strings.Join([]string{
		`<main class="fixture">`,
		`<div class="fixture-controls">`,
		`<button id="swap-table-btn" type="button" class="ui-button ui-outlined ui-small" hx-get="/table?v=2" hx-target="#table-region" hx-swap="innerHTML">Swap table</button>`,
		`<button id="swap-rail-btn" type="button" class="ui-button ui-outlined ui-small" hx-get="/rail?v=2" hx-target="#rail-region" hx-swap="innerHTML">Swap rail sidebar</button>`,
		`<button id="swap-popover-btn" type="button" class="ui-button ui-outlined ui-small" hx-get="/popover?v=2" hx-target="#popover-region" hx-swap="innerHTML">Swap popover sidebar</button>`,
		`<button id="swap-dropdown-btn" type="button" class="ui-button ui-outlined ui-small" hx-get="/dropdown?v=2" hx-target="#dropdown-region" hx-swap="innerHTML">Swap dropdown sidebar</button>`,
		`<button id="swap-shell-btn" type="button" class="ui-button ui-outlined ui-small" hx-get="/shell?v=2" hx-target="#shell-region" hx-swap="innerHTML">Swap shell</button>`,
		`<button id="swap-dialog-btn" type="button" class="ui-button ui-outlined ui-small" hx-get="/dialog?v=2" hx-target="#dialog-region" hx-swap="innerHTML">Swap dialog sidebar</button>`,
		`<button id="swap-filetree-btn" type="button" class="ui-button ui-outlined ui-small" hx-get="/filetree?v=2" hx-target="#filetree-region" hx-swap="innerHTML">Swap file tree sidebar</button>`,
		`<button id="swap-calendar-btn" type="button" class="ui-button ui-outlined ui-small" hx-get="/calendar?v=2" hx-target="#calendar-region" hx-swap="innerHTML">Swap calendar sidebar</button>`,
		`<button id="swap-tabs-btn" type="button" class="ui-button ui-outlined ui-small" hx-get="/tabs?v=2" hx-target="#tabs-region" hx-swap="innerHTML">Swap tabs</button>`,
		`<button id="swap-theme-btn" type="button" class="ui-button ui-outlined ui-small" hx-get="/theme?v=2" hx-target="#theme-region" hx-swap="innerHTML">Swap theme toggle</button>`,
		`</div>`,
		`<section id="table-region" class="fixture-region" aria-label="Data table region">` + mustRender(fixtureTable(queryVersion(r), r, 2)) + `</section>`,
		`<section id="rail-region" class="fixture-region" aria-label="Rail sidebar region">` + mustRender(fixtureRail(1)) + `</section>`,
		`<section id="popover-region" class="fixture-region" aria-label="Popover sidebar region">` + mustRender(fixturePopover(1)) + `</section>`,
		`<section id="dropdown-region" class="fixture-region" aria-label="Dropdown sidebar region">` + mustRender(fixtureDropdown(1)) + `</section>`,
		`<section id="shell-region" class="fixture-region" aria-label="Shell region">` + mustRender(fixtureShell(1)) + `</section>`,
		`<section id="dialog-region" class="fixture-region" aria-label="Dialog sidebar region">` + mustRender(fixtureDialog(1)) + `</section>`,
		`<section id="filetree-region" class="fixture-region" aria-label="File tree sidebar region">` + mustRender(fixtureFileTree(1)) + `</section>`,
		`<section id="calendar-region" class="fixture-region" aria-label="Calendar sidebar region">` + mustRender(fixtureCalendar(1)) + `</section>`,
		`<section id="tabs-region" class="fixture-region" aria-label="Tabs region">` + mustRender(fixtureTabs(1)) + `</section>`,
		`<section id="theme-region" class="fixture-region" aria-label="Theme region">` + mustRender(fixtureTheme(1)) + `</section>`,
		`</main>`,
	}, "")

	head := `<style>
		body { margin: 0; padding: 1rem; }
		.fixture { display: grid; gap: 1rem; grid-template-columns: 1fr 1fr; }
		.fixture-controls { display: flex; flex-wrap: wrap; gap: 0.5rem; grid-column: 1 / -1; }
		.fixture-region { border: 1px solid var(--border-color); border-radius: var(--radius-3); min-inline-size: 0; padding: 0.5rem; }
		#table-region, #shell-region, #dialog-region, #filetree-region, #calendar-region, #tabs-region { grid-column: 1 / -1; }
		.fixture .ui-block-shell { block-size: 28rem; min-block-size: 0; overflow: hidden; }
		.fixture .ui-block-sidebar-dialog { block-size: 28rem; min-block-size: 0; }
		.fixture .ui-block-shell-main { min-block-size: 0; overflow: auto; }
		.fixture .ui-block-shell .ui-block-shell-sidebar,
		.fixture .ui-block-shell .ui-block-shell-sidebar-right { block-size: 100%; min-block-size: 0; }
		.fixture .ui-block-shell .ui-block-sidebar { block-size: 100%; position: static; }
		@media (max-width: 48rem) {
			.fixture { grid-template-columns: 1fr; }
		}
	</style>` + mustRender(ui.HTMX("/htmx.min.js"))

	doc := ui.Document(ui.DocumentProps{
		Lang:   "en",
		Title:  "Block htmx swap fixture",
		Head:   templ.Raw(head),
		Assets: ui.AssetOptions{Path: "/ui/"},
	})
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := doc.Render(templ.WithChildren(r.Context(), templ.Raw(body)), w); err != nil {
		log.Printf("render page: %v", err)
	}
}

func tableHandler(w http.ResponseWriter, r *http.Request) {
	renderPartial(w, r, fixtureTable(queryVersion(r), r, 10))
}

func railHandler(w http.ResponseWriter, r *http.Request) {
	renderPartial(w, r, fixtureRail(queryVersion(r)))
}

func popoverHandler(w http.ResponseWriter, r *http.Request) {
	renderPartial(w, r, fixturePopover(queryVersion(r)))
}

func dropdownHandler(w http.ResponseWriter, r *http.Request) {
	renderPartial(w, r, fixtureDropdown(queryVersion(r)))
}

func shellHandler(w http.ResponseWriter, r *http.Request) {
	renderPartial(w, r, fixtureShell(queryVersion(r)))
}

func dialogHandler(w http.ResponseWriter, r *http.Request) {
	renderPartial(w, r, fixtureDialog(queryVersion(r)))
}

func fileTreeHandler(w http.ResponseWriter, r *http.Request) {
	renderPartial(w, r, fixtureFileTree(queryVersion(r)))
}

func calendarHandler(w http.ResponseWriter, r *http.Request) {
	renderPartial(w, r, fixtureCalendar(queryVersion(r)))
}

func tabsHandler(w http.ResponseWriter, r *http.Request) {
	renderPartial(w, r, fixtureTabs(queryVersion(r)))
}

func themeHandler(w http.ResponseWriter, r *http.Request) {
	renderPartial(w, r, fixtureTheme(queryVersion(r)))
}

func htmxHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	_, _ = w.Write(htmxJS)
}

func queryVersion(r *http.Request) int {
	n, err := strconv.Atoi(r.URL.Query().Get("v"))
	if err != nil || n <= 0 {
		return 1
	}
	return n
}

func renderPartial(w http.ResponseWriter, r *http.Request, c templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := c.Render(r.Context(), w); err != nil {
		log.Printf("render partial: %v", err)
	}
}

func mustRender(c templ.Component) string {
	var b strings.Builder
	if err := c.Render(context.Background(), &b); err != nil {
		panic(err)
	}
	return b.String()
}

func fixtureTable(version int, r *http.Request, defaultPageSize int) templ.Component {
	emptyBase := r.URL.Path == "/empty-base"
	if emptyBase && version < 2 {
		// Keep five rows on the empty-BaseURL page so page size and search
		// changes are visible without a version query in the URL.
		version = 2
	}
	state := blocks.DataTableStateFromRequest(r, blocks.DataTableStateOptions{DefaultPageSize: defaultPageSize})
	names := []string{"Ada Lovelace", "Grace Hopper"}
	if version > 1 {
		// Later versions are taller, so a swap can move the sidebar below it.
		names = append(names, "Katherine Johnson", "Alan Turing", "Margaret Hamilton")
	}
	if state.Search != "" {
		needle := strings.ToLower(strings.TrimSpace(state.Search))
		filtered := names[:0]
		for _, name := range names {
			if strings.Contains(strings.ToLower(name), needle) {
				filtered = append(filtered, name)
			}
		}
		names = filtered
	}
	if state.Sort == "name" && strings.EqualFold(state.SortDir, "desc") {
		slices.Reverse(names)
	}
	rows := make([]blocks.DataRow, 0, len(names))
	for _, name := range names {
		id := strings.ToLower(strings.ReplaceAll(name, " ", "-"))
		rows = append(rows, blocks.DataRow{
			ID: id,
			Cells: map[string]templ.Component{
				"name":   ui.Text(fmt.Sprintf("%s v%d", name, version)),
				"role":   ui.Text("Engineer"),
				"status": ui.Text("Active"),
			},
			Actions: []blocks.DataTableRowAction{
				{Label: "View profile", Href: "#profile"},
				{Label: "Archive", Action: "#archive", Method: "get", Name: "member", Value: id},
			},
		})
	}
	attrs := templ.Attributes{
		"data-swap-version": strconv.Itoa(version),
	}
	if state.Sort != "" {
		attrs["data-sort"] = state.Sort
		attrs["data-dir"] = state.SortDir
	}
	baseURL := "/"
	if emptyBase {
		baseURL = ""
	} else if version > 1 {
		baseURL = "/?v=2"
	}
	return blocks.DataTable(blocks.DataTableProps{
		Caption: fmt.Sprintf("Fixture table v%d", version),
		Columns: []blocks.DataColumn{
			{Key: "name", Label: "Name", Sortable: true},
			{Key: "role", Label: "Role", Sortable: true},
			{Key: "status", Label: "Status", Sortable: true},
		},
		Rows:              rows,
		ColumnVisibility:  true,
		HiddenColumns:     state.HiddenColumns,
		Search:            true,
		SearchValue:       state.Search,
		SearchPlaceholder: "Search names...",
		Actions: []templ.Component{
			ui.Button(ui.ButtonProps{Label: "Add member", Variant: ui.VariantOutlined, Size: ui.SizeSmall}),
		},
		BaseURL:   baseURL,
		Sort:      state.Sort,
		SortDir:   state.SortDir,
		Page:      state.Page,
		PageSize:  state.PageSize,
		PageSizes: []int{2, 5, 10},
		Attrs:     attrs,
	})
}

func fixtureRail(version int) templ.Component {
	return blocks.Sidebar(blocks.SidebarProps{
		Variant: blocks.SidebarIconRail,
		Attrs: templ.Attributes{
			"data-swap-version": strconv.Itoa(version),
		},
	})
}

func fixturePopover(version int) templ.Component {
	return blocks.Sidebar(blocks.SidebarProps{
		Variant: blocks.SidebarPopover,
		Attrs: templ.Attributes{
			"data-swap-version": strconv.Itoa(version),
		},
	})
}

func fixtureDropdown(version int) templ.Component {
	return blocks.Sidebar(blocks.SidebarProps{
		Variant: blocks.SidebarDropdownSubmenus,
		Attrs: templ.Attributes{
			"data-swap-version": strconv.Itoa(version),
		},
	})
}

func fixtureShell(version int) templ.Component {
	return blocks.AppShell(blocks.AppShellProps{
		Sidebar: ui.Text("Desktop navigation"),
		Attrs: templ.Attributes{
			"data-swap-version": strconv.Itoa(version),
		},
	}, ui.Text(fmt.Sprintf("Shell content v%d", version)))
}

func fixtureDialog(version int) templ.Component {
	return blocks.Sidebar(blocks.SidebarProps{
		Variant: blocks.SidebarDialog,
		Attrs: templ.Attributes{
			"data-swap-version": strconv.Itoa(version),
		},
	})
}

func fixtureFileTree(version int) templ.Component {
	return blocks.Sidebar(blocks.SidebarProps{
		Variant: blocks.SidebarFileTree,
		Attrs: templ.Attributes{
			"data-swap-version": strconv.Itoa(version),
		},
	})
}

func fixtureCalendar(version int) templ.Component {
	return blocks.Sidebar(blocks.SidebarProps{
		Variant: blocks.SidebarCalendar,
		Attrs: templ.Attributes{
			"data-swap-version": strconv.Itoa(version),
		},
	})
}

func fixtureTabs(version int) templ.Component {
	return ui.Tabs(ui.TabsProps{
		Name: "fixture-tabs",
		Attrs: templ.Attributes{
			"data-swap-version": strconv.Itoa(version),
		},
		Items: []ui.TabItem{
			{Label: "Overview", Content: ui.Text(fmt.Sprintf("Overview v%d", version))},
			{Label: "Details", Content: ui.Text(fmt.Sprintf("Details v%d", version))},
			{Label: "History", Content: ui.Text(fmt.Sprintf("History v%d", version))},
		},
	})
}

func fixtureTheme(version int) templ.Component {
	return ui.ThemeToggle(ui.ThemeToggleProps{
		Attrs: templ.Attributes{
			"data-swap-version": strconv.Itoa(version),
		},
	})
}

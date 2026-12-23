package blocks

import (
	"fmt"
	"hash/fnv"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	ui "github.com/roborobs1023/ui-library"
)

// DataTable renders the shared data table wrapper. It slices Rows to the
// selected page and builds normal links and forms for sorting, paging and
// search, with htmx table-only swaps when htmx is loaded. When Total is greater
// than zero, Rows holds only the current page rows and DataTable uses Total for
// paging and the summary.
func DataTable(p DataTableProps) templ.Component {
	return dataTableView(buildDataTableView(p))
}

type tableFormField struct {
	name  string
	value string
}

type tableHeadData struct {
	label      string
	alignEnd   bool
	headAttrs  templ.Attributes
	sortHref   string
	sortAttrs  templ.Attributes
	sortState  string
	sortHidden string
}

type tableSelectData struct {
	label   string
	name    string
	value   string
	checked bool
	formID  string
}

type tableSelectionFormData struct {
	id          string
	action      string
	method      string
	submitLabel string
	attrs       templ.Attributes
}

// tableSelectInputAttrs links a row checkbox to the selection form by id.
func tableSelectInputAttrs(formID string) templ.Attributes {
	if formID == "" {
		return nil
	}
	return templ.Attributes{"form": formID}
}

type tableColumnMenuItem struct {
	label     string
	href      string
	attrs     templ.Attributes
	visible   bool
	disabled  bool
	ariaLabel string
}

type tableColumnsMenuData struct {
	id       string
	toggleID string
	items    []tableColumnMenuItem
}

type tableActionItem struct {
	label       string
	href        string
	action      string
	method      string
	name        string
	value       string
	destructive bool
	attrs       templ.Attributes
}

type tableRowActionsData struct {
	id    string
	items []tableActionItem
}

// tableHiddenColumnKeys returns hidden column keys in column order without
// duplicates, so the hide parameter stays canonical.
func tableHiddenColumnKeys(columns []DataColumn, hidden map[string]bool) []string {
	keys := make([]string, 0, len(columns))
	seen := map[string]bool{}
	for _, col := range columns {
		if col.Key == "" || !hidden[col.Key] || seen[col.Key] {
			continue
		}
		seen[col.Key] = true
		keys = append(keys, col.Key)
	}
	return keys
}

// tableRowActionItems drops incomplete actions and applies the default post
// method to form actions.
func tableRowActionItems(actions []DataTableRowAction) []tableActionItem {
	items := make([]tableActionItem, 0, len(actions))
	for _, action := range actions {
		if action.Label == "" || (action.Href == "" && action.Action == "") {
			continue
		}
		item := tableActionItem{
			label:       action.Label,
			href:        action.Href,
			action:      action.Action,
			method:      action.Method,
			name:        action.Name,
			value:       action.Value,
			destructive: action.Destructive,
			attrs:       action.Attrs,
		}
		if item.href == "" && item.method == "" {
			item.method = "post"
		}
		items = append(items, item)
	}
	return items
}

type tablePageData struct {
	kind     string
	label    string
	href     string
	attrs    templ.Attributes
	disabled bool
}

type dataTableViewData struct {
	attrs             templ.Attributes
	tableID           string
	toolbar           templ.Component
	actions           []templ.Component
	showToolbar       bool
	search            bool
	searchName        string
	searchValue       string
	searchPlaceholder string
	formAction        string
	formAttrs         templ.Attributes
	searchHidden      []tableFormField
	pageSizeHidden    []tableFormField
	headCells         []templ.Component
	headCellAttrs     []templ.Attributes
	rows              [][]templ.Component
	emptyText         string
	tableAttrs        templ.Attributes
	cellLabels        [][]string
	regionLabel       string
	selectionForm     *tableSelectionFormData
	columnsMenu       *tableColumnsMenuData
	summary           string
	pageInfo          string
	pageLinks         []tablePageData
	pageSize          string
	perPageName       string
	pageSizeOptions   []ui.SelectOption
}

func tableBaseQuery(base string) url.Values {
	if base == "" || base == "#" {
		return url.Values{}
	}
	u, err := url.Parse(base)
	if err != nil {
		return url.Values{}
	}
	return u.Query()
}

func tableFormAction(base string) string {
	if base == "" || base == "#" {
		return ""
	}
	u, err := url.Parse(base)
	if err != nil {
		return base
	}
	u.RawQuery = ""
	u.Fragment = ""
	return u.String()
}

// tableURL merges changes into the query of base. An empty change value deletes
// the parameter. The remove list deletes parameters that no longer apply.
func tableURL(base string, changes map[string]string, remove ...string) string {
	if base == "#" {
		base = ""
	}
	u, err := url.Parse(base)
	if err != nil {
		u = &url.URL{}
	}
	q := u.Query()
	for _, key := range remove {
		q.Del(key)
	}
	for key, value := range changes {
		if value == "" {
			q.Del(key)
		} else {
			q.Set(key, value)
		}
	}
	u.RawQuery = q.Encode()
	return u.String()
}

// tableStateOptions resolves the shared DataTable request options.
func tableStateOptions(opts DataTableStateOptions) (prefix, searchName string, defaultPageSize int) {
	prefix = opts.ParamPrefix
	searchName = opts.SearchName
	if searchName == "" {
		searchName = "q"
	}
	defaultPageSize = opts.DefaultPageSize
	if defaultPageSize <= 0 {
		defaultPageSize = 10
	}
	return prefix, searchName, defaultPageSize
}

// tableQueryInt returns a positive decimal query value, or fallback otherwise.
func tableQueryInt(value string, fallback int) int {
	n, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || n <= 0 {
		return fallback
	}
	return n
}

// tableHiddenQuery returns the non-empty hide keys in order without duplicates.
func tableHiddenQuery(value string) []string {
	if value == "" {
		return nil
	}
	var keys []string
	seen := map[string]bool{}
	for _, raw := range strings.Split(value, ",") {
		key := strings.TrimSpace(raw)
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		keys = append(keys, key)
	}
	return keys
}

// DataTableStateFromRequest reads the DataTable query parameters from r. It
// uses the same prefix and search name as DataTableProps. Missing or invalid
// page and per_page values use 1 and opts.DefaultPageSize (10 when unset).
// SortDir is "asc" unless dir is "desc". HiddenColumns holds the trimmed,
// non-empty comma-separated values of the hide parameter without duplicates.
func DataTableStateFromRequest(r *http.Request, opts DataTableStateOptions) DataTableState {
	prefix, searchName, defaultPageSize := tableStateOptions(opts)
	state := DataTableState{
		SortDir:  "asc",
		Page:     1,
		PageSize: defaultPageSize,
	}
	if r == nil || r.URL == nil {
		return state
	}
	q := r.URL.Query()
	state.Search = q.Get(prefix + searchName)
	state.Sort = q.Get(prefix + "sort")
	if strings.EqualFold(strings.TrimSpace(q.Get(prefix+"dir")), "desc") {
		state.SortDir = "desc"
	}
	state.Page = tableQueryInt(q.Get(prefix+"page"), 1)
	state.PageSize = tableQueryInt(q.Get(prefix+"per_page"), defaultPageSize)
	state.HiddenColumns = tableHiddenQuery(q.Get(prefix + "hide"))
	return state
}

// DataTableBaseURL returns the request path with its other query parameters,
// without the DataTable state parameters for opts. Use it as
// DataTableProps.BaseURL so parameters such as filters survive links and forms.
// The result is a relative URL and has no fragment.
func DataTableBaseURL(r *http.Request, opts DataTableStateOptions) string {
	if r == nil || r.URL == nil {
		return ""
	}
	prefix, searchName, _ := tableStateOptions(opts)
	u := *r.URL
	q := u.Query()
	for _, key := range []string{
		prefix + "sort",
		prefix + "dir",
		prefix + "page",
		prefix + "per_page",
		prefix + "hide",
		prefix + searchName,
	} {
		q.Del(key)
	}
	u.Scheme = ""
	u.Host = ""
	u.User = nil
	u.Fragment = ""
	u.RawFragment = ""
	u.RawQuery = q.Encode()
	u.ForceQuery = false
	return u.String()
}

func tableHiddenValues(base string, updates [][2]string) []tableFormField {
	q := tableBaseQuery(base)
	for _, update := range updates {
		if update[1] == "" {
			q.Del(update[0])
		} else {
			q.Set(update[0], update[1])
		}
	}
	keys := make([]string, 0, len(q))
	for key := range q {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	out := make([]tableFormField, 0, len(keys))
	for _, key := range keys {
		for _, value := range q[key] {
			out = append(out, tableFormField{name: key, value: value})
		}
	}
	return out
}

func tableDefaultPageSizes() []int {
	return []int{10, 20, 30, 40, 50}
}

// tableHtmxAttrs makes a link swap only the table. The response may be a full
// page or just the table because both contain the stable table id. The
// request omits the fragment so htmx does not scroll the page to an anchor;
// the pushed URL keeps the fragment for history and reloads.
func tableHtmxAttrs(tableID, href string) templ.Attributes {
	action, _, _ := strings.Cut(href, "#")
	return templ.Attributes{
		"hx-get":      action,
		"hx-target":   "#" + tableID,
		"hx-select":   "#" + tableID,
		"hx-swap":     "outerHTML",
		"hx-push-url": href,
	}
}

// tableFormHtmxAttrs makes a search or rows-per-page form swap only the table
// and push the submitted URL with its query values. An empty action becomes
// "?", which resolves to the current page path without a query.
func tableFormHtmxAttrs(tableID, action string) templ.Attributes {
	if action == "" {
		action = "?"
	}
	attrs := tableHtmxAttrs(tableID, action)
	attrs["hx-push-url"] = "true"
	return attrs
}

// tableRootAttrs returns a copy of p.Attrs with a stable table id. Callers can
// set Attrs["id"] to choose the id; otherwise a deterministic id is derived
// from the table identity so renders after a swap keep the same id.
func tableRootAttrs(p DataTableProps) (templ.Attributes, string) {
	attrs := make(templ.Attributes, len(p.Attrs)+1)
	for key, value := range p.Attrs {
		attrs[key] = value
	}
	tableID, _ := attrs["id"].(string)
	if tableID == "" {
		h := fnv.New32a()
		_, _ = h.Write([]byte(p.ParamPrefix))
		_, _ = h.Write([]byte{0})
		_, _ = h.Write([]byte(p.BaseURL))
		_, _ = h.Write([]byte{0})
		_, _ = h.Write([]byte(p.Caption))
		tableID = "ui-block-table-" + strconv.FormatUint(uint64(h.Sum32()), 36)
		attrs["id"] = tableID
	}
	return attrs, tableID
}

// tablePageRange clamps the page number and returns the page count and the
// row indexes shown on that page.
func tablePageRange(total, page, pageSize int) (pageNum, pageCount, start, end int) {
	if pageSize <= 0 {
		pageSize = 10
	}
	if page <= 0 {
		page = 1
	}
	pageCount = 1
	if total > 0 {
		pageCount = (total-1)/pageSize + 1
	}
	if page > pageCount {
		page = pageCount
	}
	start = (page - 1) * pageSize
	if start > total {
		start = total
	}
	end = start + pageSize
	if end > total {
		end = total
	}
	return page, pageCount, start, end
}

func buildDataTableView(p DataTableProps) dataTableViewData {
	pageSize := p.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}
	pageSizes := make([]int, 0, len(p.PageSizes)+1)
	seenSizes := map[int]bool{}
	for _, size := range p.PageSizes {
		if size <= 0 || seenSizes[size] {
			continue
		}
		seenSizes[size] = true
		pageSizes = append(pageSizes, size)
	}
	if len(pageSizes) == 0 {
		pageSizes = tableDefaultPageSizes()
		for _, size := range pageSizes {
			seenSizes[size] = true
		}
	}
	if !seenSizes[pageSize] {
		pageSizes = append(pageSizes, pageSize)
	}
	selectable := p.Selectable || p.SelectionForm != nil

	serverPaged := p.Total > 0
	total := len(p.Rows)
	if serverPaged {
		total = p.Total
	}
	page, pageCount, start, end := tablePageRange(total, p.Page, pageSize)
	rowOffset := (page - 1) * pageSize
	pageRows := p.Rows
	pageStart := 0
	if !serverPaged {
		pageRows = p.Rows[start:end]
		pageStart = start
	}

	selected := 0
	for _, row := range p.Rows {
		if row.Selected {
			selected++
		}
	}

	sortDir := "asc"
	if strings.EqualFold(p.SortDir, "desc") {
		sortDir = "desc"
	}

	searchName := p.SearchName
	if searchName == "" {
		searchName = "q"
	}
	sortParam := p.ParamPrefix + "sort"
	dirParam := p.ParamPrefix + "dir"
	pageParam := p.ParamPrefix + "page"
	perPageParam := p.ParamPrefix + "per_page"
	searchParam := p.ParamPrefix + searchName
	hideParam := p.ParamPrefix + "hide"
	attrs, tableID := tableRootAttrs(p)
	formAction := tableFormAction(p.BaseURL)
	formAttrs := tableFormHtmxAttrs(tableID, formAction)

	hiddenSet := map[string]bool{}
	for _, key := range p.HiddenColumns {
		if key != "" {
			hiddenSet[key] = true
		}
	}
	visibleColumns := make([]DataColumn, 0, len(p.Columns))
	for _, col := range p.Columns {
		if col.Key != "" && hiddenSet[col.Key] {
			continue
		}
		visibleColumns = append(visibleColumns, col)
	}
	if len(visibleColumns) == 0 {
		visibleColumns = p.Columns
		hiddenSet = map[string]bool{}
	}
	hideValue := strings.Join(tableHiddenColumnKeys(p.Columns, hiddenSet), ",")
	hasKeyedColumn := false
	for _, col := range p.Columns {
		if col.Key != "" {
			hasKeyedColumn = true
			break
		}
	}
	showColumnsMenu := p.ColumnVisibility && hasKeyedColumn

	stateHidden := [][2]string{
		{sortParam, p.Sort},
		{dirParam, ""},
		{perPageParam, strconv.Itoa(pageSize)},
		{hideParam, hideValue},
	}
	if p.Sort != "" {
		stateHidden[1][1] = sortDir
	}

	changes := map[string]string{
		sortParam:    p.Sort,
		dirParam:     "",
		perPageParam: strconv.Itoa(pageSize),
		searchParam:  p.SearchValue,
		hideParam:    hideValue,
	}
	if p.Sort != "" {
		changes[dirParam] = sortDir
	}
	makePageURL := func(target int) string {
		local := make(map[string]string, len(changes)+1)
		for key, value := range changes {
			local[key] = value
		}
		local[pageParam] = strconv.Itoa(target)
		return tableURL(p.BaseURL, local)
	}

	d := dataTableViewData{
		attrs:             attrs,
		tableID:           tableID,
		toolbar:           p.Toolbar,
		actions:           p.Actions,
		showToolbar:       p.Toolbar != nil || p.Search || len(p.Actions) > 0 || showColumnsMenu,
		search:            p.Search,
		searchName:        searchParam,
		searchValue:       p.SearchValue,
		searchPlaceholder: p.SearchPlaceholder,
		formAction:        formAction,
		formAttrs:         formAttrs,
		summary:           fmt.Sprintf("%d of %d row(s) selected.", selected, total),
		pageInfo:          fmt.Sprintf("Page %d of %d", page, pageCount),
		pageSize:          strconv.Itoa(pageSize),
		perPageName:       perPageParam,
	}
	d.regionLabel = p.Caption
	if d.regionLabel == "" {
		d.regionLabel = "Data table"
	}
	if p.Caption != "" {
		d.tableAttrs = templ.Attributes{"aria-label": p.Caption}
	}

	d.searchHidden = tableHiddenValues(p.BaseURL, append([][2]string{{pageParam, ""}, {searchParam, ""}}, stateHidden...))
	pageSizeUpdates := append([][2]string{{pageParam, ""}, {searchParam, p.SearchValue}}, stateHidden...)
	// The rows-per-page select submits per_page itself; a hidden copy would
	// come first in the query and win on the server.
	pageSizeUpdates = append(pageSizeUpdates, [2]string{perPageParam, ""})
	d.pageSizeHidden = tableHiddenValues(p.BaseURL, pageSizeUpdates)

	selectionName := "selected"
	selectionFormID := ""
	if p.SelectionForm != nil {
		selectionFormID = p.SelectionForm.ID
		if selectionFormID == "" {
			selectionFormID = ui.NextID("ui-block-table-selection")
		}
		if p.SelectionForm.Name != "" {
			selectionName = p.SelectionForm.Name
		}
		method := p.SelectionForm.Method
		if method == "" && p.SelectionForm.Action != "" {
			method = "post"
		}
		d.selectionForm = &tableSelectionFormData{
			id:          selectionFormID,
			action:      p.SelectionForm.Action,
			method:      method,
			submitLabel: p.SelectionForm.SubmitLabel,
			attrs:       p.SelectionForm.Attrs,
		}
	}

	if showColumnsMenu {
		menu := &tableColumnsMenuData{
			id:       ui.NextID("ui-block-table-columns"),
			toggleID: tableID + "-columns-toggle",
		}
		for _, col := range p.Columns {
			visible := col.Key == "" || !hiddenSet[col.Key]
			item := tableColumnMenuItem{label: col.Label, visible: visible}
			if col.Key == "" || (visible && len(visibleColumns) == 1) {
				item.disabled = true
			} else {
				next := make(map[string]bool, len(hiddenSet)+1)
				for key := range hiddenSet {
					next[key] = true
				}
				if visible {
					next[col.Key] = true
				} else {
					delete(next, col.Key)
				}
				toggle := make(map[string]string, len(changes)+1)
				for key, value := range changes {
					toggle[key] = value
				}
				toggle[hideParam] = strings.Join(tableHiddenColumnKeys(p.Columns, next), ",")
				item.href = tableURL(p.BaseURL, toggle)
				item.attrs = tableHtmxAttrs(tableID, item.href)
				item.attrs["data-ui-table-columns-toggle"] = ""
				if visible {
					item.ariaLabel = "Hide " + col.Label
				} else {
					item.ariaLabel = "Show " + col.Label
				}
			}
			menu.items = append(menu.items, item)
		}
		d.columnsMenu = menu
	}

	for _, size := range pageSizes {
		d.pageSizeOptions = append(d.pageSizeOptions, ui.SelectOption{
			Value: strconv.Itoa(size),
			Label: strconv.Itoa(size),
		})
	}

	rowActions := make([][]tableActionItem, len(p.Rows))
	hasRowActions := false
	for i, row := range p.Rows {
		rowActions[i] = tableRowActionItems(row.Actions)
		if len(rowActions[i]) > 0 {
			hasRowActions = true
		}
	}

	if selectable {
		d.headCells = append(d.headCells, dataTableSelectCell(tableSelectData{
			label: "Select all",
			name:  p.ParamPrefix + "select-all",
		}))
		d.headCellAttrs = append(d.headCellAttrs, nil)
	}
	for _, col := range visibleColumns {
		head := tableHeadData{label: col.Label, alignEnd: col.AlignEnd}
		if col.Sortable && col.Key != "" {
			state := ""
			if p.Sort == col.Key {
				state = sortDir
			}
			next := "asc"
			ariaSort := "none"
			if state == "asc" {
				next = "desc"
				ariaSort = "ascending"
			} else if state == "desc" {
				next = "asc"
				ariaSort = "descending"
			}
			head.sortState = state
			head.headAttrs = templ.Attributes{"aria-sort": ariaSort}
			if state == "asc" {
				head.sortHidden = "sorted ascending"
			} else if state == "desc" {
				head.sortHidden = "sorted descending"
			}
			head.sortHref = tableURL(p.BaseURL, map[string]string{
				sortParam:    col.Key,
				dirParam:     next,
				perPageParam: strconv.Itoa(pageSize),
				searchParam:  p.SearchValue,
				hideParam:    hideValue,
			}, pageParam)
			head.sortAttrs = tableHtmxAttrs(tableID, head.sortHref)
			head.sortAttrs["id"] = tableID + "-sort-" + col.Key
		}
		d.headCells = append(d.headCells, dataTableHeadCell(head))
		d.headCellAttrs = append(d.headCellAttrs, head.headAttrs)
	}
	if hasRowActions {
		d.headCells = append(d.headCells, dataTableHeadCell(tableHeadData{label: "Actions"}))
		d.headCellAttrs = append(d.headCellAttrs, nil)
	}

	rowLabels := make([]string, 0, len(visibleColumns)+2)
	if selectable {
		rowLabels = append(rowLabels, "")
	}
	for _, col := range visibleColumns {
		rowLabels = append(rowLabels, col.Label)
	}
	if hasRowActions {
		rowLabels = append(rowLabels, "")
	}
	for i, row := range pageRows {
		id := row.ID
		if id == "" {
			id = strconv.Itoa(rowOffset + i + 1)
		}
		cells := make([]templ.Component, 0, len(visibleColumns)+2)
		if selectable {
			name := p.ParamPrefix + "select-row-" + id
			if selectionFormID != "" {
				name = selectionName
			}
			cells = append(cells, dataTableSelectCell(tableSelectData{
				label:   "Select row",
				name:    name,
				value:   id,
				checked: row.Selected,
				formID:  selectionFormID,
			}))
		}
		for _, col := range visibleColumns {
			if cell := row.Cells[col.Key]; cell != nil {
				cells = append(cells, cell)
			} else {
				cells = append(cells, ui.Text(""))
			}
		}
		if hasRowActions {
			if items := rowActions[pageStart+i]; len(items) > 0 {
				cells = append(cells, dataTableRowActions(tableRowActionsData{
					id:    ui.NextID("ui-block-table-actions"),
					items: items,
				}))
			} else {
				cells = append(cells, ui.Text(""))
			}
		}
		d.rows = append(d.rows, cells)
		d.cellLabels = append(d.cellLabels, rowLabels)
	}

	d.emptyText = p.EmptyText
	if d.emptyText == "" {
		d.emptyText = "No results."
	}

	pageLinks := []tablePageData{
		{kind: "first", label: "Go to first page"},
		{kind: "prev", label: "Go to previous page"},
		{kind: "next", label: "Go to next page"},
		{kind: "last", label: "Go to last page"},
	}
	if page > 1 {
		pageLinks[0].href = makePageURL(1)
		pageLinks[1].href = makePageURL(page - 1)
	} else {
		pageLinks[0].disabled = true
		pageLinks[1].disabled = true
	}
	if page < pageCount {
		pageLinks[2].href = makePageURL(page + 1)
		pageLinks[3].href = makePageURL(pageCount)
	} else {
		pageLinks[2].disabled = true
		pageLinks[3].disabled = true
	}
	for i := range pageLinks {
		if pageLinks[i].disabled {
			continue
		}
		pageLinks[i].attrs = tableHtmxAttrs(tableID, pageLinks[i].href)
		pageLinks[i].attrs["id"] = tableID + "-page-" + pageLinks[i].kind
	}
	d.pageLinks = pageLinks
	return d
}

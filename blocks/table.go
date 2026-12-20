package blocks

import (
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	ui "github.com/roborobs1023/ui-library"
)

// DataTable renders the shared data table wrapper. It slices Rows to the
// selected page and builds normal links and forms for sorting, paging and
// search.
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
	sortHref   string
	sortState  string
	sortHidden string
}

type tableSelectData struct {
	label   string
	name    string
	value   string
	checked bool
}

type tablePageData struct {
	kind     string
	label    string
	href     string
	disabled bool
}

type dataTableViewData struct {
	attrs             templ.Attributes
	toolbar           templ.Component
	actions           []templ.Component
	showToolbar       bool
	search            bool
	searchName        string
	searchValue       string
	searchPlaceholder string
	formAction        string
	searchHidden      []tableFormField
	pageSizeHidden    []tableFormField
	headCells         []templ.Component
	rows              [][]templ.Component
	emptyText         string
	tableAttrs        templ.Attributes
	cellLabels        [][]string
	regionLabel       string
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

func buildDataTableView(p DataTableProps) dataTableViewData {
	pageSize := p.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}
	pageSizes := p.PageSizes
	if len(pageSizes) == 0 {
		pageSizes = tableDefaultPageSizes()
	}
	hasPageSize := false
	for _, size := range pageSizes {
		if size == pageSize {
			hasPageSize = true
			break
		}
	}
	if !hasPageSize {
		pageSizes = append(append([]int(nil), pageSizes...), pageSize)
	}

	page := p.Page
	if page <= 0 {
		page = 1
	}
	total := len(p.Rows)
	pageCount := (total + pageSize - 1) / pageSize
	if pageCount < 1 {
		pageCount = 1
	}
	if page > pageCount {
		page = pageCount
	}
	start := (page - 1) * pageSize
	if start > total {
		start = total
	}
	end := start + pageSize
	if end > total {
		end = total
	}
	pageRows := p.Rows[start:end]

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

	stateHidden := [][2]string{
		{sortParam, p.Sort},
		{dirParam, ""},
		{perPageParam, strconv.Itoa(pageSize)},
	}
	if p.Sort != "" {
		stateHidden[1][1] = sortDir
	}

	changes := map[string]string{
		sortParam:    p.Sort,
		dirParam:     "",
		perPageParam: strconv.Itoa(pageSize),
		searchParam:  p.SearchValue,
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
		attrs:             p.Attrs,
		toolbar:           p.Toolbar,
		actions:           p.Actions,
		showToolbar:       p.Toolbar != nil || p.Search || len(p.Actions) > 0,
		search:            p.Search,
		searchName:        searchParam,
		searchValue:       p.SearchValue,
		searchPlaceholder: p.SearchPlaceholder,
		formAction:        tableFormAction(p.BaseURL),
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
	d.pageSizeHidden = tableHiddenValues(p.BaseURL, pageSizeUpdates)

	for _, size := range pageSizes {
		d.pageSizeOptions = append(d.pageSizeOptions, ui.SelectOption{
			Value: strconv.Itoa(size),
			Label: strconv.Itoa(size),
		})
	}

	if p.Selectable {
		d.headCells = append(d.headCells, dataTableSelectCell(tableSelectData{
			label: "Select all",
			name:  p.ParamPrefix + "select-all",
		}))
	}
	for _, col := range p.Columns {
		head := tableHeadData{label: col.Label, alignEnd: col.AlignEnd}
		if col.Sortable && col.Key != "" {
			state := ""
			if p.Sort == col.Key {
				state = sortDir
			}
			next := "asc"
			if state == "asc" {
				next = "desc"
			} else if state == "desc" {
				next = "asc"
			}
			head.sortState = state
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
			}, pageParam)
		}
		d.headCells = append(d.headCells, dataTableHeadCell(head))
	}

	rowLabels := make([]string, 0, len(p.Columns)+1)
	if p.Selectable {
		rowLabels = append(rowLabels, "")
	}
	for _, col := range p.Columns {
		rowLabels = append(rowLabels, col.Label)
	}
	for i, row := range pageRows {
		id := row.ID
		if id == "" {
			id = strconv.Itoa(start + i + 1)
		}
		cells := make([]templ.Component, 0, len(p.Columns)+1)
		if p.Selectable {
			cells = append(cells, dataTableSelectCell(tableSelectData{
				label:   "Select row",
				name:    p.ParamPrefix + "select-row-" + id,
				value:   id,
				checked: row.Selected,
			}))
		}
		for _, col := range p.Columns {
			if cell := row.Cells[col.Key]; cell != nil {
				cells = append(cells, cell)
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
	d.pageLinks = pageLinks
	return d
}

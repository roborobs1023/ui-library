package blocks

import (
	"hash/fnv"
	"sort"
	"strconv"
	"strings"

	"github.com/a-h/templ"
	ui "github.com/roborobs1023/ui-library"
)

// ResourceListPage renders a resource list page with a page header, filter
// bar, DataTable, bulk action bar and one detail drawer per resource. The
// zero value uses the sample resources. Nil HeaderActions uses Export and New
// resource buttons; an empty, non-nil slice hides them. A nil Items slice
// uses the sample resources; an empty, non-nil slice shows the empty table.
func ResourceListPage(p ResourceListPageProps) templ.Component {
	title := p.Title
	if title == "" {
		title = "Resources"
	}
	description := p.Description
	if description == "" {
		description = "View, filter and manage resources in your workspace."
	}
	headerActions := p.HeaderActions
	if headerActions == nil {
		headerActions = resourceDefaultHeaderActions()
	}

	items := p.Items
	if items == nil {
		items = resourceDefaultItems()
	}
	items = append([]ResourceItem(nil), items...)
	for i := range items {
		if items[i].ID == "" {
			items[i].ID = strconv.Itoa(i + 1)
		}
	}

	searchName := p.SearchName
	if searchName == "" {
		searchName = "q"
	}
	statusName := p.StatusName
	if statusName == "" {
		statusName = "status"
	}
	typeName := p.TypeName
	if typeName == "" {
		typeName = "type"
	}
	bulkField := p.BulkField
	if bulkField == "" {
		bulkField = "bulk_action"
	}
	selectionName := p.SelectionName
	if selectionName == "" {
		selectionName = "selected"
	}
	bulkMethod := p.BulkMethod
	if bulkMethod == "" {
		bulkMethod = "post"
	}

	statusOptions := p.StatusOptions
	if statusOptions == nil {
		statusOptions = resourceUniqueField(items, func(item ResourceItem) string { return item.Status })
	}
	typeOptions := p.TypeOptions
	if typeOptions == nil {
		typeOptions = resourceUniqueField(items, func(item ResourceItem) string { return item.Type })
	}

	filtered := resourceFilterItems(items, p.SearchValue, p.StatusValue, p.TypeValue)
	sorted := resourceSortItems(filtered, p.Sort, p.SortDir)

	tableID := resourceTableID(p.ParamPrefix)
	selectionFormID := tableID + "-selection"
	filterAction := tableFormAction(p.BaseURL)

	resourceItems := make([]resourceViewItem, len(sorted))
	rows := make([]DataRow, len(sorted))
	selected := 0
	for i, item := range sorted {
		view := resourceViewItem{
			ResourceItem: item,
			drawerID:     resourceDetailID(tableID, item.ID),
		}
		resourceItems[i] = view
		if item.Selected {
			selected++
		}
		var status templ.Component
		if item.Status != "" {
			status = ui.Chip(ui.ChipProps{Label: item.Status, Variant: ui.VariantOutlined, Size: ui.SizeSmall})
		} else {
			status = ui.Text("")
		}
		rows[i] = DataRow{
			ID:       item.ID,
			Selected: item.Selected,
			Cells: map[string]templ.Component{
				"name":    resourceNameCell(view),
				"status":  status,
				"type":    ui.Text(item.Type),
				"owner":   ui.Text(item.Owner),
				"updated": ui.Text(item.Updated),
			},
		}
	}

	bulkAction := p.BulkAction
	if bulkAction == "" {
		bulkAction = filterAction
	}
	bulkActions := p.BulkActions
	if bulkActions == nil {
		bulkActions = []ResourceBulkAction{
			{Label: "Archive", Value: "archive"},
			{Label: "Delete", Value: "delete", Destructive: true},
		}
	}
	bulkActionViews := make([]resourceBulkActionView, 0, len(bulkActions))
	for _, action := range bulkActions {
		if action.Label == "" || action.Value == "" {
			continue
		}
		bulkActionViews = append(bulkActionViews, resourceBulkActionView{
			label:       action.Label,
			value:       action.Value,
			destructive: action.Destructive,
		})
	}

	prefix := p.ParamPrefix
	removeParams := []string{
		searchName, statusName, typeName,
		prefix + "page", prefix + "sort", prefix + "dir", prefix + "per_page", prefix + "hide",
	}
	cleanBase := tableURL(p.BaseURL, nil, removeParams...)
	sortDir := "asc"
	if strings.EqualFold(p.SortDir, "desc") {
		sortDir = "desc"
	}
	stateUpdates := [][2]string{
		{prefix + "sort", p.Sort},
		{prefix + "dir", ""},
		{prefix + "per_page", ""},
		{prefix + "hide", strings.Join(p.HiddenColumns, ",")},
	}
	if p.Sort != "" {
		stateUpdates[1][1] = sortDir
	}
	if p.PageSize > 0 {
		stateUpdates[2][1] = strconv.Itoa(p.PageSize)
	}

	table := DataTableProps{
		Caption: "Resources",
		Columns: []DataColumn{
			{Key: "name", Label: "Name", Sortable: true},
			{Key: "status", Label: "Status", Sortable: true},
			{Key: "type", Label: "Type", Sortable: true},
			{Key: "owner", Label: "Owner", Sortable: true},
			{Key: "updated", Label: "Updated", Sortable: true},
		},
		Rows:             rows,
		Selectable:       true,
		SelectionForm:    &DataTableSelectionForm{ID: selectionFormID, Action: bulkAction, Method: bulkMethod, Name: selectionName},
		ColumnVisibility: true,
		HiddenColumns:    p.HiddenColumns,
		BaseURL:          p.BaseURL,
		ParamPrefix:      p.ParamPrefix,
		Sort:             p.Sort,
		SortDir:          p.SortDir,
		Page:             p.Page,
		PageSize:         p.PageSize,
		EmptyText:        "No resources found.",
		Attrs:            templ.Attributes{"id": tableID},
	}

	activeFilters := strings.TrimSpace(p.SearchValue) != "" ||
		strings.TrimSpace(p.StatusValue) != "" ||
		strings.TrimSpace(p.TypeValue) != ""
	clearHref := tableURL(p.BaseURL, map[string]string{
		searchName: "",
		statusName: "",
		typeName:   "",
	}, prefix+"page")

	searchPlaceholder := p.SearchPlaceholder
	if searchPlaceholder == "" {
		searchPlaceholder = "Search resources..."
	}

	return resourceListView(resourceListViewData{
		attrs:             p.Attrs,
		title:             title,
		description:       description,
		headerActions:     headerActions,
		searchName:        searchName,
		searchValue:       p.SearchValue,
		searchLabel:       "Search resources",
		searchPlaceholder: searchPlaceholder,
		statusName:        statusName,
		statusValue:       p.StatusValue,
		statusOptions:     resourceFilterOptions("All statuses", statusOptions),
		typeName:          typeName,
		typeValue:         p.TypeValue,
		typeOptions:       resourceFilterOptions("All types", typeOptions),
		filterAction:      filterAction,
		filterHidden:      tableHiddenValues(cleanBase, stateUpdates),
		clearHref:         clearHref,
		showClear:         activeFilters,
		table:             table,
		items:             resourceItems,
		bulk: resourceBulkView{
			field:           bulkField,
			selectionFormID: selectionFormID,
			actions:         bulkActionViews,
			count:           selected,
			hidden:          selected == 0,
		},
	})
}

type resourceViewItem struct {
	ResourceItem
	drawerID string
}

type resourceBulkActionView struct {
	label       string
	value       string
	destructive bool
}

type resourceBulkView struct {
	field           string
	selectionFormID string
	actions         []resourceBulkActionView
	count           int
	hidden          bool
}

type resourceListViewData struct {
	attrs             templ.Attributes
	title             string
	description       string
	headerActions     []templ.Component
	searchName        string
	searchValue       string
	searchLabel       string
	searchPlaceholder string
	statusName        string
	statusValue       string
	statusOptions     []ui.SelectOption
	typeName          string
	typeValue         string
	typeOptions       []ui.SelectOption
	filterAction      string
	filterHidden      []tableFormField
	clearHref         string
	showClear         bool
	table             DataTableProps
	items             []resourceViewItem
	bulk              resourceBulkView
}

func resourceDefaultHeaderActions() []templ.Component {
	return []templ.Component{
		ui.Button(ui.ButtonProps{Label: "Export", Variant: ui.VariantOutlined, Size: ui.SizeSmall}),
		ui.Button(ui.ButtonProps{
			Label:   "New resource",
			Variant: ui.VariantFilled,
			Color:   ui.ColorPrimary,
			Size:    ui.SizeSmall,
		}),
	}
}

func resourceDefaultItems() []ResourceItem {
	return []ResourceItem{
		{
			ID:          "res-101",
			Name:        "Quarterly report",
			Description: "Q4 revenue summary and outlook for the leadership team.",
			Status:      "Active",
			Type:        "Report",
			Owner:       "Ada Lovelace",
			Updated:     "2026-12-18",
			Details: []ResourceDetail{
				{Label: "Region", Value: "Global"},
				{Label: "Format", Value: "PDF"},
			},
		},
		{
			ID:          "res-102",
			Name:        "Customer list",
			Description: "Active customer accounts with contact and plan details.",
			Status:      "Active",
			Type:        "Dataset",
			Owner:       "Grace Hopper",
			Updated:     "2026-12-16",
			Details: []ResourceDetail{
				{Label: "Rows", Value: "1,284"},
				{Label: "Source", Value: "CRM"},
			},
		},
		{
			ID:          "res-103",
			Name:        "Onboarding guide",
			Description: "Step-by-step guide for new team members.",
			Status:      "Draft",
			Type:        "Document",
			Owner:       "Katherine Johnson",
			Updated:     "2026-12-14",
			Details: []ResourceDetail{
				{Label: "Version", Value: "0.4"},
				{Label: "Audience", Value: "New hires"},
			},
		},
		{
			ID:          "res-104",
			Name:        "API reference",
			Description: "Endpoint reference for the public API.",
			Status:      "Active",
			Type:        "Document",
			Owner:       "Linus Torvalds",
			Updated:     "2026-12-12",
			Details: []ResourceDetail{
				{Label: "Language", Value: "English"},
				{Label: "Format", Value: "HTML"},
			},
		},
		{
			ID:          "res-105",
			Name:        "Usage metrics",
			Description: "Daily usage metrics for the previous billing period.",
			Status:      "Archived",
			Type:        "Dataset",
			Owner:       "Margaret Hamilton",
			Updated:     "2026-11-30",
			Details: []ResourceDetail{
				{Label: "Period", Value: "2025"},
				{Label: "Rows", Value: "48,210"},
			},
		},
		{
			ID:          "res-106",
			Name:        "Security checklist",
			Description: "Review checklist for new services and releases.",
			Status:      "Active",
			Type:        "Document",
			Owner:       "Alan Turing",
			Updated:     "2026-12-10",
			Details: []ResourceDetail{
				{Label: "Team", Value: "Security"},
				{Label: "Review", Value: "Annual"},
			},
		},
		{
			ID:          "res-107",
			Name:        "Pricing analysis",
			Description: "Comparison of current and proposed pricing tiers.",
			Status:      "Draft",
			Type:        "Report",
			Owner:       "Ada Lovelace",
			Updated:     "2026-12-08",
			Details: []ResourceDetail{
				{Label: "Region", Value: "EMEA"},
				{Label: "Format", Value: "Slides"},
			},
		},
		{
			ID:          "res-108",
			Name:        "Incident log",
			Description: "Record of service incidents and their follow-up actions.",
			Status:      "Archived",
			Type:        "Dataset",
			Owner:       "Grace Hopper",
			Updated:     "2026-11-22",
			Details: []ResourceDetail{
				{Label: "Period", Value: "2026"},
				{Label: "Rows", Value: "312"},
			},
		},
	}
}

func resourceUniqueField(items []ResourceItem, field func(ResourceItem) string) []string {
	var out []string
	seen := map[string]bool{}
	for _, item := range items {
		value := strings.TrimSpace(field(item))
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	return out
}

func resourceFilterOptions(allLabel string, values []string) []ui.SelectOption {
	out := []ui.SelectOption{{Value: "", Label: allLabel}}
	for _, value := range values {
		if value == "" {
			continue
		}
		out = append(out, ui.SelectOption{Value: value, Label: value})
	}
	return out
}

func resourceFilterItems(items []ResourceItem, search, status, typ string) []ResourceItem {
	needle := strings.ToLower(strings.TrimSpace(search))
	status = strings.TrimSpace(status)
	typ = strings.TrimSpace(typ)
	out := make([]ResourceItem, 0, len(items))
	for _, item := range items {
		if status != "" && !strings.EqualFold(strings.TrimSpace(item.Status), status) {
			continue
		}
		if typ != "" && !strings.EqualFold(strings.TrimSpace(item.Type), typ) {
			continue
		}
		if needle != "" {
			haystack := strings.ToLower(strings.Join([]string{
				item.ID, item.Name, item.Description, item.Status, item.Type, item.Owner, item.Updated,
			}, "\n"))
			if !strings.Contains(haystack, needle) {
				continue
			}
		}
		out = append(out, item)
	}
	return out
}

func resourceField(item ResourceItem, key string) string {
	switch key {
	case "name":
		return item.Name
	case "status":
		return item.Status
	case "type":
		return item.Type
	case "owner":
		return item.Owner
	case "updated":
		return item.Updated
	default:
		return ""
	}
}

func resourceSortItems(items []ResourceItem, key, dir string) []ResourceItem {
	switch key {
	case "name", "status", "type", "owner", "updated":
	default:
		return items
	}
	out := append([]ResourceItem(nil), items...)
	desc := strings.EqualFold(dir, "desc")
	sort.SliceStable(out, func(i, j int) bool {
		a := strings.ToLower(resourceField(out[i], key))
		b := strings.ToLower(resourceField(out[j], key))
		if desc {
			return a > b
		}
		return a < b
	})
	return out
}

func resourceSelectedLabel(count int) string {
	if count == 1 {
		return "1 selected"
	}
	return strconv.Itoa(count) + " selected"
}

func resourceTableID(prefix string) string {
	h := fnv.New32a()
	_, _ = h.Write([]byte("resource-list"))
	_, _ = h.Write([]byte{0})
	_, _ = h.Write([]byte(prefix))
	return "ui-block-resource-table-" + strconv.FormatUint(uint64(h.Sum32()), 36)
}

func resourceDetailID(tableID, itemID string) string {
	h := fnv.New32a()
	_, _ = h.Write([]byte(itemID))
	var slug strings.Builder
	lastDash := false
	for _, r := range strings.ToLower(itemID) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			slug.WriteRune(r)
			lastDash = false
		case !lastDash && slug.Len() > 0:
			slug.WriteByte('-')
			lastDash = true
		}
	}
	name := strings.TrimRight(slug.String(), "-")
	if name == "" {
		name = "item"
	}
	return tableID + "-detail-" + name + "-" + strconv.FormatUint(uint64(h.Sum32()), 36)
}

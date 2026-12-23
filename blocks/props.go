package blocks

import (
	"github.com/a-h/templ"
	ui "github.com/roborobs1023/ui-library"
)

// AuthLayoutProps configures the page-level auth layout. Children sit in the
// centered panel. Set Image to show a cover image beside the panel on wide
// screens, or Media to show the same panel with a styled placeholder. Muted
// uses the tonal surface for the page background.
type AuthLayoutProps struct {
	Image    string
	ImageAlt string
	Media    bool
	Muted    bool
	Attrs    templ.Attributes
}

// AuthCardProps configures the card inside an AuthLayout. Title renders as the
// page heading, Description sits below it, and Footer is a small centered slot
// below the form or other children. Plain removes the card surface so the form
// sits directly on the page, and Centered centers the header text.
type AuthCardProps struct {
	Title       string
	Description string
	Plain       bool
	Centered    bool
	Footer      templ.Component
	Attrs       templ.Attributes
}

// AuthProvider configures one social sign-in button. Name is the provider name,
// such as "Google"; it becomes the button label and the form value in
// lower-case letters and digits. Icon is decorative and defaults use the
// official provider brand marks. On icon-only layouts the label becomes the
// accessible name; if any provider has an empty Icon, all providers use
// labeled buttons.
type AuthProvider struct {
	Name string
	Icon templ.Component
}

// LoginProps configures a Login block. Variant selects one of the five
// official login blocks; the zero value renders login-01. Action and Method
// configure the form, and Title, Description and Brand override variant
// defaults. A nil Providers slice uses the variant defaults; an empty, non-nil
// slice hides the provider buttons. EmailValue refills the email field. Error
// renders a callout and links the fields to it with aria-describedby.
// ForgotHref, SignupHref, TermsHref and PrivacyHref default to "#".
// FormAttrs is spread on the <form>, and Attrs is spread on the layout root.
type LoginProps struct {
	Variant     LoginVariant
	Action      string
	Method      string
	Title       string
	Description string
	Brand       string
	BrandHref   string
	EmailValue  string
	ForgotHref  string
	SignupHref  string
	TermsHref   string
	PrivacyHref string
	Providers   []AuthProvider
	Image       string
	ImageAlt    string
	Error       string
	FormAttrs   templ.Attributes
	Attrs       templ.Attributes
}

// SignupProps configures a Signup block. Variant selects one of the five
// official signup blocks; the zero value renders signup-01. Fields follow
// LoginProps, with NameValue for the full-name field, SigninHref for the
// footer link, FormAttrs on the <form> and Attrs on the layout root.
type SignupProps struct {
	Variant     SignupVariant
	Action      string
	Method      string
	Title       string
	Description string
	Brand       string
	BrandHref   string
	NameValue   string
	EmailValue  string
	SigninHref  string
	TermsHref   string
	PrivacyHref string
	Providers   []AuthProvider
	Image       string
	ImageAlt    string
	Error       string
	FormAttrs   templ.Attributes
	Attrs       templ.Attributes
}

// BreadcrumbItem configures one breadcrumb trail entry. An empty Href marks the
// current page and renders with aria-current="page".
type BreadcrumbItem struct {
	Title string
	Href  string
}

// NavItem configures one navigation link or submenu parent. Navbar uses it for
// bar and mobile menu links, while Sidebar also uses Children for submenus.
// Icon is decorative and
// hidden from assistive technology. Active marks the current page. Set Open on
// a parent with Children to open its collapsible submenu or file tree folder.
// BadgeLabel is the accessible text for an item's Badge in SidebarFileTree.
type NavItem struct {
	Title      string
	Href       string
	Icon       templ.Component
	Badge      string
	BadgeLabel string
	Active     bool
	Open       bool
	Children   []NavItem
}

// NavGroup configures one sidebar navigation section. Collapsible renders the
// group title as a summary that opens and closes the group; Open sets its
// initial state. A group with an empty Title renders its items without a
// heading. Bottom pins the group to the end of the navigation area, and
// HideWhenCollapsed hides it in the collapsed SidebarIconRail.
type NavGroup struct {
	Title             string
	Items             []NavItem
	Collapsible       bool
	Open              bool
	Bottom            bool
	HideWhenCollapsed bool
}

// MailItem configures one message in the SidebarNested message list. Name and
// Date render on the first line, Subject below them and Teaser in a two-line
// clamp.
type MailItem struct {
	Name    string
	Subject string
	Date    string
	Teaser  string
}

// SidebarProps configures a Sidebar block. Variant selects one of the official
// sidebar blocks; the zero value renders sidebar-01. Brand, BrandMeta and
// BrandHref override the header defaults; SidebarCalendar uses the user header
// and ignores them. NoSearch hides the variant search form, while a non-empty
// SearchPlaceholder shows it and changes the placeholder; in
// SidebarStickyHeader it changes the site header search placeholder, and in
// SidebarNested it changes the message list search placeholder. A nil Groups
// slice uses the variant defaults; an empty, non-nil slice hides the
// navigation. In SidebarRight, Groups configures the right sidebar. In
// SidebarNested, Groups configures the icon strip items. In SidebarCalendar,
// Groups replaces the calendar lists; Active items show a checked box and
// include the hidden text Selected. In SidebarDropdownSubmenus, top-level items
// with Children open native popover dropdown menus in place of the default
// groups, and the parent Href is ignored. A nil Mails slice uses the default
// messages in SidebarNested; an empty, non-nil slice hides the message list. A
// nil Breadcrumbs slice uses the default trail; an empty, non-nil slice hides
// it. Content replaces the default placeholder panels in the main area. Footer
// replaces the footer of the single or left sidebar; right-side footers are
// part of the right panel. SidebarDropdownSubmenus uses a newsletter opt-in
// form by default. Right replaces the default date picker and calendar lists
// panel in SidebarSplit. SidebarPopover adds page actions in the header that
// open a native popover menu. SidebarDialog renders a centered trigger and a
// native settings dialog; Groups configures its sidebar, Breadcrumbs its header
// trail and Content its main area. SidebarFileTree renders a Changes group and
// a collapsible file tree; items with Children become folders, Open sets the
// initial folder state, Active marks the current file, and Badge and BadgeLabel
// show a change marker and its accessible text. SidebarCalendar renders the
// user header, native date input, calendar lists and New Calendar footer;
// Breadcrumbs replaces its header trail and Content replaces its square
// placeholder grid. SidebarNested renders an icon strip and a message pane; the
// message pane title is the active item title, and the rail toggle collapses
// the pane to the icon strip. Attrs is spread on the shell root, or on the
// dialog wrapper for SidebarDialog.
type SidebarProps struct {
	Variant           SidebarVariant
	Brand             string
	BrandMeta         string
	BrandHref         string
	SearchPlaceholder string
	NoSearch          bool
	Groups            []NavGroup
	Mails             []MailItem
	Breadcrumbs       []BreadcrumbItem
	Content           templ.Component
	Footer            templ.Component
	Right             templ.Component
	Attrs             templ.Attributes
}

// AppShellProps configures the shared sidebar page shell. Sidebar renders in
// the desktop column and inside the mobile navigation drawer, so avoid fixed
// element IDs inside it; the shell renders it twice. SidebarRight adds a second
// sidebar column from 64rem up. Set SidebarRightDrawer to show SidebarRight in
// a right-aligned drawer below 64rem with a header trigger and the title "Right
// navigation". Breadcrumbs render in the header before HeaderActions. Inset
// puts the main area in a rounded card on a muted background, and StickyHeader
// keeps the header at the top while the main area scrolls. SiteHeader moves
// the header above the sidebar and main area as a full-width sticky site
// header. Children render in the main area, after the header.
type AppShellProps struct {
	Sidebar            templ.Component
	SidebarRight       templ.Component
	SidebarRightDrawer bool
	Breadcrumbs        []BreadcrumbItem
	HeaderActions      templ.Component
	Inset              bool
	StickyHeader       bool
	SiteHeader         bool
	Attrs              templ.Attributes
}

// NavbarMenu configures the optional actions dropdown in a Navbar. Label is
// the trigger button text and the ui.DropdownMenu accessible name, and defaults
// to "Actions". Items are passed to ui.DropdownMenu. The menu renders in the
// desktop bar and in the mobile drawer, each with its own generated id; avoid
// fixed element IDs in the item Attrs because both copies contain the same
// items.
type NavbarMenu struct {
	Label string
	Items []ui.DropdownMenuItem
}

// NavbarProps configures a Navbar block. Variant selects the simple, centered
// or action-bar layout; the zero value renders the simple layout. Brand,
// BrandHref and BrandIcon override the brand defaults ("Acme Inc.", "#" and the
// shared brand mark). A nil Links slice uses the default Product, Features,
// Pricing and About links; an empty, non-nil slice hides the links. A nil
// Actions slice uses the default Sign in and Get started buttons; an empty,
// non-nil slice hides the actions. Actions render in the desktop bar and in
// the mobile drawer, so avoid fixed element IDs inside them. NavLabel is the
// navigation landmark name and defaults to "Primary". Breadcrumbs renders a
// ui.Breadcrumb trail in a strip below the bar; nil or an empty slice hides it,
// and BreadcrumbLabel overrides the trail's accessible name. Menu renders an
// optional ui.DropdownMenu in the desktop bar and the mobile drawer; nil or an
// empty Items slice hides it. MobileTitle is the mobile drawer title and
// defaults to "Menu". ThemeToggle shows in the desktop bar and in the mobile
// drawer unless NoThemeToggle is set. Below 48rem the links, actions, menu and
// theme toggle move into the mobile Drawer, opened by a Menu Button. Attrs is
// spread on the root <header>.
type NavbarProps struct {
	Variant         NavbarVariant
	Brand           string
	BrandHref       string
	BrandIcon       templ.Component
	Links           []NavItem
	Actions         []templ.Component
	Menu            *NavbarMenu
	Breadcrumbs     []ui.BreadcrumbItem
	BreadcrumbLabel string
	NavLabel        string
	MobileTitle     string
	NoThemeToggle   bool
	Attrs           templ.Attributes
}

// PageHeaderProps configures a page title block. Actions are aligned to the end
// on wide screens and wrap below the text on narrow screens.
type PageHeaderProps struct {
	Title       string
	Description string
	Actions     []templ.Component
	Attrs       templ.Attributes
}

// StatCardProps configures a summary metric. Icon is decorative and hidden
// from assistive technology; the label supplies the meaning. Description is an
// optional muted line below the trend text.
type StatCardProps struct {
	Label       string
	Value       string
	Trend       string
	Description string
	Icon        templ.Component
	Attrs       templ.Attributes
}

// EmptyStateProps configures an empty-state panel. Icon is decorative, and
// Actions are centered below the description.
type EmptyStateProps struct {
	Title       string
	Description string
	Icon        templ.Component
	Actions     []templ.Component
	Attrs       templ.Attributes
}

// ChartSeries is one data series for a Chart. Values align with ChartProps
// Labels; missing values count as zero. Negative values count as zero unless
// ChartProps.AllowNegative is set. Color sets one CSS color for the whole
// series. Colors sets one CSS color per data point, aligned with Labels; an
// empty entry or missing value falls back to Color, then to the default series
// tone. Pattern sets one fill pattern for the whole series and Patterns sets
// one fill pattern per data point, aligned with Labels; an empty entry falls
// back to Pattern, then to no pattern. Patterns are stripes or dots so color is
// not the only signal. CSS colors can use OPUI tokens such as var(--primary).
type ChartSeries struct {
	Name     string
	Color    string
	Colors   []string
	Pattern  ChartPattern
	Patterns []ChartPattern
	Values   []float64
}

// ChartProps configures the Chart.js chart primitive. Variant selects an area,
// line or bar chart; the zero value renders an area chart. Labels name the data
// points on the x axis, and Series hold the values. Title and Description
// render in an optional figcaption and name the canvas. Caption names the
// visually hidden data table and defaults to Title. LabelHeader names the first
// table column and defaults to "Label". The server always renders the data
// table for screen readers. The page must load chart.umd.min.js and chartjs.js
// so Chart.js can draw the plot; without JavaScript the canvas shows a short
// fallback message. Each series can set its own Color or per-point Colors, and
// its own Pattern or per-point Patterns. Stacked stacks bar and line series;
// area charts are always stacked. Horizontal turns bars into horizontal bars.
// AllowNegative keeps negative values and draws them below zero; otherwise
// negative values count as zero. TickFormat formats value axis ticks and
// tooltip values, with TickPrefix and TickSuffix around each tick.
// LegendPosition moves the legend. Loading renders a loading state with
// LoadingText instead of the plot. Error renders an error state with ErrorText
// instead of the plot, and Retry adds an optional component such as an htmx
// retry button below the message; Loading takes priority over Error. An empty
// chart renders EmptyText when there are no labels or series. Loading, error
// and empty states render no canvas or data table. Attrs is spread on the
// figure root.
type ChartProps struct {
	Variant        ChartVariant
	Title          string
	Description    string
	Caption        string
	LabelHeader    string
	Labels         []string
	Series         []ChartSeries
	Stacked        bool
	Horizontal     bool
	AllowNegative  bool
	TickFormat     ChartTickFormat
	TickPrefix     string
	TickSuffix     string
	LegendPosition ChartLegendPosition
	Loading        bool
	LoadingText    string
	Error          bool
	ErrorText      string
	Retry          templ.Component
	EmptyText      string
	Attrs          templ.Attributes
}

// DataColumn configures one DataTable column. Key matches a row Cells key and
// the sort query value. AlignEnd aligns the heading to the end.
type DataColumn struct {
	Key      string
	Label    string
	Sortable bool
	AlignEnd bool
}

// DataTableRowAction configures one item in a row action menu. Set Href to
// render a link or Action to render a small form with a submit button;
// Href wins when both are set. Method defaults to "post" when Action is set,
// like ui.Form. Name and Value add one hidden field to that form. Destructive
// colors the item with the critical tone. Attrs is spread on the link or on
// the form.
type DataTableRowAction struct {
	Label       string
	Href        string
	Action      string
	Method      string
	Name        string
	Value       string
	Destructive bool
	Attrs       templ.Attributes
}

// DataRow configures one DataTable row. Cells maps column Key to a component;
// a missing key renders an empty cell. Selected checks the row selection box.
// Actions adds a row action menu in a trailing Actions column when any row has
// at least one valid action; empty or incomplete actions are skipped.
type DataRow struct {
	ID       string
	Cells    map[string]templ.Component
	Selected bool
	Actions  []DataTableRowAction
}

// DataTableSelectionForm configures the optional form that submits selected
// row IDs. ID is the form id and defaults to a unique generated id. Action and
// Method set the form target; Method defaults to "post" when Action is set,
// like ui.Form. Name is the shared checkbox field name and defaults to
// "selected". SubmitLabel renders a small outlined submit button in the
// footer; leave it empty when another control submits the form, for example a
// toolbar button that targets ID through its form attribute. Attrs is spread
// on the <form>. The form sits in the footer and the row checkboxes join it
// through their HTML form attribute, so the search and rows-per-page forms
// stay valid. The Select all box stays presentational and is not part of the
// form.
type DataTableSelectionForm struct {
	ID          string
	Action      string
	Method      string
	Name        string
	SubmitLabel string
	Attrs       templ.Attributes
}

// DataTableStateOptions configures DataTableStateFromRequest and
// DataTableBaseURL. ParamPrefix and SearchName must match the DataTableProps
// values they serve. DefaultPageSize is the page size when per_page is absent
// or invalid; the zero value uses 10.
type DataTableStateOptions struct {
	ParamPrefix     string
	SearchName      string
	DefaultPageSize int
}

// DataTableState holds DataTable query state parsed from an HTTP request.
// SortDir is "asc" or "desc", Page and PageSize are positive, and
// HiddenColumns holds the comma-separated hide keys without blanks or
// duplicates.
type DataTableState struct {
	Search        string
	Sort          string
	SortDir       string
	Page          int
	PageSize      int
	HiddenColumns []string
}

// DataTableProps configures the shared data table. It wraps ui.Table with a
// toolbar, an optional search form, sortable column headings, selection
// checkboxes, paging and an empty state. Links and forms use normal URLs: set
// BaseURL to the current page so query parameters such as range survive.
// Sortable headings, page links, column visibility links, the search form and
// the rows-per-page form also add htmx attributes so they swap only the table
// and update the URL; the server may return a full page or just the table. The
// table root uses Attrs["id"] when set, otherwise it gets a stable generated
// id. Stable control ids restore focus after a swap, and the sorted heading
// gets aria-sort. Use DataTableStateFromRequest and DataTableBaseURL to read
// the table state
// from a request. ParamPrefix prefixes the generated sort, dir, page, per_page,
// search and hide query names so two tables can share one page. SearchName
// defaults to "q", Page is 1-based and defaults to 1, PageSize defaults to 10,
// EmptyText defaults to "No results." and PageSizes defaults to 10, 20, 30, 40
// and 50; non-positive and duplicate sizes are ignored. Column labels become
// cell data-label attributes for the stacked narrow layout. Toolbar and Actions fill the left and right sides of the
// toolbar row. Selectable adds presentational row checkboxes. SelectionForm
// also adds the selection column and a real form that submits the checked row
// IDs; without it the boxes stay presentational and the summary counts the
// Selected rows. ColumnVisibility adds a Columns menu to the toolbar when at
// least one column has a Key; each item toggles one column through a link and
// the hide query parameter, which is prefixed by ParamPrefix.
// HiddenColumns lists column keys to hide; unknown keys are ignored, columns
// without a Key cannot be hidden and at least one column stays visible. The
// hide parameter is kept by sorting, paging, search and rows-per-page controls.
// Row actions appear when any row has Actions. Set Total to the full row count
// to use server-side paging: Rows then holds only the current page rows and
// DataTable does not slice it. In that mode Selected counts the rows in Rows.
type DataTableProps struct {
	Caption           string
	Columns           []DataColumn
	Rows              []DataRow
	Total             int
	Toolbar           templ.Component
	Actions           []templ.Component
	Selectable        bool
	SelectionForm     *DataTableSelectionForm
	ColumnVisibility  bool
	HiddenColumns     []string
	Search            bool
	SearchName        string
	SearchValue       string
	SearchPlaceholder string
	BaseURL           string
	ParamPrefix       string
	Sort              string
	SortDir           string
	Page              int
	PageSize          int
	PageSizes         []int
	EmptyText         string
	Attrs             templ.Attributes
}

// ResourceDetail is one label and value pair in a ResourceListPage detail
// drawer.
type ResourceDetail struct {
	Label string
	Value string
}

// ResourceItem is one row in a ResourceListPage. ID is the row value submitted
// by selection checkboxes and falls back to the row number. Description,
// Status, Type, Owner and Updated show in the table and detail drawer, and
// Details adds extra label and value rows to the drawer.
type ResourceItem struct {
	ID          string
	Name        string
	Description string
	Status      string
	Type        string
	Owner       string
	Updated     string
	Details     []ResourceDetail
	Selected    bool
}

// ResourceBulkAction configures one button in the ResourceListPage bulk action
// bar. Value is submitted under ResourceListPageProps.BulkField with the
// selected row IDs. Destructive colors the button with the critical tone.
type ResourceBulkAction struct {
	Label       string
	Value       string
	Destructive bool
}

// ResourceListPageProps configures the Resource List Page block. Title and
// Description override the page header defaults, and a nil HeaderActions slice
// uses Export and New resource buttons; an empty, non-nil slice hides them. A
// nil Items slice uses the sample resources; an empty, non-nil slice shows the
// empty table state. SearchValue, StatusValue and TypeValue filter items and
// fill the filter bar; SearchName, StatusName and TypeName set the filter field
// names (default q, status and type). A nil StatusOptions or TypeOptions slice
// derives options from the resource values in order. Sort, SortDir, Page,
// PageSize and HiddenColumns set the DataTable state, and BaseURL is the
// current page URL that filter, sort, paging and bulk forms keep. ParamPrefix
// prefixes the table query names. BulkField is the submitted bulk action field
// name (default bulk_action), BulkAction and BulkMethod set the selection form
// target and method (Method defaults to post), and SelectionName is the shared
// checkbox field name (default selected). A nil BulkActions slice uses Archive
// and Delete buttons; an empty, non-nil slice keeps the bar with only Clear
// selection. The bar shows when row checkboxes are selected and needs the
// library script to update its count after changes and htmx swaps. Each row
// name opens a right-aligned detail drawer with a Close button. Attrs is spread
// on the block root.
type ResourceListPageProps struct {
	Title             string
	Description       string
	HeaderActions     []templ.Component
	Items             []ResourceItem
	SearchValue       string
	StatusValue       string
	TypeValue         string
	StatusOptions     []string
	TypeOptions       []string
	SearchName        string
	StatusName        string
	TypeName          string
	SearchPlaceholder string
	Sort              string
	SortDir           string
	Page              int
	PageSize          int
	HiddenColumns     []string
	BaseURL           string
	ParamPrefix       string
	BulkField         string
	BulkAction        string
	BulkMethod        string
	SelectionName     string
	BulkActions       []ResourceBulkAction
	Attrs             templ.Attributes
}

// DashboardTask is one document row in the Dashboard data table.
type DashboardTask struct {
	ID       int
	Header   string
	Type     string
	Status   string
	Target   string
	Limit    string
	Reviewer string
}

// DashboardProps configures the Dashboard block. Variant selects the official
// dashboard block; the zero value renders dashboard-01. Brand and BrandHref
// override the sidebar brand. Stats replaces the four summary cards when
// non-nil. Tasks replaces the sample document rows when non-nil; an empty,
// non-nil slice shows the empty table state. Chart replaces the area chart when
// it has labels or series. Range selects the default chart range: "90d" (last 3
// months), "30d" or "7d". SearchValue, Sort, SortDir, Page, PageSize and
// HiddenColumns set the table state, and BaseURL is the current page URL that
// range links, sorting, paging, column visibility and forms keep so the block
// works with normal server requests. The table always has its Columns menu.
// RowActions adds a trailing actions menu to every row; nil uses Edit (a link
// that sets edit=<id>), Make a copy and Delete (forms posting copy=<id> and
// delete=<id> to the page). An empty, non-nil slice hides the actions column.
// Each action may use {id} in Href, Action and Value. Each task title opens a
// right-aligned detail drawer. SelectionForm submits checked rows as selected
// fields to SelectionAction (default: the BaseURL path) with a submit button
// named SelectionLabel (default "Save selection"). AddSection replaces the Add
// Section button below the views, and NoAddSection hides it. Attrs is spread
// on the shell root.
type DashboardProps struct {
	Variant         DashboardVariant
	Brand           string
	BrandHref       string
	Stats           []StatCardProps
	Tasks           []DashboardTask
	Chart           ChartProps
	Range           string
	SearchValue     string
	Sort            string
	SortDir         string
	Page            int
	PageSize        int
	HiddenColumns   []string
	RowActions      []DataTableRowAction
	AddSection      templ.Component
	NoAddSection    bool
	SelectionAction string
	SelectionLabel  string
	BaseURL         string
	Attrs           templ.Attributes
}

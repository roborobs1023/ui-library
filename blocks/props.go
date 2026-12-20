package blocks

import "github.com/a-h/templ"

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

// NavItem configures one sidebar link or submenu parent. Icon is decorative and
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
// Labels; missing values count as zero.
type ChartSeries struct {
	Name   string
	Values []float64
}

// ChartProps configures the server-rendered SVG chart primitive. Variant
// selects an area, line or bar chart; the zero value renders an area chart.
// Labels name the data points on the x axis, and Series hold the values.
// Title and Description render in an optional figcaption; Caption names the
// visually hidden data table and defaults to Title. LabelHeader names the first
// table column and defaults to "Label". The data table is always rendered for
// screen readers and as a fallback when CSS is unavailable. Attrs is spread on
// the figure root.
type ChartProps struct {
	Variant     ChartVariant
	Title       string
	Description string
	Caption     string
	LabelHeader string
	Labels      []string
	Series      []ChartSeries
	Attrs       templ.Attributes
}

// DataColumn configures one DataTable column. Key matches a row Cells key and
// the sort query value. AlignEnd aligns the heading to the end.
type DataColumn struct {
	Key      string
	Label    string
	Sortable bool
	AlignEnd bool
}

// DataRow configures one DataTable row. Cells maps column Key to a component;
// a missing key renders an empty cell. Selected checks the row selection box.
type DataRow struct {
	ID       string
	Cells    map[string]templ.Component
	Selected bool
}

// DataTableProps configures the shared data table. It wraps ui.Table with a
// toolbar, an optional search form, sortable column headings, selection
// checkboxes, paging and an empty state. Links and forms use normal URLs: set
// BaseURL to the current page so query parameters such as range survive, and
// pass htmx attributes through Attrs when the server swaps the table instead.
// ParamPrefix prefixes the generated sort, dir, page, per_page and search query
// names so two tables can share one page. SearchName defaults to "q", Page is
// 1-based and defaults to 1, PageSize defaults to 10, EmptyText defaults to
// "No results." and PageSizes defaults to 10, 20, 30, 40 and 50. Column labels
// become cell data-label attributes for the stacked narrow layout. Toolbar and
// Actions fill the left and right sides of the toolbar row.
type DataTableProps struct {
	Caption           string
	Columns           []DataColumn
	Rows              []DataRow
	Toolbar           templ.Component
	Actions           []templ.Component
	Selectable        bool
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
// months), "30d" or "7d". SearchValue, Sort, SortDir and Page set the table
// state, and BaseURL is the current page URL that range links, sorting, paging
// and forms keep so the block works with normal server requests. Attrs is
// spread on the shell root.
type DashboardProps struct {
	Variant     DashboardVariant
	Brand       string
	BrandHref   string
	Stats       []StatCardProps
	Tasks       []DashboardTask
	Chart       ChartProps
	Range       string
	SearchValue string
	Sort        string
	SortDir     string
	Page        int
	PageSize    int
	BaseURL     string
	Attrs       templ.Attributes
}

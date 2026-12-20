# Blocks

The `blocks` package builds larger page compositions from the root `ui`
components. Phase 0 adds the shared auth and layout primitives. Phase 1 adds
the `Login` and `Signup` blocks for the official `login-01` to `login-05` and
`signup-01` to `signup-05` variants. Phase 2 adds the `AppShell` and `Sidebar`
primitives and the `sidebar-01` to `sidebar-16` variants. Phase 3 adds the
`Chart` and `DataTable` primitives and the `Dashboard` block for
`dashboard-01`.

```go
import blocks "github.com/roborobs1023/ui-library/blocks"
```

## Assets

`blocks.css` is embedded with the other assets and loaded by `ui.Links` after
`ui.css`. It lives in `@layer ui`, so application CSS still wins.

| Option | Effect |
| --- | --- |
| `AssetOptions.BlocksCSSURL` | Serve `blocks.css` from another URL |
| `AssetOptions.NoBlocksCSS` | Do not emit the `blocks.css` link tag |

`ui.Handler()` and `ui.Assets()` serve `blocks.css` like the other files.

## Primitives

| Component | Root | Purpose |
| --- | --- | --- |
| `AuthLayout` | `<div class="ui-block-auth">` | Centers an auth panel and adds an optional image or placeholder panel on wide screens |
| `AuthCard` | `<section class="ui-block-auth-card">` | Card with a page heading, description, body and footer slot; `Plain` removes the card surface and `Centered` centers the header |
| `AppShell` | `<div class="ui-block-shell">` | Shared page shell with a sidebar slot, optional right sidebar, breadcrumbs, header actions, sticky header, sticky site header, inset content and mobile drawer |
| `Sidebar` | `<div class="ui-block-shell">` or `<div class="ui-block-sidebar-dialog">` | Sidebar block with the shared navigation panel, optional icon rail, inset shell, right sidebar, popover actions, file tree, calendar sidebar or settings dialog, footer and right-panel slots, `AppShell` and default placeholder content |
| `PageHeader` | `<header class="ui-block-page-header">` | Page title, description and wrapping actions |
| `StatCard` | `<article class="ui-block-stat">` | Label, value, trend, optional description and decorative icon |
| `EmptyState` | `<section class="ui-block-empty">` | Decorative icon, title, description and action buttons |
| `Chart` | `<figure class="ui-block-chart">` | Server-rendered SVG area, line or bar chart with a legend and a visually hidden data table |
| `DataTable` | `<div class="ui-block-table">` | `ui.Table` wrapper with toolbar, search, sortable headings, selection, paging and empty state |
| `Dashboard` | `<div class="ui-block-shell">` | The official `dashboard-01` block: inset sidebar, sticky header, stat cards, chart and data table |

Every props struct ends with `Attrs templ.Attributes`. Slots and actions take
`templ.Component` values.

```go
@blocks.AuthLayout(blocks.AuthLayoutProps{Muted: true}) {
	@blocks.AuthCard(blocks.AuthCardProps{
		Title:       "Sign in",
		Description: "Use your email and password.",
		Footer:      ui.Text("Need an account? Sign up."),
	}) {
		@ui.Form(ui.FormProps{Action: "/login", Method: "post"}) {
			@ui.TextField(ui.TextFieldProps{Label: "Email", Name: "email", Type: "email", Required: true})
			@ui.TextField(ui.TextFieldProps{Label: "Password", Name: "password", Type: "password", Required: true})
			@ui.Button(ui.ButtonProps{Label: "Sign in", Type: "submit", Variant: ui.VariantFilled, Color: ui.ColorPrimary})
		}
	}
}
```

`AuthLayout` shows the media panel from `48rem` viewport width up when `Image`
is set or `Media` is true. Set `Media` to show a styled placeholder when no
image URL is available. `ImageAlt` is required when the image carries meaning;
leave it empty for a decorative image.

## Login and signup blocks

`Login` and `Signup` render the official shadcn/ui auth blocks. Each takes a
variant; the zero value renders the simple block. Variant constants use the
official block names as values.

```go
@blocks.Login(blocks.LoginProps{
	Action:     "/login",
	SignupHref: "/signup",
	ForgotHref: "/forgot-password",
})

@blocks.Signup(blocks.SignupProps{
	Variant:    blocks.SignupCover,
	Action:     "/signup",
	SigninHref: "/login",
})
```

### Login variants

| Constant | Block | Layout | Fields | Default providers |
| --- | --- | --- | --- | --- |
| `LoginSimple` | `login-01` | Simple card | Email, password | Google |
| `LoginCover` | `login-02` | Two-column cover image | Email, password | GitHub |
| `LoginMuted` | `login-03` | Muted background with brand | Email, password | Apple, Google above the form |
| `LoginSplit` | `login-04` | Card with form and image | Email, password | Apple, Google, Meta icon buttons |
| `LoginEmailOnly` | `login-05` | Email-only form with brand | Email | Apple, Google |

### Signup variants

| Constant | Block | Layout | Fields | Default providers |
| --- | --- | --- | --- | --- |
| `SignupSimple` | `signup-01` | Simple card | Full Name, Email, Password, Confirm Password | Google |
| `SignupCover` | `signup-02` | Two-column cover image | Full Name, Email, Password, Confirm Password | GitHub |
| `SignupMuted` | `signup-03` | Muted background with brand | Full Name, Email, Password, Confirm Password | None |
| `SignupSplit` | `signup-04` | Card with form and image | Email, Password, Confirm Password | Apple, Google, Meta icon buttons |
| `SignupSocial` | `signup-05` | Email-only form with social providers | Email | Apple, Google |

### Props

`LoginProps` and `SignupProps` share most fields. The table marks fields that
apply to only one block.

| Field | Props | Effect |
| --- | --- | --- |
| `Variant` | Both | Selects the block variant; the zero value renders `login-01` or `signup-01` |
| `Action`, `Method` | Both | Set the form `action` and `method`; forms submit normally |
| `Title`, `Description` | Both | Override the variant's default heading and description |
| `Brand`, `BrandHref` | Both | Brand name (default `Acme Inc.`) and link (default `#`) for layouts that show a brand |
| `EmailValue` | Both | Prefill the email field |
| `NameValue` | Signup | Prefill the full-name field |
| `ForgotHref` | Login | Link target for "Forgot your password?" (default `#`) |
| `SignupHref` | Login | Footer link target (default `#`) |
| `SigninHref` | Signup | Footer link target (default `#`) |
| `TermsHref`, `PrivacyHref` | Both | Terms and privacy link targets (default `#`) on layouts that show terms |
| `Providers` | Both | Social provider buttons; `nil` uses the variant defaults, an empty non-nil slice hides them |
| `Image`, `ImageAlt` | Both | Cover image for media layouts; an empty `Image` shows the placeholder panel |
| `Error` | Both | Renders a critical callout and points the fields at it with `aria-describedby` and `aria-invalid` |
| `FormAttrs` | Both | Spread on the `<form>`, for htmx or Alpine form attributes |
| `Attrs` | Both | Spread on the layout root |

`AuthProvider` takes `Name` and an optional `Icon templ.Component`. The button
text comes from the variant, for example "Login with Google", "Sign up with
GitHub" or "Continue with Apple". Icon-only layouts use `IconButton`, so the
label becomes the accessible name. If any provider in an icon-only layout has
no icon, all providers fall back to labeled buttons. Provider buttons submit
the form without field validation, so social sign-in works from an empty form;
the `provider` field carries the provider name in lower-case letters and
digits, for example `google` or `gitlab`. Default providers use the official
brand marks for Google, GitHub, Apple and Meta. The Google G keeps its four
brand colors, Meta keeps its brand blue, and the GitHub and Apple marks follow
`currentColor`. The GitHub, Apple and Meta paths come from Simple Icons
(CC0 1.0). The brand marks belong to their owners. `SignupMuted` hides
providers by default; pass `Providers` to show them below the form.

Field names are fixed: `name`, `email`, `password` and `confirm_password`.
Each field sets `autocomplete` (`name`, `email`, `current-password` for login
and `new-password` for signup) and `required`. Signup variants with password
fields show the hint "Must be at least 8 characters long."

## Sidebar and app shell blocks

`Sidebar` renders one official sidebar block. Most variants use the shared
`AppShell`; `SidebarDialog` renders a trigger and a native settings dialog.
Each variant uses grouped or nested navigation and has its own default brand,
active item, search form, breadcrumbs and placeholder content. The layouts
cover a left sidebar, inset card, icon rail, nested icon and message sidebars,
popover actions, file tree, calendar sidebar, settings dialog, right sidebar,
split sidebars and sticky site header. For `AppShell` variants,
the mobile header trigger opens the same navigation panel in a native
`ui.Drawer`; `SidebarRight` opens a right-aligned drawer with a panel icon.

```go
@blocks.Sidebar(blocks.SidebarProps{
	Variant:   blocks.SidebarCollapsible,
	BrandHref: "/docs",
})
```

`AppShell` is the layout primitive behind the blocks. Use it directly when the
sidebar content is custom:

```go
@blocks.AppShell(blocks.AppShellProps{
	Sidebar:      customSidebar(),
	Inset:        true,
	StickyHeader: true,
	Breadcrumbs: []blocks.BreadcrumbItem{
		{Title: "Workspace", Href: "/workspace"},
		{Title: "Overview"},
	},
}) {
	@blocks.PageHeader(blocks.PageHeaderProps{Title: "Overview"})
}
```

### Sidebar variants

| Constant | Block | Navigation | Search |
| --- | --- | --- | --- |
| `SidebarSimple` | `sidebar-01` | Grouped sections with plain links | Yes |
| `SidebarCollapsible` | `sidebar-02` | Collapsible groups using `<details>` and `<summary>` | Yes |
| `SidebarSubmenus` | `sidebar-03` | Top-level items with visible submenus | No |
| `SidebarFloating` | `sidebar-04` | Floating card sidebar with visible submenus | No |
| `SidebarCollapsibleSubmenus` | `sidebar-05` | Collapsible submenus using `<details>` and `<summary>` | Yes |
| `SidebarDropdownSubmenus` | `sidebar-06` | Top-level items open submenu links in dropdown popovers, with a newsletter opt-in footer | No |
| `SidebarIconRail` | `sidebar-07` | Icon rail that collapses to icons with a toggle, icon navigation and a user footer | No |
| `SidebarInset` | `sidebar-08` | Inset shell with icons, collapsible submenus and bottom-pinned secondary navigation | No |
| `SidebarNested` | `sidebar-09` | Nested icon strip and message list that collapse to the icon strip | Yes (message list) |
| `SidebarPopover` | `sidebar-10` | Workspace sidebar with collapsible workspaces, bottom secondary navigation and header page actions in a popover | No |
| `SidebarFileTree` | `sidebar-11` | Inset shell with a Changes list and a collapsible Files tree with folder and file icons | No |
| `SidebarCalendar` | `sidebar-12` | Inset shell with user header, native date input, collapsible calendar lists and a New Calendar footer | No |
| `SidebarDialog` | `sidebar-13` | Centered trigger and native settings dialog with icon navigation, breadcrumb header and scrollable content | No |
| `SidebarRight` | `sidebar-14` | Right sidebar with a table of contents and a right-aligned mobile drawer trigger | No |
| `SidebarSplit` | `sidebar-15` | Left workspace sidebar and right date picker with calendar lists in a three-column shell | No |
| `SidebarStickyHeader` | `sidebar-16` | Full-width sticky site header with search, collapsible sections, projects and a user footer | Yes (site header) |

Variant constants use the official block names as values. The zero value
renders `sidebar-01`. The active item sets `aria-current="page"`. Collapsible
groups work in every variant when `NavGroup.Collapsible` is set. Items with
`Children` use `<details>` in `SidebarCollapsibleSubmenus`, `SidebarInset`,
`SidebarPopover` and `SidebarStickyHeader`, a native popover dropdown in
`SidebarDropdownSubmenus`, and a visible submenu in the other variants. In
`SidebarFileTree`, items with `Children` render as folders with
`<details>`, a chevron and a folder icon; files render as links with a file
icon. `Open` sets the initial folder state, `Active` marks the current file,
and `Badge` shows a change marker on files or folders. Set `BadgeLabel` to give
the marker accessible text; the default changes use `Modified` and
`Untracked`. `SidebarIconRail` collapses to a
`4.5rem` icon rail with a native checkbox toggle and a CSS container query.
`ui.js` remembers the rail state across page loads and htmx swaps; without the
script, the checkbox still works for the current page. `SidebarRight` puts the
sidebar in the right column from `64rem` up and uses a right-aligned drawer
below that width. `SidebarSplit` shows the right sidebar from `64rem` up; below
that width, the left sidebar keeps its normal mobile drawer. `SidebarSplit` and
`SidebarCalendar` share the calendar panel: a user header, a labeled native
date input with the initial value `2026-12-18`, collapsible calendar lists and
a `New Calendar` footer. The browser supplies the date picker, keyboard
controls and focus style. Set `Right` to replace the `SidebarSplit` panel with
other content. `SidebarCalendar` uses this panel as its left sidebar in an
inset shell with a 20-item square placeholder grid and an `October 2024`
current-page breadcrumb. `Groups` replaces the calendar lists, `Footer`
replaces the `New Calendar` footer, `Breadcrumbs` replaces the header trail and
`Content` replaces the placeholder grid. Active calendar items show a checked
box and include the hidden text `Selected` for assistive technology. It uses a
user header instead of a brand header, so `Brand` props do not change it; the
header opens no menu. The official preview shows a month calendar grid; this
block uses the native date input like `SidebarSplit` and omits the official edge
rail. `SidebarStickyHeader` moves the breadcrumbs and search form into a
sticky site header above the sidebar and main area. `SearchPlaceholder`
changes the site search placeholder, and `NoSearch` hides it. `SidebarPopover`
uses the shared brand header instead of the official team switcher and omits
the official row action menus. It adds
`Edit Oct 08`, a star button and a `Page actions` button to the header. The
button opens a native popover menu with grouped action buttons. The menu closes
on outside click, Escape or an action button. CSS anchor positioning places the
menu under the button when supported. With `ui.js`, the menu stays inside the
viewport and is placed next to its trigger without anchor positioning.
`SidebarDropdownSubmenus` renders one group of top-level items. Each item with
`Children` is a button with a `MoreHorizontal` icon that opens a native popover
dropdown of links; items without `Children` stay plain links, and the parent
`Href` is ignored when `Children` is set. The dropdown opens beside the item
from `48rem` up and below it below that width. It closes on outside click or
Escape. CSS anchor positioning places it when supported. With `ui.js`, it
stays inside the viewport and a link click closes it. Its default footer is a
newsletter card with the heading `Subscribe to our newsletter`, an email field
and a `Subscribe` button. The form submits normally, and the email field has
the label `Email` and `autocomplete="email"`. `Groups` replaces the navigation,
`Footer` replaces the newsletter card, and a non-empty `SearchPlaceholder`
adds the shared search form. It uses the shared brand header and an inset
shell with default placeholders. The active child link has a bold highlight,
and the block omits the official edge rail.
`SidebarNested` renders two nested panels inside the left sidebar: an icon
strip and a message list. The icon strip uses the shared brand mark and a rail
toggle like `SidebarIconRail`, and shows the `Groups` items, which default to
`Inbox`, `Drafts`, `Sent`, `Junk` and `Trash` with icons and `Inbox` active. The
default footer is the shared user footer. The message pane has a header with
the active item title, an `Unreads` switch and the shared search form with the
default placeholder `Type to search...`, followed by the message list. Each
message shows the sender, date, subject and a two-line teaser. `Mails` replaces
the default ten messages; an empty, non-nil slice hides the message list.
`SearchPlaceholder` changes the message search placeholder, `NoSearch` hides it
and `Footer` replaces the user footer. `Content` replaces the 24 placeholder
bars in the main area below the sticky header, and `Breadcrumbs` defaults to
`All Inboxes` then `Inbox`. The rail toggle hides the message pane and narrows
the shell to the `4.5rem` icon strip. It uses the same `ui.js` persistence and
CSS container query as `SidebarIconRail`; without the script, the checkbox still
works for the current page. In the mobile drawer the message pane stays visible
and the rail toggle stays hidden. The official preview changes the active
folder and reshuffles messages in client state, shows icon tooltips and opens a
user menu; this block renders fixed server data without client state, uses the
shared brand mark and user footer, and omits the official edge rail.
`SidebarDialog` renders a centered `Open settings` button and a native modal
dialog. The dialog starts closed. It has a visually hidden title and
description, a close button, a `16rem` icon sidebar from `48rem` up, a
breadcrumb header and a scrollable main area with ten placeholder panels.
Below `48rem`, the sidebar hides and the main area fills the dialog. `Content`
replaces the placeholder panels, `Groups` replaces the sidebar items, and
`Breadcrumbs` replaces the header trail. The official preview opens on load
with an `Open Dialog` trigger; this block starts closed with an `Open settings`
trigger. `SidebarFileTree` renders an inset shell with a `Changes` group and a
`Files` group. The `components` and `ui` folders start open and `button.tsx` is
the active file. It has no default brand header, search form or footer. `Groups`
replaces both groups, `Breadcrumbs` replaces the `components / ui / button.tsx`
trail and `Content` replaces the placeholder panels. Like the other sidebar
blocks, it omits the official edge rail; on narrow screens the full breadcrumb
trail stays visible.

### Sidebar props

| Field | Effect |
| --- | --- |
| `Variant` | Selects the sidebar block; the zero value renders `sidebar-01` |
| `Brand`, `BrandMeta`, `BrandHref` | Brand name, secondary line and link. The defaults are `Documentation` and `v1.0.0` for `sidebar-01` to `sidebar-06`, and `Acme Inc` and `Enterprise` for `sidebar-07`, `sidebar-08`, `sidebar-09`, `sidebar-10`, `sidebar-15` and `sidebar-16`; `sidebar-12` always uses the user header, and `sidebar-11`, `sidebar-13` and `sidebar-14` have no default brand header. `BrandHref` defaults to `#`. Setting `Brand` replaces both default text values unless `BrandMeta` is also set |
| `SearchPlaceholder` | Changes the search placeholder. A non-empty value shows the search form on variants that hide it by default; on `SidebarStickyHeader` it changes the site header search, and on `SidebarNested` it changes the message list search |
| `NoSearch` | Hides the search form and wins over `SearchPlaceholder` |
| `Groups` | Navigation data. `nil` uses the variant defaults; an empty, non-nil slice hides the navigation. In `SidebarRight`, this configures the right sidebar. In `SidebarNested`, it configures the icon strip items. In `SidebarFileTree`, it replaces the `Changes` and `Files` groups. In `SidebarCalendar`, it replaces the calendar lists; `Active` items show a checked box and hidden `Selected` text. In `SidebarDropdownSubmenus`, it replaces the top-level items; items with `Children` open dropdown menus |
| `Mails` | Message list in `SidebarNested`. `nil` uses ten default messages with sender, date, subject and teaser; an empty, non-nil slice hides the message list |
| `Breadcrumbs` | Header trail. `nil` uses "Build Your Application" then "Data Fetching"; `SidebarSplit` and `SidebarPopover` use one current-page item, "Project Management & Task Tracking"; `SidebarCalendar` uses "October 2024"; `SidebarFileTree` uses "components", "ui" and "button.tsx"; `SidebarDialog` uses "Settings" then "Messages & media"; `SidebarNested` uses "All Inboxes" then "Inbox". An empty, non-nil slice hides the trail |
| `Content` | Replaces the default placeholder panels in the main area. `SidebarNested` uses 24 placeholder bars by default |
| `Footer` | Replaces the footer slot of the single or left sidebar. `SidebarIconRail`, `SidebarInset`, `SidebarNested` and `SidebarStickyHeader` show a default user footer; `SidebarDropdownSubmenus` shows a newsletter opt-in footer; `SidebarCalendar` and the default `SidebarSplit` right panel show a `New Calendar` footer |
| `Right` | Replaces the default date picker and calendar lists panel in `SidebarSplit`; other variants ignore it |
| `Attrs` | Spread on the shell root, or on the dialog wrapper for `SidebarDialog` |

`NavGroup` takes `Title`, `Items`, `Collapsible`, `Open`, `Bottom` and
`HideWhenCollapsed`. A group with an empty `Title` renders its items without a
heading. `Bottom` pins the group to the end of the navigation area, and
`HideWhenCollapsed` hides it in the collapsed icon rail. `NavItem` takes
`Title`, `Href`, `Icon`, `Badge`, `BadgeLabel`, `Active`, `Open` and `Children`.
`Icon` is decorative and hidden from assistive technology. `Open` sets the
initial state of a collapsible group or an item in a variant that uses
collapsible submenus. In `SidebarDropdownSubmenus`, an item with `Children`
opens a dropdown menu and its `Href` is ignored. In `SidebarFileTree`,
`BadgeLabel` is the accessible text for `Badge`.

### AppShell props

| Field | Effect |
| --- | --- |
| `Sidebar` | Renders in the desktop sidebar column and inside the mobile navigation drawer. The shell renders it twice, so avoid fixed element IDs inside it |
| `SidebarRight` | Adds a right sidebar column from `64rem` up |
| `SidebarRightDrawer` | Shows `SidebarRight` in a right-aligned drawer below `64rem`, with a trigger at the end of the header. The shell renders `SidebarRight` twice, so avoid fixed element IDs inside it |
| `Breadcrumbs` | Renders a breadcrumb trail in the header; an empty `Href` marks the current page |
| `HeaderActions` | Renders actions at the end of the header |
| `Inset` | Puts the main area in a rounded card on a muted background |
| `StickyHeader` | Keeps the header at the top while the main area scrolls |
| `SiteHeader` | Moves the header above the sidebar and main area as a full-width sticky site header |
| `Attrs` | Spread on the shell root |

Main content is passed as children. The search field is a real form control
with a label and `autocomplete="off"`; it submits normally. In `AppShell`
variants, the sidebar is hidden below `48rem` and replaced by the header
trigger and drawer. With
`SidebarRightDrawer`, the right sidebar is hidden below `64rem` and replaced by

a right-aligned trigger and an end-side drawer. Drawers are native `dialog`
elements with a close button. The left drawer is named "Navigation"; the right
drawer is named "Right navigation". A closed drawer in a shell is hidden from
focus and assistive technology, including drawers that hold custom `Sidebar`
content. With `SiteHeader`, the header spans the shell above the sidebar and
main area. Below `48rem`, its breadcrumb hides and the site search fills the
available space. Breadcrumb links, the drawer triggers and the navigation links
are keyboard accessible and use OPUI focus styles. The icon rail state (for
`SidebarIconRail` and `SidebarNested`), the `SidebarPopover` viewport
placement, and `SidebarDropdownSubmenus` viewport placement, link-click closing
and `aria-expanded` updates use `ui.js`; the other sidebar layouts need no
JavaScript.

## Chart and data table primitives

`Chart` and `DataTable` are reusable primitives behind the dashboard block.
Both are server-rendered and keep their controls as normal links and forms.

```go
@blocks.Chart(blocks.ChartProps{
	Variant: blocks.ChartBar,
	Title:   "Quarterly customers",
	Labels:  []string{"Q1", "Q2", "Q3", "Q4"},
	Series: []blocks.ChartSeries{
		{Name: "New", Values: []float64{320, 410, 380, 520}},
		{Name: "Returning", Values: []float64{210, 260, 300, 340}},
	},
})

@blocks.DataTable(blocks.DataTableProps{
	Caption:           "Members",
	Columns:           columns,
	Rows:              rows,
	Selectable:        true,
	Search:            true,
	SearchPlaceholder: "Search members...",
	BaseURL:           "/members",
	Sort:              "name",
	SortDir:           "asc",
	Page:              1,
	PageSize:          10,
})
```

### Chart

`Chart` draws a server-rendered SVG chart. `ChartArea` renders stacked areas,
`ChartLine` renders lines and `ChartBar` renders grouped bars. The zero
`Variant` renders an area chart. Series tones map to OPUI colors: the first
four series use `--primary`, `--warning`, `--success` and `--info`; later
series reuse the fourth tone. A legend shows when there is more than one
series. The x axis shows up to six labels in an HTML row below the plot, so
they keep their size at narrow widths, and four horizontal grid lines use the
shared block border token. Empty labels or series render `No chart
data.`

| Field | Effect |
| --- | --- |
| `Variant` | `ChartArea`, `ChartLine` or `ChartBar`; the zero value renders an area chart |
| `Title`, `Description` | Optional `figcaption` text and the default SVG accessible name |
| `Caption` | Table caption for the hidden data table; defaults to `Title`, then `Chart data` |
| `LabelHeader` | First header cell of the hidden data table; defaults to `Label` |
| `Labels` | X-axis labels for each data point |
| `Series` | Typed `ChartSeries` values with `Name` and `Values`; missing values count as zero |
| `Attrs` | Spread on the `<figure>` root |

The chart always renders a real data table in a visually hidden
`ui-block-chart-table` wrapper. It has a caption, a header row and one row per
label with each series value, so screen readers get the same data as the SVG.
The SVG has `role="img"` and an `aria-label` from `Title` and `Description`.
Use the hidden table as the visible fallback when CSS is unavailable.

### DataTable

`DataTable` wraps `ui.Table` with a toolbar, an optional search form, sortable
column headings, a selection checkbox column, a rows-per-page form, a
page summary and first, previous, next and last page links. It slices `Rows`
to the current page and counts selected rows across all rows.

All controls use normal GET urls, so they work without scripts or with htmx
swaps. `BaseURL` is the current page url: its path, query string and fragment
are kept in generated links and as hidden form fields. `ParamPrefix` prefixes
the generated query names (`sort`, `dir`, `page`, `per_page` and the search
name, which defaults to `q`), so two tables can share one page. Sortable
headings link to ascending order on a new column and toggle the current
column; sorting resets the page to 1. Page links keep the current search, sort
and page size. The rows-per-page form and the search form reset the page to 1.
The rows-per-page form keeps the search, sort and direction, and the search
form keeps the sort, direction and page size. The footer has an `Apply` submit
button, so the select works without JavaScript; with htmx, swap the table from
`Attrs` or submit the forms normally. A table with no rows renders `EmptyText`
in one full-width cell.

When the table wrapper is 36rem wide or narrower, a container query stacks
each row into a bordered card. Each cell shows its column `Label` before the
value through a `data-label` attribute. The header row stays in the markup for
screen readers but is visually hidden. The selection checkbox shows first
without a label. The empty-state row keeps its centered message. The stacked
layout follows the table wrapper width, so it also works inside the dashboard
and in narrow cards.

| Field | Effect |
| --- | --- |
| `Caption` | Accessible name for the scroll region and the table; nothing visible is added |
| `Columns` | Typed `DataColumn` values with `Key`, `Label`, `Sortable` and `AlignEnd` |
| `Rows` | Typed `DataRow` values with `ID`, a `Cells` map keyed by column `Key`, and `Selected` |
| `Toolbar`, `Actions` | Components on the start and end of the toolbar row; for example view tabs or action buttons |
| `Selectable` | Adds a selection checkbox column with `Select all` and `Select row` labels; `Selected` sets the checked state and the summary counts selected rows across all rows. The boxes are presentational and not tied to a form |
| `Search` | Adds a GET search form with a labeled `search` input and an icon submit button |
| `SearchName`, `SearchValue`, `SearchPlaceholder` | Search field name (default `q`, then prefixed), current value and placeholder |
| `BaseURL` | Current page url that links and forms keep |
| `ParamPrefix` | Prefix for the `sort`, `dir`, `page`, `per_page` and search query names |
| `Sort`, `SortDir` | Current sort column key and direction (`asc` by default, or `desc`) |
| `Page`, `PageSize` | 1-based page number (default 1) and rows per page (default 10) |
| `PageSizes` | Rows-per-page select options; defaults to 10, 20, 30, 40 and 50. The current size is always added |
| `EmptyText` | Message shown when there are no rows; defaults to `No results.` |
| `Attrs` | Spread on the root `<div>` |

`ui.Table` gained three optional fields for this wrapper: `HeadCells` replaces
`Head` with rich header cells, `CellLabels` adds a `data-label` attribute to
each cell for stacked layouts, and `Empty` renders one full-width message row
when `Rows` is empty. Existing callers are unchanged.

## Dashboard block

`Dashboard` renders the official `dashboard-01` block. It composes `AppShell`,
the shared sidebar markup, `StatCard`, `Chart`, `ui.Tabs`, `DataTable` and
`ui.Table`. The zero `Variant` renders `dashboard-01`.

```go
@blocks.Dashboard(blocks.DashboardProps{
	BaseURL: "/dashboard",
})
```

The block uses the inset, sticky-header `AppShell`. The header shows the
`Documents` current-page breadcrumb and a `GitHub` link. The sidebar has the
`Acme Inc.` brand, a `Quick Create` primary button, an `Inbox` icon button,
the `Dashboard` (active), `Lifecycle`, `Analytics`, `Projects` and `Team`
links, a `Documents` group with `Data Library`, `Reports` and `Word Assistant`,
a bottom group with `Settings`, `Get Help` and `Search`, and the shared user
footer (`shadcn`, `m@example.com`).

The main area has four summary cards (`Total Revenue`, `New Customers`,
`Active Accounts`, `Growth Rate`) with the official sample values, trend text
and descriptions. The `Total Visitors` card holds the area chart and three
range links: `Last 3 months` (`range=90d`), `Last 30 days` (`range=30d`) and
`Last 7 days` (`range=7d`). The links are normal urls that keep the table
query parameters, so the server picks the range: 91 daily points from April 1
to June 30, 30 points in June, or 7 points from June 24 to June 30. The active
link has `aria-current="true"`.

The data section uses CSS-only tabs: `Outline`, `Past Performance`, `Key
Personnel` and `Focus Documents`. The `Outline` panel holds the `Documents`
`DataTable`; the other panels show a dashed placeholder. The table has header,
type, status, target, limit and reviewer columns, selection checkboxes, search
(`Search documents...`), sortable headings, rows per page, paging and the
empty state. Its default data is the official set of 68 document tasks. Each
row shows a chip for the section type, a chip with a check or loader icon for
the status, editable `Target` and `Limit` fields with accessible labels, and a
`Reviewer` value or a select with `Assign reviewer`, `Eddie Lake` and `Jamik
Tashpulatov`. The table state comes from `SearchValue`, `Sort`, `SortDir`,
`Page` and `PageSize`: the block filters tasks by a case-insensitive substring
and sorts by header, type, status, target (numeric), limit (numeric) or
reviewer before it passes rows to `DataTable`. `PageSize` defaults to 10, so
the 68 sample rows show 7 pages.

At 36rem or narrower, the shared container query stacks each table row into a
labeled card, including the status chips and the target, limit and reviewer
fields. `BaseURL` is the current page url, so range links, sort links, page
links and forms keep the page path and fragment, and `SearchValue` and the
other table fields survive a reload when the server passes them back in. The
demo handler
in `cmd/demo` reads `range`, `q`, `sort`, `dir`, `page` and `per_page` to show
this without JavaScript; it puts the current range in `BaseURL` so table forms
keep it.

| Field | Effect |
| --- | --- |
| `Variant` | Selects the dashboard block; `Dashboard01` is `dashboard-01` and the zero value renders it |
| `Brand`, `BrandHref` | Sidebar brand name (default `Acme Inc.`) and link (default `#`) |
| `Stats` | Replaces the four summary cards when non-nil |
| `Tasks` | Replaces the 68 sample document rows when non-nil; an empty, non-nil slice shows the empty table state |
| `Chart` | Replaces the area chart when it has labels or series |
| `Range` | Default chart range: `90d`, `30d` or `7d` |
| `SearchValue`, `Sort`, `SortDir`, `Page`, `PageSize` | Table search text, sort column key and direction, page number and page size |
| `BaseURL` | Current page url for links, paging and forms |
| `Attrs` | Spread on the shell root |

The official preview uses client state and a data grid library for drag
reorder, column visibility, row actions, the row detail drawer and the narrow
view select. This server-rendered block omits those parts: it keeps the shared
tabs at every width, has no drag handle or row action menu, no column menu, no
Add Section button and no row detail drawer. The target, limit and reviewer
fields are ordinary form controls without a save endpoint, and the row
selection boxes are presentational: the selected count comes from
`DataRow.Selected` and no form submits them. The chart has no hover tooltip;
its hidden data table carries the values. The official sidebar
uses a team switcher and user menu; this block uses the shared brand mark and
user footer without a menu.

## Conversion rules

Blocks use native CSS and OPUI tokens. They do not use Tailwind utility
classes or a build step.

- Prefix every block class with `ui-block-`. Keep rules in `@layer ui` and use
  `:where()` to keep specificity low.
- Do not use `@apply`, `@tailwind`, `dark:`, Tailwind arbitrary values or raw
  hex colors or color functions. Use OPUI tokens or local `--ui-block-*`
  custom properties.
- Replace spacing utilities with `gap` on flex or grid containers. Use logical
  properties such as `margin-inline` and `padding-block`.
- Replace fixed sizes with `min-inline-size`, `max-inline-size`,
  `min-block-size` and `aspect-ratio` where possible.
- Replace responsive visibility utilities with container or media queries that
  change the layout.
- Replace `dark:*` with OPUI theme tokens. Do not write separate dark rules
  unless a token cannot express the difference.
- Replace React state selectors with native selectors: `[open]`,
  `:popover-open`, `[aria-expanded="true"]`, `[data-state="open"]` or
  `:has(...)`.
- Replace animation utilities with transitions that respect
  `prefers-reduced-motion` and OPUI's `--motion` token.
- Prefer native `dialog`, `popover`, `details`, forms and existing `ui`
  components before adding JavaScript.
- Add JavaScript only to `assets/ui.js` when CSS and HTML cannot do the job.
  It must work after htmx swaps and must not require Alpine.js.
- Forms submit normally. htmx attributes pass through `FormAttrs`.
- Do not put callbacks or JavaScript handlers in props. Callers add them
  through `Attrs` or `FormAttrs`.

## Token map

| shadcn token or utility | OPUI / Open Props token |
| --- | --- |
| `bg-background` | `--surface-default` |
| `bg-card`, `bg-popover` | `--surface-elevated` |
| `bg-muted`, `bg-accent` | `--surface-tonal` or `--surface-filled` |
| `text-foreground` | `--text-primary` |
| `text-muted-foreground` | `--text-muted` |
| `border`, `border-input` | `--border-color`, `--field-border-color` |
| `bg-primary`, `text-primary-foreground` | `--primary`, `--primary-contrast` |
| `bg-destructive` | `--critical` |
| `ring` | `--focus-ring-width`, `--focus-ring-color`, `--focus-ring-offset` |
| `rounded-*` | `--radius-*` or `--border-radius` |
| `shadow-*` | `--shadow-1` to `--shadow-6` |
| `p-*`, `m-*`, `gap-*` | `--size-*` |
| `text-*`, `font-*` | `--font-size-*`, `--font-sans`, `--font-mono` |
| `transition-*`, `duration-*` | `--ease-*` and `--motion` |

Blocks define local aliases on their roots, for example `--ui-block-surface`
and `--ui-block-text-muted`, and point those aliases at OPUI tokens. Theme
changes follow the tokens automatically. `--ui-block-border` uses the OPUI gray
pair `light-dark(var(--gray-4), var(--gray-10))` because OPUI's
`--border-color` equals the dark raised surface (`--gray-12`) and would hide
borders inside dark sidebars.

## Tests

The `blocks` package tests check rendered markup, every login, signup and
sidebar variant including the icon rail, inset, nested icon strip and message
list, popover, dropdown submenus, file tree, calendar, dialog, right, split and
sticky header layouts. They also check sidebar options and custom navigation,
search overrides, nested rail toggles, switches, message labels and list
overrides, dropdown trigger targets, anchors and unique popover ids, newsletter
labels and autocomplete, file tree group options, icons and badge labels,
calendar groups, selected-state text, sidebar footer and content overrides,
popover trigger and action targets, dialog trigger, close and content
overrides, right-panel replacement, the active item, the mobile drawer trigger
and target, `AppShell` slots and children, site header and right-aligned drawer
support, form options and providers, provider submit attributes, brand-logo
pairing, error and field linking, the chart variants, legend, axes, empty state
and visually hidden data table, the data table search, sorting links, page
slicing, selection, pagination, page reset, empty state, query prefix and
stacked cell labels and container rules, the dashboard variant, default
layout, data labels, range links, chart ranges, table state, filters,
sorting, paging and overrides, the CSS class contract (parity, one `@layer
ui` block, no raw CSS colors) and the no-Tailwind guard. The root package tests check that
`blocks.css` is embedded and that `Links` emits it after `ui.css`, omits it or
overrides it.

```sh
go tool templ generate
go vet ./...
go test ./...
git diff --check
```

Run `go run ./cmd/demo` and open `/blocks` to check the primitives, all auth
variants, `sidebar-01` to `sidebar-16` and `dashboard-01` in light and dark
themes and at a narrow viewport. Use the mobile navigation trigger to open the
sidebar drawer,
the rail toggle to collapse `sidebar-07` or `sidebar-09`, a `sidebar-06` submenu
trigger to open its dropdown, the
`Page actions` button to open the `sidebar-10` popover, the `Open settings`
button to open the `sidebar-13` dialog, and the header trigger at the end of
the header to open the `sidebar-14` drawer. In `dashboard-01`, use the range
links to change the chart, a column heading to sort, the search form to filter,
the rows-per-page form to resize pages and the page links to move through the
table. Below the blocks, the Chart section shows area, line and bar charts, and
the DataTable section shows a working table with the `t_` query prefix.

## Current scope

Phase 0 includes the assets, primitives, `/blocks` demo route, tests and this
guide. Phase 1 adds the `login-01` to `login-05` and `signup-01` to
`signup-05` variants, their demos and tests. Phase 2 adds the `AppShell` and
`Sidebar` primitives and the `sidebar-01` to `sidebar-16` variants, with demos
and tests. Phase 3 adds the `Chart` and `DataTable` primitives and the
`Dashboard` block for `dashboard-01`, with demos, tests and this guide. All
registry blocks other than the `preview` entries are now converted.

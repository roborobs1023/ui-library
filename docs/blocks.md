# Blocks

The `blocks` package builds larger page compositions from the root `ui`
components. Phase 0 adds the shared auth and layout primitives. Phase 1 adds
the `Login` and `Signup` blocks for the official `login-01` to `login-05` and
`signup-01` to `signup-05` variants. Phase 2 adds the `AppShell` and `Sidebar`
primitives and the `sidebar-01` to `sidebar-16` variants. Phase 3 adds the
`Chart` and `DataTable` primitives and the `Dashboard` block for
`dashboard-01`. The `Navbar` block adds simple, centered and action-bar
layouts with a mobile drawer menu, optional breadcrumb trail and optional
actions dropdown, built from `Drawer`, `Button`, `ThemeToggle`, `Breadcrumb`
and `DropdownMenu`. The `ResourceListPage` block composes a page header, filter bar,
`DataTable`, bulk action bar and detail drawers.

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
| `AssetOptions.Charts` | Load the Chart.js files: `Links` emits `chart.umd.min.js` before `chartjs.js` |
| `AssetOptions.ChartURL`, `AssetOptions.ChartJSURL` | Serve the two Chart.js files from other URLs |

`ui.Handler()` and `ui.Assets()` serve `blocks.css` and the Chart.js files
(`chart.umd.min.js` and `chartjs.js`) like the other assets. Pages without
`Charts: true` load no Chart.js.

## Primitives

| Component | Root | Purpose |
| --- | --- | --- |
| `AuthLayout` | `<div class="ui-block-auth">` | Centers an auth panel and adds an optional image or placeholder panel on wide screens |
| `AuthCard` | `<section class="ui-block-auth-card">` | Card with a page heading, description, body and footer slot; `Plain` removes the card surface and `Centered` centers the header |
| `AppShell` | `<div class="ui-block-shell">` | Shared page shell with a sidebar slot, optional right sidebar, breadcrumbs, header actions, sticky header, sticky site header, inset content and mobile drawer |
| `Navbar` | `<header class="ui-block-navbar">` | Page navigation bar with simple, centered or action-bar layout, links, actions, optional breadcrumb trail and dropdown menu, and a mobile drawer menu |
| `Sidebar` | `<div class="ui-block-shell">` or `<div class="ui-block-sidebar-dialog">` | Sidebar block with the shared navigation panel, optional icon rail, inset shell, right sidebar, popover actions, file tree, calendar sidebar or settings dialog, footer and right-panel slots, `AppShell` and default placeholder content |
| `PageHeader` | `<header class="ui-block-page-header">` | Page title, description and wrapping actions |
| `StatCard` | `<article class="ui-block-stat">` | Label, value, trend, optional description and decorative icon |
| `EmptyState` | `<section class="ui-block-empty">` | Decorative icon, title, description and action buttons |
| `Chart` | `<figure class="ui-block-chart">` | Chart.js area, line or bar chart on a canvas with stacked or horizontal bars, tick formatting, legend position, fill patterns, loading, error and empty states, a hover tooltip and a visually hidden data table |
| `DataTable` | `<div class="ui-block-table">` | `ui.Table` wrapper with toolbar, search, sortable headings, selection, paging and empty state |
| `ResourceListPage` | `<div class="ui-block-resource">` | Page header, filter bar, `DataTable`, bulk action bar and right-aligned detail drawers |
| `Dashboard` | `<div class="ui-block-shell">` | The official `dashboard-01` block: inset sidebar, sticky header, stat cards, chart, data table with column visibility, row actions and selection form, row detail drawers and an `Add Section` slot |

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

## Navbar block

`Navbar` renders a page navigation bar. Above `48rem` the links, actions,
optional `DropdownMenu` and `ThemeToggle` show in the bar. Below `48rem` they
move into a mobile `Drawer`, opened by a `Menu` `Button` in the bar. The mobile
drawer also contains the `ThemeToggle`, the same actions and the same menu, so
avoid fixed element IDs inside `Actions` and `Menu.Items`; the block renders
them twice. An optional `Breadcrumbs` trail renders with `ui.Breadcrumb` in a
strip below the bar.

```go
@blocks.Navbar(blocks.NavbarProps{
	Variant:   blocks.NavbarCentered,
	Brand:     "Acme Inc.",
	BrandHref: "/",
	Links: []blocks.NavItem{
		{Title: "Product", Href: "/product", Active: true},
		{Title: "Pricing", Href: "/pricing"},
	},
	Actions: []templ.Component{
		ui.Button(ui.ButtonProps{Label: "Sign in", Variant: ui.VariantText}),
		ui.Button(ui.ButtonProps{Label: "Get started", Variant: ui.VariantFilled, Color: ui.ColorPrimary}),
	},
	Breadcrumbs: []ui.BreadcrumbItem{
		{Label: "Home", Href: "/"},
		{Label: "Components", Href: "/components"},
		{Label: "Navbar", Current: true},
	},
	Menu: &blocks.NavbarMenu{
		Label: "Account",
		Items: []ui.DropdownMenuItem{
			{Label: "Profile", Href: "/profile"},
			{Separator: true},
			{Label: "Sign out", Href: "/logout", Danger: true},
		},
	},
})
```

### Navbar variants

| Constant | Value | Layout |
| --- | --- | --- |
| `NavbarSimple` | `simple` | Brand and links on the left, theme toggle, actions and the mobile Menu button on the right |
| `NavbarCentered` | `centered` | Links centered between the brand and the actions |
| `NavbarActionBar` | `action-bar` | Links styled as compact action buttons in the bar |

The zero value renders `NavbarSimple`. An unknown variant also renders
`NavbarSimple`. The mobile layout is the same for all three variants.

### Navbar props

| Field | Effect |
| --- | --- |
| `Variant` | Selects the layout; the zero value renders `simple` |
| `Brand`, `BrandHref`, `BrandIcon` | Brand name (default `Acme Inc.`), link (default `#`) and decorative mark (default shared brand icon) |
| `Links` | `NavItem` links for the bar and mobile drawer; `nil` uses Product, Features, Pricing and About, an empty non-nil slice hides them |
| `NavLabel` | Navigation landmark name (default `Primary`) |
| `Actions` | Components shown in the bar and mobile drawer; `nil` uses Sign in and Get started buttons, an empty non-nil slice hides them |
| `Menu` | Optional `*NavbarMenu` rendered with `ui.DropdownMenu` in the desktop bar and mobile drawer; `nil` or empty `Items` hides it |
| `Breadcrumbs` | Optional `[]ui.BreadcrumbItem` trail rendered with `ui.Breadcrumb` in a strip below the bar; `nil` or empty hides it |
| `BreadcrumbLabel` | Accessible name for the breadcrumb navigation (default `Breadcrumb`) |
| `MobileTitle` | Mobile drawer title (default `Menu`) |
| `NoThemeToggle` | Hide the `ThemeToggle` in both the bar and the mobile drawer |
| `Attrs` | Spread on the root `<header>` |

`NavbarMenu` takes `Label` (trigger text and menu accessible name, default
`Actions`) and `Items []ui.DropdownMenuItem`. The menu trigger is a small
outlined `ui.Button` with a chevron; the menu panel aligns to its inline end.
The block generates a unique id for each menu copy, so the desktop and mobile
menus do not collide. Breadcrumb items use `ui.BreadcrumbItem`: `Href`,
`Label`, `Icon`, `Ellipsis`, `Current` and `Attrs`.

Links use `NavItem.Title`, `Href`, `Icon`, `Badge` and `Active`; an active link
sets `aria-current="page"`. The mobile drawer is a native `ui.Drawer` with title
`MobileTitle`, and its closed state is hidden from focus and assistive
technology. If `Links`, `Actions`, `Menu` and the theme toggle are all empty,
the block hides the Menu button and the drawer too.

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
`Chart` renders a canvas and a hidden data table on the server, then draws the
plot with Chart.js in the browser. `DataTable` is server-rendered and keeps its
controls as normal links and forms.

```go
@blocks.Chart(blocks.ChartProps{
	Variant: blocks.ChartBar,
	Title:   "Quarterly customers",
	Labels:  []string{"Q1", "Q2", "Q3", "Q4"},
	Series: []blocks.ChartSeries{
		{
			Name:   "New",
			Colors: []string{"var(--primary)", "var(--warning)", "var(--success)", "var(--info)"},
			Values: []float64{320, 410, 380, 520},
		},
		{Name: "Returning", Color: "var(--text-muted)", Values: []float64{210, 260, 300, 340}},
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

`Chart` draws a Chart.js chart on a canvas. `ChartArea` renders stacked areas,
`ChartLine` renders lines and `ChartBar` renders grouped bars. Set `Stacked` to
stack bars or lines; area charts are always stacked. Set `Horizontal` to draw
`ChartBar` bars horizontally. Set `AllowNegative` to keep negative values and
draw them below a zero baseline; without it, negative values count as zero.
Missing values count as zero. Tooltip totals and the hidden table use the same
signed values. The zero `Variant` renders an area chart. The
page must load the vendored `chart.umd.min.js` and `chartjs.js` assets from the
library. Set `Assets: ui.AssetOptions{Charts: true}` in `ui.DocumentProps` (or
pass `Charts: true` to `ui.Links`) to emit both script tags, or serve them
yourself. Pages that do not render charts can leave `Charts` off, and `Links`
emits neither script.

`chartjs.js` reads the server-rendered JSON from the canvas `data-ui-chartjs`
attribute and creates the Chart.js chart. Chart.js draws the axes, a clickable
legend and a tooltip on hover or tap. The tooltip shows the label, each series
value and the total for multi-series charts. Series tones map to OPUI colors:
the first four series use `--primary`, `--warning`, `--success` and `--info`;
later series repeat these colors. Set `Color` on a `ChartSeries` to use one
CSS color for the whole series. Set `Colors` to use one CSS color per data
point, aligned with `Labels`; an empty or missing entry falls back to `Color`,
then to the default series tone. On line and area charts, a per-point color
also colors the line segment that starts at that point. Both fields accept any
CSS color, including OPUI tokens such as `var(--primary)`. The script resolves
the block and OPUI color tokens for the current light or dark theme. It rebuilds the chart colors
when the theme class on `<html>` changes and initializes new canvases after an
htmx swap.

Set `Pattern` on a `ChartSeries` to give the whole series a fill pattern, or
`Patterns` to give each data point its own pattern, aligned with `Labels`; an
empty per-point entry falls back to `Pattern`, then to no pattern. The values
are `ChartPatternStripes` and `ChartPatternDots`. The pattern keeps the series
color as its base and adds contrast stripes or dots, so color is not the only
signal. Bar fills use the pattern directly, and patterned bars get a patterned
hover fill. Line and area points use the pattern and grow slightly. An area
fill uses the series pattern, or the first non-empty point pattern when only
`Patterns` is set. Invalid pattern values are ignored. The hidden table caption names the
patterns, for example `Patterns: Online: January stripes, February dots`.

`TickFormat` formats value axis ticks and tooltip values. Leave it empty for
plain numbers; `ChartTickCompact` uses short units such as `1.2K`, and
`ChartTickPercent` adds a percent sign. `TickPrefix` and `TickSuffix` add text
around each tick, such as `$` or ` users`.
`LegendPosition` sets `bottom` (the default), `top`, `left` or `right`, and
the legend shows for two or more series. Invalid format or position values
fall back to the defaults.

Set `Loading` to render a loading state instead of the plot. `LoadingText`
changes its text and defaults to `Loading chart…`. Set `Error` to render an
error state instead of the plot. `ErrorText` changes its text and defaults to
`Could not load chart data.`, and `Retry` adds an optional component such as a
retry button below the message. The error state has `role="alert"`. Use it
when an htmx load fails; pass a button with `hx-get` as `Retry` to request the
chart again. `Loading` takes priority over `Error`. When `Labels` or `Series`
is empty, the chart renders an empty state with `EmptyText`, which defaults to
`No chart data.` The loading, error and empty states keep the optional title
and description and render no canvas or data table. When a loading chart is
replaced by a chart through an htmx swap, `chartjs.js` draws the new canvas.
When the user prefers reduced motion, the loading bars do not animate and
charts do not animate.

| Field | Effect |
| --- | --- |
| `Variant` | `ChartArea`, `ChartLine` or `ChartBar`; the zero value renders an area chart |
| `Title`, `Description` | Optional `figcaption` text and the default canvas accessible name |
| `Caption` | Table caption for the hidden data table; defaults to `Title`, then `Chart data` |
| `LabelHeader` | First header cell of the hidden data table; defaults to `Label` |
| `Labels` | X-axis labels for each data point |
| `Series` | Typed `ChartSeries` values with `Name` and `Values`; missing values count as zero and negative values count as zero unless `AllowNegative` is set. Optional `Color` sets the series color and `Colors` sets a color for each data point. Optional `Pattern` sets one fill pattern for the series and `Patterns` sets a pattern for each data point |
| `Stacked` | Stacks bar or line series; area charts are always stacked |
| `Horizontal` | Draws `ChartBar` bars horizontally |
| `AllowNegative` | Keeps negative values and draws them below zero; without it they count as zero |
| `TickFormat`, `TickPrefix`, `TickSuffix` | Value axis and tooltip number format: empty for plain numbers, `ChartTickCompact` or `ChartTickPercent`, with optional text before and after each tick |
| `LegendPosition` | `ChartLegendBottom` (default), `ChartLegendTop`, `ChartLegendLeft` or `ChartLegendRight` |
| `Loading`, `LoadingText` | Renders a loading state instead of the plot; text defaults to `Loading chart…` |
| `Error`, `ErrorText`, `Retry` | Renders an error state with `role="alert"` instead of the plot; text defaults to `Could not load chart data.`; `Retry` is an optional component, such as an htmx button, shown below the message |
| `EmptyText` | Empty state text when there are no labels or series; defaults to `No chart data.` |
| `Attrs` | Spread on the `<figure>` root |

The server always renders a real data table in a `ui-block-chart-table`
wrapper. The wrapper is visually hidden while scripts run. It has a caption, a
header row and one row per label with each series value, so screen readers get
the same data as the chart. When fill patterns are used, the caption lists them by series and
label. The canvas has `role="img"`, an `aria-label` from `Title` and
`Description`, and an `aria-describedby` that points to the hidden table id,
so assistive technology can reach the values and the pattern caption from the
chart. Chart.js 4.6.3 is vendored at `assets/chart.umd.min.js` (MIT,
about 222 KB). The plot is drawn in the browser and needs JavaScript. When
scripts are off, the canvas is hidden and the data table is shown in its
place, so users can read the values without scripts. The canvas also has
`Chart requires JavaScript.` as its fallback text.

### DataTable

`DataTable` wraps `ui.Table` with a toolbar, an optional search form, sortable
column headings, a selection checkbox column, a rows-per-page form, a
page summary and first, previous, next and last page links. It slices `Rows`
to the current page and counts selected rows across all rows. Set `Total` to a
positive full row count to use server-side paging: `Rows` then holds only the
current page and `DataTable` does not slice it.

All controls use normal GET urls, so they work without scripts or with htmx
swaps. `BaseURL` is the current page url: its path, query string and fragment
are kept in generated links and as hidden form fields. An empty `BaseURL` still
works: forms use `?` and swap only the table when htmx is loaded.
`ParamPrefix` prefixes the generated query names (`sort`, `dir`, `page`,
`per_page`, `hide` and the search name, which defaults to `q`), so two tables
can share one page. Sortable headings link to ascending order on a new column
and toggle the current column; sorting resets the page to 1 and the sorted
heading gets `aria-sort` (`ascending`, `descending` or `none`). Page links keep
the current search, sort and page size. The rows-per-page form and the search
form reset the page to 1. The rows-per-page form keeps the search, sort and
direction, and the search form keeps the sort, direction and page size. The
footer has an `Apply` submit button, so the select works without JavaScript.
With htmx loaded, sortable headings, page links, column visibility links, the
search form and the rows-per-page form swap only the table and update the URL;
the server may return a full page or just the table. Stable control ids restore
focus after a swap. A table with no rows renders `EmptyText` in one full-width
cell.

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
| `Rows` | Typed `DataRow` values with `ID`, a `Cells` map keyed by column `Key`, `Selected` and optional `Actions` |
| `Total` | Full row count for server-side paging; when zero, `Rows` is sliced to the page |
| `Toolbar`, `Actions` | Components on the start and end of the toolbar row; for example view tabs or action buttons |
| `Selectable` | Adds a selection checkbox column with `Select all` and `Select row` labels; `Selected` sets the checked state and the summary counts selected rows across all rows |
| `SelectionForm` | Adds the selection column and a real footer form that submits checked row IDs, with or without `Selectable`; row boxes join it through the HTML `form` attribute. `ID` defaults to a unique generated id, `Action` and `Method` set the target (method defaults to `post`), `Name` is the shared field name (default `selected`), `SubmitLabel` adds a small submit button, and `Attrs` is spread on the form. Without it the boxes stay presentational |
| `ColumnVisibility`, `HiddenColumns` | `ColumnVisibility` adds a Columns menu when a column has a `Key`; each item toggles one column through the prefixed `hide` parameter. `HiddenColumns` lists keys to hide, unknown keys are ignored, columns without a `Key` cannot be hidden and at least one column stays visible |
| `Search` | Adds a GET search form with a labeled `search` input and an icon submit button |
| `SearchName`, `SearchValue`, `SearchPlaceholder` | Search field name (default `q`, then prefixed), current value and placeholder |
| `BaseURL` | Current page url that links and forms keep |
| `ParamPrefix` | Prefix for the `sort`, `dir`, `page`, `per_page`, `hide` and search query names |
| `Sort`, `SortDir` | Current sort column key and direction (`asc` by default, or `desc`) |
| `Page`, `PageSize` | 1-based page number (default 1) and rows per page (default 10) |
| `PageSizes` | Rows-per-page select options; defaults to 10, 20, 30, 40 and 50. Non-positive and duplicate sizes are ignored, and the current size is always added |
| `EmptyText` | Message shown when there are no rows; defaults to `No results.` |
| `Attrs` | Spread on the root `<div>`; `Attrs["id"]` sets the stable table id used by htmx swaps |

`DataTableStateFromRequest` reads the prefixed table query parameters into a
`DataTableState` with defaults for missing or invalid values, and
`DataTableBaseURL` returns the current request path and other query parameters
without the table state, ready for `DataTableProps.BaseURL`.

### Row actions

Set `Actions` on a row to add a trailing Actions column. Each row with at least
one valid action gets a button with a More icon that opens a native popover
menu. Rows without actions get an empty actions cell. The column appears when
any row in `Rows` has an action, so it stays the same across pages. An action
with an empty `Label`, or with neither `Href` nor `Action`, is skipped.

| Field | Effect |
| --- | --- |
| `Label` | Visible item text; an empty label skips the action |
| `Href` | Renders a link; wins when both `Href` and `Action` are set |
| `Action`, `Method` | Renders a small form with a submit button; `Method` defaults to `post` when `Action` is set |
| `Name`, `Value` | Add one hidden field to the action form |
| `Destructive` | Colors the item with the critical tone |
| `Attrs` | Spread on the link or the form, for example to add htmx attributes |

```go
rows[i].Actions = []blocks.DataTableRowAction{
	{Label: "Edit", Href: "/members/" + row.ID + "/edit"},
	{Label: "Archive", Action: "/members/" + row.ID + "/archive", Name: "id", Value: row.ID},
	{Label: "Delete", Action: "/members/" + row.ID + "/delete", Destructive: true},
}
```

Each row has a unique popover id. The trigger uses `commandfor` and
`command="toggle-popover"`, light dismiss closes the menu, and no script is
needed. The actions column has an `Actions` heading and each popover has the
accessible name `Row actions`.

`ui.Table` gained optional fields for this wrapper: `HeadCells` replaces
`Head` with rich header cells, `HeadCellAttrs` adds attributes such as
`aria-sort` to each rich header cell, `CellLabels` adds a `data-label`
attribute to each cell for stacked layouts, and `Empty` renders one full-width
message row when `Rows` is empty. Existing callers are unchanged.

## Dashboard block

`Dashboard` renders the official `dashboard-01` block. It composes `AppShell`,
the shared sidebar markup, `StatCard`, `Chart`, `ui.Tabs`, `DataTable` and
`ui.Table`. The zero `Variant` renders `dashboard-01`. The `Total Visitors`
card uses the shared `Chart` primitive, so pages that render `Dashboard` must
load the Chart.js assets to show the plot.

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
the 68 sample rows show 7 pages. `HiddenColumns` hides the named table columns,
the same way as on `DataTable`.

The table enables its Columns menu and a `SelectionForm` with the stable id
`ui-block-dashboard-table-selection`, method `post`, field `selected` and a
`Save selection` submit button. `SelectionAction` sets the form target (the
table form action from `BaseURL` by default) and `SelectionLabel` changes the
button text. Each row has an Actions menu: the default actions are `Edit` (a
link to `BaseURL` with `edit=<id>`), `Make a copy` and `Delete` (forms that post
`copy=<id>` or `delete=<id>` to the table form action). Set `RowActions` to
replace them; `{id}` in `Href`, `Action` and `Value` is replaced with the row
ID, and an empty, non-nil slice hides the Actions column.

Each task title is a button that opens a right-aligned `ui.Drawer` detail view.
The drawer shows the type, status, target, limit, reviewer and ID and has a
`Close` footer button. Its id comes from the table id and the row id, and only
rows on the current page get a drawer. Below the tabs, an `Add Section` button
with a plus icon sits in the `.ui-block-dashboard-add-section` row; pass
`AddSection` to replace it with your own component, or set `NoAddSection` to
hide it.

At 36rem or narrower, the shared container query stacks each table row into a
labeled card, including the status chips and the target, limit and reviewer
fields. `BaseURL` is the current page url, so range links, sort links, page
links and forms keep the page path and fragment, and `SearchValue` and the
other table fields survive a reload when the server passes them back in. The
demo handler
in `cmd/demo` reads `range`, `q`, `sort`, `dir`, `page`, `per_page` and `hide`
to show this without JavaScript; it puts the current range in `BaseURL` so
table forms keep it, and a `POST /blocks` answers with a `303 See Other`
redirect back to `/blocks` so the row action forms work.

| Field | Effect |
| --- | --- |
| `Variant` | Selects the dashboard block; `Dashboard01` is `dashboard-01` and the zero value renders it |
| `Brand`, `BrandHref` | Sidebar brand name (default `Acme Inc.`) and link (default `#`) |
| `Stats` | Replaces the four summary cards when non-nil |
| `Tasks` | Replaces the 68 sample document rows when non-nil; an empty, non-nil slice shows the empty table state |
| `Chart` | Replaces the area chart when it has labels or series |
| `Range` | Default chart range: `90d`, `30d` or `7d` |
| `SearchValue`, `Sort`, `SortDir`, `Page`, `PageSize` | Table search text, sort column key and direction, page number and page size |
| `HiddenColumns` | Column keys to hide in the table; unknown keys are ignored |
| `RowActions` | Row action menus; `nil` uses Edit, Make a copy and Delete; an empty, non-nil slice hides the Actions column. `{id}` in `Href`, `Action` and `Value` is replaced with the row ID |
| `SelectionAction`, `SelectionLabel` | Target of the table selection form (default: the table form action from `BaseURL`) and its submit button label (default `Save selection`) |
| `AddSection`, `NoAddSection` | Component shown in place of the default `Add Section` button; `NoAddSection` hides it |
| `BaseURL` | Current page url for links, paging and forms |
| `Attrs` | Spread on the shell root |

The official preview uses client state and a data grid library for drag
reorder and the narrow view select. This server-rendered block omits those
parts: it keeps the shared tabs at every width, has no drag handle, and the
`Add Section` action is a plain button with no dialog. The target, limit and
reviewer fields are ordinary form controls without a save endpoint. The chart
shows a hover tooltip, and its hidden data table carries the values. The
official sidebar uses a team switcher and user menu; this block uses the
shared brand mark and user footer without a menu.

## Resource list page block

`ResourceListPage` composes `PageHeader`, a filter bar, `DataTable`, a bulk
action bar and one right-aligned `ui.Drawer` detail view per resource. The
block renders plain HTML, CSS and forms; the small bulk-bar script in `ui.js`
keeps the selected count and visibility in step with the row checkboxes.

```go
@blocks.ResourceListPage(blocks.ResourceListPageProps{
	SearchValue: r.URL.Query().Get("q"),
	StatusValue: r.URL.Query().Get("status"),
	TypeValue:   r.URL.Query().Get("type"),
	BaseURL:     "/resources",
	ParamPrefix: "rl_",
	BulkAction:  "/resources/bulk",
	Items:       resources,
})
```

The page header shows `Resources` and a short description by default, with
`Export` and `New resource` buttons on the end; set `Title`, `Description` and
`HeaderActions` to replace them. A nil `HeaderActions` slice uses the defaults
and an empty, non-nil slice hides the actions.

The filter bar is a normal GET form. The search field, status select and type
select submit under `SearchName`, `StatusName` and `TypeName` (defaults `q`,
`status` and `type`). The block filters `Items` with a case-insensitive search
across ID, name, description, status, type, owner and updated date, and exact
status and type matches. A nil `StatusOptions` or `TypeOptions` slice derives
the options from the resources in order; the selects always start with `All
statuses` and `All types`. When a filter is active, a `Clear` link removes the
filter values and resets the page while keeping other query parameters. The
filter form keeps the current table sort, direction, page size and hidden
columns as hidden fields.

The `DataTable` has Name, Status, Type, Owner and Updated columns. Name, Status,
Type, Owner and Updated sort with the existing table links; `Sort`, `SortDir`,
`Page`, `PageSize`, `HiddenColumns`, `BaseURL` and `ParamPrefix` set its state.
The search form is off because the filter bar owns the search field. Column
visibility is on. The block sorts the filtered resources before it builds the
rows, and the table id is derived from `ParamPrefix` only, so it stays the same
across filter changes and htmx table swaps.

Each row has a selection checkbox tied to a `DataTableSelectionForm` with the
stable id `<table-id>-selection`, method `post` by default and shared field
`SelectionName` (default `selected`). The bulk action bar sits between the
filter bar and the table. It starts hidden, shows `N selected`, and holds the
bulk action buttons plus `Clear selection`. `BulkActions` defaults to `Archive`
(`archive`) and `Delete` (`delete`, critical tone); an empty, non-nil slice
keeps the bar with only `Clear selection`. Each button submits the selection
form through its HTML `form` attribute with `BulkField` (default `bulk_action`)
and the action `Value`; `BulkAction` and `BulkMethod` set the form target and
method (`post` by default). The script updates the count, visibility and button
disabled state on change and after htmx swaps.

Each resource name is a button that opens a right-aligned `ui.Drawer` titled
with the resource name. The drawer shows the description, Status, Type, Owner,
Updated, ID and every `Details` label and value, with a `Close` footer button.
Escape closes it and returns focus to the name button. The drawer id is derived
from the table id and resource ID, so it stays stable when the table swaps.
A nil `Items` slice uses eight sample resources; an empty, non-nil slice shows
`No resources found.` and no drawers.

| Field | Effect |
| --- | --- |
| `Title`, `Description`, `HeaderActions` | Page header text and actions; `HeaderActions` defaults to Export and New resource |
| `Items` | Resources to show; `nil` uses the sample resources; `ResourceItem` holds ID, Name, Description, Status, Type, Owner, Updated, Details and Selected |
| `SearchValue`, `StatusValue`, `TypeValue` | Current filter values and the values used to filter `Items` |
| `StatusOptions`, `TypeOptions` | Filter option labels; `nil` derives unique values from `Items` |
| `SearchName`, `StatusName`, `TypeName` | Filter query parameter names; defaults `q`, `status` and `type` |
| `SearchPlaceholder` | Search field placeholder; defaults `Search resources...` |
| `Sort`, `SortDir`, `Page`, `PageSize`, `HiddenColumns` | DataTable state; sort keys are Name, Status, Type, Owner and Updated |
| `BaseURL`, `ParamPrefix` | Current page URL and table query prefix |
| `BulkField`, `BulkAction`, `BulkMethod`, `SelectionName` | Bulk form field name (`bulk_action`), target, method (`post`) and checkbox field name (`selected`) |
| `BulkActions` | Bulk bar buttons; `nil` uses Archive and Delete; an empty slice hides the buttons |
| `Attrs` | Spread on the block root |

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

The `blocks` package tests check rendered markup, the navbar variants and
options, navbar mobile drawer trigger and target, default and custom links,
actions and theme toggles, navbar breadcrumb rendering and optional dropdown
menus with unique popover ids, the resource list page default layout, filters,
sorting, paging, custom options, bulk bar state and targets, detail drawer
triggers and content, stable table and drawer ids, empty state and overrides,
every login, signup and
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
pairing, error and field linking, the chart variants, stacked and horizontal
bars, negative values on area, line, stacked and horizontal charts with a zero
baseline, tick formatting, percent ticks, legend positions,
per-point and area patterns, pattern captions, loading, empty, error and
htmx-swapped states with retry, axes and visually hidden data table, the no-JavaScript data table fallback, the data table search, sorting links, page
slicing, selection, the selection form and its defaults, column visibility
links, hide state, pagination and fallbacks, row action links and forms, unique popover
ids, menu styles, pagination, page reset, empty state, query prefix, request
state parsing, BaseURL building, server-side paging with a total count, and
stacked cell labels and container rules, the dashboard variant, default
layout, data labels, range links, chart ranges, table state, filters,
sorting, paging, column visibility, row actions, selection form, row detail
drawers, Add Section and overrides, the CSS class contract (parity, one
`@layer ui` block, no raw CSS colors) and the no-Tailwind guard. The root
package tests check that `blocks.css` is embedded, that `Links` emits it after
`ui.css`, omits it or overrides it, and that `Links` emits the Chart.js scripts
only with `Charts: true`. They also check `DropdownMenu` checkbox, radio and
submenu markup, field `Error` messages and `Badge` position classes. Tests in
the `blocks` package compile every Go and templ example in `docs/blocks.md`
and `README.md` against the current API.

```sh
go tool templ generate
go vet ./...
go test ./...
git diff --check
```

The browser tests in `tests/browser` use Playwright and Chromium. They start a
small Go fixture that serves real blocks and the real `/blocks` demo. The
fixture swaps the DataTable, the sidebar icon rail, popover, dropdown, dialog,
file tree and calendar, the AppShell mobile drawer, tabs, the theme toggle and
a dropdown with checkbox, radio and submenu items with htmx 4. The tests check
that:

- sorting, paging, rows per page, search and column visibility swap only the
  table without a page reload, update the URL, keep focus, and set `aria-sort`;
- the table controls still work as normal links and forms when htmx is not
  loaded, and the forms swap only the table with an empty `BaseURL`;
- the dashboard and standalone tables on the real `/blocks` demo swap only
  their table, keep the scroll position, push history, and restore the previous
  state with the back button;
- the dashboard Columns menu hides a column through htmx, row actions open
  with Edit, Make a copy and Delete, the selection form ties the row
  checkboxes, the Add Section button shows, and a task title opens its detail
  drawer and returns focus on Escape;
- the DropdownMenu demo on `/blocks` opens with checkbox items, radio groups and
  nested submenus, moves through them with the arrow keys, closes each submenu
  with ArrowLeft, closes the menu with Escape, and returns focus to its
  trigger;
- the rail keeps its collapsed state, the column menu and row actions open next
  to their trigger, and popovers and dropdowns stay next to their trigger and
  inside the viewport, including when a swap above moves the trigger;
- the dialog, mobile drawer, file tree, calendar, tabs and theme toggle work
  and keep focus after swaps;
- dropdown checkbox and radio items keep their roles and `aria-checked` states,
  a submenu opens beside its trigger with ArrowRight or Enter, closes with
  ArrowLeft or Escape, keeps the parent menu open and inside the viewport, and
  choosing an item closes the menu and returns focus;
- the Navbar mobile menu opens its drawer at a narrow width, contains the
  links, actions, account dropdown, breadcrumb trail and theme toggle, closes
  the dropdown before the drawer on Escape, returns focus to each menu trigger,
  and shows the links, breadcrumb trail and account menu in the bar at a wide
  width;
- the Resource List Page filters through the filter bar, shows the Clear link
  and keeps values, updates the bulk bar count on selection and clears it on
  Clear selection, opens a detail drawer from a resource name and returns
  focus on Escape;
- the narrow layout stacks table rows into labeled cards and opens the mobile
  drawer, and a popover stays inside the viewport in dark mode;
- the `/blocks` demo passes axe-core WCAG 2.2 A and AA checks in light and dark
  themes at wide and narrow widths, and so do the fixture pages;
- block controls from the navbar, resource list, dashboard, data table, auth
  blocks and sidebar show a visible focus indicator on keyboard focus;
- Calendar month buttons, day selection and arrow, Home, End and Page keys
  work, DatePicker opens its Calendar in a popover, selects a day, updates its
  hidden input and returns focus, and ContextMenu opens at the pointer or from
  Shift+F10, moves with the arrow keys, closes on Tab or a modified item click,
  closes other open menus, returns focus, and supports a `tabindex` override;
  the open DatePicker and ContextMenu panels also pass axe checks in both
  themes;
- light and dark screenshots of the navbar, resource list, dashboard, sidebar,
  login, chart and data table sections match the committed baselines at wide
  and narrow widths.

The fixture embeds a local copy of htmx 4.0.0 and serves it itself. For the
demo, the tests serve that copy in place of the CDN htmx script and stub the
CDN Alpine script. All other requests outside the test servers are blocked, so
the tests need no network access. axe-core is a test-only dependency. CI runs
the browser tests in the `mcr.microsoft.com/playwright:v1.62.1-noble` container
on Linux, so the browser, fonts and Linux screenshots match the CI run.

```sh
cd tests/browser
npm ci
npx playwright install chromium
npm test
```

Screen baselines live in `tests/browser/htmx-swap.test.mjs-snapshots/`, with a
`-win32` and a `-linux` file for each shot. After an intended visual change, run
`npx playwright test --update-snapshots` on Windows. For the Linux files, run
the same command in the Playwright container with Go on the path.

The browser tests need Node 20 or later.

Set `PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH` to use an installed Chromium binary
instead of the Playwright browser download.

Run `go run ./cmd/demo` and open `/blocks` to check the primitives, the Resource
List Page, the Navbar variants, all auth
variants, `sidebar-01` to `sidebar-16` and `dashboard-01` in light and dark
themes and at a narrow viewport. Use the Navbar Menu button to open the mobile
menu drawer and the mobile navigation trigger to open the
sidebar drawer,
the rail toggle to collapse `sidebar-07` or `sidebar-09`, a `sidebar-06` submenu
trigger to open its dropdown, the
`Page actions` button to open the `sidebar-10` popover, the `Open settings`
button to open the `sidebar-13` dialog, and the header trigger at the end of
the header to open the `sidebar-14` drawer. In the Resource List Page, use the
filter bar to search or filter by status and type, select rows to show the bulk
bar, clear the selection and open a resource name to check the detail drawer.
In `dashboard-01`, use the range
links to change the chart, a column heading to sort, the search form to filter,
the rows-per-page form to resize pages and the page links to move through the
table. Below the blocks, the Chart section shows area, line, bar, stacked
horizontal, negative, percent and patterned charts plus loading, htmx-swapped
and empty states, and the
DataTable section shows a working table with the `t_` query prefix, a
selection form that submits checked rows, a Columns menu and row action menus.
In the DropdownMenu section, open `View options` to check the checkbox items,
radio groups and the nested `Share` submenu.
The demo handler reads the table state with `DataTableStateFromRequest` and
builds its BaseURL with `DataTableBaseURL` before adding `#blocks-table`.

## Current scope

Phase 0 includes the assets, primitives, `/blocks` demo route, tests and this
guide. Phase 1 adds the `login-01` to `login-05` and `signup-01` to
`signup-05` variants, their demos and tests. Phase 2 adds the `AppShell` and
`Sidebar` primitives and the `sidebar-01` to `sidebar-16` variants, with demos
and tests. Phase 3 adds the `Chart` and `DataTable` primitives and the
`Dashboard` block for `dashboard-01`, with demos, tests and this guide. The
Navbar block adds simple, centered and action-bar variants with an optional
breadcrumb trail and actions dropdown, with a demo and tests. The
Resource List Page block adds a page header, filter bar, `DataTable`, bulk
action bar and detail drawers, with a demo and tests. All
registry blocks other than the `preview` entries are now converted.

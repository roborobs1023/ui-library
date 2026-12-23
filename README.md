# ui-library

Server-rendered UI components for Go web interfaces, written with
[templ](https://templ.guide) and styled by
[Open Props UI](https://open-props-ui.netlify.app/) (OPUI) on top of
[Open Props](https://open-props.style/) custom properties.

- **Plain HTML out.** Every component renders the markup and `ui-*` classes OPUI
  documents, so the output is inspectable, cacheable and works without
  JavaScript.
- **No CSS build step.** The OPUI bundle is vendored and served as-is; add your
  own rules in a later cascade layer.
- **htmx 4 and Alpine.js are optional.** Every component accepts
  `Attrs templ.Attributes`, spread last, so `hx-*`, `x-*`, `@click`, `:class`
  and `data-*` pass straight through.
- **Importable.** One Go dependency (`github.com/a-h/templ`), generated code
  committed, `net/http` only.

```
Go 1.27+ · templ v0.3.1118 · Open Props UI 5.4.3 · Alpine 3.17.5 · htmx 4.0.0
```

## Install

```sh
go get github.com/roborobs1023/ui-library
```

Importing projects need only the Go toolchain: the `*_templ.go` files are
committed. To change a `.templ` file you need the templ CLI, which this module
pins through the Go 1.24+ `tool` directive:

```sh
go tool templ generate
```

The module path is `github.com/roborobs1023/ui-library` and the package name is
`ui`. If you fork or rename it, update `go.mod` and the import in
`cmd/demo` and `examples/standalone`.

## Quickstart

```go
package main

import (
	"log"
	"net/http"

	"github.com/a-h/templ"
	ui "github.com/roborobs1023/ui-library"
)

func main() {
	mux := http.NewServeMux()

	// Serve opui.css, ui.css, blocks.css and ui.js from the binary.
	mux.Handle("GET /ui/", http.StripPrefix("/ui/", ui.Handler()))

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		page := ui.Document(ui.DocumentProps{
			Lang:  "en",
			Title: "Hello",
			Head:  ui.Alpine(ui.AlpineOptions{}), // optional
		})
		body := ui.Card(ui.CardProps{
			Overline: "ui-library",
			Title:    "It renders",
			Variant:  ui.VariantElevated,
		},
			ui.Paragraph(ui.ParagraphProps{Text: "Server-rendered HTML, OPUI classes."}),
			ui.Button(ui.ButtonProps{Label: "Save", Variant: ui.VariantFilled}),
		)

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		// Document reads its children from the context; in a .templ file the
		// children follow the call in braces instead.
		if err := page.Render(templ.WithChildren(r.Context(), body), w); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	log.Fatal(http.ListenAndServe("127.0.0.1:8080", mux))
}
```

`ui.Document` emits the doctype, `<head>`, asset links and the OPUI-required
`color-scheme` meta. If you render inside your own layout, call
`@ui.Links(ui.AssetOptions{})` in your `<head>` instead.

## Assets

| Function                      | Purpose                                                      |
| ----------------------------- | ------------------------------------------------------------ |
| `ui.Handler()`                | `http.Handler` serving the embedded CSS and JS                |
| `ui.Assets()`                 | `fs.FS` with the same files, for your own router or a CDN     |
| `ui.Links(opts)`              | `<link>` and `<script>` tags                                  |
| `ui.AssetOptions`             | `Path`, URL overrides, `NoOPUI` / `NoCSS` / `NoBlocksCSS` / `NoJS`, and `Charts` |

`Links` emits `opui.css`, `ui.css`, `blocks.css`, and a module script for each
of `opui-checkbox.js`, `opui-toast.js` and `ui.js`. `ui.js` imports the two OPUI
modules, so the script tags name the dependencies without loading them twice.
Set `NoBlocksCSS` to omit the blocks stylesheet, or `BlocksCSSURL` to serve it
from a CDN. `Handler` and `Assets` also include `chart.umd.min.js` and
`chartjs.js` for the `Chart` primitive. Chart.js is opt-in: set `Charts: true`
in `AssetOptions` and `Links` emits `chart.umd.min.js` before `chartjs.js`.
`ChartURL` and `ChartJSURL` override the two URLs. Without `Charts`, pages
load no Chart.js.

`Links` defaults to the `/ui/` prefix, matching the `http.StripPrefix` above.
If you mount the handler somewhere else, set `Path` to match:

```go
ui.AssetOptions{Path: "/static/ui/"}
```

`Handler` serves every asset with `Cache-Control: no-cache` and an `ETag`
computed from the file content. The browser revalidates on each load, so an
upgraded library reaches visitors on a plain reload and an unchanged file costs
a `304 Not Modified`. No version query string or cache clear is needed.

To serve the stylesheets and script from a CDN instead, copy `ui.Assets()` to
your bucket and set `OPUIURL`, `CSSURL`, `BlocksCSSURL` and `JSURL`. Set a
revalidating cache policy on the bucket too, because a CDN does not use
`ui.Handler`.

## Components

| Group       | Components                                                                                                                |
| ----------- | ------------------------------------------------------------------------------------------------------------------------- |
| Actions     | `Button`, `IconButton`, `ButtonGroup`, `ToggleButton`, `ToggleGroup`                                                      |
| Containers  | `Card`, `Accordion`, `Collapsible`, `Dialog`, `Drawer`, `DrawerHeader`, `DrawerFooter`, `Tabs`                            |
| Feedback    | `Callout`, `ToastManager`, `Tooltip`, `Progress`, `Spinner`, `Skeleton`                                                   |
| Display     | `Badge`, `Chip`, `Avatar`, `AvatarGroup`, `Divider`, `List`, `ListItem`, `DescriptionList`, `DescriptionItem`, `Table`    |
| Navigation  | `Breadcrumb`, `Pagination`                                                                                                |
| Overlays    | `Popover`, `DropdownMenu`, `ContextMenu`                                                                                 |
| Positioning | `Anchor`                                                                                                                  |
| Typography  | `Heading`, `Paragraph`, `Overline`, `Caption`, `HGroup`, `Blockquote`, `CodeBlock`, `RichText`, `Text`, `Kbd`             |
| Forms       | `Form`, `Fieldset`, `FieldGroup`, `TextField`, `Textarea`, `DatePicker`, `Calendar`, `Select`, `SelectMenu`, `Combobox`, `Checkbox`, `Radio`, `Switch`, `Range` |
| Layout      | `Document`, `Links`, `ScrollArea`, `Resizable`                                                                            |
| Theming     | `ThemeToggle`                                                                                                             |

Every component takes a props struct, containers take trailing children, and
every props struct ends with `Attrs`:

```go
@ui.Card(ui.CardProps{Title: "Deploy", Variant: ui.VariantOutlined, Actions: cardActions()}) {
	@ui.TextField(ui.TextFieldProps{Label: "Name", Name: "name", Value: v})
}
```

Typed enums map to OPUI modifiers and are documented per component:
`Variant`, `Color`, `Size`, `Layout`, `Border`, `DrawerSide`. An empty value
renders no modifier, which leaves OPUI's default. `Badge` takes `Position`:
`BadgeTopEnd` (the default, no class), `BadgeTopStart` (`ui-start-start`),
`BadgeBottomEnd` (`ui-end-end`) or `BadgeBottomStart` (`ui-end-start`). These
are OPUI's anchor classes for badges placed on an avatar or another anchored
element.

`Drawer` opens from an edge and is a native `<dialog>`: open it with
`ui.DialogOpen(id)` and close it with `ui.DialogClose(id)`, like a dialog.
`Tooltip` and a `Hover` `Anchor` link the trigger to the floating element by
id, so set `ID` and spread `ui.AnchorTrigger(ID)` on the trigger's `Attrs`.
`AnchorTrigger` also sets `aria-describedby` on the trigger, and `Tooltip`
renders its hint with `role="tooltip"`. `ui.WithTooltip` does both in one
call: it puts `AnchorTrigger(ID)` in the props you pass and returns the
`Tooltip`. `WithTooltip` and `WithTooltipChildren` combine a caller
`aria-describedby` with the tooltip id instead of replacing it; other caller
attributes win. When you spread `AnchorTrigger` by hand, include both ids if
you also set `aria-describedby`. Components that render children use
`ui.WithTooltipChildren`, so the children land inside the trigger:

```go
@ui.WithTooltip("tip-save", "Saves the draft",
	ui.ButtonProps{Label: "Save"})

@ui.WithTooltipChildren("tip-save", "Saves the draft", ui.ButtonProps{},
	ui.Text("Save"))
```

Use `ui.WithTooltipProps` or `ui.WithTooltipChildrenProps` for custom content,
an arrow, an explicit `Position` or timing. They take the trigger props and a
`ui.TooltipProps`; the helper sets `ID` and `Trigger`, and `Content`, `Text`,
`Arrow`, `Position`, `OpenDelay` and `CloseDelay` configure the hint:

```go
@ui.WithTooltipProps("tip-save", ui.TooltipProps{
	Content:  saveHint(),
	Arrow:    true,
	Position: "inline-start",
}, ui.ButtonProps{Label: "Save", Variant: ui.VariantFilled})
```

`OpenDelay` and `CloseDelay` take CSS time values such as `"250ms"` or `"1s"`.
An empty value uses the browser default for native interest invokers; the CSS
fallback uses `0.5s` to open and close. Tooltip motion follows OPUI's `--motion`
token: `prefers-reduced-motion: reduce`, `--motion: 0` and `.ui-motion-off` turn
the fade and delays off, and `.ui-motion-on` turns them back on.

Disabled `Button` and `IconButton` triggers keep `disabled`. The one-call
helpers wrap them in a focusable span with `tabindex="0"` and
`aria-describedby`, so the tooltip opens on hover and on keyboard or tap
focus. For a manual `Tooltip`, set `DisabledTrigger: true`. Keep important
reasons in visible text too.

A hint opens on hover and focus. A click keeps it open until you click the
trigger again or press Escape; Escape dismisses it without moving the pointer
or focus, and it stays hidden until hover and focus leave. These behaviors
follow WCAG 1.4.13.

In browsers without interest invokers, the CSS fallback shows hints on hover
only when the device can hover. Focus also shows the hint, so keyboard focus
opens it, and on a touch screen a tap that gives the trigger focus opens it
until focus moves away. The hint stays visible while the pointer moves onto
it. The fallback also follows an explicit `Position`: a single-tile value such
as `block-end`, `inline-start` or `top left` places the hint on that side of
the trigger. Other values keep the default above the trigger.

Every props struct in the library appears once in this table. Root is the
element that receives `Attrs` in the generated templates. Every other props
type, and children passed to a props type that renders none, fail to compile.

| Props | `Attrs` on root | Root element | `WithTooltip` |
| --- | --- | --- | --- |
| `ButtonProps` | yes | `<button>` | accepted; children too; disabled triggers get a focusable wrapper |
| `IconButtonProps` | yes | `<button>` | accepted; disabled triggers get a focusable wrapper |
| `ChipProps` | yes | `<a>` with `Href`, else `<div>` | accepted only with `Href`; otherwise a plain chip |
| `ToggleButtonProps`, `TextFieldProps`, `TextareaProps`, `SelectProps`, `SelectMenuProps`, `CheckboxProps`, `RadioProps`, `SwitchProps`, `RangeProps` | yes | `<label>` (`CheckboxProps` and `SwitchProps` also have `InputAttrs`) | excluded; no hint on hover or focus |
| `ButtonGroupProps`, `ToggleGroupProps`, `CardProps`, `CalloutProps`, `BadgeProps`, `AvatarProps`, `AvatarGroupProps`, `FieldGroupProps`, `TabsProps`, `ProgressProps`, `DrawerHeaderProps`, `ThemeToggleProps`, `SkeletonProps` | yes | `<div>` | excluded; no hint on hover |
| `ComboboxProps`, `ScrollAreaProps`, `ResizableProps`, `CalendarProps`, `DatePickerProps`, `ContextMenuProps` | yes | `<div>` | excluded; no hint on hover |
| `ToastManagerProps` | yes, on the manager div | `<div>` | excluded; no hint on hover; its `<template>` sits beside this div |
| `SpinnerProps`, `AnchorProps`, `TooltipProps`, `PopoverProps`, `DropdownMenuProps` | yes | `<span>` | excluded; no hint on hover |
| `BreadcrumbProps`, `PaginationProps` | yes | `<nav>` | excluded; no `interestForElement` |
| `KbdProps` | yes | `<kbd>` | excluded; no `interestForElement` |
| `BreadcrumbItem`, `PaginationItem`, `DropdownMenuItem` | yes | `<a>`, `<span>` or `<button>` | excluded; item attributes only |
| `ResizablePanel` | yes | `<div>` | excluded; item attributes only |
| `AccordionProps`, `CollapsibleProps` | yes | `<details>` | excluded; its `<summary>` showed no hint on hover |
| `DialogProps`, `DrawerProps` | yes | `<dialog>` | excluded; no `interestForElement` |
| `TableProps` | yes | `<table>` | excluded; no `interestForElement` |
| `ListProps` | yes | `<ul>` | excluded; no `interestForElement` |
| `ListItemProps` | yes | `<li>` | excluded; no `interestForElement` |
| `DescriptionListProps` | yes | `<dl>` | excluded; no `interestForElement` |
| `HeadingProps` | yes | `<h1>`–`<h6>` | excluded; no `interestForElement` |
| `ParagraphProps` | yes | `<p>` | excluded; no `interestForElement` |
| `DividerProps` | yes | `<hr>` | excluded; no `interestForElement` |
| `FormProps` | yes | `<form>` | excluded; no `interestForElement` |
| `FieldsetProps` | yes | `<fieldset>` | excluded; no `interestForElement` |
| `DocumentProps` | no, it has `HTMLAttrs` and `BodyAttrs` | `<html>` | excluded; no `Attrs` |
| `MetadataProps` | no | `<meta>` | excluded; no `Attrs` |
| `AlpineOptions` | no | `<style>` | excluded; options for `Alpine`, which also writes `<script>` tags |
| `AssetOptions` | no | `<link>` | excluded; options for `Links`, which also writes `<script>` tags |
| `SelectOption`, `TabItem`, `ToastOptions`, `ComboboxOption` | no | none | excluded; values for other props |

Two excluded components look like buttons. `ToggleButton` renders a `<label>`
around a radio or checkbox input, so it follows the label rule. `ButtonGroup`
renders a `<div role="group">`, so it follows the div rule; put the tooltip on
the buttons inside it. In the browser, the rendered `ToggleButton` and
`ButtonGroup` elements themselves had no `interestForElement`, and their hints
stayed shut, while a rendered `Chip` link and `Button` did have it.

Chromium 156, with a real pointer: a button and an `<a href>` with `interestfor`
opened their hint; an `<a>` without href, a div, a span, a label, an input and
a `summary` did not, even when focused. `interestForElement` existed only on
`button`, `a`, `a[href]` and `area`; it was absent on `details`, `dialog`,
`table`, `ul`, `li`, `dl`, `h1`, `p`, `hr`, `form`, `fieldset`, `template`,
`select`, `textarea`, `output`, `progress` and `section`.

`SelectMenu` is OPUI's customisable select and falls back to a native select
in browsers without support; `Select` stays the classic native select.

`TextField`, `Textarea`, `Select`, `SelectMenu`, `Checkbox`, `Radio`, `Switch`,
`Range`, `DatePicker` and `Fieldset` take `Error`. A non-empty string shows a
critical message under the control with class `ui-field-error`, and the control
gets `aria-invalid="true"` and `aria-describedby`. The message id is the field
`ID` plus `-error` (or a generated id when `ID` is empty); caller
`aria-describedby` values are kept. `DatePicker` puts the attributes on its
trigger button:

```go
@ui.TextField(ui.TextFieldProps{ID: "email", Label: "Email", Name: "email", Error: "Enter a valid email."})
```

An explicit `Position` on `Tooltip` or `Anchor` is kept exactly: OPUI's
automatic flip is off, so the placement cannot silently change. Leave
`Position` empty to keep OPUI's default area and its flip fallbacks.

## Navigation, loading and overlays

`Breadcrumb` renders a `<nav aria-label="Breadcrumb">` with an ordered list.
Each `BreadcrumbItem` with `Href` is a link unless `Current` is set. Other
items render as a page label; items with `Current` set and the last item get
`aria-current="page"`. Set `Ellipsis` for a hidden overflow marker, `Icon` for
a leading icon and `Attrs` for attributes on the link or label. `Label` and
`Separator` override the nav name and the default `/` separator:

```go
@ui.Breadcrumb(ui.BreadcrumbProps{
	Items: []ui.BreadcrumbItem{
		{Label: "Home", Href: "/"},
		{Ellipsis: true},
		{Label: "Projects", Href: "/projects"},
		{Label: "Settings"},
	},
})
```

`Pagination` renders a `<nav aria-label="Pagination">` with a list of
`PaginationItem` values. An item with `Href` is a link; without `Href` it is a
button. `Current` renders a span with `aria-current="page"`, `Disabled` a span
with `aria-disabled="true"`, and `PaginationEllipsis` a hidden overflow
marker. `PaginationPrevious` and `PaginationNext` add a chevron and default the
label to "Previous" and "Next":

```go
@ui.Pagination(ui.PaginationProps{
	Items: []ui.PaginationItem{
		{Kind: ui.PaginationPrevious, Href: "/items?page=1", Disabled: true},
		{Label: "1", Href: "/items?page=1"},
		{Label: "2", Current: true},
		{Kind: ui.PaginationEllipsis},
		{Label: "5", Href: "/items?page=5"},
		{Kind: ui.PaginationNext, Href: "/items?page=3"},
	},
})
```

`Kbd` wraps a key name in OPUI's `ui-kbd` class. Use `Text` or pass children:

```go
@ui.Kbd(ui.KbdProps{Text: "Ctrl"})
@ui.Kbd(ui.KbdProps{Text: "K"})
```

`Skeleton` renders an `aria-hidden` loading placeholder with the `ui-skeleton`
class. Set `Circle` for a round placeholder, and set the size with `Attrs` or
application CSS. The pulse turns off under `prefers-reduced-motion: reduce` and
when `--motion: 0`:

```go
@ui.Skeleton(ui.SkeletonProps{Attrs: ui.Attrs("style", "inline-size: 12rem; block-size: 1rem")})
@ui.Skeleton(ui.SkeletonProps{Circle: true})
```

`Popover` is a click-triggered panel built on the native `popover` attribute
and invoker commands. `ID` is required: put `ui.PopoverTrigger(ID)` on the
trigger's `Attrs` and pass the panel content as children. `Label` sets
`aria-label`, `Role` defaults to `dialog`, and `AlignEnd` aligns the panel to
the trigger's inline end. Use `ui.PopoverClose(ID)` on a button inside the
panel:

```go
@ui.Popover(ui.PopoverProps{
	ID:      "share-page",
	Label:   "Share options",
	Trigger: ui.Button(ui.ButtonProps{Label: "Share", Attrs: ui.PopoverTrigger("share-page")}),
}) {
	@ui.Paragraph(ui.ParagraphProps{Text: "Anyone with the link can view this page."})
	@ui.Button(ui.ButtonProps{Label: "Close", Attrs: ui.PopoverClose("share-page")})
}
```

`DropdownMenu` is a `role="menu"` panel opened by a button using the same
native popover API. Put `ui.DropdownMenuTrigger(ID)` on the trigger's `Attrs`.
Each `DropdownMenuItem` is a link with `Href`, a button without `Href`, or a
disabled span; `Separator` renders a rule, and `Icon`, `Shortcut` and `Danger`
style an entry. `Label` defaults to "Menu" and `AlignEnd` aligns the menu to
the trigger's inline end. Set `Checkbox` for a `menuitemcheckbox` item and
`Checked` for its `aria-checked` state. Set `Radio` for a `menuitemradio` item;
consecutive `Radio` items with the same `Group` value share a `role="group"`
named by the group. Checkbox and radio items ignore `Href`. Set `Submenu` to
open a nested menu beside an item; the item gets a chevron and
`aria-haspopup="menu"`. `Disabled` wins over `Submenu`, and a checkbox or radio
item wins over `Submenu`: one item is either checkable or a submenu trigger.

```go
@ui.DropdownMenu(ui.DropdownMenuProps{
	ID:      "row-actions",
	Label:   "Row actions",
	Trigger: ui.Button(ui.ButtonProps{Label: "Actions", Attrs: ui.DropdownMenuTrigger("row-actions")}),
	Items: []ui.DropdownMenuItem{
		{Label: "Show grid", Checkbox: true, Checked: true},
		{Label: "Edit", Href: "/edit"},
		{Label: "Share", Submenu: []ui.DropdownMenuItem{
			{Label: "Copy link"},
			{Label: "Email link"},
		}},
		{Separator: true},
		{Label: "Sort by", Group: "Sort", Radio: true, Checked: true},
		{Label: "Name", Group: "Sort", Radio: true},
		{Label: "Delete", Danger: true},
	},
})
```

`ui.js` positions `Popover` and `DropdownMenu` panels inside the viewport below
their trigger (or above it when space is short), keeps the trigger's
`aria-expanded` in step, and repositions an open panel after an htmx swap. A
submenu opens beside its trigger when there is space, or on the other side when
the viewport edge is close. `DropdownMenu` adds ArrowUp, ArrowDown, Home and
End navigation over enabled items, checkbox items, radio items and submenu
triggers, skips disabled items, and closes after an item is chosen. ArrowRight
opens a submenu and focuses its first item; ArrowLeft or Escape closes the
submenu and returns focus to its trigger while the parent menu stays open.
Choosing an item closes the whole menu and returns focus to the main trigger.
Escape or a close button on the main menu returns focus to the main trigger.
Without JavaScript, the native popover still opens and a submenu trigger opens
its panel; CSS anchor positioning places the panel where the browser supports
it.

## Calendar, DatePicker and ContextMenu

`Calendar` renders a month grid for `Month` (`"YYYY-MM"`), or the month of
`Selected`, or the current month. `Selected` is `"YYYY-MM-DD"`; `Today` marks
a day with `aria-current="date"` and defaults to the current date. `WeekStart`
sets the first column (the zero value is Sunday), `Name` adds a hidden input
with the selected date, `Label` names the group and `Attrs` is spread on the
root `<div>`. With `ui.js`, the previous and next buttons change the month,
a day click selects a date, and ArrowLeft, ArrowRight, ArrowUp, ArrowDown,
Home, End, PageUp and PageDown move focus across days and months. Each
selection dispatches a bubbling `ui:calendar:select` event on the calendar.
When `Name` is set, a selection also dispatches `input` and `change` events on
the hidden input:

```go
@ui.Calendar(ui.CalendarProps{
	ID:       "due-date",
	Label:    "Due date",
	Month:    "2026-12",
	Selected: "2026-12-18",
	Name:     "due",
})
```

`DatePicker` is a date field that opens a `Calendar` in a native popover.
`Value` is `"YYYY-MM-DD"`; an empty or invalid value shows `Placeholder`
("Pick a date"). `Name` and `Value` drive a hidden input, and `InputAttrs` is
spread on that input. `Invalid` sets `aria-invalid` on the trigger, and
`Disabled` disables the trigger and hidden input. Browsers do not validate
hidden inputs, so validate the date on the server or in form code. With
`ui.js`, opening the panel focuses the selected day (or today), choosing a day
updates the hidden input and trigger text, closes the panel and returns focus
to the trigger. Choosing a day fires `input` and `change` on the hidden input
and a bubbling `ui:datepicker:change` event on the root. Escape closes the
panel and returns focus without changing the value. `Attrs` is spread on the
root `<div>`:

```go
@ui.DatePicker(ui.DatePickerProps{
	ID:          "start-date",
	Label:       "Start date",
	Name:        "start",
	Value:       "2026-12-18",
	Placeholder: "Pick a date",
})
```

`ContextMenu` wraps an area and opens a `role="menu"` panel at the pointer on
right click. `Items` takes the same `DropdownMenuItem` values as
`DropdownMenu`: `Href` makes a link, `Label` without `Href` a button,
`Separator` a rule, `Disabled`, `Icon`, `Shortcut` and `Danger` style the
entry, and checkbox, radio and submenu items work as in `DropdownMenu`.
  `Label` names the menu ("Context menu") and `ID` names the panel. The
root is focusable through `tabindex="0"`; pass `tabindex` in `Attrs` to change
it. With `ui.js`, Shift+F10 or the ContextMenu key opens the menu next to the
focused element, and opening a menu closes any other open context menu.
ArrowDown, ArrowUp, Home and End move over enabled items. Escape or choosing
an item closes the menu, and focus returns to the element that opened it. Tab
or focus leaving the menu closes it and leaves focus outside the menu. The
panel stays inside the viewport. Without `ui.js` the menu does not open:

```go
@ui.ContextMenu(ui.ContextMenuProps{
	ID:    "row-actions",
	Label: "Row actions",
	Items: []ui.DropdownMenuItem{
		{Label: "Duplicate", Shortcut: "Ctrl+D"},
		{Label: "Archive"},
		{Separator: true},
		{Label: "Delete", Danger: true},
	},
}) {
	@ui.Card(ui.CardProps{Title: "Report", Subtitle: "Right-click for actions."})
}
```

## Disclosure, selection, scrolling and layout

`Collapsible` is a native `<details>` with a styled `<summary>` trigger. It
needs no JavaScript: the browser opens and closes it, and `Open` sets the
initial state. `Summary` is the trigger text; pass the content as children.
`Attrs` is spread on the root `<details>`:

```go
@ui.Collapsible(ui.CollapsibleProps{Summary: "Advanced settings", Open: true}) {
	@ui.Paragraph(ui.ParagraphProps{Text: "These options apply to new projects."})
}
```

`Combobox` is a searchable select backed by a native popover. `Label` is the
accessible name, `Name` and `Selected` drive a hidden input for normal form
submission, and `Options` holds `ComboboxOption` values. `Placeholder` shows
when `Selected` matches no option. `ID` is optional: a unique id is generated
when empty and used for the trigger, panel, search and listbox. `Disabled`
disables the trigger and input; `Required` sets `aria-required` on the trigger.
Browsers do not validate hidden inputs, so validate the value on the server or
in form code. `InputAttrs` is spread on the hidden input and `Attrs` on the
root `<div>`. With `ui.js`, the panel opens near the trigger and stays inside
the viewport, focuses the search field, filters options as you type, skips
disabled options with ArrowUp/ArrowDown, selects with Enter or a click, and
returns focus to the trigger on Escape or selection. A search matching no option
shows `EmptyText`. Without `ui.js`, the native popover can open, but options do
not filter or select:

```go
@ui.Combobox(ui.ComboboxProps{
	ID:        "framework",
	Label:     "Framework",
	Name:      "framework",
	Selected:  "go",
	Options: []ui.ComboboxOption{
		{Value: "go", Label: "Go"},
		{Value: "templ", Label: "templ"},
		{Value: "css", Label: "Open Props UI"},
	},
})
```

`ScrollArea` is a scroll container with thin scrollbars that follow the theme
tokens (`scrollbar-color`, `scrollbar-width` and WebKit scrollbar rules). It is
focusable with `tabindex="0"`, so keyboard users can scroll it with the arrow
and Page keys. `Label` adds `role="region"` and its accessible name;
`Horizontal` limits scrolling to the inline axis. Size it with `Attrs` or
application CSS; it needs no JavaScript:

```go
@ui.ScrollArea(ui.ScrollAreaProps{Label: "Recent activity", Attrs: ui.Attrs("style", "block-size: 12rem")}) {
	@activityList()
}
```

`Resizable` lays out `ResizablePanel` values in a horizontal row, or a column
with `Vertical`. Adjacent panels have a focusable `role="separator"` handle.
Each panel has `Content`, an initial `Size` share, and optional `MinSize` and
`MaxSize` percentages. `Size` values are normalized to 100%; a zero `Size`
shares the remaining space equally. With `ui.js`, drag a handle with a pointer
or focus it and use ArrowUp/ArrowDown (vertical) or ArrowLeft/ArrowRight
(horizontal) to move it by 2%, hold Shift for 10%, and use Home/End for the
limits. `aria-valuenow` reports the separator position as a percentage of the
group. Without `ui.js`, panels render at their initial sizes, but the handles do
not move. `Attrs` is spread on the root `<div>` and each panel has its own
`Attrs`:

```go
@ui.Resizable(ui.ResizableProps{
	Attrs: ui.Attrs("style", "block-size: 16rem"),
	Panels: []ui.ResizablePanel{
		{Size: 30, MinSize: 20, Content: ui.Text("Sidebar")},
		{Size: 70, MinSize: 30, Content: ui.Text("Editor")},
	},
})
```

## Blocks

The separate `blocks` package builds larger page compositions on top of the
components. It ships the shared primitives `AuthLayout`, `AuthCard`,
`AppShell`, `PageHeader`, `StatCard`, `EmptyState`, `Chart` and `DataTable`,
plus `Login`, `Signup`, `Sidebar` and `Dashboard` with variants for the
official `login-01` to `login-05`, `signup-01` to `signup-05`, `sidebar-01` to
`sidebar-16` and `dashboard-01` blocks, `Navbar` with simple, centered and
action-bar variants, a mobile drawer menu, an optional `Breadcrumb` trail and
an optional `DropdownMenu` actions menu, and `ResourceListPage` with a
page header, filter bar, data table, bulk action bar and detail drawers.
`Dashboard` has table column visibility, row actions, a selection form, row
detail drawers and an `Add Section` slot. Blocks use native CSS in `blocks.css`,
with `ui-block-*` classes and OPUI tokens instead of Tailwind utilities.
`Chart` draws with the vendored Chart.js build, so pages that render charts
must load `chart.umd.min.js` and `chartjs.js` from the library assets: set
`Assets: ui.AssetOptions{Charts: true}` in `DocumentProps` or pass
`Charts: true` to `ui.Links`. See [`docs/blocks.md`](docs/blocks.md) for the
variant map, conversion rules, token map and component reference.

## htmx 4

`HX` builds attributes; `Attrs()` feeds any component:

```go
@ui.Button(ui.ButtonProps{
	Label: "Save",
	Variant: ui.VariantFilled,
	Attrs: ui.HXPost("/save").Target("#panel").Swap(ui.SwapInnerMorph).Attrs(),
})
```

- Verbs: `HXGet`, `HXPost`, `HXPut`, `HXPatch`, `HXDelete`, and `HXAction` +
  `Method` for progressive enhancement over a native form action.
- Modifiers: `Target`, `Swap`, `Trigger`, `Select`, `Include`, `Indicator`,
  `Confirm`, `Vals`, `PushURL`, `ReplaceURL`, `Status`.
- `Inherit()` appends `:inherited` to every attribute, because htmx 4 no longer
  inherits implicitly.
- `ui.Swap*` covers `innerHTML`, `outerHTML`, `innerMorph`, `outerMorph`,
  `textContent`, `delete`, `none`, `before`, `after`, `prepend`, `append`.
- `ui.Partial(target, swap, children...)` renders `<hx-partial>` to update
  several targets from one response.
- `ui.HTMX("")` (or a URL) renders the script tag; `DefaultHTMXURL` is the
  pinned 4.0.0 build.

htmx 4 behaviour that changes how you write handlers:

- **4xx and 5xx responses swap.** Return the error markup you want to show;
  `hx-status:422` narrows it per code (`ui.HXStatus("422", "swap:innerHTML target:#errors")`).
- **Inheritance is explicit.** Put `hx-target` on the element with the request,
  or use `Inherit()`.
- **`hx-delete` no longer includes the enclosing form.** Add
  `Include("closest form")`.
- **Renames:** `hx-disable` (skip processing) is now `hx-ignore`;
  `hx-disabled-elt` is now `hx-disable`. The library emits neither.
- **Events** follow `htmx:phase:action` (`htmx:after:swap`,
  `htmx:config:request`); the bundled script uses the new names.

### `hx-on` and templ

templ classifies `on*` and `hx-on*` as script attributes. Inside `Attrs` a
string value is replaced with a failed-sanitization comment, so write:

```go
Attrs: templ.Attributes{"hx-on:click": templ.JSFuncCall("doThing")},
```

A `templ.ComponentScript` in a spread renders only its **call**: templ emits the
`<script>` block for a script template at its constant use site in a `.templ`
file, not for one held in an `Attrs` map. So inside `Attrs` use
`templ.JSFuncCall` naming a function that already exists on the page; a script
template will not be emitted for you.

Constant attributes in a `.templ` file still accept static JavaScript
(`hx-on:click="alert('hi')"`). Alpine's `@click` / `x-on:click` are **not**
script-classified by templ: they render as written, but templ cannot make their
values safe, so never put untrusted input in them.

Alpine evaluates `@click` **without** binding `this` to the element or to its
reactive data — a called function gets the global object as `this`. Write the
expression against scope names (`count++`), or pass a selector/root into the
function; do not rely on `this`.

## Alpine.js

```go
Head: ui.Alpine(ui.AlpineOptions{Plugins: []string{"morph"}})
```

`AlpineOptions` also takes `Version`, `URL`, `CSP` (the CSP build) and
`NoCloak`. `ui.XData(v)` / `ui.XAttrs(v)` JSON-encode a Go value for `x-data`.

```go
<div { ui.XAttrs(map[string]any{"open": false})... }>
	@ui.Button(ui.ButtonProps{Label: "Toggle", Attrs: xclick("open = !open")})
</div>
```

## Scripts

`ui.js` is one dependency-free ES module, loaded by `Links` (or your own
`<script type="module">`). It:

1. initialises the OPUI toast manager and indeterminate checkboxes (both need
   JavaScript-only DOM APIs), and re-applies indeterminate checkboxes after
   htmx swaps; `ToastManager` renders `#toast-manager` **without** OPUI's
   `popover` attribute, and `ui.css` keeps it displayed: an open popover
   light-dismisses on the next click (hiding queued toasts) and swallows Escape
   before it can close an open dialog;
2. provides an invoker-commands fallback so `commandfor` / `command` triggers
   work in browsers without native support;
3. implements `data-ui-busy`, which sets `aria-busy` on a target while a form
   submits — OPUI renders a spinner for `[aria-busy="true"]`;
4. keeps a `Range`'s `<output>` in step with its input (OPUI has no script for
   it), including ranges swapped in by htmx;
5. handles tooltip click-to-pin and dismissal: a click keeps a hint open, a
   second click or Escape closes it, and it stays hidden until hover and focus
   leave the tooltip;
6. remembers the collapsed state of the block sidebar icon rail across page
   loads and htmx swaps;
7. keeps block sidebar popovers and submenu dropdowns inside the viewport,
   places them next to their trigger when CSS anchor positioning is not
   supported, repositioning after htmx swaps and keeping dropdown
   `aria-expanded` in step;
8. returns focus to a DataTable Columns button after a hide or show link
   swaps the table;
9. positions `Popover` and `DropdownMenu` panels and their submenus inside the
   viewport, keeps trigger `aria-expanded` in step, gives `DropdownMenu`
   arrow-key navigation over items, checkbox items, radio items and submenus
   (ArrowRight opens a submenu, ArrowLeft or Escape closes it), and closes a
   menu after an item is chosen;
10. keeps the block Resource List Page bulk action bar in step with the
    selected row checkboxes, including after htmx swaps;
11. filters and selects `Combobox` options with keyboard support, and resizes
    `Resizable` panels by pointer drag or separator keys, including after htmx
    swaps;
12. renders `Calendar` months with month buttons, selection and arrow-key
    navigation, and keeps `DatePicker` open, selection, hidden value and trigger
    text in step;
13. opens `ContextMenu` at the pointer or from the keyboard, keeps it inside
    the viewport, and returns focus to the element that opened it.

```html
<form data-ui-busy="#results" ...>
```

## Theming

Override Open Props tokens; do not fight the classes:

```css
:where(html) {
	--palette-source: oklch(0.58 0.18 264);
	--palette-hue-rotate-by: 0;
}
```

`opui.css` declares the layer order
`openprops, theme, normalize, components.root, components.extended, utils`.
`ui.css` adds an `ui` layer after those, and `blocks.css` adds block rules to
the same `ui` layer after `ui.css`. Your application's unlayered CSS beats
every layer. Motion follows OPUI: `--motion`, `.ui-motion-off`,
`.ui-motion-on`. `ui.css` also tunes `--primary`, `--primary-light` and
`--primary-contrast` in the `ui` layer so primary text and filled controls
meet WCAG AA contrast in both themes. It patches primary buttons, icon buttons,
button groups, avatars and dark overlines where OPUI hardcodes a text color.

`ThemeToggle` switches OPUI between light and dark. OPUI does this with the
`.ui-light` and `.ui-dark` classes on `<html>`, so the component sets one of
them and writes the `ui-theme` cookie. Read that cookie on the server to theme
the first paint, before any JavaScript runs:

```go
@ui.Document(ui.DocumentProps{
	HTMLAttrs: templ.Attributes{"class": ui.ThemeClass(ui.ThemeFromCookie(r))},
})
```

With no cookie, `ThemeClass` returns `""` and OPUI follows the operating system
through `color-scheme: light dark`. `ThemeToggle` needs no Alpine.js: it is a
plain checkbox and a small inline script. Without JavaScript the switch renders
and does nothing, and the page still follows the OS. While the visitor has not
chosen a theme, the switch also follows OS changes. The script also binds a
switch that htmx swaps in later.

## Demo and the import example

From the repository root:

```sh
go run ./cmd/demo                        # gallery on http://127.0.0.1:8099
go run ./cmd/demo -addr 127.0.0.1:9123   # same gallery on another address
```

The blocks demo is at `/blocks`. The gallery header links to it.

The demo embeds `assets/` in the binary and serves it at `/ui/`, so there is no
build or copy step; rebuild the binary after changing anything under `assets/`.
The browser revalidates those URLs, so a rebuild is all you need.

The import example is a separate module:

```sh
cd examples/standalone    # separate module, replace ../..
go run .                  # http://127.0.0.1:8100
```

`examples/standalone` is the proof that the library imports from another
module: it uses only the public API and the committed generated code.

## Releases

A push to `main` runs the tag action, which reads commit messages since the last
tag to choose the bump:

- a plain commit gives a patch bump;
- a commit with a `feat:` prefix gives a minor bump;
- a commit with a `BREAKING CHANGE:` footer gives a major bump.

The action then creates the tag and GitHub release.

## Licences

The library is MIT. Vendored and CDN assets and their licences are recorded in
[`assets/VENDOR.md`](assets/VENDOR.md): Open Props UI and Open Props (MIT),
Alpine.js (MIT), htmx (BSD-2-Clause).

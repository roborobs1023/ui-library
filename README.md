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

	ui "github.com/roborobs1023/ui-library"
)

func main() {
	mux := http.NewServeMux()

	// Serve opui.css, ui.css, blocks.css and ui.js from the binary.
	mux.Handle("GET /ui/", http.StripPrefix("/ui/", ui.Handler()))

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		page := ui.Document(
			ui.DocumentProps{
				Lang:  "en",
				Title: "Hello",
				Head:  ui.Alpine(ui.AlpineOptions{}), // optional
			},
			ui.Card(ui.CardProps{
				Overline: "ui-library",
				Title:    "It renders",
				Variant:  ui.VariantElevated,
			},
				ui.Paragraph(ui.ParagraphProps{Text: "Server-rendered HTML, OPUI classes."}),
				ui.Button(ui.ButtonProps{Label: "Save", Variant: ui.VariantFilled}),
			),
		)

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := page.Render(r.Context(), w); err != nil {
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
| `ui.AssetOptions`             | `Path`, URL overrides, `NoOPUI` / `NoCSS` / `NoBlocksCSS` / `NoJS` |

`Links` emits `opui.css`, `ui.css`, `blocks.css`, and a module script for each
of `opui-checkbox.js`, `opui-toast.js` and `ui.js`. `ui.js` imports the two OPUI
modules, so the script tags name the dependencies without loading them twice.
Set `NoBlocksCSS` to omit the blocks stylesheet, or `BlocksCSSURL` to serve it
from a CDN.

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
| Containers  | `Card`, `Accordion`, `Dialog`, `Drawer`, `DrawerHeader`, `DrawerFooter`, `Tabs`                                           |
| Feedback    | `Callout`, `ToastManager`, `Tooltip`, `Progress`, `Spinner`                                                               |
| Display     | `Badge`, `Chip`, `Avatar`, `AvatarGroup`, `Divider`, `List`, `ListItem`, `DescriptionList`, `DescriptionItem`, `Table`    |
| Positioning | `Anchor`                                                                                                                  |
| Typography  | `Heading`, `Paragraph`, `Overline`, `Caption`, `HGroup`, `Blockquote`, `CodeBlock`, `RichText`, `Text`                    |
| Forms       | `Form`, `Fieldset`, `FieldGroup`, `TextField`, `Textarea`, `Select`, `SelectMenu`, `Checkbox`, `Radio`, `Switch`, `Range` |
| Layout      | `Document`, `Links`                                                                                                       |
| Theming     | `ThemeToggle`                                                                                                             |

Every component takes a props struct, containers take trailing children, and
every props struct ends with `Attrs`:

```go
@ui.Card(ui.CardProps{Title: "Deploy", Variant: ui.VariantOutlined, Actions: cardActions()},
	@ui.TextField(ui.TextFieldProps{Label: "Name", Name: "name", Value: v}),
)
```

Typed enums map to OPUI modifiers and are documented per component:
`Variant`, `Color`, `Size`, `Layout`, `Border`, `DrawerSide`. An empty value
renders no modifier, which leaves OPUI's default.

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
| `ToggleButtonProps`, `TextFieldProps`, `TextareaProps`, `SelectProps`, `SelectMenuProps`, `CheckboxProps`, `RadioProps`, `SwitchProps`, `RangeProps` | yes | `<label>` (`SwitchProps` also has `InputAttrs`) | excluded; no hint on hover or focus |
| `ButtonGroupProps`, `ToggleGroupProps`, `CardProps`, `CalloutProps`, `BadgeProps`, `AvatarProps`, `AvatarGroupProps`, `FieldGroupProps`, `TabsProps`, `ProgressProps`, `DrawerHeaderProps`, `ThemeToggleProps` | yes | `<div>` | excluded; no hint on hover |
| `ToastManagerProps` | yes, on the manager div | `<div>` | excluded; no hint on hover; its `<template>` sits beside this div |
| `SpinnerProps`, `AnchorProps`, `TooltipProps` | yes | `<span>` | excluded; no hint on hover |
| `AccordionProps` | yes | `<details>` | excluded; its `<summary>` showed no hint on hover |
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
| `SelectOption`, `TabItem`, `ToastOptions` | no | none | excluded; values for other props |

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

An explicit `Position` on `Tooltip` or `Anchor` is kept exactly: OPUI's
automatic flip is off, so the placement cannot silently change. Leave
`Position` empty to keep OPUI's default area and its flip fallbacks.

## Blocks

The separate `blocks` package builds larger page compositions on top of the
components. It ships the shared primitives `AuthLayout`, `AuthCard`,
`AppShell`, `PageHeader`, `StatCard` and `EmptyState`, plus `Login`, `Signup`
and `Sidebar` with variants for the official `login-01` to `login-05`,
`signup-01` to `signup-05`, plus `sidebar-01` to `sidebar-05`, `sidebar-07`,
`sidebar-08`, `sidebar-10`, `sidebar-11`, `sidebar-12`, `sidebar-13`,
`sidebar-14`, `sidebar-15` and `sidebar-16` blocks.
Blocks use native CSS in `blocks.css`, with `ui-block-*` classes and OPUI tokens instead
of Tailwind utilities. See [`docs/blocks.md`](docs/blocks.md) for the variant
map, conversion rules, token map and component reference.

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
<div { ui.XAttrs(map[string]any{"open": false}) }>
	@ui.Button(ui.ButtonProps{Label: "Toggle", Attrs: xclick("open = !open")})
</div>
```

## Scripts

`ui.js` is one dependency-free ES module, loaded by `Links` (or your own
`<script type="module">`). It:

1. initialises the OPUI toast manager and indeterminate checkboxes (both need
   JavaScript-only DOM APIs); `ToastManager` renders `#toast-manager` **without**
   OPUI's `popover` attribute, and `ui.css` keeps it displayed: an open popover
   light-dismisses on the next click (hiding queued toasts) and swallows Escape
   before it can close an open dialog;
2. re-applies `data-indeterminate` after htmx swaps;
3. provides an invoker-commands fallback so `commandfor` / `command` triggers
   work in browsers without native support;
4. implements `data-ui-busy`, which sets `aria-busy` on a target while a form
   submits — OPUI renders a spinner for `[aria-busy="true"]`;
5. keeps a `Range`'s `<output>` in step with its input (OPUI has no script for
   it), including ranges swapped in by htmx;
6. handles tooltip click-to-pin and dismissal: a click keeps a hint open, a
   second click or Escape closes it, and it stays hidden until hover and focus
   leave the tooltip.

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
`.ui-motion-on`.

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
chosen a theme, the switch also follows OS changes.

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

## Not implemented yet

Badge anchor positioning: `Badge` uses OPUI's default placement. The `ui-*`
classes for other OPUI components all have Go components.

## Licences

The library is MIT. Vendored and CDN assets and their licences are recorded in
[`assets/VENDOR.md`](assets/VENDOR.md): Open Props UI and Open Props (MIT),
Alpine.js (MIT), htmx (BSD-2-Clause).

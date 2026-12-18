# Blocks

The `blocks` package builds larger page compositions from the root `ui`
components. Phase 0 adds the shared auth and layout primitives. Later phases
add the official shadcn/ui blocks as variants of these primitives.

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
| `AuthCard` | `<section class="ui-block-auth-card">` | Card with a page heading, description, body and footer slot |
| `PageHeader` | `<header class="ui-block-page-header">` | Page title, description and wrapping actions |
| `StatCard` | `<article class="ui-block-stat">` | Label, value, trend and decorative icon |
| `EmptyState` | `<section class="ui-block-empty">` | Decorative icon, title, description and action buttons |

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
is set. Set `Media` to show a styled placeholder when no image URL is
available. `ImageAlt` is required when the image carries meaning; leave it
empty for a decorative image.

## Conversion rules

Blocks use native CSS and OPUI tokens. They do not use Tailwind utility
classes or a build step.

- Prefix every block class with `ui-block-`. Keep rules in `@layer ui` and use
  `:where()` to keep specificity low.
- Do not use `@apply`, `@tailwind`, `dark:`, Tailwind arbitrary values or raw
  hex colors. Use OPUI tokens or local `--ui-block-*` custom properties.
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
- Forms submit normally. htmx attributes pass through `Attrs`.
- Do not put callbacks or JavaScript handlers in props. Callers add them
  through `Attrs`.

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
changes follow the tokens automatically.

## Tests

The `blocks` package tests check rendered markup, the CSS class contract (class
parity, one `@layer ui` block, no raw hex colors or color functions) and the
no-Tailwind guard. The root package tests check that `blocks.css` is embedded
and that `Links` emits it after `ui.css`, omits it or overrides it.

```sh
go tool templ generate
go vet ./...
go test ./...
git diff --check
```

Run `go run ./cmd/demo` and open `/blocks` to check the primitives in light and
dark themes and at a narrow viewport.

## Current scope

Phase 0 includes the assets, primitives, `/blocks` demo route, tests and this
guide. Phase 1 adds the login and signup variants on top of `AuthLayout` and
`AuthCard`.

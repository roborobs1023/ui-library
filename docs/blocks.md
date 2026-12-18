# Blocks

The `blocks` package builds larger page compositions from the root `ui`
components. Phase 0 adds the shared auth and layout primitives. Phase 1 adds
the `Login` and `Signup` blocks for the official `login-01` to `login-05` and
`signup-01` to `signup-05` variants. Later phases add the remaining shadcn/ui
blocks.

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
changes follow the tokens automatically.

## Tests

The `blocks` package tests check rendered markup, every login and signup
variant, form options and providers, provider submit attributes, brand-logo
pairing, error and field linking, the CSS class contract (parity, one
`@layer ui` block, no raw CSS colors) and the no-Tailwind guard. The root
package tests check that `blocks.css` is embedded and that `Links` emits it
after `ui.css`, omits it or overrides it.

```sh
go tool templ generate
go vet ./...
go test ./...
git diff --check
```

Run `go run ./cmd/demo` and open `/blocks` to check the primitives and all auth
variants in light and dark themes and at a narrow viewport.

## Current scope

Phase 0 includes the assets, primitives, `/blocks` demo route, tests and this
guide. Phase 1 adds the `login-01` to `login-05` and `signup-01` to
`signup-05` variants, their demos and tests. Phase 2 adds the sidebar and app
shell blocks.

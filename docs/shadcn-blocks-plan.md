# Plan: shadcn/ui blocks with native CSS

Status: draft for review. Date: 2026-12-18.

## Goal

Add the official shadcn/ui blocks to this library as Go and templ
components. Convert their Tailwind CSS classes to native CSS in the
library's own stylesheet. Keep the library's rules:

- Plain HTML output, with no React, Radix UI, Base UI or Tailwind runtime.
- No CSS build step and no npm dependency.
- Open Props UI (OPUI) and Open Props tokens for color, spacing, type,
  radius, shadow and motion.
- `Attrs templ.Attributes` on every root, so htmx and Alpine.js stay
  optional.
- Native HTML first: `dialog`, `popover`, `details`, forms and CSS.
- Small, dependency-free JavaScript only where CSS and HTML cannot do
  the job.

## Starting point

The official shadcn/ui blocks are MIT licensed. The current registry has
these blocks:

| Family | Blocks |
| --- | --- |
| Dashboard | `dashboard-01` |
| Login | `login-01` to `login-05` |
| Signup | `signup-01` to `signup-05` |
| Sidebar | `sidebar-01` to `sidebar-16` |

The `preview` entries in the registry are demos, not blocks. Leave them
out.

Each upstream block is React markup with Tailwind utility classes. Many
also use Radix UI or Base UI primitives, Lucide icons, Recharts, Sonner
or React state. None of those can be copied into this library as-is.

This library already has the core pieces the blocks need: `Button`,
`Card`, `TextField`, `Checkbox`, `Select`, `Tabs`, `Table`, `Dialog`,
`Drawer`, `Accordion`, `Tooltip`, `Anchor`, `Avatar`, `Badge`, `Callout`,
`Progress`, `ToastManager` and `ThemeToggle`. The demo in `cmd/demo`
shows every component, and `assets/ui.css` holds the library's own
cascade layer.

## Design decisions

### 1. Put blocks in a separate `blocks` package

Create `blocks/` as a package in this module:

```go
import "github.com/roborobs1023/ui-library/blocks"
```

The package imports the root `ui` package and composes its components.
This keeps the core package small and keeps the tooltip contract test in
the root package focused on core components. The module path stays the
same, so users still install one Go module.

Generated `*_templ.go` files are committed, like the root package.

### 2. Build shared block primitives before individual blocks

Do not copy 16 sidebar layouts or 10 auth layouts. Build a small set of
reusable block components first, then express each official block as a
variant or a thin composition:

- `AuthLayout` and `AuthCard`: centered card, two-column image layout,
  muted background layout, social provider row, footer slot.
- `Sidebar` and `AppShell`: grouped navigation, collapsible sections,
  submenus, icon-only rail, inset content, sticky header, mobile drawer.
- `PageHeader`, `StatCard`, `DataTable`, `Chart` and `EmptyState` for
  the dashboard.
- `NavItem`, `NavGroup`, `UserMenu` and `Breadcrumb` as needed by the
  sidebar and dashboard.

Expose one public component per family with a variant enum:

```go
blocks.Login(blocks.LoginProps{Variant: blocks.LoginSimple})
blocks.Signup(blocks.SignupProps{Variant: blocks.SignupCover})
blocks.Sidebar(blocks.SidebarProps{Variant: blocks.SidebarCollapsible})
blocks.Dashboard(blocks.DashboardProps{})
```

Each variant constant maps to one official block name, for example
`Login01` to `login-01`. The demo and docs name that mapping. This keeps
the API small and lets shared layout code handle the common parts.

### 3. Use native CSS, not generated Tailwind classes

Do not add Tailwind, PostCSS, Lightning CSS or a class generator. Write
semantic block classes in a new `assets/blocks.css` file:

- Prefix every class with `ui-block-`, for example `.ui-block-auth`,
  `.ui-block-sidebar`, `.ui-block-stat`.
- Put the rules in `@layer ui`, after `ui.css`, so application CSS still
  wins.
- Use `:where()` to keep specificity low, as `ui.css` does.
- Use logical properties (`margin-inline`, `padding-block`,
  `inset-inline-start`) so right-to-left layouts work.
- Use grid, flexbox, `clamp()`, `minmax()` and container queries instead
  of fixed breakpoint utilities.
- Use local custom properties such as `--ui-block-sidebar-width` with
  OPUI token fallbacks. Users can override them without editing rules.

`Links` will load `blocks.css` after `ui.css`. Add
`AssetOptions.BlocksCSSURL` and `AssetOptions.NoBlocksCSS`, matching the
existing `CSSURL` and `NoCSS` options. Keep `blocks.css` as one embedded
file so there is still no build step.

### 4. Map shadcn theme tokens to OPUI tokens

Do not recreate shadcn's CSS variable theme. Map its semantic names to
the tokens OPUI already provides:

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

Dark mode needs no separate rules when both themes use the same OPUI
tokens. If a block needs a local alias, define it as
`--ui-block-*: var(--opui-token)` so it still follows the theme.

### 5. Convert Tailwind patterns with fixed rules

Apply these rules to every block:

- Replace utility classes with one semantic class per element or a small
  set of state classes. Do not keep long class lists.
- Replace `space-x-*` and `space-y-*` with `gap` on a flex or grid
  container.
- Replace fixed widths and heights with `min-inline-size`,
  `max-inline-size`, `min-block-size` and `aspect-ratio` where possible.
- Replace `hidden md:flex` with a container query or media query that
  changes layout, not visibility alone.
- Replace `dark:*` with OPUI theme tokens. Add a theme-specific rule only
  when a token cannot express the difference.
- Replace `group-hover:*` with `:has()` or a parent state attribute.
- Replace React state classes such as `data-[state=open]:*` with native
  selectors: `[open]`, `:popover-open`, `[aria-expanded="true"]`,
  `[data-state="open"]` or `:has(...)`.
- Replace Tailwind animation utilities with CSS transitions that respect
  `prefers-reduced-motion` and OPUI's `--motion` token.
- Do not copy arbitrary values such as `w-[347px]` or
  `bg-[#123456]`. Use a token, a local custom property or a layout rule.
- Do not add `@apply`, `@tailwind` or a Tailwind import.

### 6. Replace React and Radix behavior with native patterns

| Upstream behavior | Library approach |
| --- | --- |
| Radix Dialog, Sheet | Existing `ui.Dialog` and `ui.Drawer` (`<dialog>`) |
| Radix Popover, DropdownMenu | Native `popover` plus invoker commands, or a small menu primitive built on them |
| Radix Collapsible, Accordion | Native `<details>`/`<summary>` or existing `ui.Accordion` |
| Radix Tabs | Existing CSS-only `ui.Tabs` |
| Radix Tooltip, HoverCard | Existing `ui.Tooltip` and hover `ui.Anchor` |
| Sonner toasts | Existing `ui.ToastManager` |
| Recharts charts | New Chart.js chart primitive on a canvas with an accessible data table |
| Lucide React icons | Inline SVG `templ` components using `currentColor`; record the icon license if copied |
| React state for sidebar, menus, filters | CSS state first; a small dependency-free script in `ui.js` only when needed |
| Client-side table sorting and filtering | Prefer server-side htmx; add a small progressive script only for local data |

Keep JavaScript out of individual blocks. If a block needs script, add a
small documented function to `assets/ui.js` that works after htmx swaps
and does not require Alpine.js.

### 7. Keep block APIs server-rendered and data-driven

- Every props struct ends with `Attrs templ.Attributes`.
- Use typed slices for repeated data: navigation items, table rows,
  stats, chart points and social providers.
- Use `templ.Component` slots for custom content, actions, headers and
  footers.
- Forms submit normally with `action` and `method`. htmx attributes pass
  through `Attrs`.
- Do not put callbacks or JavaScript handlers in props. Callers can add
  them through `Attrs`.
- Require IDs only where an element must be referenced, such as a dialog
  or drawer. Generate internal IDs with `ui.NextID` when needed.
- Do not bundle photos. Image props take a URL and alt text; provide a
  styled placeholder when the URL is empty.

## Work plan

### Phase 0: Foundation

1. Add `assets/blocks.css` with the `ui-block-*` naming rules and token
   aliases. Add it to `assets.go`, `Links` and `AssetOptions`.
2. Add `blocks/` with shared helpers, props conventions and the first
   layout primitives: `AuthLayout`, `AuthCard`, `PageHeader`, `StatCard`
   and `EmptyState`.
3. Add a "Blocks" section or `/blocks` route to `cmd/demo`, with a
   light/dark switch and a narrow viewport check.
4. Add tests:
   - Render tests for each block: landmarks, headings, labels, roles and
     accessible names.
   - A CSS contract test: every `ui-block-*` class used in generated
     templates exists in `blocks.css`, and every rule in `blocks.css`
     matches a used class.
   - A guard test: no Tailwind utility classes, `@apply`, `@tailwind`,
     `dark:` or arbitrary `[...]` values in block templates or CSS.
   - A token test: no raw hex colors in `blocks.css`; colors come from
     OPUI tokens or `currentColor`.
5. Document the conversion rules and token map in `docs/blocks.md`, and
   link it from `README.md`.

### Phase 1: Authentication blocks

Build `login-01` to `login-05` and `signup-01` to `signup-05` on the
shared auth layout.

- Simple form, two-column cover image, muted background, form with image
  and social provider variants.
- Use existing `TextField`, `Checkbox`, `Button`, `Divider` and
  `Callout`.
- Keep the form markup accessible: labels, `autocomplete`, error text
  linked with `aria-describedby`, and a visible focus ring.
- Add a demo for every variant and a test for the shared layout and each
  variant's unique fields.

### Phase 2: Sidebar and app shell

Build `Sidebar` and `AppShell`, then the 16 sidebar blocks as variants.

- Start with the shared pieces: grouped navigation, active item,
  collapsible group, submenu, icon rail, inset content, sticky header and
  mobile drawer.
- Use `<details>` for collapsible groups where possible. Use a native
  `popover` or `Drawer` for the mobile sidebar.
- Use CSS grid for the shell and container queries for the collapsed
  rail. Keep the toggle state in a small script only if CSS cannot keep
  it across navigation.
- Implement the variants in this order: simple grouped sidebar,
  collapsible sections, submenus, icon rail, inset sidebar, nested
  sidebars, right sidebar, left and right sidebars, sticky header,
  popover sidebar, dialog sidebar, file tree and calendar sidebar.
- Reuse one sidebar primitive for all variants. Do not duplicate layout
  CSS per block.

### Phase 3: Dashboard

Build `dashboard-01` from the sidebar, page header, stat cards, chart and
data table primitives.

- Add a Chart.js chart primitive with bar, line and area variants. Include a
  visually hidden data table for screen readers, and load the vendored
  Chart.js assets.
- Add a `DataTable` wrapper around `ui.Table` with toolbar, search,
  column headings, pagination and empty state. Prefer htmx for sorting
  and paging; keep a small local script optional.
- Add `StatCard` with label, value, trend text and an optional icon.
- Add a demo with realistic sample data and a test for the chart's
  accessible table and the table's controls.

### Phase 4: Polish and release

1. Check every block at narrow, medium and wide widths, in light and dark
   themes, with keyboard only and with reduced motion.
2. Check focus order, focus visibility, Escape handling, outside-click
   dismissal and scroll locking for dialogs, drawers and popovers.
3. Check that htmx swaps keep block state and scripts working.
4. Update `README.md`, `docs/blocks.md`, `assets/VENDOR.md` and the demo.
5. Run `go tool templ generate`, `go vet ./...`, `go test ./...` and
   `git diff --check`.
6. Record the shadcn/ui MIT license and the source block names in the
   docs. Do not copy React code or Tailwind class strings into the
   library.

## Testing and acceptance criteria

A block is done when:

- It renders plain HTML with `ui-*` and `ui-block-*` classes only. No
  Tailwind class names or build step are needed.
- It uses existing `ui` components for buttons, fields, cards, tables,
  dialogs and feedback where they fit.
- It has a visible focus style, an accessible name for every control and
  a keyboard path for every action.
- It works in light and dark themes, at 320px width and at desktop
  width, and with `prefers-reduced-motion: reduce`.
- It has a demo entry, a render test and documentation.
- `go vet ./...` and `go test ./...` pass.
- No new runtime dependency is added to `go.mod`, and no npm package or
  CSS build step is added.

## Out of scope

- React, Radix UI, Base UI, Tailwind, PostCSS or a Node build pipeline.
- Copying upstream block source or Tailwind class strings.
- Authentication, database, session or form-handling logic.
- A client-side data grid or a charting framework beyond the vendored
  Chart.js build.
- Paid or third-party block collections.
- The `preview` registry entries.

## Risks and mitigations

| Risk | Mitigation |
| --- | --- |
| Tailwind layouts do not map one-to-one to native CSS | Use tokens and layout primitives; accept a close visual match, not pixel parity |
| Radix focus management and collision handling are hard to match | Use native `dialog`, `popover` and `details`; test keyboard and screen reader paths |
| 16 sidebar variants cause duplicated CSS | Build one `Sidebar` primitive with variants and shared state rules |
| Charts need a new primitive | Use the vendored Chart.js build on a canvas with a data-table fallback |
| CSS grows without a build step | Keep one `blocks.css` file, low-specificity `:where()` rules and local custom properties |
| Block CSS affects core components | Prefix every class with `ui-block-` and keep rules in the `ui` layer |
| Copied icons or markup need attribution | Record source and license in `assets/VENDOR.md`; rewrite markup and CSS |

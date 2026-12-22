# Vendored assets

These files are copied from upstream releases and are **not** modified. The
only edits to this directory are additions of the library's own files
(`ui.css`, `blocks.css`, `ui.js`, `chartjs.js`), the Chart.js licence and this
note.

| File               | Package      | Version | Source                                                                    |
| ------------------ | ------------ | ------- | ------------------------------------------------------------------------- |
| `opui.css`         | `opui-css`   | 5.4.3   | https://cdn.jsdelivr.net/npm/opui-css@5.4.3/dist/opui.css                 |
| `opui-checkbox.js` | `opui-css`   | 5.4.3   | https://cdn.jsdelivr.net/npm/opui-css@5.4.3/css/js/checkbox.js            |
| `opui-toast.js`    | `opui-css`   | 5.4.3   | https://cdn.jsdelivr.net/npm/opui-css@5.4.3/css/js/toast.js               |
| `chart.umd.min.js` | `chart.js`   | 4.6.3   | https://cdn.jsdelivr.net/npm/chart.js@4.6.3/dist/chart.umd.min.js         |

`Links` emits a module script tag for each of the OPUI script files, and `ui.js`
imports the same URLs, so the browser evaluates each module once.
`chart.umd.min.js` is a plain script; pages with `Chart` load it before
`chartjs.js`.

SHA-256:

```
b9750e0529031b4d278958e104bf106639232045bb160d4afdee6ddde7cbf833  opui.css
9e3f59b5c21250be945b216d8f0ff62edd0b51ffe3e9b9207760ccabb1ebc557  opui-checkbox.js
19fa12a703e298e8462140df35177a5cae873cc1df4991fe292ab0ecfd3b5480  opui-toast.js
aa7281a46b2bee72d57d87f710ff7d4e085b6c44681b0eb79556dd2513c96ea8  chart.umd.min.js
```

`opui.css` is the single-file bundle: Open Props custom properties, the OPUI
theme, normalize, components and utilities, in these cascade layers:

```css
@layer openprops, theme, normalize, components.root, components.extended, utils;
```

## Loaded from a CDN, not vendored

| Library   | Version | URL                                                                     | Licence      |
| --------- | ------- | ----------------------------------------------------------------------- | ------------ |
| Alpine.js | 3.17.5  | https://cdn.jsdelivr.net/npm/alpinejs@3.17.5/dist/cdn.min.js             | MIT          |
| htmx      | 4.0.0   | https://cdn.jsdelivr.net/npm/htmx.org@4.0.0/dist/htmx.min.js             | BSD-2-Clause |

Both are optional and both can be self-hosted: pass `AlpineOptions.URL` or the
URL argument of `ui.HTMX` to point at your own copy.

## Licences

- **Open Props UI** (`opui-css`) — MIT. See `LICENSE.opui-css`.
- **Open Props** — MIT, included inside `opui.css`. See `LICENSE.open-props`.
- **Alpine.js** — MIT, (c) Caleb Porzio and contributors.
- **htmx** — BSD 2-Clause, (c) Carson Gross and contributors.
- **Chart.js** — MIT, (c) Chart.js Contributors. See `LICENSE.chartjs`.

## Brand marks

`blocks/icons.templ` inlines the social provider marks used by the auth blocks.
The GitHub, Apple and Meta paths come from
[Simple Icons](https://simpleicons.org/) under CC0 1.0. The Google G uses the
official four-color mark. These marks remain trademarks of their owners.

## Upgrading

1. Download the new files from the URLs above.
2. Update the table and the SHA-256 block.
3. Run `go build ./... && go test ./...` and the demo: component class names
   and part structure are part of OPUI's public API and do change between
   minor versions.

// Package ui is a server-rendered component library for Go web applications.
//
// Components are written in templ and emit the markup and class names of
// Open Props UI (OPUI): every component renders plain HTML with OPUI's
// "ui-*" classes, styled by the vendored OPUI stylesheet built on Open Props
// custom properties. No JavaScript is required to render a page; Alpine.js and
// htmx are opt-in conveniences whose attributes pass through the component
// "Attrs" field untouched.
//
// A minimal application:
//
//	mux := http.NewServeMux()
//	mux.Handle("GET /ui/", http.StripPrefix("/ui/", ui.Handler()))
//	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
//		page := ui.Document(ui.DocumentProps{
//			Lang:  "en",
//			Title: "Hello",
//			Head:  ui.Alpine(ui.AlpineOptions{}),
//		}, ui.Button(ui.ButtonProps{Label: "Save", Variant: ui.VariantFilled}))
//		page.Render(r.Context(), w)
//	})
//	http.ListenAndServe("127.0.0.1:8080", mux)
//
// The generated *_templ.go files are committed, so importing projects need
// only the Go toolchain. Regenerating after editing a .templ file requires the
// templ CLI, which this module pins through the "tool" directive:
//
//	go tool templ generate
package ui

import (
	"strconv"
	"sync/atomic"
)

// Version is the library version. It follows the version of the vendored
// Open Props UI stylesheet: OPUI 5.4.3.
const Version = "0.1.0"

//go:generate go tool templ generate

var idCounter atomic.Uint64

// NextID returns a process-unique id with the given prefix. It is used for
// elements that need to be referenced by id (tabs), and is deterministic
// within a single render but not across renders. Components that need a
// stable id, such as Dialogs, require the caller to supply one.
func NextID(prefix string) string {
	if prefix == "" {
		prefix = "ui"
	}
	return prefix + "-" + strconv.FormatUint(idCounter.Add(1), 10)
}

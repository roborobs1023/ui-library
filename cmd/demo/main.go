// Command demo serves a gallery of every library component, plus live htmx 4
// and Alpine.js examples. Run it from the repository root:
//
//	go run ./cmd/demo
package main

import (
	"flag"
	"log"
	"net"
	"net/http"
	"strconv"

	"github.com/a-h/templ"
	ui "github.com/roborobs1023/ui-library"
)

// feedItems seeds the htmx append example; appends are not persisted.
var feedItems = []string{
	"Read the README",
	"Mounted the library assets on /ui/",
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8099", "address to listen on")
	flag.Parse()

	mux := http.NewServeMux()
	mux.Handle("GET /ui/", http.StripPrefix("/ui/", ui.Handler()))
	mux.HandleFunc("GET /{$}", galleryHandler)
	mux.HandleFunc("GET /blocks", blocksHandler)
	mux.HandleFunc("GET /blocks/chart", chartHandler)
	mux.HandleFunc("POST /blocks", blocksSubmitHandler)
	mux.HandleFunc("POST /demo/counter", counterHandler)
	mux.HandleFunc("POST /demo/validate", validateHandler)
	mux.HandleFunc("POST /demo/items", itemsHandler)

	ln, err := net.Listen("tcp", *addr)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("ui-library demo listening on http://%s", ln.Addr().String())
	if err := http.Serve(ln, mux); err != nil {
		log.Fatal(err)
	}
}

func galleryHandler(w http.ResponseWriter, r *http.Request) {
	render(w, r, http.StatusOK, galleryPage(feedItems, ui.ThemeFromCookie(r)))
}

func blocksHandler(w http.ResponseWriter, r *http.Request) {
	render(w, r, http.StatusOK, blocksPage(ui.ThemeFromCookie(r), demoDashboardProps(r), demoResourceListProps(r), demoDataTableProps(r)))
}

// blocksSubmitHandler keeps demo credentials out of the URL and returns to the
// blocks page after a form or provider submit.
func blocksSubmitHandler(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/blocks", http.StatusSeeOther)
}

func counterHandler(w http.ResponseWriter, r *http.Request) {
	n, err := strconv.Atoi(r.FormValue("n"))
	if err != nil {
		n = 0
	}
	render(w, r, http.StatusOK, counterCard(n+1))
}

func validateHandler(w http.ResponseWriter, r *http.Request) {
	email := r.FormValue("email")
	if email == "" {
		// htmx 4 swaps 4xx responses, so this HTML lands in the target.
		render(w, r, http.StatusUnprocessableEntity,
			validationResult(false, "Email is required. htmx 4 swapped this 422 response into the target."))
		return
	}
	render(w, r, http.StatusOK, validationResult(true, "Thanks — "+email+" looks fine."))
}

func itemsHandler(w http.ResponseWriter, r *http.Request) {
	message := r.FormValue("message")
	if message == "" {
		message = "(empty message)"
	}
	// A single <li>: the trigger appends it to the list with hx-swap="append".
	render(w, r, http.StatusOK, ui.ListItem(ui.ListItemProps{Headline: message}))
}

// htmlClassAttrs returns the theme class for <html>, or nil when the visitor
// has no stored theme and OPUI should follow the OS preference.
func htmlClassAttrs(theme string) templ.Attributes {
	if class := ui.ThemeClass(theme); class != "" {
		return templ.Attributes{"class": class}
	}
	return nil
}

func render(w http.ResponseWriter, r *http.Request, status int, c templ.Component) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := c.Render(r.Context(), w); err != nil {
		log.Printf("render: %v", err)
	}
}

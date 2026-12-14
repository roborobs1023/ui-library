// Command standalone is a separate Go module that imports the library by its
// published module path. It exists to prove the import works from outside the
// library module and that generated templ code needs no extra tooling.
//
//	cd examples/standalone
//	go run .
package main

import (
	"log"
	"net/http"

	"github.com/a-h/templ"
	ui "github.com/roborobs1023/ui-library"
)

func main() {
	mux := http.NewServeMux()
	mux.Handle("GET /ui/", http.StripPrefix("/ui/", ui.Handler()))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		page := ui.Document(ui.DocumentProps{Lang: "en", Title: "Standalone consumer"})
		body := ui.Card(ui.CardProps{
			Overline: "example.com/standalone",
			Title:    "It imports",
			Variant:  ui.VariantElevated,
		},
			ui.Paragraph(ui.ParagraphProps{
				Text: "This page is rendered by a module that only requires the library.",
			}),
		)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		// Document reads its children from the context, so a caller outside templ
		// passes them with templ.WithChildren.
		if err := page.Render(templ.WithChildren(r.Context(), body), w); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})

	log.Println("standalone example on http://127.0.0.1:8100")
	log.Fatal(http.ListenAndServe("127.0.0.1:8100", mux))
}

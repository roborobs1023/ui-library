package ui

import (
	"io/fs"
	"net/http"
)

// DefaultAssetsPath is the URL prefix Links and Document use when
// AssetOptions.Path is empty. Applications that mount Handler elsewhere must
// set Path to match.
const DefaultAssetsPath = "/ui/"

// Assets returns the library's embedded static files: opui.css, ui.css, ui.js
// and the OPUI runtime modules. It is rooted at the assets directory, so
// "opui.css" is a valid path.
//
// Most applications use Handler instead; Assets is for serving the files with
// your own router, embedding them into another bundle, or copying them to a
// CDN.
func Assets() fs.FS {
	sub, err := fs.Sub(embedded, "assets")
	if err != nil {
		panic("ui: embedded assets: " + err.Error())
	}
	return sub
}

// Handler serves the embedded assets. Mount it at DefaultAssetsPath (or the
// prefix given to AssetOptions.Path):
//
//	mux.Handle("GET /ui/", http.StripPrefix("/ui/", ui.Handler()))
func Handler() http.Handler {
	files := http.FileServerFS(Assets())
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=86400")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		files.ServeHTTP(w, r)
	})
}

// AssetURL returns the URL of a named asset under the given options, for
// applications that need to reference a single file, such as a favicon or a
// preload link.
func (o AssetOptions) AssetURL(name string) string {
	if name == "" {
		return ""
	}
	return o.prefix() + name
}

func (o AssetOptions) prefix() string {
	p := o.Path
	if p == "" {
		p = DefaultAssetsPath
	}
	if !hasSuffixSlash(p) {
		p += "/"
	}
	return p
}

func (o AssetOptions) opuiURL() string {
	if o.OPUIURL != "" {
		return o.OPUIURL
	}
	return o.AssetURL("opui.css")
}

func (o AssetOptions) cssURL() string {
	if o.CSSURL != "" {
		return o.CSSURL
	}
	return o.AssetURL("ui.css")
}

func (o AssetOptions) jsURL() string {
	if o.JSURL != "" {
		return o.JSURL
	}
	return o.AssetURL("ui.js")
}

func hasSuffixSlash(s string) bool {
	return len(s) > 0 && s[len(s)-1] == '/'
}

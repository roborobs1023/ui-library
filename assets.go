package ui

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"
)

// DefaultAssetsPath is the URL prefix Links and Document use when
// AssetOptions.Path is empty. Applications that mount Handler elsewhere must
// set Path to match.
const DefaultAssetsPath = "/ui/"

// Assets returns the library's embedded static files: opui.css, ui.css,
// blocks.css, ui.js, chart.umd.min.js, chartjs.js and the OPUI runtime
// modules. It is rooted at the assets directory, so "opui.css" is a valid path.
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
//
// Assets are part of the binary and change when the library is upgraded, so
// every file is served with Cache-Control: no-cache and a content ETag. The
// browser revalidates on each load and gets a 304 until the file changes, so
// no URL version is needed and Links and Handler always agree.
func Handler() http.Handler {
	files := Assets()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		data, err := fs.ReadFile(files, name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Etag", assetETag(data))
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		// ServeContent handles HEAD, Range and If-None-Match with the Etag above.
		http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(data))
	})
}

// assetETag returns the quoted SHA-256 of the asset content. It changes
// whenever the file changes, which is what makes the cache revalidate.
func assetETag(data []byte) string {
	sum := sha256.Sum256(data)
	return `"` + hex.EncodeToString(sum[:16]) + `"`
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

func (o AssetOptions) blocksCSSURL() string {
	if o.BlocksCSSURL != "" {
		return o.BlocksCSSURL
	}
	return o.AssetURL("blocks.css")
}

func (o AssetOptions) jsURL() string {
	if o.JSURL != "" {
		return o.JSURL
	}
	return o.AssetURL("ui.js")
}

func (o AssetOptions) chartURL() string {
	if o.ChartURL != "" {
		return o.ChartURL
	}
	return o.AssetURL("chart.umd.min.js")
}

func (o AssetOptions) chartJSURL() string {
	if o.ChartJSURL != "" {
		return o.ChartJSURL
	}
	return o.AssetURL("chartjs.js")
}

func hasSuffixSlash(s string) bool {
	return len(s) > 0 && s[len(s)-1] == '/'
}

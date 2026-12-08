package ui

import (
	"encoding/json"

	"github.com/a-h/templ"
)

// DefaultAlpineVersion is the Alpine.js version used by Alpine when no version
// or URL is given.
const DefaultAlpineVersion = "3.17.5"

const alpineCDN = "https://cdn.jsdelivr.net/npm/"

// XData marshals v to JSON for an x-data attribute. Marshalling escapes HTML
// characters, so the result is safe to place in an attribute; values that
// cannot be marshalled render as "{}".
func XData(v any) string {
	if v == nil {
		return "{}"
	}
	b, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(b)
}

// XAttrs returns the x-data attribute for v.
func XAttrs(v any) templ.Attributes {
	return templ.Attributes{"x-data": XData(v)}
}

func alpineVersion(o AlpineOptions) string {
	if o.Version != "" {
		return o.Version
	}
	return DefaultAlpineVersion
}

func alpineURL(o AlpineOptions) string {
	if o.URL != "" {
		return o.URL
	}
	return alpineCDN + "alpinejs@" + alpineVersion(o) + "/dist/cdn.min.js"
}

func alpineCSPURL(o AlpineOptions) string {
	if o.URL != "" {
		return o.URL
	}
	return alpineCDN + "@alpinejs/csp@" + alpineVersion(o) + "/dist/cdn.min.js"
}

func alpinePluginURL(o AlpineOptions, plugin string) string {
	return alpineCDN + "@alpinejs/" + plugin + "@" + alpineVersion(o) + "/dist/cdn.min.js"
}

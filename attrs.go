package ui

import (
	"strings"

	"github.com/a-h/templ"
)

// Class joins the non-empty class names with single spaces. It is used by
// every component to combine the base OPUI class with its modifiers.
func Class(names ...string) string {
	var b strings.Builder
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(name)
	}
	return b.String()
}

// Merge combines attribute maps in order; later maps win. It is a convenience
// for building Attrs values from htmx, Alpine and application attributes.
func Merge(attrs ...templ.Attributes) templ.Attributes {
	out := templ.Attributes{}
	for _, a := range attrs {
		for k, v := range a {
			out[k] = v
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// Data builds data-* attributes from the given keys, without the prefix.
func Data(kv map[string]string) templ.Attributes {
	if len(kv) == 0 {
		return nil
	}
	out := make(templ.Attributes, len(kv))
	for k, v := range kv {
		out["data-"+k] = v
	}
	return out
}

// DialogOpen returns the invoker attributes that open the dialog with the
// given id: commandfor=<id> command="show-modal".
func DialogOpen(id string) templ.Attributes {
	return templ.Attributes{"commandfor": id, "command": "show-modal"}
}

// DialogClose returns the invoker attributes that close the dialog with the
// given id: commandfor=<id> command="close".
func DialogClose(id string) templ.Attributes {
	return templ.Attributes{"commandfor": id, "command": "close"}
}

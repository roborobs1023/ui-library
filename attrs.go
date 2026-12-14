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

// Attrs builds templ.Attributes from alternating name/value pairs. Empty names
// and empty values are skipped, so optional attributes need no conditional:
//
//	Attrs: ui.Attrs("id", "save", "aria-label", "")
//
// returns only id. It returns nil when no pair survives.
func Attrs(pairs ...string) templ.Attributes {
	out := templ.Attributes{}
	for i := 0; i+1 < len(pairs); i += 2 {
		name := strings.TrimSpace(pairs[i])
		if name == "" || pairs[i+1] == "" {
			continue
		}
		out[name] = pairs[i+1]
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// Bool returns a boolean attribute when set is true and nil otherwise. templ
// writes a true attribute without a value and omits a false one, so
// Bool("disabled", true) is the same as an HTML boolean attribute:
//
//	Attrs: ui.Bool("aria-busy", busy)
func Bool(name string, set bool) templ.Attributes {
	if name == "" || !set {
		return nil
	}
	return templ.Attributes{name: true}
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

// AnchorTrigger returns the attributes that show an Anchor or Tooltip on hover
// and focus: interestfor and commandfor point at the floating element with the
// given id, and command toggles its popover. Put them on the trigger:
//
//	@ui.Tooltip(ui.TooltipProps{
//		ID: "tip-save",
//		Text: "Saves the draft",
//		Trigger: ui.Button(ui.ButtonProps{
//			Label: "Save",
//			Attrs: ui.AnchorTrigger("tip-save"),
//		}),
//	})
func AnchorTrigger(id string) templ.Attributes {
	if id == "" {
		return nil
	}
	return templ.Attributes{
		"interestfor": id,
		"commandfor":  id,
		"command":     "toggle-popover",
	}
}

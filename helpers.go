package ui

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/a-h/templ"
)

// buttonType defaults an empty button type to "button".
func buttonType(t string) string {
	if t == "" {
		return "button"
	}
	return t
}

// formMethod defaults an empty form method to "post" when an action is set.
func formMethod(action, method string) string {
	if method != "" {
		return method
	}
	if action != "" {
		return "post"
	}
	return ""
}

// textFieldType defaults an empty input type to "text".
func textFieldType(t string) string {
	if t == "" {
		return "text"
	}
	return t
}

// num formats a float without a trailing ".0", and returns fallback when v is
// zero so that the attribute can be omitted by the caller.
func num(v float64) string {
	return strconv.FormatFloat(v, 'g', -1, 64)
}

// outputValue formats a range value for display.
func outputValue(v float64) string {
	return fmt.Sprintf("%g", v)
}

// progressMax defaults a progress max to 100.
func progressMax(v float64) float64 {
	if v <= 0 {
		return 100
	}
	return v
}

// tabIDs returns one id per tab, derived from the group name.
func tabIDs(name string, n int) []string {
	ids := make([]string, n)
	for i := range ids {
		ids[i] = name + "-" + strconv.Itoa(i)
	}
	return ids
}

// tabName returns the radio group name for a Tabs component, generating a
// unique one when the caller did not provide it.
func tabName(name string) string {
	if name == "" {
		return NextID("ui-tabs")
	}
	return name
}

// indexAttr is a small helper for building the "aria-current" style state.
func ariaPressed(v bool) string {
	if v {
		return "true"
	}
	return "false"
}

// boolAttr converts a bool to the string "true"/"false" for attributes that
// are not boolean attributes, such as aria-* or data-*.
func boolAttr(v bool) string { return ariaPressed(v) }

// tableCellAttrs returns the data-label attribute for a stacked cell, or nil
// when the label is missing.
func tableCellAttrs(labels [][]string, row, col int) templ.Attributes {
	if row >= len(labels) || col >= len(labels[row]) {
		return nil
	}
	label := labels[row][col]
	if label == "" {
		return nil
	}
	return templ.Attributes{"data-label": label}
}

// tableColSpan returns the column count used by the empty message row.
func tableColSpan(p TableProps) int {
	if n := len(p.HeadCells); n > 0 {
		return n
	}
	if n := len(p.Head); n > 0 {
		return n
	}
	return 1
}

// safeID returns id, or a generated one when id is empty.
func safeID(id, prefix string) string {
	if id != "" {
		return id
	}
	return NextID(prefix)
}

// joinComponents returns a non-nil slice of components, so that templ ranges
// over it without nil checks.
func joinComponents(cs ...templ.Component) []templ.Component {
	out := make([]templ.Component, 0, len(cs))
	for _, c := range cs {
		if c != nil {
			out = append(out, c)
		}
	}
	return out
}

// classes joins a base class with modifiers, dropping empties.
func classes(base string, mods ...string) string {
	return Class(append([]string{base}, mods...)...)
}

// trimLower trims and lowercases a string, used for closedby and severity.
func trimLower(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// lang defaults the document language to "en".
func lang(s string) string {
	if s == "" {
		return "en"
	}
	return s
}

// htmxURL returns the default htmx 4 build when no URL is given.
func htmxURL(url string) string {
	if url == "" {
		return DefaultHTMXURL
	}
	return url
}

// on returns class when cond is true, and "" otherwise. Templates use it for
// optional OPUI modifier classes.
func on(cond bool, class string) string {
	if !cond {
		return ""
	}
	return class
}

// itoa formats a non-negative int attribute value; zero renders "".
func itoa(n int) string {
	if n <= 0 {
		return ""
	}
	return strconv.Itoa(n)
}

// toggleRole returns the ARIA role of a toggle group: radiogroup when only
// one button can be selected, group otherwise.
func toggleRole(single bool) string {
	if single {
		return "radiogroup"
	}
	return "group"
}

// templateID defaults the toast template id.
func templateID(id string) string {
	if id == "" {
		return "toast-template"
	}
	return id
}

// anchorPositionStyle returns the custom property that places anchored
// floating content, or "" for OPUI's default position.
func anchorPositionStyle(position string) string {
	position = strings.TrimSpace(position)
	if position == "" {
		return ""
	}
	return "--anchor-position-area: " + position
}

// tooltipStyle combines the custom properties that place a tooltip and set its
// open and close delays. Each value is a CSS position-area or time value.
func tooltipStyle(position, openDelay, closeDelay string) string {
	parts := make([]string, 0, 3)
	if s := anchorPositionStyle(position); s != "" {
		parts = append(parts, s)
	}
	if s := strings.TrimSpace(openDelay); s != "" {
		parts = append(parts, "--ui-tooltip-open-delay: "+s)
	}
	if s := strings.TrimSpace(closeDelay); s != "" {
		parts = append(parts, "--ui-tooltip-close-delay: "+s)
	}
	return strings.Join(parts, "; ")
}

// anchorPositionAttrs returns the data attributes that tell the CSS fallback
// which block and inline sides to place the floating element on. It returns
// nil for an empty or unsupported Position.
func anchorPositionAttrs(position string) templ.Attributes {
	block, inline := anchorFallbackPosition(position)
	if block == "" || inline == "" {
		return nil
	}
	return templ.Attributes{
		"data-ui-anchor-block":  block,
		"data-ui-anchor-inline": inline,
	}
}

// anchorFallbackPosition maps a CSS position-area value to the block and
// inline sides used by the CSS fallback. It supports single-tile positions
// made of physical, logical, coordinate and self keywords, plus start, end
// and center. Values it cannot map return "", "" so the fallback keeps its
// default above the trigger.
func anchorFallbackPosition(position string) (block, inline string) {
	tokens := strings.Fields(strings.ToLower(position))
	if len(tokens) == 0 || len(tokens) > 2 {
		return "", ""
	}
	generic := make([]string, 0, len(tokens))
	for _, token := range tokens {
		token = strings.TrimPrefix(token, "self-")
		switch token {
		case "top":
			if block != "" {
				return "", ""
			}
			block = "top"
		case "bottom":
			if block != "" {
				return "", ""
			}
			block = "bottom"
		case "block-start", "y-start":
			if block != "" {
				return "", ""
			}
			block = "block-start"
		case "block-end", "y-end":
			if block != "" {
				return "", ""
			}
			block = "block-end"
		case "left":
			if inline != "" {
				return "", ""
			}
			inline = "left"
		case "right":
			if inline != "" {
				return "", ""
			}
			inline = "right"
		case "inline-start", "x-start":
			if inline != "" {
				return "", ""
			}
			inline = "inline-start"
		case "inline-end", "x-end":
			if inline != "" {
				return "", ""
			}
			inline = "inline-end"
		case "center", "start", "end":
			generic = append(generic, token)
		default:
			return "", ""
		}
	}
	if len(tokens) == 1 && len(generic) == 1 {
		switch generic[0] {
		case "center":
			return "center", "center"
		case "start":
			return "block-start", "inline-start"
		case "end":
			return "block-end", "inline-end"
		}
	}
	// Generic keywords fill the axes that the explicit keywords left empty.
	// With two generic keywords, the first is the block axis and the second is
	// the inline axis.
	for _, keyword := range generic {
		if block == "" {
			block = genericPosition(keyword, true)
		} else if inline == "" {
			inline = genericPosition(keyword, false)
		}
	}
	if block == "" {
		block = "center"
	}
	if inline == "" {
		inline = "center"
	}
	return block, inline
}

func genericPosition(keyword string, block bool) string {
	if keyword == "center" {
		return "center"
	}
	if block {
		if keyword == "start" {
			return "block-start"
		}
		return "block-end"
	}
	if keyword == "start" {
		return "inline-start"
	}
	return "inline-end"
}

// drawerClosedBy defaults a drawer's close behavior to "any" and ignores
// values OPUI does not define.
func drawerClosedBy(v string) string {
	switch trimLower(v) {
	case "any", "closerequest", "none":
		return trimLower(v)
	default:
		return "any"
	}
}

// safeSeverity returns an OPUI toast severity, defaulting to "info".
func safeSeverity(c Color) string {
	s := trimLower(string(c))
	switch s {
	case "success", "critical", "warning", "info":
		return s
	default:
		return "info"
	}
}

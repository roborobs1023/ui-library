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

// tableHeadCellAttrs returns the attributes for a rich header cell, or nil
// when none are set.
func tableHeadCellAttrs(attrs []templ.Attributes, col int) templ.Attributes {
	if col >= len(attrs) {
		return nil
	}
	return attrs[col]
}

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

// fieldErrorID returns the id of a field error message, or "" when the field
// has no error. With an ID the message id is ID + "-error".
func fieldErrorID(id, errText, prefix string) string {
	if errText == "" {
		return ""
	}
	if id != "" {
		return id + "-error"
	}
	return NextID(prefix)
}

// fieldInputAttrs returns InputAttrs with aria-invalid and aria-describedby
// set for a field error. It keeps a caller aria-describedby by adding the
// error id after it; other caller attributes win.
func fieldInputAttrs(attrs templ.Attributes, errID string) templ.Attributes {
	if errID == "" {
		return attrs
	}
	out := make(templ.Attributes, len(attrs)+2)
	for key, value := range attrs {
		out[key] = value
	}
	if existing, _ := out["aria-describedby"].(string); strings.TrimSpace(existing) != "" {
		out["aria-describedby"] = addDescribedByID(existing, errID)
	} else {
		out["aria-describedby"] = errID
	}
	if _, ok := out["aria-invalid"]; !ok {
		out["aria-invalid"] = "true"
	}
	return out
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

// breadcrumbLabel defaults the breadcrumb nav accessible name.
func breadcrumbLabel(s string) string {
	if strings.TrimSpace(s) == "" {
		return "Breadcrumb"
	}
	return s
}

// breadcrumbSeparator defaults the separator between breadcrumb items.
func breadcrumbSeparator(s string) string {
	if s == "" {
		return "/"
	}
	return s
}

// paginationLabel defaults the pagination nav accessible name.
func paginationLabel(s string) string {
	if strings.TrimSpace(s) == "" {
		return "Pagination"
	}
	return s
}

// paginationItemLabel returns the visible text for a pagination item, giving
// Previous and Next their default labels.
func paginationItemLabel(item PaginationItem) string {
	if item.Label != "" {
		return item.Label
	}
	switch item.Kind {
	case PaginationPrevious:
		return "Previous"
	case PaginationNext:
		return "Next"
	}
	return ""
}

// dropdownItemClass returns the shared classes for one dropdown menu entry.
func dropdownItemClass(item DropdownMenuItem) string {
	return Class(
		"ui-dropdown-item",
		on(item.Disabled, "ui-dropdown-item-disabled"),
		on(item.Danger, "ui-dropdown-item-danger"),
	)
}

// dropdownLabel defaults the dropdown menu accessible name.
func dropdownLabel(s string) string {
	if strings.TrimSpace(s) == "" {
		return "Menu"
	}
	return s
}

// popoverRole defaults the popover panel role to dialog.
func popoverRole(s string) string {
	if strings.TrimSpace(s) == "" {
		return "dialog"
	}
	return s
}

// cssAnchorName turns an id into a dashed ident for CSS anchor-name. It keeps
// ASCII letters, digits, hyphens and underscores, and replaces other runes
// with a hyphen so any id makes a valid anchor name.
func cssAnchorName(prefix, id string) string {
	var b strings.Builder
	b.WriteString("--")
	b.WriteString(prefix)
	for _, r := range id {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
			b.WriteRune(r)
		default:
			b.WriteByte('-')
		}
	}
	return b.String()
}

// popoverAnchorStyle returns the custom property that names the popover anchor
// used by CSS anchor positioning, or "" when the id is empty.
func popoverAnchorStyle(id string) string {
	if id == "" {
		return ""
	}
	return "--ui-popover-anchor: " + cssAnchorName("ui-popover-", id)
}

// dropdownAnchorStyle returns the custom property that names the dropdown
// anchor used by CSS anchor positioning, or "" when the id is empty.
func dropdownAnchorStyle(id string) string {
	if id == "" {
		return ""
	}
	return "--ui-dropdown-anchor: " + cssAnchorName("ui-dropdown-", id)
}

// comboboxLabel defaults the combobox accessible name.
func comboboxLabel(s string) string {
	if strings.TrimSpace(s) == "" {
		return "Options"
	}
	return s
}

// comboboxSearchLabel names the search input from the combobox label.
func comboboxSearchLabel(s string) string {
	return "Search " + comboboxLabel(s)
}

// comboboxPlaceholder defaults the trigger text when nothing is selected.
func comboboxPlaceholder(s string) string {
	if strings.TrimSpace(s) == "" {
		return "Select an option"
	}
	return s
}

// comboboxSearchPlaceholder defaults the search input placeholder.
func comboboxSearchPlaceholder(s string) string {
	if strings.TrimSpace(s) == "" {
		return "Search..."
	}
	return s
}

// comboboxEmpty defaults the empty-results message.
func comboboxEmpty(s string) string {
	if strings.TrimSpace(s) == "" {
		return "No results."
	}
	return s
}

// comboboxOptionID returns the id of one option in a combobox listbox.
func comboboxOptionID(id string, index int) string {
	return id + "-option-" + strconv.Itoa(index)
}

// comboboxAnchorStyle returns the custom property that names the combobox
// anchor used by CSS anchor positioning, or "" when the id is empty.
func comboboxAnchorStyle(id string) string {
	if id == "" {
		return ""
	}
	return "--ui-combobox-anchor: " + cssAnchorName("ui-combobox-", id)
}

// resizableMin clamps a panel minimum share to 0-100.
func resizableMin(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

// resizableMax returns a panel maximum share, defaulting to 100 and never
// below the panel minimum.
func resizableMax(panel ResizablePanel) float64 {
	min := resizableMin(panel.MinSize)
	max := panel.MaxSize
	if max <= 0 || max > 100 {
		max = 100
	}
	if max < min {
		max = min
	}
	return max
}

// resizableOrientation returns the aria-orientation of the handles.
func resizableOrientation(vertical bool) string {
	if vertical {
		return "vertical"
	}
	return "horizontal"
}

// resizableHandleLabel names the separator between two panels.
func resizableHandleLabel(index int) string {
	return fmt.Sprintf("Resize panel %d and %d", index+1, index+2)
}

// resizablePosition returns the separator position before handle as a rounded
// percentage of the group.
func resizablePosition(sizes []float64, handle int) string {
	total := 0.0
	for _, size := range sizes {
		total += size
	}
	if total <= 0 {
		return "0"
	}
	before := 0.0
	for i := 0; i <= handle && i < len(sizes); i++ {
		before += sizes[i]
	}
	return fmt.Sprintf("%.0f", before/total*100)
}

// resizableSizes normalizes panel sizes to 100. Zero sizes share the space
// left by the sized panels equally. Invalid totals fall back to equal shares.
func resizableSizes(panels []ResizablePanel) []float64 {
	n := len(panels)
	if n == 0 {
		return nil
	}
	sizes := make([]float64, n)
	remaining := 100.0
	zeros := 0
	for i, panel := range panels {
		if panel.Size > 0 {
			sizes[i] = panel.Size
			remaining -= panel.Size
		} else {
			zeros++
		}
	}
	if zeros > 0 {
		if remaining <= 0 {
			for i := range sizes {
				sizes[i] = 100 / float64(n)
			}
			return sizes
		}
		share := remaining / float64(zeros)
		for i, panel := range panels {
			if panel.Size <= 0 {
				sizes[i] = share
			}
		}
	}
	total := 0.0
	for _, size := range sizes {
		total += size
	}
	if total <= 0 {
		for i := range sizes {
			sizes[i] = 100 / float64(n)
		}
		return sizes
	}
	for i := range sizes {
		sizes[i] = sizes[i] / total * 100
	}
	return sizes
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

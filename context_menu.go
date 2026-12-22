package ui

import (
	"strings"

	"github.com/a-h/templ"
)

// ContextMenu renders an area that opens a menu at the pointer on right click.
// The exported wrapper resolves the menu id before rendering the template.
func ContextMenu(p ContextMenuProps, children ...templ.Component) templ.Component {
	id := safeID(p.ID, "ui-context-menu")
	return contextMenuView(p, id, children...)
}

func contextMenuLabel(s string) string {
	if strings.TrimSpace(s) == "" {
		return "Context menu"
	}
	return s
}

func contextMenuHasTabIndex(attrs templ.Attributes) bool {
	for key := range attrs {
		if strings.EqualFold(key, "tabindex") {
			return true
		}
	}
	return false
}

package ui

import (
	"strconv"

	"github.com/a-h/templ"
)

// DropdownMenu renders a menu opened by a button using the native popover API.
// The wrapper resolves the menu id before rendering, so submenu ids are stable.
func DropdownMenu(p DropdownMenuProps) templ.Component {
	return dropdownMenuView(p, safeID(p.ID, "ui-dropdown-menu"))
}

// menuNodeKind is the kind of one node in a rendered menu.
type menuNodeKind int

const (
	menuNodeItem menuNodeKind = iota
	menuNodeSeparator
	menuNodeGroup
)

// menuNode is one item, separator or radio group in a menu. Submenu items
// carry the nodes of their nested panel and the id that links trigger and
// panel.
type menuNode struct {
	kind    menuNodeKind
	item    DropdownMenuItem
	group   string
	items   []DropdownMenuItem
	subID   string
	submenu []menuNode
}

// menuNodesFor builds the menu tree. baseID names the panel that holds the
// nodes; submenu ids are derived from it and the item position.
func menuNodesFor(items []DropdownMenuItem, baseID string) []menuNode {
	nodes := make([]menuNode, 0, len(items))
	for i, item := range items {
		switch {
		case item.Separator:
			nodes = append(nodes, menuNode{kind: menuNodeSeparator})
		case item.Radio:
			last := len(nodes) - 1
			if last >= 0 && nodes[last].kind == menuNodeGroup && nodes[last].group == item.Group {
				nodes[last].items = append(nodes[last].items, item)
				continue
			}
			nodes = append(nodes, menuNode{
				kind:  menuNodeGroup,
				group: item.Group,
				items: []DropdownMenuItem{item},
			})
		default:
			node := menuNode{kind: menuNodeItem, item: item}
			if len(item.Submenu) > 0 && !item.Disabled && !item.Checkbox && !item.Radio {
				node.subID = baseID + "-sub-" + strconv.Itoa(i+1)
				node.submenu = menuNodesFor(item.Submenu, node.subID)
			}
			nodes = append(nodes, node)
		}
	}
	return nodes
}

// menuItemRole returns the ARIA role of one menu entry.
func menuItemRole(item DropdownMenuItem) string {
	switch {
	case item.Checkbox:
		return "menuitemcheckbox"
	case item.Radio:
		return "menuitemradio"
	default:
		return "menuitem"
	}
}

// menuItemCheckable reports whether the entry has an aria-checked state.
func menuItemCheckable(item DropdownMenuItem) bool {
	return item.Checkbox || item.Radio
}

// dropdownSubmenuAnchorStyle names the submenu trigger as the CSS anchor for
// its panel.
func dropdownSubmenuAnchorStyle(subID string) string {
	if subID == "" {
		return ""
	}
	return "--ui-dropdown-anchor: " + cssAnchorName("ui-dropdown-", subID)
}

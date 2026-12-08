package ui

import "github.com/a-h/templ"

// Tabs renders a CSS-only tab set. Each tab is a radio input, its label and
// its panel, which means tabs work without JavaScript and respond to arrow
// keys the way a native radio group does.
//
// A unique group name (and matching element ids) is generated when
// TabsProps.Name is empty; pass a stable name when the same page is rendered
// by multiple components or when you need deep links to a tab.
func Tabs(p TabsProps) templ.Component {
	name := tabName(p.Name)
	return tabsView(p, name, tabIDs(name, len(p.Items)))
}

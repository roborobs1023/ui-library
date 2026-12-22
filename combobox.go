package ui

import "github.com/a-h/templ"

// Combobox renders a searchable select backed by a native popover. It generates
// the trigger, panel, search and listbox ids from ComboboxProps.ID, or from
// ui.NextID when ID is empty.
func Combobox(p ComboboxProps) templ.Component {
	id := safeID(p.ID, "ui-combobox")
	selectedValue := ""
	selectedLabel := comboboxPlaceholder(p.Placeholder)
	selectedIndex := -1
	for i, option := range p.Options {
		if option.Value == p.Selected {
			selectedValue = option.Value
			selectedLabel = option.Label
			selectedIndex = i
			break
		}
	}
	return comboboxView(p, id, selectedValue, selectedLabel, selectedIndex)
}

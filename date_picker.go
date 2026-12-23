package ui

import (
	"strings"

	"github.com/a-h/templ"
)

// DatePicker renders a date field that opens a Calendar in a native popover.
// The exported wrapper resolves the id and value before rendering the
// template.
func DatePicker(p DatePickerProps) templ.Component {
	id := safeID(p.ID, "ui-datepicker")
	return datePickerView(p, id, normalizeISODate(p.Value), fieldErrorID(id, p.Error, "ui-datepicker-error"))
}

func datePickerPlaceholder(s string) string {
	if strings.TrimSpace(s) == "" {
		return "Pick a date"
	}
	return s
}

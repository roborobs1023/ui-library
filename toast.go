package ui

import "github.com/a-h/templ"

// Trigger returns the invoker-command attributes that show a toast through the
// ToastManager rendered on the page:
//
//	@ui.Button(ui.ButtonProps{
//		Label: "Saved",
//		Attrs: ui.ToastOptions{Title: "Saved", Severity: ui.ColorSuccess}.Trigger(),
//	})
//
// Without invoker-command support the library's ui.js dispatches the same
// command, so the trigger works in every browser that runs the script.
func (t ToastOptions) Trigger() templ.Attributes {
	attrs := templ.Attributes{
		"commandfor": "toast-manager",
		"command":    "--show-toast",
	}
	if t.Title != "" {
		attrs["data-title"] = t.Title
	}
	if t.Description != "" {
		attrs["data-description"] = t.Description
	}
	if t.Severity != "" {
		attrs["data-severity"] = safeSeverity(t.Severity)
	}
	if t.Duration != "" {
		attrs["data-duration"] = t.Duration
	}
	return attrs
}

package ui

import "github.com/a-h/templ"

// Resizable renders panels separated by draggable separator handles. The
// initial panel sizes are normalized to 100%.
func Resizable(p ResizableProps) templ.Component {
	return resizableView(p, resizableSizes(p.Panels))
}

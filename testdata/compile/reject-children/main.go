// Package rejectchildren holds a usage that must not compile: an IconButton
// renders no children.
package rejectchildren

import "github.com/roborobs1023/ui-library"

var _ = ui.WithTooltipChildren("tip-icon", "Hint", ui.IconButtonProps{Label: "Close"}, ui.Text("Save"))

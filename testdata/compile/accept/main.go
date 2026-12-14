// Package accept holds WithTooltip usages that must compile.
package accept

import "github.com/roborobs1023/ui-library"

var (
	button     = ui.WithTooltip("tip-button", "Hint", ui.ButtonProps{Label: "Save"})
	iconButton = ui.WithTooltip("tip-icon", "Hint", ui.IconButtonProps{Label: "Close"})
	chip       = ui.WithTooltip("tip-chip", "Hint", ui.ChipProps{Label: "Chip", Href: "/chip"})
	withKids   = ui.WithTooltipChildren("tip-kids", "Hint", ui.ButtonProps{}, ui.Text("Save"))
)

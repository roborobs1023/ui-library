// Package rejectprops holds WithTooltip and WithTooltipProps usages that must
// not compile: a div is not an interest invoker.
package rejectprops

import "github.com/roborobs1023/ui-library"

var _ = ui.WithTooltip("tip-card", "Hint", ui.CardProps{Title: "Card"})
var _ = ui.WithTooltipProps("tip-card", ui.TooltipProps{Text: "Hint"}, ui.CardProps{Title: "Card"})

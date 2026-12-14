// Package rejectprops holds a WithTooltip usage that must not compile: a div
// is not an interest invoker.
package rejectprops

import "github.com/roborobs1023/ui-library"

var _ = ui.WithTooltip("tip-card", "Hint", ui.CardProps{Title: "Card"})

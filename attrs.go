package ui

import (
	"strings"

	"github.com/a-h/templ"
)

// Class joins the non-empty class names with single spaces. It is used by
// every component to combine the base OPUI class with its modifiers.
func Class(names ...string) string {
	var b strings.Builder
	for _, name := range names {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(name)
	}
	return b.String()
}

// Attrs builds templ.Attributes from alternating name/value pairs. Empty names
// and empty values are skipped, so optional attributes need no conditional:
//
//	Attrs: ui.Attrs("id", "save", "aria-label", "")
//
// returns only id. It returns nil when no pair survives.
func Attrs(pairs ...string) templ.Attributes {
	out := templ.Attributes{}
	for i := 0; i+1 < len(pairs); i += 2 {
		name := strings.TrimSpace(pairs[i])
		if name == "" || pairs[i+1] == "" {
			continue
		}
		out[name] = pairs[i+1]
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// Bool returns a boolean attribute when set is true and nil otherwise. templ
// writes a true attribute without a value and omits a false one, so
// Bool("disabled", true) is the same as an HTML boolean attribute:
//
//	Attrs: ui.Bool("aria-busy", busy)
func Bool(name string, set bool) templ.Attributes {
	if name == "" || !set {
		return nil
	}
	return templ.Attributes{name: true}
}

// Merge combines attribute maps in order; later maps win. It is a convenience
// for building Attrs values from htmx, Alpine and application attributes.
func Merge(attrs ...templ.Attributes) templ.Attributes {
	out := templ.Attributes{}
	for _, a := range attrs {
		for k, v := range a {
			out[k] = v
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// Data builds data-* attributes from the given keys, without the prefix.
func Data(kv map[string]string) templ.Attributes {
	if len(kv) == 0 {
		return nil
	}
	out := make(templ.Attributes, len(kv))
	for k, v := range kv {
		out["data-"+k] = v
	}
	return out
}

// DialogOpen returns the invoker attributes that open the dialog with the
// given id: commandfor=<id> command="show-modal".
func DialogOpen(id string) templ.Attributes {
	return templ.Attributes{"commandfor": id, "command": "show-modal"}
}

// DialogClose returns the invoker attributes that close the dialog with the
// given id: commandfor=<id> command="close".
func DialogClose(id string) templ.Attributes {
	return templ.Attributes{"commandfor": id, "command": "close"}
}

// AnchorTrigger returns the attributes that show an Anchor or Tooltip on hover
// and focus: interestfor and commandfor point at the floating element with the
// given id, command shows its popover so a click keeps a hovered element open,
// and aria-describedby links the trigger to the same id. A second click hides
// a tooltip hint again; Escape dismisses it until hover and focus leave. Put
// them on the trigger:
//
//	@ui.Tooltip(ui.TooltipProps{
//		ID: "tip-save",
//		Text: "Saves the draft",
//		Trigger: ui.Button(ui.ButtonProps{
//			Label: "Save",
//			Attrs: ui.AnchorTrigger("tip-save"),
//		}),
//	})
//
// A disabled Button or IconButton cannot use interestfor; use WithTooltip or
// set TooltipProps.DisabledTrigger instead.
func AnchorTrigger(id string) templ.Attributes {
	if id == "" {
		return nil
	}
	return templ.Attributes{
		"interestfor":      id,
		"commandfor":       id,
		"command":          "show-popover",
		"aria-describedby": id,
	}
}

// PopoverTrigger returns the invoker attributes that toggle the popover or
// dropdown menu with the given id: commandfor and command="toggle-popover",
// aria-haspopup, aria-controls and aria-expanded. Spread them on the trigger's
// Attrs:
//
//	@ui.Popover(ui.PopoverProps{
//		ID: "share",
//		Trigger: ui.Button(ui.ButtonProps{Label: "Share", Attrs: ui.PopoverTrigger("share")}),
//	}) { ... }
//
// ui.js keeps aria-expanded in step as the popover opens and closes. An empty
// id returns nil.
func PopoverTrigger(id string) templ.Attributes {
	return popoverTrigger(id, "dialog")
}

// DropdownMenuTrigger is PopoverTrigger for a DropdownMenu: it sets
// aria-haspopup="menu" and points at the menu with the given id. An empty id
// returns nil.
func DropdownMenuTrigger(id string) templ.Attributes {
	return popoverTrigger(id, "menu")
}

func popoverTrigger(id, haspopup string) templ.Attributes {
	if id == "" {
		return nil
	}
	return templ.Attributes{
		"commandfor":    id,
		"command":       "toggle-popover",
		"aria-haspopup": haspopup,
		"aria-controls": id,
		"aria-expanded": "false",
	}
}

// PopoverClose returns the invoker attributes that close the popover or
// dropdown menu with the given id: commandfor and command="hide-popover".
// Spread them on a close button inside the panel. An empty id returns nil.
func PopoverClose(id string) templ.Attributes {
	if id == "" {
		return nil
	}
	return templ.Attributes{"commandfor": id, "command": "hide-popover"}
}

// tooltipped is implemented by the props of the components whose root element
// the browser accepts as an interest invoker: a <button> or an <a href>. The
// method is unexported, so this package owns the whole set and any other props
// type fails to compile. withTrigger returns the component, whether it can
// trigger, and whether the trigger is disabled.
type tooltipped interface {
	withTrigger(id string) (templ.Component, bool, bool)
}

// WithTooltip adds a tooltip to a component in one call. It merges
// AnchorTrigger(id) into the props' Attrs and returns the finished tooltip:
//
//	@ui.WithTooltip("tip-save", "Saves the draft",
//		ui.ButtonProps{Label: "Save"})
//
// Attributes set in the props win over the ones WithTooltip adds, except
// aria-describedby, which combines the caller's ids with the tooltip id. An
// empty id returns the component without a tooltip. Use WithTooltipChildren
// when the component renders children.
//
// WithTooltip accepts the props of the components whose root element is an
// interest invoker: ButtonProps and IconButtonProps (root <button>) and
// ChipProps with Href (root <a href>). WithTooltipChildren adds the children
// case for ButtonProps, the only accepted component that renders children.
//
// The contract below covers every props struct in the package, and each one
// appears on exactly one line. "Root" is the element that receives Attrs in
// the generated code. Chromium 156 probes with interestfor and a real pointer
// gave the observations:
//
//	Supported (root <button>): ButtonProps, IconButtonProps
//	Supported only with Href (root <a>, else root <div>): ChipProps
//	Excluded, Attrs on root <label>, no hint on hover or focus: ToggleButtonProps, TextFieldProps, TextareaProps, SelectProps, SelectMenuProps, CheckboxProps, RadioProps, SwitchProps, RangeProps
//	Excluded, Attrs on root <div>, no hint on hover: ButtonGroupProps, ToggleGroupProps, CardProps, CalloutProps, BadgeProps, AvatarProps, AvatarGroupProps, FieldGroupProps, TabsProps, ProgressProps, DrawerHeaderProps, ThemeToggleProps
//	Excluded, Attrs on root <div>, the manager element beside its template, no hint on hover: ToastManagerProps
//	Excluded, Attrs on root <div>, no hint on hover: SkeletonProps, ComboboxProps, ScrollAreaProps, ResizableProps, CalendarProps, DatePickerProps, ContextMenuProps
//	Excluded, Attrs on root <nav>, no interestForElement: BreadcrumbProps, PaginationProps
//	Excluded, Attrs on root <kbd>, no interestForElement: KbdProps
//	Excluded, Attrs on item root <a>, <span> or <button>, item attributes only: BreadcrumbItem, PaginationItem, DropdownMenuItem
//	Excluded, Attrs on item root <div>, item attributes only: ResizablePanel
//	Excluded, Attrs on root <span>, no hint on hover: SpinnerProps, AnchorProps, TooltipProps, PopoverProps, DropdownMenuProps
//	Excluded, Attrs on root <details>, whose summary showed no hint on hover: AccordionProps, CollapsibleProps
//	Excluded, Attrs on root <dialog>, no interestForElement: DialogProps, DrawerProps
//	Excluded, Attrs on root <table>, no interestForElement: TableProps
//	Excluded, Attrs on root <ul>, no interestForElement: ListProps
//	Excluded, Attrs on root <li>, no interestForElement: ListItemProps
//	Excluded, Attrs on root <dl>, no interestForElement: DescriptionListProps
//	Excluded, Attrs on root <h1>-<h6>, no interestForElement: HeadingProps
//	Excluded, Attrs on root <p>, no interestForElement: ParagraphProps
//	Excluded, Attrs on root <hr>, no interestForElement: DividerProps
//	Excluded, Attrs on root <form>, no interestForElement: FormProps
//	Excluded, Attrs on root <fieldset>, no interestForElement: FieldsetProps
//	Excluded, no Attrs, root <html>: DocumentProps, which carries HTMLAttrs and BodyAttrs
//	Excluded, no Attrs, root <meta>: MetadataProps
//	Excluded, no Attrs, root <style>: AlpineOptions
//	Excluded, no Attrs, root <link>: AssetOptions
//	Excluded, no Attrs, no element: SelectOption, TabItem, ToastOptions, ComboboxOption
//
// So ButtonProps, IconButtonProps and ChipProps with Href trigger; every other
// props type with Attrs carries the field but cannot trigger; DocumentProps,
// MetadataProps, AlpineOptions, AssetOptions and the four item types have no
// Attrs. A Chip without Href renders a div and returns a plain chip.
// ButtonGroup is a div and ToggleButton is a label, so put the tooltip on a
// button inside them. A disabled Button or IconButton keeps its disabled
// attribute; the one-call helpers wrap it in a focusable span so its tooltip
// can still open on hover and focus.
func WithTooltip[P tooltipped](id, text string, props P) templ.Component {
	return WithTooltipProps(id, TooltipProps{Text: text}, props)
}

// WithTooltipProps is WithTooltip for a tooltip with custom content and
// options. Set Content, Arrow, Position, OpenDelay or CloseDelay on tip; the
// helper replaces tip.ID and tip.Trigger. Text is used when Content is nil. An
// empty id returns the component without a tooltip. It accepts the same props
// types as WithTooltip; use WithTooltipChildrenProps when the trigger renders
// children.
func WithTooltipProps[P tooltipped](id string, tip TooltipProps, props P) templ.Component {
	comp, triggers, disabled := props.withTrigger(id)
	return finishTooltip(id, tip, comp, triggers, disabled)
}

// WithTooltipChildren is WithTooltip for ButtonProps, the only trigger that
// renders children. The children land inside the button:
//
//	@ui.WithTooltipChildren("tip-save", "Saves the draft", ui.ButtonProps{},
//		ui.Text("Save"))
func WithTooltipChildren(id, text string, props ButtonProps, children ...templ.Component) templ.Component {
	return WithTooltipChildrenProps(id, TooltipProps{Text: text}, props, children...)
}

// WithTooltipChildrenProps is WithTooltipProps for ButtonProps. The children
// land inside the button.
func WithTooltipChildrenProps(id string, tip TooltipProps, props ButtonProps, children ...templ.Component) templ.Component {
	props.Attrs = buttonTriggerAttrs(id, props.Disabled, props.Attrs)
	return finishTooltip(id, tip, Button(props, children...), true, props.Disabled)
}

// finishTooltip wraps comp in a Tooltip unless there is no id or the root
// element cannot trigger.
func finishTooltip(id string, tip TooltipProps, comp templ.Component, triggers, disabled bool) templ.Component {
	if id == "" || !triggers {
		return comp
	}
	tip.ID = id
	tip.Trigger = comp
	tip.DisabledTrigger = disabled
	return Tooltip(tip)
}

// mergeTriggerAttrs puts the trigger attributes under the caller's own.
// Caller attributes win, except aria-describedby keeps both values so the
// trigger points at its own help text and the hint.
func mergeTriggerAttrs(trigger, caller templ.Attributes) templ.Attributes {
	out := Merge(trigger, caller)
	id, ok := trigger["aria-describedby"].(string)
	if !ok || id == "" {
		return out
	}
	if own, ok := caller["aria-describedby"]; ok {
		ownText, _ := own.(string)
		out["aria-describedby"] = addDescribedByID(ownText, id)
	}
	return out
}

// addDescribedByID appends id to the space-separated id list unless present.
func addDescribedByID(existing, id string) string {
	fields := strings.Fields(existing)
	for _, field := range fields {
		if field == id {
			return strings.Join(fields, " ")
		}
	}
	fields = append(fields, id)
	return strings.Join(fields, " ")
}

// buttonTriggerAttrs merges the tooltip trigger attributes into caller attrs.
// A disabled button cannot be an interest invoker, so it keeps only
// aria-describedby; Tooltip wraps it in a focusable span instead.
func buttonTriggerAttrs(id string, disabled bool, caller templ.Attributes) templ.Attributes {
	if id == "" {
		return caller
	}
	if disabled {
		return mergeTriggerAttrs(templ.Attributes{"aria-describedby": id}, caller)
	}
	return mergeTriggerAttrs(AnchorTrigger(id), caller)
}

// withTrigger returns the button with the anchor attributes under the caller's
// own, which still win except for aria-describedby. A disabled button gets a
// focusable wrapper through Tooltip instead of inert interest attributes.
func (p ButtonProps) withTrigger(id string) (templ.Component, bool, bool) {
	p.Attrs = buttonTriggerAttrs(id, p.Disabled, p.Attrs)
	return Button(p), true, p.Disabled
}

// withTrigger returns the icon button with the anchor attributes under the
// caller's own. IconButton renders no children.
func (p IconButtonProps) withTrigger(id string) (templ.Component, bool, bool) {
	p.Attrs = buttonTriggerAttrs(id, p.Disabled, p.Attrs)
	return IconButton(p), true, p.Disabled
}

// withTrigger returns the chip with the anchor attributes under the caller's
// own. Without Href the chip is a div, so it keeps no tooltip.
func (p ChipProps) withTrigger(id string) (templ.Component, bool, bool) {
	if p.Href == "" {
		return Chip(p), false, false
	}
	p.Attrs = mergeTriggerAttrs(AnchorTrigger(id), p.Attrs)
	return Chip(p), true, false
}

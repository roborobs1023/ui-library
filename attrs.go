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
// given id, and command toggles its popover. Put them on the trigger:
//
//	@ui.Tooltip(ui.TooltipProps{
//		ID: "tip-save",
//		Text: "Saves the draft",
//		Trigger: ui.Button(ui.ButtonProps{
//			Label: "Save",
//			Attrs: ui.AnchorTrigger("tip-save"),
//		}),
//	})
func AnchorTrigger(id string) templ.Attributes {
	if id == "" {
		return nil
	}
	return templ.Attributes{
		"interestfor": id,
		"commandfor":  id,
		"command":     "toggle-popover",
	}
}

// tooltipped is implemented by the props of the components whose root element
// the browser accepts as an interest invoker: a <button> or an <a href>. The
// method is unexported, so this package owns the whole set and any other props
// type fails to compile.
type tooltipped interface {
	withTrigger(attrs templ.Attributes) (templ.Component, bool)
}

// tooltippedWithChildren is implemented by the props of a component that is a
// trigger and also renders children. Children passed to any other props type
// fail to compile, so they are never dropped at runtime.
type tooltippedWithChildren interface {
	withTriggerChildren(attrs templ.Attributes, children ...templ.Component) (templ.Component, bool)
}

// WithTooltip adds a tooltip to a component in one call. It merges
// AnchorTrigger(id) into the props' Attrs and returns the finished tooltip:
//
//	@ui.WithTooltip("tip-save", "Saves the draft",
//		ui.ButtonProps{Label: "Save"})
//
// Attributes set in the props win over the ones WithTooltip adds. An empty id
// returns the component without a tooltip. Use WithTooltipChildren when the
// component renders children.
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
//	Excluded, Attrs on root <span>, no hint on hover: SpinnerProps, AnchorProps, TooltipProps
//	Excluded, Attrs on root <details>, whose summary showed no hint on hover: AccordionProps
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
//	Excluded, no Attrs, no element: SelectOption, TabItem, ToastOptions
//
// So ButtonProps, IconButtonProps and ChipProps with Href trigger; every other
// props type with Attrs carries the field but cannot trigger; DocumentProps,
// MetadataProps, AlpineOptions, AssetOptions and the three item types have no
// Attrs. A Chip without Href renders a div and returns a plain chip.
// ButtonGroup is a div and ToggleButton is a label, so put the tooltip on a
// button inside them. A disabled Button or IconButton cannot show its tooltip,
// because a disabled button gets no hover or focus. AlpineOptions and AssetOptions belong
// to Alpine and Links, which also write script tags.
func WithTooltip[P tooltipped](id, text string, props P) templ.Component {
	comp, triggers := props.withTrigger(AnchorTrigger(id))
	return finishTooltip(id, text, comp, triggers)
}

// WithTooltipChildren is WithTooltip for a component that renders children.
// The children land inside the trigger:
//
//	@ui.WithTooltipChildren("tip-save", "Saves the draft", ui.ButtonProps{},
//		ui.Text("Save"))
//
// Only ButtonProps satisfies tooltippedWithChildren; passing children to a
// props type that renders none fails to compile.
func WithTooltipChildren[P tooltippedWithChildren](id, text string, props P, children ...templ.Component) templ.Component {
	comp, triggers := props.withTriggerChildren(AnchorTrigger(id), children...)
	return finishTooltip(id, text, comp, triggers)
}

// finishTooltip wraps comp in a Tooltip unless there is no id or the root
// element cannot trigger.
func finishTooltip(id, text string, comp templ.Component, triggers bool) templ.Component {
	if id == "" || !triggers {
		return comp
	}
	return Tooltip(TooltipProps{ID: id, Text: text, Trigger: comp})
}

// withTrigger returns the button with the anchor attributes under the caller's
// own, which still win.
func (p ButtonProps) withTrigger(attrs templ.Attributes) (templ.Component, bool) {
	p.Attrs = Merge(attrs, p.Attrs)
	return Button(p), true
}

// withTriggerChildren returns the button with the children and the anchor
// attributes under the caller's own.
func (p ButtonProps) withTriggerChildren(attrs templ.Attributes, children ...templ.Component) (templ.Component, bool) {
	p.Attrs = Merge(attrs, p.Attrs)
	return Button(p, children...), true
}

// withTrigger returns the icon button with the anchor attributes under the
// caller's own. IconButton renders no children.
func (p IconButtonProps) withTrigger(attrs templ.Attributes) (templ.Component, bool) {
	p.Attrs = Merge(attrs, p.Attrs)
	return IconButton(p), true
}

// withTrigger returns the chip with the anchor attributes under the caller's
// own. Without Href the chip is a div, so it keeps no tooltip.
func (p ChipProps) withTrigger(attrs templ.Attributes) (templ.Component, bool) {
	if p.Href == "" {
		return Chip(p), false
	}
	p.Attrs = Merge(attrs, p.Attrs)
	return Chip(p), true
}

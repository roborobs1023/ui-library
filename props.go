package ui

import "github.com/a-h/templ"

// ButtonProps configures a Button. Type defaults to "button" so that buttons
// inside forms do not submit unless asked to. Icon is rendered before the
// label; children, when given, replace Label with richer content.
type ButtonProps struct {
	Label    string
	Icon     templ.Component
	Variant  Variant
	Color    Color
	Size     Size
	Type     string
	Disabled bool
	Attrs    templ.Attributes
}

// IconButtonProps configures an icon-only button. Label is required: it
// becomes the accessible name through aria-label.
type IconButtonProps struct {
	Label    string
	Icon     templ.Component
	Variant  Variant
	Color    Color
	Size     Size
	Type     string
	Disabled bool
	Attrs    templ.Attributes
}

// ButtonGroupProps groups buttons; the modifiers are inherited by the buttons
// inside through OPUI's descendant selectors.
type ButtonGroupProps struct {
	Variant  Variant
	Color    Color
	Size     Size
	Vertical bool
	Attrs    templ.Attributes
}

// ToggleButtonProps configures a single toggle button backed by a checkbox
// input, so it works without JavaScript and submits with a form.
type ToggleButtonProps struct {
	Label    string
	Name     string
	Value    string
	Checked  bool
	Disabled bool
	Radio    bool
	Size     Size
	Attrs    templ.Attributes
}

// ToggleGroupProps groups toggle buttons into one control.
type ToggleGroupProps struct {
	Single   bool
	Vertical bool
	Size     Size
	Attrs    templ.Attributes
}

// CardProps configures a Card. The header is rendered only when one of
// Overline, Title or Subtitle is set.
type CardProps struct {
	Overline string
	Title    string
	Subtitle string
	Variant  Variant
	AlignEnd bool
	Actions  []templ.Component
	Attrs    templ.Attributes
}

// CalloutProps configures an inline note. Severity colors the callout and
// picks the default icon for info, warning and critical.
type CalloutProps struct {
	Title    string
	Severity Color
	Outlined bool
	Icon     templ.Component
	Attrs    templ.Attributes
}

// BadgeProps configures an indicator attached to its single child. Alignment
// classes are not supported yet; the badge is placed with OPUI's default.
type BadgeProps struct {
	Indicator string
	Dot       bool
	Color     Color
	Invisible bool
	Attrs     templ.Attributes
}

// ChipProps configures a chip. With Href set the chip renders as a link,
// otherwise as a div.
type ChipProps struct {
	Label     string
	Href      string
	Variant   Variant
	Size      Size
	Multiline bool
	Start     templ.Component
	End       templ.Component
	Attrs     templ.Attributes
}

// AvatarProps configures an avatar image. When Src is empty the children are
// rendered instead, which is the place for initials.
type AvatarProps struct {
	Src      string
	Alt      string
	Rounded  bool
	Squared  bool
	Squircle bool
	Attrs    templ.Attributes
}

// AvatarGroupProps groups avatars into a stack.
type AvatarGroupProps struct {
	Attrs templ.Attributes
}

// DividerProps configures a horizontal rule.
type DividerProps struct {
	Border Border
	Attrs  templ.Attributes
}

// ListProps configures a list container.
type ListProps struct {
	Variant    Variant
	Bordered   bool
	Dense      bool
	Gutterless bool
	Attrs      templ.Attributes
}

// ListItemProps configures one list item. Children, when given, are rendered
// inside the text slot; otherwise Headline and Text are used.
type ListItemProps struct {
	Headline  string
	Text      string
	Start     templ.Component
	End       templ.Component
	Inset     bool
	BorderTop bool
	Attrs     templ.Attributes
}

// DescriptionListProps configures a description list.
type DescriptionListProps struct {
	Bordered bool
	Dotted   bool
	Attrs    templ.Attributes
}

// ProgressProps configures a progress bar. Indeterminate omits the value.
type ProgressProps struct {
	Value         float64
	Max           float64
	Variant       Variant
	Indeterminate bool
	Attrs         templ.Attributes
}

// TableProps configures a data table. Each row is a slice of cell
// components; cells are wrapped in <td>. HeadCells optionally replaces Head
// with rich header cells, one per column. CellLabels optionally adds a
// data-label attribute to cells for stacked layouts; each entry matches the
// row and column index. Empty renders one full-width message row when Rows is
// empty.
type TableProps struct {
	Caption    string
	Dense      bool
	Spacious   bool
	Head       []string
	HeadCells  []templ.Component
	Rows       [][]templ.Component
	CellLabels [][]string
	Empty      string
	Attrs      templ.Attributes
}

// FormProps configures a form. Method defaults to "post" when Action is set.
type FormProps struct {
	Action string
	Method string
	Attrs  templ.Attributes
}

// FieldsetProps configures a fieldset with a legend and optional description.
type FieldsetProps struct {
	Legend      string
	Description string
	Disabled    bool
	Invalid     bool
	Attrs       templ.Attributes
}

// FieldGroupProps groups related fields; Row places them side by side.
type FieldGroupProps struct {
	Row   bool
	Attrs templ.Attributes
}

// TextFieldProps configures a single-line input.
type TextFieldProps struct {
	Label       string
	Name        string
	ID          string
	Value       string
	Type        string
	Placeholder string
	StartText   string
	EndText     string
	Required    bool
	Disabled    bool
	Invalid     bool
	Spread      bool
	Small       bool
	Filled      bool
	AutoFit     bool
	InputAttrs  templ.Attributes
	Attrs       templ.Attributes
}

// TextareaProps configures a multi-line input.
type TextareaProps struct {
	Label       string
	Name        string
	ID          string
	Value       string
	Placeholder string
	StartText   string
	EndText     string
	Rows        int
	Required    bool
	Disabled    bool
	Invalid     bool
	Spread      bool
	Small       bool
	Filled      bool
	AutoFit     bool
	InputAttrs  templ.Attributes
	Attrs       templ.Attributes
}

// SelectOption is one option of a Select.
type SelectOption struct {
	Value    string
	Label    string
	Disabled bool
}

// SelectProps configures OPUI's classic native select.
type SelectProps struct {
	Label     string
	Name      string
	ID        string
	Selected  string
	StartText string
	EndText   string
	Options   []SelectOption
	Small     bool
	Filled    bool
	Spread    bool
	Invalid   bool
	Disabled  bool
	Required  bool
	Attrs     templ.Attributes
}

// CheckboxProps configures a checkbox. Indeterminate needs the library's
// script, which is included by Links.
type CheckboxProps struct {
	Label         string
	Name          string
	ID            string
	Value         string
	EndText       string
	Checked       bool
	Indeterminate bool
	Disabled      bool
	Invalid       bool
	Spread        bool
	Stack         bool
	Small         bool
	Attrs         templ.Attributes
}

// RadioProps configures a radio button.
type RadioProps struct {
	Label    string
	Name     string
	ID       string
	Value    string
	EndText  string
	Checked  bool
	Disabled bool
	Invalid  bool
	Stack    bool
	Small    bool
	Attrs    templ.Attributes
}

// SwitchProps configures a switch.
type SwitchProps struct {
	Label         string
	Name          string
	ID            string
	Value         string
	EndText       string
	Checked       bool
	Disabled      bool
	Invalid       bool
	Spread        bool
	Stack         bool
	Small         bool
	UncheckedIcon templ.Component
	CheckedIcon   templ.Component
	// InputAttrs is spread on the <input> after the switch's own attributes,
	InputAttrs templ.Attributes
	// for directives that belong on the control itself (x-model, hx-*). Attrs
	// stays on the <label>, which is the component's root.
	Attrs templ.Attributes
}

// RangeProps configures a range input. Min, Max and Step are omitted when
// zero, leaving the browser defaults. ShowOutput renders an <output> with the
// current value plus Suffix.
type RangeProps struct {
	Label      string
	Name       string
	ID         string
	StartText  string
	EndText    string
	Suffix     string
	Min        float64
	Max        float64
	Step       float64
	Value      float64
	ShowOutput bool
	Invalid    bool
	Disabled   bool
	Attrs      templ.Attributes
}

// AccordionProps configures a details/summary accordion. Name groups
// accordions exclusively; Open starts it expanded.
type AccordionProps struct {
	Summary string
	Name    string
	Open    bool
	Variant Variant
	Card    bool
	Actions []templ.Component
	Attrs   templ.Attributes
}

// DialogProps configures a native dialog. ID is required: the invoker
// attributes from DialogOpen and DialogClose refer to it, as does aria.
// ClosedBy accepts "any", "closerequest" or "none".
type DialogProps struct {
	ID          string
	Title       string
	Description string
	ClosedBy    string
	Variant     Variant
	Card        bool
	Alert       bool
	AlignEnd    bool
	Actions     []templ.Component
	Attrs       templ.Attributes
}

// TabItem is one tab and its panel.
type TabItem struct {
	Label   string
	Content templ.Component
}

// TabsProps configures a CSS-only tab set. Name is used for the radio group
// and element ids; a unique name is generated when it is empty.
type TabsProps struct {
	Name  string
	Items []TabItem
	Attrs templ.Attributes
}

// ToastManagerProps configures the toast container and its template. Attrs is
// spread on the #toast-manager container; keep its id, which is how OPUI's
// toast module finds the container at import time.
type ToastManagerProps struct {
	TemplateID string
	Attrs      templ.Attributes
}

// ToastOptions describes a toast raised by a trigger with
// commandfor="toast-manager". Severity is "success", "critical" or "info";
// Duration uses CSS time units such as "3s" or "1500ms".
type ToastOptions struct {
	Title       string
	Description string
	Severity    Color
	Duration    string
}

// SpinnerProps configures an indeterminate spinner. Label is exposed to
// assistive technology; Attrs is spread on the spinner element.
type SpinnerProps struct {
	Label string
	Attrs templ.Attributes
}

// HeadingProps configures a heading. Level is clamped to 1–6.
type HeadingProps struct {
	Level int
	Text  string
	Attrs templ.Attributes
}

// ParagraphProps configures a paragraph.
type ParagraphProps struct {
	Text  string
	Size  Size
	Attrs templ.Attributes
}

// DocumentProps configures a full HTML document. HTMLAttrs is spread on the
// <html> element, which is where a theme class such as ThemeClass(...) belongs;
// BodyAttrs goes on <body>.
type DocumentProps struct {
	Lang        string
	Title       string
	Description string
	Assets      AssetOptions
	Head        templ.Component
	HTMLAttrs   templ.Attributes
	BodyAttrs   templ.Attributes
	Metadata    []MetadataProps
}

type MetadataProps struct {
	Charset   string
	Name      string
	Content   string
	Property  string
	Httpequiv string
}

// ThemeToggleProps configures ThemeToggle. Label defaults to "Theme".
// Attrs is spread on the wrapper element.
type ThemeToggleProps struct {
	Label string
	Attrs templ.Attributes
}

// DrawerProps configures a drawer: a modal dialog that slides in from an edge
// of the screen. ID is required, because the invoker attributes from
// DialogOpen refer to it. ClosedBy defaults to "any", which also closes the
// drawer on a click outside. The drawer locks page scroll unless NoScrollLock
// is set.
type DrawerProps struct {
	ID                  string
	Title               string
	Side                DrawerSide
	ClosedBy            string
	TransparentBackdrop bool
	NoScrollLock        bool
	Autofocus           bool
	Footer              []templ.Component
	Attrs               templ.Attributes
}

// DrawerHeaderProps configures a drawer header. The close button is rendered
// only when ID is set, because it closes the drawer with that id.
type DrawerHeaderProps struct {
	ID    string
	Title string
	Attrs templ.Attributes
}

// AnchorProps configures a CSS anchor-positioning wrapper. Trigger is the
// element the floating content is anchored to; Floating is the floating
// content. With Hover set the floating content shows on hover and focus, and
// ID is required: spread ui.AnchorTrigger(ID) on the trigger, which also sets
// aria-describedby. Position is a CSS position-area value such as
// "block-start"; empty leaves OPUI's default.
type AnchorProps struct {
	ID       string
	Position string
	Hover    bool
	Trigger  templ.Component
	Floating templ.Component
	Attrs    templ.Attributes
}

// TooltipProps configures a tooltip: a hint that shows on hover and focus and
// stays open on click. A second click or Escape dismisses the hint. ID is
// required: spread ui.AnchorTrigger(ID) on the trigger, which also sets
// aria-describedby. The hint renders with role="tooltip". Text is used when
// Content is nil. Position is a CSS position-area value; empty uses OPUI's
// default, block-start. OpenDelay and CloseDelay take CSS time values such as
// "250ms" or "1s"; empty uses the browser default for native interest
// invokers and 0.5s for the CSS fallback. Delays and the fade follow OPUI's
// --motion token, so prefers-reduced-motion: reduce turns them off.
// DisabledTrigger wraps Trigger in a focusable span so a disabled control can
// show the tooltip; the one-call helpers set it for a disabled trigger.
type TooltipProps struct {
	ID              string
	Text            string
	Content         templ.Component
	Arrow           bool
	Position        string
	OpenDelay       string
	CloseDelay      string
	DisabledTrigger bool
	Trigger         templ.Component
	Attrs           templ.Attributes
}

// SelectMenuProps configures OPUI's customisable select: a native <select>
// with a custom option list. Browsers without customisable selects show a
// normal native select. SelectProps remains the classic select.
type SelectMenuProps struct {
	Label     string
	Name      string
	ID        string
	Selected  string
	StartText string
	EndText   string
	Options   []SelectOption
	Small     bool
	Filled    bool
	Spread    bool
	Invalid   bool
	Disabled  bool
	Required  bool
	Start     templ.Component
	End       templ.Component
	Attrs     templ.Attributes
}

// AlpineOptions configures the Alpine.js script tags. Plugins are Alpine
// package names such as "morph", "focus" or "collapse"; they are loaded from
// the same CDN and version as the core.
type AlpineOptions struct {
	Version string
	URL     string
	Plugins []string
	CSP     bool
	NoCloak bool
}

// AssetOptions locates the stylesheets and script tags emitted by Links and
// Document. Path is the URL prefix the files are mounted at; the *URL fields
// override individual files so assets can be self-hosted or served from a CDN.
// BlocksCSSURL overrides blocks.css, and NoBlocksCSS omits its link tag.
type AssetOptions struct {
	Path         string
	OPUIURL      string
	CSSURL       string
	BlocksCSSURL string
	JSURL        string
	NoOPUI       bool
	NoCSS        bool
	NoBlocksCSS  bool
	NoJS         bool
}

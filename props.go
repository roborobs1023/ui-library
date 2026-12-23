package ui

import (
	"time"

	"github.com/a-h/templ"
)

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

// BadgeProps configures an indicator attached to its single child. Position
// picks the corner; the zero value uses OPUI's default, the top inline-end
// corner.
type BadgeProps struct {
	Indicator string
	Dot       bool
	Color     Color
	Position  BadgePosition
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
// with rich header cells, one per column. HeadCellAttrs optionally adds
// attributes such as aria-sort to each header cell; each entry matches the
// HeadCells index and empty entries are skipped. CellLabels optionally adds a
// data-label attribute to cells for stacked layouts; each entry matches the
// row and column index. Empty renders one full-width message row when Rows is
// empty.
type TableProps struct {
	Caption       string
	Dense         bool
	Spacious      bool
	Head          []string
	HeadCells     []templ.Component
	HeadCellAttrs []templ.Attributes
	Rows          [][]templ.Component
	CellLabels    [][]string
	Empty         string
	Attrs         templ.Attributes
}

// FormProps configures a form. Method defaults to "post" when Action is set.
type FormProps struct {
	Action string
	Method string
	Attrs  templ.Attributes
}

// FieldsetProps configures a fieldset with a legend and optional description.
// Error renders a message in the fieldset and sets data-invalid on it.
type FieldsetProps struct {
	Legend      string
	Description string
	Error       string
	Disabled    bool
	Invalid     bool
	Attrs       templ.Attributes
}

// FieldGroupProps groups related fields; Row places them side by side.
type FieldGroupProps struct {
	Row   bool
	Attrs templ.Attributes
}

// TextFieldProps configures a single-line input. Error renders a message
// below the field, marks the field invalid and points the input at the
// message with aria-describedby and aria-invalid. The message id is ID +
// "-error" when ID is set.
type TextFieldProps struct {
	Label       string
	Name        string
	ID          string
	Value       string
	Type        string
	Placeholder string
	StartText   string
	EndText     string
	Error       string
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

// TextareaProps configures a multi-line input. Error renders a message below
// the field, marks the field invalid and points the textarea at the message
// with aria-describedby and aria-invalid. The message id is ID + "-error"
// when ID is set.
type TextareaProps struct {
	Label       string
	Name        string
	ID          string
	Value       string
	Placeholder string
	StartText   string
	EndText     string
	Error       string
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

// SelectProps configures OPUI's classic native select. Error renders a
// message below the field, marks the field invalid and points the select at
// the message with aria-describedby and aria-invalid. The message id is ID +
// "-error" when ID is set.
type SelectProps struct {
	Label     string
	Name      string
	ID        string
	Selected  string
	StartText string
	EndText   string
	Error     string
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
// script, which is included by Links. InputAttrs is spread on the <input>
// after the checkbox's own attributes, for directives that belong on the
// control itself such as form, hx-* or x-model; Attrs stays on the <label>,
// which is the component's root.
type CheckboxProps struct {
	Label         string
	Name          string
	ID            string
	Value         string
	EndText       string
	Error         string
	Checked       bool
	Indeterminate bool
	Disabled      bool
	Invalid       bool
	Spread        bool
	Stack         bool
	Small         bool
	InputAttrs    templ.Attributes
	Attrs         templ.Attributes
}

// RadioProps configures a radio button. Error renders a message below the
// field, marks the field invalid and points the input at the message with
// aria-describedby and aria-invalid. The message id is ID + "-error" when ID
// is set.
type RadioProps struct {
	Label    string
	Name     string
	ID       string
	Value    string
	EndText  string
	Error    string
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
	Error         string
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
// current value plus Suffix. Error renders a message below the field, marks
// the field invalid and points the input at the message with aria-describedby
// and aria-invalid. The message id is ID + "-error" when ID is set.
type RangeProps struct {
	Label      string
	Name       string
	ID         string
	StartText  string
	EndText    string
	Error      string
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

// BreadcrumbItem is one step of a Breadcrumb. With Href set and Current
// false, the item renders as a link; otherwise it renders as the current page
// when it is the last item or Current is true. Ellipsis renders an ellipsis
// with a visually hidden "More" label and ignores Label and Href. Attrs is
// spread on the link or text element.
type BreadcrumbItem struct {
	Label    string
	Href     string
	Icon     templ.Component
	Ellipsis bool
	Current  bool
	Attrs    templ.Attributes
}

// BreadcrumbProps configures a breadcrumb trail. Label overrides the nav
// accessible name ("Breadcrumb"). Separator overrides the separator between
// items ("/"). Attrs is spread on the root <nav>.
type BreadcrumbProps struct {
	Label     string
	Separator string
	Items     []BreadcrumbItem
	Attrs     templ.Attributes
}

// PaginationKind is the role of a PaginationItem. The zero value is a page
// number. Previous and Next add a chevron and default the label to "Previous"
// and "Next"; Ellipsis renders a hidden overflow marker.
type PaginationKind string

const (
	PaginationPage     PaginationKind = ""
	PaginationPrevious PaginationKind = "previous"
	PaginationNext     PaginationKind = "next"
	PaginationEllipsis PaginationKind = "ellipsis"
)

// PaginationItem is one control of a Pagination. Href renders a link; without
// Href the control is a button, except for Current (a span with
// aria-current="page") and Disabled (a span with aria-disabled="true").
// Ellipsis items ignore Label, Href, Current and Disabled. Attrs is spread on
// the link, button or span.
type PaginationItem struct {
	Label    string
	Href     string
	Kind     PaginationKind
	Current  bool
	Disabled bool
	Attrs    templ.Attributes
}

// PaginationProps configures a pagination navigation. Label overrides the nav
// accessible name ("Pagination"). Attrs is spread on the root <nav>.
type PaginationProps struct {
	Label string
	Items []PaginationItem
	Attrs templ.Attributes
}

// KbdProps configures a keyboard key hint rendered with OPUI's ui-kbd class.
// Text is used when no children are given; children allow rich key content.
type KbdProps struct {
	Text  string
	Attrs templ.Attributes
}

// SkeletonProps configures a loading placeholder. Circle renders a round
// placeholder. Size comes from Attrs, for example a style with inline-size
// and block-size, or from application CSS. The element is hidden from
// assistive technology.
type SkeletonProps struct {
	Circle bool
	Attrs  templ.Attributes
}

// PopoverProps configures a click-triggered popover built on the native
// popover API. ID is required: spread ui.PopoverTrigger(ID) on the trigger's
// Attrs. Label sets aria-label on the popover panel; Role defaults to
// "dialog". AlignEnd aligns the panel to the trigger's inline end. Attrs is
// spread on the wrapper span. Content is passed as children.
type PopoverProps struct {
	ID       string
	Label    string
	Role     string
	AlignEnd bool
	Trigger  templ.Component
	Attrs    templ.Attributes
}

// DropdownMenuItem is one entry of a DropdownMenu. A Separator renders a
// horizontal rule and ignores the other fields. With Href set the entry is a
// link, otherwise a button; a Disabled entry is a span with
// aria-disabled="true". Shortcut renders a right-aligned key hint. Checkbox
// makes the entry a menuitemcheckbox and Radio makes it a menuitemradio, and
// Href is ignored for those two; Checked sets aria-checked and adds a check
// mark. Consecutive radio items with the same Group value share one
// role="group" wrapper, and Group names that group. Submenu turns the entry
// into a submenu trigger with its own menu panel that opens beside it;
// Disabled wins over Submenu, and Checkbox and Radio win over Submenu. Attrs
// is spread on the entry element.
type DropdownMenuItem struct {
	Label     string
	Href      string
	Icon      templ.Component
	Shortcut  string
	Disabled  bool
	Separator bool
	Danger    bool
	Checkbox  bool
	Radio     bool
	Checked   bool
	Group     string
	Submenu   []DropdownMenuItem
	Attrs     templ.Attributes
}

// DropdownMenuProps configures a menu opened by a button using the native
// popover API. ID is required: spread ui.DropdownMenuTrigger(ID) on the
// trigger's Attrs. Label is the menu accessible name and defaults to "Menu".
// AlignEnd aligns the menu to the trigger's inline end. Attrs is spread on the
// wrapper span.
type DropdownMenuProps struct {
	ID       string
	Label    string
	AlignEnd bool
	Trigger  templ.Component
	Items    []DropdownMenuItem
	Attrs    templ.Attributes
}

// CalendarProps configures a month calendar. Month is "YYYY-MM"; an empty
// Month uses the month of Selected, or the current month. Selected is
// "YYYY-MM-DD". Today defaults to the current date and marks that day with
// aria-current="date". WeekStart sets the first column; the zero value is
// Sunday. Name adds a hidden input that submits the selected date. Label names
// the calendar group ("Calendar"). Attrs is spread on the root <div>. With
// ui.js, the previous and next buttons change the month, a day click selects a
// date, and arrow keys, Home, End, PageUp and PageDown move focus. Without
// ui.js the initial month renders and the buttons do not act.
type CalendarProps struct {
	ID        string
	Label     string
	Month     string
	Selected  string
	Today     string
	Name      string
	WeekStart time.Weekday
	Attrs     templ.Attributes
}

// DatePickerProps configures a date field that opens a Calendar in a native
// popover. Value is "YYYY-MM-DD"; an invalid or empty Value shows Placeholder
// ("Pick a date"). Label is the visible field label. Name and Value drive a
// hidden input for form submission, and InputAttrs is spread on that input.
// ID is optional: a unique id is generated when empty and used for the
// trigger, panel and calendar ids. Invalid sets aria-invalid on the trigger.
// Error renders a message below the field, marks the trigger invalid and
// points it at the message with aria-describedby and aria-invalid. Disabled
// disables the trigger and hidden input. Browsers do not validate hidden
// inputs, so validate the date on the server or in form code. Attrs is spread
// on the root <div>. With ui.js, opening the panel focuses the selected day,
// choosing a day updates the hidden input and trigger text, closes the panel
// and returns focus to the trigger. Without ui.js the native popover opens
// with the initial calendar.
type DatePickerProps struct {
	ID          string
	Label       string
	Name        string
	Value       string
	Placeholder string
	Error       string
	Disabled    bool
	Invalid     bool
	InputAttrs  templ.Attributes
	Attrs       templ.Attributes
}

// ContextMenuProps configures a menu that opens at the pointer on right click,
// or on Shift+F10 or the ContextMenu key while focus is inside the area.
// Items use the same fields as DropdownMenuItem: Href makes a link, Label a
// button, Separator a rule, Disabled an inert entry, Icon, Shortcut and Danger
// style the entry, Checkbox and Radio add check marks, and Submenu opens a
// nested menu panel. Label is the menu accessible name ("Context menu").
// ID is optional and names the menu panel. The area content is passed as
// children. The root is focusable by default through tabindex="0"; set
// tabindex in Attrs to change that. Attrs is spread on the root <div>. ui.js
// opens, positions and moves focus into the menu and returns focus to the
// element that opened it on Escape or item choice. Tab or focus leaving the
// menu closes it, and opening a menu closes any other open context menu.
// Without ui.js the menu does not open.
type ContextMenuProps struct {
	ID    string
	Label string
	Items []DropdownMenuItem
	Attrs templ.Attributes
}

// CollapsibleProps configures a native <details> disclosure. Summary is the
// trigger text; Open starts it expanded. Attrs is spread on the root <details>.
type CollapsibleProps struct {
	Summary string
	Open    bool
	Attrs   templ.Attributes
}

// ComboboxOption is one option of a Combobox.
type ComboboxOption struct {
	Value    string
	Label    string
	Disabled bool
}

// ComboboxProps configures a searchable select backed by a native popover. ID
// is optional; a unique id is generated when empty and used for the trigger,
// panel, search and listbox ids. Label is the accessible name ("Options").
// Placeholder shows when no option matches Selected. Name and Selected drive
// the hidden input that submits with a form; InputAttrs is spread on that
// input. Disabled disables the trigger and input. Required sets aria-required
// on the trigger; browsers do not validate hidden inputs, so validate the
// value on the server or in form code. Attrs is spread on the root <div>.
// ui.js filters options and handles selection and keyboard navigation.
type ComboboxProps struct {
	ID                string
	Label             string
	Name              string
	Selected          string
	Placeholder       string
	SearchPlaceholder string
	EmptyText         string
	Options           []ComboboxOption
	Disabled          bool
	Required          bool
	InputAttrs        templ.Attributes
	Attrs             templ.Attributes
}

// ScrollAreaProps configures a scrollable container with styled scrollbars.
// Label adds role="region" and an accessible name; the container is focusable
// so keyboard users can scroll it. Horizontal limits scrolling to the inline
// axis. Size the area with Attrs or application CSS. Attrs is spread on the
// root <div>.
type ScrollAreaProps struct {
	Label      string
	Horizontal bool
	Attrs      templ.Attributes
}

// ResizablePanel is one panel of a Resizable. Content is the panel content.
// Size is the initial share of the group; zero shares the remaining space
// equally. Sizes are normalized to 100%. MinSize and MaxSize are percentages
// enforced while resizing; zero MinSize means 0 and zero MaxSize means 100.
// Attrs is spread on the panel <div>.
type ResizablePanel struct {
	Content templ.Component
	Size    float64
	MinSize float64
	MaxSize float64
	Attrs   templ.Attributes
}

// ResizableProps configures a group of panels separated by draggable handles.
// Vertical stacks panels; the default lays them out horizontally. Each handle
// between adjacent panels is a focusable separator: drag it with a pointer, or
// use the arrow keys, Home and End when it has focus. ui.js keeps the sizes and
// aria-valuenow in step. Attrs is spread on the root <div>.
type ResizableProps struct {
	Vertical bool
	Panels   []ResizablePanel
	Attrs    templ.Attributes
}

// SelectMenuProps configures OPUI's customisable select: a native <select>
// with a custom option list. Browsers without customisable selects show a
// normal native select. SelectProps remains the classic select. Error renders
// a message below the field, marks the field invalid and points the select at
// the message with aria-describedby and aria-invalid. The message id is ID +
// "-error" when ID is set.
type SelectMenuProps struct {
	Label     string
	Name      string
	ID        string
	Selected  string
	StartText string
	EndText   string
	Error     string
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
// BlocksCSSURL overrides blocks.css, and NoBlocksCSS omits its link tag. Set
// Charts on pages that render a blocks.Chart: Links then emits chart.umd.min.js
// before chartjs.js, and pages without charts skip both files. ChartURL and
// ChartJSURL override those two files; NoJS omits them with the other scripts.
type AssetOptions struct {
	Path         string
	OPUIURL      string
	CSSURL       string
	BlocksCSSURL string
	JSURL        string
	ChartURL     string
	ChartJSURL   string
	NoOPUI       bool
	NoCSS        bool
	NoBlocksCSS  bool
	NoJS         bool
	Charts       bool
}

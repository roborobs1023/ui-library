package ui

// Variant is an Open Props UI style variant. Not every component supports
// every variant; each component documents the ones it renders.
type Variant string

const (
	VariantDefault     Variant = ""
	VariantFilled      Variant = "filled"
	VariantOutlined    Variant = "outlined"
	VariantTonal       Variant = "tonal"
	VariantText        Variant = "text"
	VariantElevated    Variant = "elevated"
	VariantTransparent Variant = "transparent"
)

// Class returns the OPUI modifier class, or "" for the default variant.
func (v Variant) Class() string { return modifier(string(v)) }

// Color is an Open Props UI severity or accent color.
type Color string

const (
	ColorDefault  Color = ""
	ColorPrimary  Color = "primary"
	ColorCritical Color = "critical"
	ColorNeutral  Color = "neutral"
	ColorInfo     Color = "info"
	ColorSuccess  Color = "success"
	ColorWarning  Color = "warning"
)

// Class returns the OPUI modifier class, or "" for the default color.
func (c Color) Class() string { return modifier(string(c)) }

// Size is an Open Props UI size modifier.
type Size string

const (
	SizeDefault Size = ""
	SizeXSmall  Size = "x-small"
	SizeSmall   Size = "small"
	SizeLarge   Size = "large"
)

// Class returns the OPUI modifier class, or "" for the default size.
func (s Size) Class() string { return modifier(string(s)) }

// Layout is the label/control layout of form controls: default, side by side
// (spread) or stacked.
type Layout string

const (
	LayoutDefault Layout = ""
	LayoutSpread  Layout = "spread"
	LayoutStack   Layout = "stack"
)

// Class returns the OPUI modifier class, or "" for the default layout.
func (l Layout) Class() string { return modifier(string(l)) }

// Border is the divider/border treatment of dividers.
type Border string

const (
	BorderDefault Border = ""
	BorderFilled  Border = "border-filled"
	BorderPrimary Border = "border-primary"
	BorderTonal   Border = "border-tonal"
)

// Class returns the OPUI modifier class, or "" for the default border.
func (b Border) Class() string { return modifier(string(b)) }

// BadgePosition is the corner a Badge indicator sits on. The zero value is
// OPUI's default, the block-start inline-end corner.
type BadgePosition string

const (
	BadgeTopEnd      BadgePosition = ""
	BadgeTopStart    BadgePosition = "start-start"
	BadgeBottomEnd   BadgePosition = "end-end"
	BadgeBottomStart BadgePosition = "end-start"
)

// Class returns the OPUI modifier class, or "" for the default corner.
func (p BadgePosition) Class() string { return modifier(string(p)) }

// DrawerSide is the edge a Drawer opens from. The zero value opens from the
// inline start, which is OPUI's default.
type DrawerSide string

const (
	DrawerInlineStart DrawerSide = ""
	DrawerInlineEnd   DrawerSide = "inline-end"
	DrawerBlockStart  DrawerSide = "block-start"
	DrawerBlockEnd    DrawerSide = "block-end"
)

// Class returns the OPUI modifier class. The default side is emitted too,
// because OPUI styles the drawer position from the class.
func (s DrawerSide) Class() string {
	if s == "" {
		return "ui-inline-start"
	}
	return modifier(string(s))
}

// modifier turns "filled" into "ui-filled" and leaves "" empty.
func modifier(name string) string {
	if name == "" {
		return ""
	}
	return "ui-" + name
}

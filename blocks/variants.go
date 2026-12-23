package blocks

// LoginVariant selects one official shadcn/ui login block. The value is the
// official block name.
type LoginVariant string

const (
	LoginSimple    LoginVariant = "login-01"
	LoginCover     LoginVariant = "login-02"
	LoginMuted     LoginVariant = "login-03"
	LoginSplit     LoginVariant = "login-04"
	LoginEmailOnly LoginVariant = "login-05"
)

// SignupVariant selects one official shadcn/ui signup block. The value is the
// official block name.
type SignupVariant string

const (
	SignupSimple SignupVariant = "signup-01"
	SignupCover  SignupVariant = "signup-02"
	SignupMuted  SignupVariant = "signup-03"
	SignupSplit  SignupVariant = "signup-04"
	SignupSocial SignupVariant = "signup-05"
)

// SidebarVariant selects one official shadcn/ui sidebar block. The value is
// the official block name.
type SidebarVariant string

const (
	SidebarSimple              SidebarVariant = "sidebar-01"
	SidebarCollapsible         SidebarVariant = "sidebar-02"
	SidebarSubmenus            SidebarVariant = "sidebar-03"
	SidebarFloating            SidebarVariant = "sidebar-04"
	SidebarCollapsibleSubmenus SidebarVariant = "sidebar-05"
	SidebarDropdownSubmenus    SidebarVariant = "sidebar-06"
	SidebarIconRail            SidebarVariant = "sidebar-07"
	SidebarInset               SidebarVariant = "sidebar-08"
	SidebarNested              SidebarVariant = "sidebar-09"
	SidebarPopover             SidebarVariant = "sidebar-10"
	SidebarFileTree            SidebarVariant = "sidebar-11"
	SidebarCalendar            SidebarVariant = "sidebar-12"
	SidebarDialog              SidebarVariant = "sidebar-13"
	SidebarRight               SidebarVariant = "sidebar-14"
	SidebarSplit               SidebarVariant = "sidebar-15"
	SidebarStickyHeader        SidebarVariant = "sidebar-16"
)

// NavbarVariant selects the Navbar layout. It is a block primitive, not an
// official shadcn/ui block name.
type NavbarVariant string

const (
	NavbarSimple    NavbarVariant = "simple"
	NavbarCentered  NavbarVariant = "centered"
	NavbarActionBar NavbarVariant = "action-bar"
)

// ChartVariant selects the Chart.js chart type. It is a block primitive, not
// an official block name.
type ChartVariant string

const (
	ChartArea ChartVariant = "area"
	ChartLine ChartVariant = "line"
	ChartBar  ChartVariant = "bar"
)

// ChartPattern selects a fill pattern for Chart.js bars and points so color is
// not the only signal. The zero value draws no pattern.
type ChartPattern string

const (
	ChartPatternStripes ChartPattern = "stripes"
	ChartPatternDots    ChartPattern = "dots"
)

// ChartTickFormat selects how Chart.js formats value axis ticks. The zero value
// uses plain numbers.
type ChartTickFormat string

const (
	ChartTickCompact ChartTickFormat = "compact"
	ChartTickPercent ChartTickFormat = "percent"
)

// ChartLegendPosition sets where the Chart.js legend sits. The zero value puts
// the legend at the bottom.
type ChartLegendPosition string

const (
	ChartLegendBottom ChartLegendPosition = "bottom"
	ChartLegendTop    ChartLegendPosition = "top"
	ChartLegendLeft   ChartLegendPosition = "left"
	ChartLegendRight  ChartLegendPosition = "right"
)

// DashboardVariant selects one official shadcn/ui dashboard block. The value
// is the official block name.
type DashboardVariant string

const (
	Dashboard01 DashboardVariant = "dashboard-01"
)

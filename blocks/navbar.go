package blocks

import (
	"github.com/a-h/templ"
	ui "github.com/roborobs1023/ui-library"
)

// Navbar renders a page navigation bar. The zero Variant renders the simple
// layout. Above 48rem the links and actions show in the bar; below 48rem they
// move into a mobile drawer opened by a Menu button. The block renders the
// ThemeToggle in the bar and in the mobile drawer unless NoThemeToggle is set.
func Navbar(p NavbarProps) templ.Component {
	v := navbarVariant(p.Variant)
	brand := p.Brand
	if brand == "" {
		brand = "Acme Inc."
	}
	title := p.MobileTitle
	if title == "" {
		title = "Menu"
	}
	label := p.NavLabel
	if label == "" {
		label = "Primary"
	}
	links := p.Links
	if links == nil {
		links = navbarDefaultLinks()
	}
	actions := p.Actions
	if actions == nil {
		actions = navbarDefaultActions()
	}
	mark := p.BrandIcon
	if mark == nil {
		mark = brandIcon()
	}
	drawerID := ui.NextID("navbar-menu")
	var menu *navbarMenuData
	if p.Menu != nil && len(p.Menu.Items) > 0 {
		menuLabel := p.Menu.Label
		if menuLabel == "" {
			menuLabel = "Actions"
		}
		menu = &navbarMenuData{
			desktopID: ui.NextID("navbar-actions"),
			mobileID:  ui.NextID("navbar-actions"),
			label:     menuLabel,
			items:     p.Menu.Items,
		}
	}
	return navbarView(navbarViewData{
		variant:         v,
		brand:           brand,
		brandHref:       sidebarHref(p.BrandHref),
		brandIcon:       mark,
		navLabel:        label,
		links:           links,
		actions:         actions,
		menu:            menu,
		breadcrumbs:     p.Breadcrumbs,
		breadcrumbLabel: p.BreadcrumbLabel,
		showTheme:       !p.NoThemeToggle,
		drawerID:        drawerID,
		mobileTitle:     title,
		attrs:           p.Attrs,
	})
}

func navbarVariant(v NavbarVariant) NavbarVariant {
	switch v {
	case NavbarSimple, NavbarCentered, NavbarActionBar:
		return v
	default:
		return NavbarSimple
	}
}

func navbarDefaultLinks() []NavItem {
	return []NavItem{
		{Title: "Product", Href: "#"},
		{Title: "Features", Href: "#"},
		{Title: "Pricing", Href: "#"},
		{Title: "About", Href: "#"},
	}
}

func navbarDefaultActions() []templ.Component {
	return []templ.Component{
		ui.Button(ui.ButtonProps{Label: "Sign in", Variant: ui.VariantText, Size: ui.SizeSmall}),
		ui.Button(ui.ButtonProps{
			Label:   "Get started",
			Variant: ui.VariantFilled,
			Color:   ui.ColorPrimary,
			Size:    ui.SizeSmall,
		}),
	}
}

type navbarViewData struct {
	variant         NavbarVariant
	brand           string
	brandHref       string
	brandIcon       templ.Component
	navLabel        string
	links           []NavItem
	actions         []templ.Component
	menu            *navbarMenuData
	breadcrumbs     []ui.BreadcrumbItem
	breadcrumbLabel string
	showTheme       bool
	drawerID        string
	mobileTitle     string
	attrs           templ.Attributes
}

type navbarMenuData struct {
	desktopID string
	mobileID  string
	label     string
	items     []ui.DropdownMenuItem
}

func (d navbarViewData) hasActions() bool {
	return len(d.actions) > 0 || d.menu != nil || d.showTheme
}

func (d navbarViewData) hasMobileActions() bool {
	return len(d.actions) > 0 || d.menu != nil
}

func (d navbarViewData) hasDrawer() bool {
	return len(d.links) > 0 || d.hasActions()
}

package blocks

import (
	"github.com/a-h/templ"
	ui "github.com/roborobs1023/ui-library"
)

// AppShell renders the shared sidebar page shell. When Sidebar is set, the
// shell renders the mobile drawer trigger and one drawer. When SidebarRight is
// set with SidebarRightDrawer, it renders a right-aligned trigger and drawer.
// Children render in the main area.
func AppShell(p AppShellProps, children ...templ.Component) templ.Component {
	drawerID := ""
	if p.Sidebar != nil {
		drawerID = ui.NextID("sidebar")
	}
	rightDrawerID := ""
	if p.SidebarRight != nil && p.SidebarRightDrawer {
		rightDrawerID = ui.NextID("sidebar")
	}
	return appShellView(p, drawerID, rightDrawerID, children...)
}

func shellTriggerAttrs(drawerID string) templ.Attributes {
	attrs := ui.DialogOpen(drawerID)
	attrs["aria-haspopup"] = "dialog"
	attrs["aria-controls"] = drawerID
	return attrs
}

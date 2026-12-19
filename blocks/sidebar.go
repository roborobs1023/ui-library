package blocks

import (
	"github.com/a-h/templ"
	ui "github.com/roborobs1023/ui-library"
)

// Sidebar renders one of the sidebar blocks. Most variants use the shared
// AppShell; SidebarDialog renders a trigger and a native settings dialog. The
// zero Variant renders sidebar-01.
func Sidebar(p SidebarProps) templ.Component {
	v := normalizeSidebarVariant(p.Variant)
	popover := v == SidebarPopover
	dialog := v == SidebarDialog
	fileTree := v == SidebarFileTree
	calendar := v == SidebarCalendar
	dropdown := v == SidebarDropdownSubmenus
	nested := v == SidebarNested
	splitLayout := v == SidebarSplit || popover
	brand, meta := sidebarBrandDefaults(v)
	if p.Brand != "" {
		brand = p.Brand
		meta = p.BrandMeta
	}
	if p.BrandMeta != "" {
		meta = p.BrandMeta
	}

	siteSearch := v == SidebarStickyHeader
	search := v == SidebarSimple || v == SidebarCollapsible || v == SidebarCollapsibleSubmenus || nested
	placeholder := "Search the docs..."
	if siteSearch || nested {
		placeholder = "Type to search..."
	}
	if p.SearchPlaceholder != "" {
		placeholder = p.SearchPlaceholder
		if !siteSearch {
			search = true
		}
	}
	if p.NoSearch {
		search = false
		siteSearch = false
	}

	groups := p.Groups
	if groups == nil {
		groups = sidebarDefaultGroups(v)
	}
	var mails []MailItem
	if nested {
		mails = p.Mails
		if mails == nil {
			mails = sidebarDefaultMails()
		}
	}
	crumbs := p.Breadcrumbs
	if crumbs == nil {
		if calendar {
			crumbs = []BreadcrumbItem{{Title: "October 2024"}}
		} else if fileTree {
			crumbs = []BreadcrumbItem{
				{Title: "components", Href: "#"},
				{Title: "ui", Href: "#"},
				{Title: "button.tsx"},
			}
		} else if dialog {
			crumbs = []BreadcrumbItem{
				{Title: "Settings", Href: "#"},
				{Title: "Messages & media"},
			}
		} else if nested {
			crumbs = []BreadcrumbItem{
				{Title: "All Inboxes", Href: "#"},
				{Title: "Inbox"},
			}
		} else if splitLayout {
			crumbs = []BreadcrumbItem{{Title: "Project Management & Task Tracking"}}
		} else {
			crumbs = []BreadcrumbItem{
				{Title: "Build Your Application", Href: "#"},
				{Title: "Data Fetching"},
			}
		}
	}
	content := p.Content
	if content == nil {
		switch {
		case calendar:
			content = sidebarCalendarContent()
		case dialog:
			content = sidebarDialogContent()
		case nested:
			content = sidebarNestedContent()
		case splitLayout:
			content = sidebarSplitContent()
		default:
			content = sidebarDefaultContent()
		}
	}
	footer := p.Footer
	if footer == nil && (v == SidebarIconRail || v == SidebarInset || v == SidebarStickyHeader || nested) {
		footer = sidebarUserFooter()
	}
	if footer == nil && calendar {
		footer = sidebarNewCalendarFooter()
	}
	if footer == nil && dropdown {
		footer = sidebarNewsletterFooter()
	}
	right := p.Right
	if v == SidebarSplit && right == nil {
		right = sidebarSplitRight()
	}
	actionsID := ""
	if popover {
		actionsID = ui.NextID("sidebar-popover")
	}
	dialogID := ""
	if dialog {
		dialogID = ui.NextID("sidebar-dialog")
	}

	return sidebarBlock(sidebarViewData{
		brand:               brand,
		brandMeta:           meta,
		brandHref:           sidebarHref(p.BrandHref),
		search:              search,
		searchPlaceholder:   placeholder,
		groups:              groups,
		mails:               mails,
		breadcrumbs:         crumbs,
		floating:            v == SidebarFloating,
		rail:                v == SidebarIconRail,
		inset:               v == SidebarInset || fileTree || calendar || dropdown,
		fileTree:            fileTree,
		calendar:            calendar,
		dropdownSubmenus:    dropdown,
		nested:              nested,
		rightOnly:           v == SidebarRight,
		sticky:              v == SidebarSplit || calendar || nested,
		siteHeader:          v == SidebarStickyHeader,
		siteSearch:          siteSearch,
		actionsID:           actionsID,
		dialogID:            dialogID,
		collapsibleSubmenus: v == SidebarCollapsibleSubmenus || v == SidebarInset || v == SidebarStickyHeader || popover,
		content:             content,
		footer:              footer,
		right:               right,
		attrs:               p.Attrs,
	})
}

func sidebarShellProps(d sidebarViewData) AppShellProps {
	props := AppShellProps{
		Breadcrumbs: d.breadcrumbs,
		Inset:       d.inset,
		SiteHeader:  d.siteHeader,
		Attrs:       d.attrs,
	}
	switch {
	case d.siteSearch:
		props.HeaderActions = sidebarSiteSearch(d)
	case d.actionsID != "":
		props.HeaderActions = sidebarPopoverActions(d)
	}
	if d.rightOnly {
		props.SidebarRight = sidebarPanel(d)
		props.SidebarRightDrawer = true
		return props
	}
	props.Sidebar = sidebarPanel(d)
	props.SidebarRight = d.right
	props.StickyHeader = d.sticky
	return props
}

type sidebarCalendarData struct {
	groups            []NavGroup
	search            bool
	searchPlaceholder string
	footer            templ.Component
	navLabel          string
}

type sidebarViewData struct {
	brand               string
	brandMeta           string
	brandHref           string
	search              bool
	searchPlaceholder   string
	groups              []NavGroup
	mails               []MailItem
	breadcrumbs         []BreadcrumbItem
	floating            bool
	rail                bool
	inset               bool
	rightOnly           bool
	sticky              bool
	siteHeader          bool
	siteSearch          bool
	actionsID           string
	dialogID            string
	collapsibleSubmenus bool
	fileTree            bool
	calendar            bool
	dropdownSubmenus    bool
	nested              bool
	content             templ.Component
	footer              templ.Component
	right               templ.Component
	attrs               templ.Attributes
}

func normalizeSidebarVariant(v SidebarVariant) SidebarVariant {
	switch v {
	case SidebarSimple, SidebarCollapsible, SidebarSubmenus, SidebarFloating, SidebarCollapsibleSubmenus, SidebarDropdownSubmenus, SidebarIconRail, SidebarInset, SidebarNested, SidebarPopover, SidebarFileTree, SidebarCalendar, SidebarDialog, SidebarRight, SidebarSplit, SidebarStickyHeader:
		return v
	default:
		return SidebarSimple
	}
}

func sidebarBrandDefaults(v SidebarVariant) (string, string) {
	switch v {
	case SidebarIconRail, SidebarInset, SidebarNested, SidebarPopover, SidebarSplit, SidebarStickyHeader:
		return "Acme Inc", "Enterprise"
	case SidebarDialog, SidebarRight, SidebarFileTree, SidebarCalendar:
		return "", ""
	default:
		return "Documentation", "v1.0.0"
	}
}

func sidebarHref(href string) string {
	if href == "" {
		return "#"
	}
	return href
}

func sidebarDefaultGroups(v SidebarVariant) []NavGroup {
	gettingStarted := []NavItem{
		{Title: "Installation", Href: "#"},
		{Title: "Project Structure", Href: "#"},
	}
	build := []NavItem{
		{Title: "Routing", Href: "#"},
		{Title: "Data Fetching", Href: "#", Active: true},
		{Title: "Rendering", Href: "#"},
		{Title: "Caching", Href: "#"},
		{Title: "Styling", Href: "#"},
		{Title: "Optimizing", Href: "#"},
		{Title: "Configuring", Href: "#"},
		{Title: "Testing", Href: "#"},
		{Title: "Authentication", Href: "#"},
		{Title: "Deploying", Href: "#"},
		{Title: "Upgrading", Href: "#"},
		{Title: "Examples", Href: "#"},
	}
	api := []NavItem{
		{Title: "Components", Href: "#"},
		{Title: "File Conventions", Href: "#"},
		{Title: "Functions", Href: "#"},
		{Title: "next.config.js Options", Href: "#"},
		{Title: "CLI", Href: "#"},
		{Title: "Edge Runtime", Href: "#"},
	}
	architecture := []NavItem{
		{Title: "Accessibility", Href: "#"},
		{Title: "Fast Refresh", Href: "#"},
		{Title: "Next.js Compiler", Href: "#"},
		{Title: "Supported Browsers", Href: "#"},
		{Title: "Turbopack", Href: "#"},
	}
	community := []NavItem{
		{Title: "Contribution Guide", Href: "#"},
	}

	platform := []NavItem{
		{
			Title: "Playground", Href: "#", Icon: sidebarTerminalIcon(), Active: true, Open: true,
			Children: []NavItem{
				{Title: "History", Href: "#"},
				{Title: "Starred", Href: "#"},
				{Title: "Settings", Href: "#"},
			},
		},
		{
			Title: "Models", Href: "#", Icon: sidebarBotIcon(),
			Children: []NavItem{
				{Title: "Genesis", Href: "#"},
				{Title: "Explorer", Href: "#"},
				{Title: "Quantum", Href: "#"},
			},
		},
		{
			Title: "Documentation", Href: "#", Icon: sidebarBookIcon(),
			Children: []NavItem{
				{Title: "Introduction", Href: "#"},
				{Title: "Get Started", Href: "#"},
				{Title: "Tutorials", Href: "#"},
				{Title: "Changelog", Href: "#"},
			},
		},
		{
			Title: "Settings", Href: "#", Icon: sidebarSettingsIcon(),
			Children: []NavItem{
				{Title: "General", Href: "#"},
				{Title: "Team", Href: "#"},
				{Title: "Billing", Href: "#"},
				{Title: "Limits", Href: "#"},
			},
		},
	}
	projects := []NavItem{
		{Title: "Design Engineering", Href: "#", Icon: sidebarProjectIcon()},
		{Title: "Sales & Marketing", Href: "#", Icon: sidebarChartIcon()},
		{Title: "Travel", Href: "#", Icon: sidebarMapIcon()},
	}

	switch v {
	case SidebarSimple, SidebarCollapsible:
		collapsible := v == SidebarCollapsible
		return []NavGroup{
			{Title: "Getting Started", Items: gettingStarted, Collapsible: collapsible, Open: collapsible},
			{Title: "Build Your Application", Items: build, Collapsible: collapsible, Open: collapsible},
			{Title: "API Reference", Items: api, Collapsible: collapsible, Open: collapsible},
			{Title: "Architecture", Items: architecture, Collapsible: collapsible, Open: collapsible},
			{Title: "Community", Items: community, Collapsible: collapsible, Open: collapsible},
		}
	case SidebarDropdownSubmenus:
		return []NavGroup{{
			Items: []NavItem{
				{Title: "Getting Started", Href: "#", Children: gettingStarted},
				{Title: "Build Your Application", Href: "#", Children: build},
				{Title: "API Reference", Href: "#", Children: api},
				{Title: "Architecture", Href: "#", Children: architecture},
			},
		}}
	case SidebarIconRail:
		return []NavGroup{
			{Title: "Platform", Items: platform},
			{Title: "Projects", Items: projects, HideWhenCollapsed: true},
		}
	case SidebarInset:
		return []NavGroup{
			{Title: "Platform", Items: platform},
			{Title: "Projects", Items: projects},
			{
				Items: []NavItem{
					{Title: "Support", Href: "#", Icon: sidebarLifeBuoyIcon()},
					{Title: "Feedback", Href: "#", Icon: sidebarSendIcon()},
				},
				Bottom: true,
			},
		}
	case SidebarNested:
		return []NavGroup{{Items: []NavItem{
			{Title: "Inbox", Href: "#", Icon: sidebarInboxIcon(), Active: true},
			{Title: "Drafts", Href: "#", Icon: sidebarFileIcon()},
			{Title: "Sent", Href: "#", Icon: sidebarSendIcon()},
			{Title: "Junk", Href: "#", Icon: sidebarArchiveXIcon()},
			{Title: "Trash", Href: "#", Icon: sidebarTrashIcon()},
		}}}
	case SidebarRight:
		return []NavGroup{{
			Title: "Table of Contents",
			Items: []NavItem{
				{Title: "Getting Started", Href: "#", Children: gettingStarted},
				{Title: "Build Your Application", Href: "#", Children: build},
				{Title: "API Reference", Href: "#", Children: api},
				{Title: "Architecture", Href: "#", Children: architecture},
				{Title: "Community", Href: "#", Children: community},
			},
		}}
	case SidebarCalendar:
		return sidebarDefaultCalendarGroups()
	case SidebarSplit, SidebarPopover:
		return []NavGroup{
			{Items: []NavItem{
				{Title: "Search", Href: "#", Icon: sidebarSearchIcon()},
				{Title: "Ask AI", Href: "#", Icon: sidebarSparklesIcon()},
				{Title: "Home", Href: "#", Icon: sidebarHomeIcon(), Active: true},
				{Title: "Inbox", Href: "#", Icon: sidebarInboxIcon(), Badge: "10"},
			}},
			{Title: "Favorites", Items: sidebarSplitFavorites()},
			{Title: "Workspaces", Items: sidebarSplitWorkspaces()},
			{Items: []NavItem{
				{Title: "Calendar", Href: "#", Icon: sidebarCalendarIcon()},
				{Title: "Settings", Href: "#", Icon: sidebarSettingsIcon()},
				{Title: "Templates", Href: "#", Icon: sidebarProjectIcon()},
				{Title: "Trash", Href: "#", Icon: sidebarTrashIcon()},
				{Title: "Help", Href: "#", Icon: sidebarLifeBuoyIcon()},
			}, Bottom: true},
		}
	case SidebarStickyHeader:
		return []NavGroup{
			{Title: "Platform", Items: platform},
			{Title: "Projects", Items: projects},
			{Items: []NavItem{
				{Title: "Support", Href: "#", Icon: sidebarLifeBuoyIcon()},
				{Title: "Feedback", Href: "#", Icon: sidebarSendIcon()},
			}, Bottom: true},
		}
	case SidebarFileTree:
		return sidebarFileTreeGroups()
	case SidebarDialog:
		return []NavGroup{{
			Items: []NavItem{
				{Title: "Notifications", Href: "#", Icon: sidebarBellIcon()},
				{Title: "Navigation", Href: "#", Icon: sidebarMenuIcon()},
				{Title: "Home", Href: "#", Icon: sidebarHomeIcon()},
				{Title: "Appearance", Href: "#", Icon: sidebarPaintbrushIcon()},
				{Title: "Messages & media", Href: "#", Icon: sidebarMessageIcon(), Active: true},
				{Title: "Language & region", Href: "#", Icon: sidebarGlobeIcon()},
				{Title: "Accessibility", Href: "#", Icon: sidebarKeyboardIcon()},
				{Title: "Mark as read", Href: "#", Icon: sidebarCheckIcon()},
				{Title: "Audio & video", Href: "#", Icon: sidebarVideoIcon()},
				{Title: "Connected accounts", Href: "#", Icon: sidebarLinkIcon()},
				{Title: "Privacy & visibility", Href: "#", Icon: sidebarLockIcon()},
				{Title: "Advanced", Href: "#", Icon: sidebarSettingsIcon()},
			},
		}}
	default:
		openBuild := v == SidebarCollapsibleSubmenus
		return []NavGroup{{
			Items: []NavItem{
				{Title: "Getting Started", Href: "#", Children: gettingStarted},
				{Title: "Build Your Application", Href: "#", Open: openBuild, Children: build},
				{Title: "API Reference", Href: "#", Children: api},
				{Title: "Architecture", Href: "#", Children: architecture},
				{Title: "Community", Href: "#", Children: community},
			},
		}}
	}
}

func sidebarFileTreeGroups() []NavGroup {
	file := func(title string) NavItem { return NavItem{Title: title} }
	folder := func(title string, open bool, children ...NavItem) NavItem {
		return NavItem{Title: title, Open: open, Children: children}
	}
	return []NavGroup{
		{Title: "Changes", Items: []NavItem{
			{Title: "README.md", Badge: "M", BadgeLabel: "Modified"},
			{Title: "api/hello/route.ts", Badge: "U", BadgeLabel: "Untracked"},
			{Title: "app/layout.tsx", Badge: "M", BadgeLabel: "Modified"},
		}},
		{Title: "Files", Items: []NavItem{
			folder("app", false,
				folder("api", false,
					folder("hello", false, file("route.ts")),
				),
				file("page.tsx"),
				file("layout.tsx"),
				folder("blog", false, file("page.tsx")),
			),
			folder("components", true,
				folder("ui", true,
					NavItem{Title: "button.tsx", Active: true},
					file("card.tsx"),
				),
				file("header.tsx"),
				file("footer.tsx"),
			),
			folder("lib", false, file("util.ts")),
			folder("public", false, file("favicon.ico"), file("vercel.svg")),
			file(".eslintrc.json"),
			file(".gitignore"),
			file("next.config.js"),
			file("tailwind.config.js"),
			file("package.json"),
			file("README.md"),
		}},
	}
}

func sidebarSplitFavorites() []NavItem {
	return []NavItem{
		{Title: "Project Management & Task Tracking", Href: "#"},
		{Title: "Family Recipe Collection & Meal Planning", Href: "#"},
		{Title: "Fitness Tracker & Workout Routines", Href: "#"},
		{Title: "Book Notes & Reading List", Href: "#"},
		{Title: "Sustainable Gardening Tips & Plant Care", Href: "#"},
		{Title: "Language Learning Progress & Resources", Href: "#"},
		{Title: "Home Renovation Ideas & Budget Tracker", Href: "#"},
		{Title: "Personal Finance & Investment Portfolio", Href: "#"},
		{Title: "Movie & TV Show Watchlist with Reviews", Href: "#"},
		{Title: "Daily Habit Tracker & Goal Setting", Href: "#"},
	}
}

func sidebarSplitWorkspaces() []NavItem {
	pages := func(titles ...string) []NavItem {
		items := make([]NavItem, len(titles))
		for i, title := range titles {
			items[i] = NavItem{Title: title, Href: "#"}
		}
		return items
	}
	return []NavItem{
		{Title: "Personal Life Management", Href: "#", Children: pages("Daily Journal & Reflection", "Health & Wellness Tracker", "Personal Growth & Learning Goals")},
		{Title: "Professional Development", Href: "#", Children: pages("Career Objectives & Milestones", "Skill Acquisition & Training Log", "Networking Contacts & Events")},
		{Title: "Creative Projects", Href: "#", Children: pages("Writing Ideas & Story Outlines", "Art & Design Portfolio", "Music Composition & Practice Log")},
		{Title: "Home Management", Href: "#", Children: pages("Household Budget & Expense Tracking", "Home Maintenance Schedule & Tasks", "Family Calendar & Event Planning")},
		{Title: "Travel & Adventure", Href: "#", Children: pages("Trip Planning & Itineraries", "Travel Bucket List & Inspiration", "Travel Journal & Photo Gallery")},
	}
}

func sidebarDefaultMails() []MailItem {
	return []MailItem{
		{
			Name:    "William Smith",
			Subject: "Meeting Tomorrow",
			Date:    "09:34 AM",
			Teaser:  "Hi team, just a reminder about our meeting tomorrow at 10 AM.\nPlease come prepared with your project updates.",
		},
		{
			Name:    "Alice Smith",
			Subject: "Re: Project Update",
			Date:    "Yesterday",
			Teaser:  "Thanks for the update. The progress looks great so far.\nLet's schedule a call to discuss the next steps.",
		},
		{
			Name:    "Bob Johnson",
			Subject: "Weekend Plans",
			Date:    "2 days ago",
			Teaser:  "Hey everyone! I'm thinking of organizing a team outing this weekend.\nWould you be interested in a hiking trip or a beach day?",
		},
		{
			Name:    "Emily Davis",
			Subject: "Re: Question about Budget",
			Date:    "2 days ago",
			Teaser:  "I've reviewed the budget numbers you sent over.\nCan we set up a quick call to discuss some potential adjustments?",
		},
		{
			Name:    "Michael Wilson",
			Subject: "Important Announcement",
			Date:    "1 week ago",
			Teaser:  "Please join us for an all-hands meeting this Friday at 3 PM.\nWe have some exciting news to share about the company's future.",
		},
		{
			Name:    "Sarah Brown",
			Subject: "Re: Feedback on Proposal",
			Date:    "1 week ago",
			Teaser:  "Thank you for sending over the proposal. I've reviewed it and have some thoughts.\nCould we schedule a meeting to discuss my feedback in detail?",
		},
		{
			Name:    "David Lee",
			Subject: "New Project Idea",
			Date:    "1 week ago",
			Teaser:  "I've been brainstorming and came up with an interesting project concept.\nDo you have time this week to discuss its potential impact and feasibility?",
		},
		{
			Name:    "Olivia Wilson",
			Subject: "Vacation Plans",
			Date:    "1 week ago",
			Teaser:  "Just a heads up that I'll be taking a two-week vacation next month.\nI'll make sure all my projects are up to date before I leave.",
		},
		{
			Name:    "James Martin",
			Subject: "Re: Conference Registration",
			Date:    "1 week ago",
			Teaser:  "I've completed the registration for the upcoming tech conference.\nLet me know if you need any additional information from my end.",
		},
		{
			Name:    "Sophia White",
			Subject: "Team Dinner",
			Date:    "1 week ago",
			Teaser:  "To celebrate our recent project success, I'd like to organize a team dinner.\nAre you available next Friday evening? Please let me know your preferences.",
		},
	}
}

func sidebarMailTitle(groups []NavGroup) string {
	for _, group := range groups {
		for _, item := range group.Items {
			if item.Active && item.Title != "" {
				return item.Title
			}
		}
	}
	return "Inbox"
}

func sidebarDefaultCalendarGroups() []NavGroup {
	return []NavGroup{
		{Title: "My Calendars", Collapsible: true, Open: true, Items: []NavItem{
			{Title: "Personal", Active: true},
			{Title: "Work", Active: true},
			{Title: "Family"},
		}},
		{Title: "Favorites", Collapsible: true, Items: []NavItem{
			{Title: "Holidays"},
			{Title: "Birthdays"},
		}},
		{Title: "Other", Collapsible: true, Items: []NavItem{
			{Title: "Travel"},
			{Title: "Reminders"},
			{Title: "Deadlines"},
		}},
	}
}

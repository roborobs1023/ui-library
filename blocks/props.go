package blocks

import "github.com/a-h/templ"

// AuthLayoutProps configures the page-level auth layout. Children sit in the
// centered panel. Set Image to show a cover image beside the panel on wide
// screens, or Media to show the same panel with a styled placeholder. Muted
// uses the tonal surface for the page background.
type AuthLayoutProps struct {
	Image    string
	ImageAlt string
	Media    bool
	Muted    bool
	Attrs    templ.Attributes
}

// AuthCardProps configures the card inside an AuthLayout. Title renders as the
// page heading, Description sits below it, and Footer is a small centered slot
// below the form or other children.
type AuthCardProps struct {
	Title       string
	Description string
	Footer      templ.Component
	Attrs       templ.Attributes
}

// PageHeaderProps configures a page title block. Actions are aligned to the end
// on wide screens and wrap below the text on narrow screens.
type PageHeaderProps struct {
	Title       string
	Description string
	Actions     []templ.Component
	Attrs       templ.Attributes
}

// StatCardProps configures a summary metric. Icon is decorative and hidden
// from assistive technology; the label supplies the meaning.
type StatCardProps struct {
	Label string
	Value string
	Trend string
	Icon  templ.Component
	Attrs templ.Attributes
}

// EmptyStateProps configures an empty-state panel. Icon is decorative, and
// Actions are centered below the description.
type EmptyStateProps struct {
	Title       string
	Description string
	Icon        templ.Component
	Actions     []templ.Component
	Attrs       templ.Attributes
}

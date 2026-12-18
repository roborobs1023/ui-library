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
// below the form or other children. Plain removes the card surface so the form
// sits directly on the page, and Centered centers the header text.
type AuthCardProps struct {
	Title       string
	Description string
	Plain       bool
	Centered    bool
	Footer      templ.Component
	Attrs       templ.Attributes
}

// AuthProvider configures one social sign-in button. Name is the provider name,
// such as "Google"; it becomes the button label and the form value in
// lower-case letters and digits. Icon is decorative and defaults use the
// official provider brand marks. On icon-only layouts the label becomes the
// accessible name; if any provider has an empty Icon, all providers use
// labeled buttons.
type AuthProvider struct {
	Name string
	Icon templ.Component
}

// LoginProps configures a Login block. Variant selects one of the five
// official login blocks; the zero value renders login-01. Action and Method
// configure the form, and Title, Description and Brand override variant
// defaults. A nil Providers slice uses the variant defaults; an empty, non-nil
// slice hides the provider buttons. EmailValue refills the email field. Error
// renders a callout and links the fields to it with aria-describedby.
// ForgotHref, SignupHref, TermsHref and PrivacyHref default to "#".
// FormAttrs is spread on the <form>, and Attrs is spread on the layout root.
type LoginProps struct {
	Variant     LoginVariant
	Action      string
	Method      string
	Title       string
	Description string
	Brand       string
	BrandHref   string
	EmailValue  string
	ForgotHref  string
	SignupHref  string
	TermsHref   string
	PrivacyHref string
	Providers   []AuthProvider
	Image       string
	ImageAlt    string
	Error       string
	FormAttrs   templ.Attributes
	Attrs       templ.Attributes
}

// SignupProps configures a Signup block. Variant selects one of the five
// official signup blocks; the zero value renders signup-01. Fields follow
// LoginProps, with NameValue for the full-name field, SigninHref for the
// footer link, FormAttrs on the <form> and Attrs on the layout root.
type SignupProps struct {
	Variant     SignupVariant
	Action      string
	Method      string
	Title       string
	Description string
	Brand       string
	BrandHref   string
	NameValue   string
	EmailValue  string
	SigninHref  string
	TermsHref   string
	PrivacyHref string
	Providers   []AuthProvider
	Image       string
	ImageAlt    string
	Error       string
	FormAttrs   templ.Attributes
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

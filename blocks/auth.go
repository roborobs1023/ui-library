package blocks

import (
	"strings"

	"github.com/a-h/templ"
	ui "github.com/roborobs1023/ui-library"
)

// Login renders one of the official login blocks. The zero Variant renders
// login-01.
func Login(p LoginProps) templ.Component {
	v := normalizeLoginVariant(p.Variant)
	brand := brandName(p.Brand)
	title, description := loginTitle(v, brand)
	if p.Title != "" {
		title = p.Title
	}
	if p.Description != "" {
		description = p.Description
	}
	return loginView(loginViewData{
		props:   p,
		variant: v,
		authView: authView{
			errorID:     authErrorID("login", p.Error),
			brand:       brand,
			title:       title,
			description: description,
			providers:   loginProviders(v, p.Providers),
		},
	})
}

// Signup renders one of the official signup blocks. The zero Variant renders
// signup-01.
func Signup(p SignupProps) templ.Component {
	v := normalizeSignupVariant(p.Variant)
	brand := brandName(p.Brand)
	title, description := signupTitle(v, brand)
	if p.Title != "" {
		title = p.Title
	}
	if p.Description != "" {
		description = p.Description
	}
	return signupView(signupViewData{
		props:   p,
		variant: v,
		authView: authView{
			errorID:     authErrorID("signup", p.Error),
			brand:       brand,
			title:       title,
			description: description,
			providers:   signupProviders(v, p.Providers),
		},
	})
}

// authView holds the values both auth blocks share after defaults are applied.
type authView struct {
	errorID     string
	brand       string
	title       string
	description string
	providers   []AuthProvider
}

type loginViewData struct {
	props   LoginProps
	variant LoginVariant
	authView
}

type signupViewData struct {
	props   SignupProps
	variant SignupVariant
	authView
}

func authErrorID(prefix, message string) string {
	if message == "" {
		return ""
	}
	return ui.NextID(prefix + "-error")
}

func authInputAttrs(autocomplete, errorID string, invalid bool) templ.Attributes {
	attrs := templ.Attributes{"autocomplete": autocomplete}
	if invalid && errorID != "" {
		attrs["aria-describedby"] = errorID
		attrs["aria-invalid"] = "true"
	}
	return attrs
}

func authProviderAttrs(name string) templ.Attributes {
	return templ.Attributes{
		"name":           "provider",
		"value":          providerSlug(name),
		"formnovalidate": true,
	}
}

func authProvidersHaveIcons(providers []AuthProvider) bool {
	for _, provider := range providers {
		if provider.Icon == nil {
			return false
		}
	}
	return true
}

func authHref(href string) string {
	if href == "" {
		return "#"
	}
	return href
}

func brandName(name string) string {
	if name == "" {
		return "Acme Inc."
	}
	return name
}

func providerSlug(name string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(name) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "provider"
	}
	return b.String()
}

func normalizeLoginVariant(v LoginVariant) LoginVariant {
	switch v {
	case LoginCover, LoginMuted, LoginSplit, LoginEmailOnly:
		return v
	default:
		return LoginSimple
	}
}

func normalizeSignupVariant(v SignupVariant) SignupVariant {
	switch v {
	case SignupCover, SignupMuted, SignupSplit, SignupSocial:
		return v
	default:
		return SignupSimple
	}
}

func loginProviders(v LoginVariant, given []AuthProvider) []AuthProvider {
	if given != nil {
		return given
	}
	switch v {
	case LoginCover:
		return []AuthProvider{{Name: "GitHub", Icon: githubIcon()}}
	case LoginMuted, LoginEmailOnly:
		return []AuthProvider{{Name: "Apple", Icon: appleIcon()}, {Name: "Google", Icon: googleIcon()}}
	case LoginSplit:
		return []AuthProvider{{Name: "Apple", Icon: appleIcon()}, {Name: "Google", Icon: googleIcon()}, {Name: "Meta", Icon: metaIcon()}}
	default:
		return []AuthProvider{{Name: "Google", Icon: googleIcon()}}
	}
}

func signupProviders(v SignupVariant, given []AuthProvider) []AuthProvider {
	if given != nil {
		return given
	}
	switch v {
	case SignupCover:
		return []AuthProvider{{Name: "GitHub", Icon: githubIcon()}}
	case SignupMuted:
		return nil
	case SignupSplit:
		return []AuthProvider{{Name: "Apple", Icon: appleIcon()}, {Name: "Google", Icon: googleIcon()}, {Name: "Meta", Icon: metaIcon()}}
	case SignupSocial:
		return []AuthProvider{{Name: "Apple", Icon: appleIcon()}, {Name: "Google", Icon: googleIcon()}}
	default:
		return []AuthProvider{{Name: "Google", Icon: googleIcon()}}
	}
}

func loginProviderPrefix(v LoginVariant) string {
	if v == LoginEmailOnly {
		return "Continue with "
	}
	return "Login with "
}

func signupProviderPrefix(v SignupVariant) string {
	if v == SignupSocial {
		return "Continue with "
	}
	return "Sign up with "
}

func welcomeTitle(brand string) string {
	return "Welcome to " + strings.TrimRight(brand, ".") + "."
}

func loginTitle(v LoginVariant, brand string) (string, string) {
	switch v {
	case LoginCover:
		return "Login to your account", "Enter your email below to login to your account"
	case LoginMuted:
		return "Welcome back", "Login with your Apple or Google account"
	case LoginSplit:
		return "Welcome back", "Login to your " + brand + " account"
	case LoginEmailOnly:
		return welcomeTitle(brand), ""
	default:
		return "Login to your account", "Enter your email below to login to your account"
	}
}

func signupTitle(v SignupVariant, brand string) (string, string) {
	switch v {
	case SignupCover:
		return "Create your account", "Fill in the form below to create your account"
	case SignupMuted, SignupSplit:
		return "Create your account", "Enter your email below to create your account"
	case SignupSocial:
		return welcomeTitle(brand), ""
	default:
		return "Create an account", "Enter your information below to create your account"
	}
}

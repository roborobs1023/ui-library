package blocks

import (
	"bytes"
	"context"
	stdhtml "html"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/a-h/templ"
	ui "github.com/roborobs1023/ui-library"
)

func render(t *testing.T, c templ.Component) string {
	t.Helper()
	var buf bytes.Buffer
	if err := c.Render(context.Background(), &buf); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func TestAuthLayoutAndCard(t *testing.T) {
	html := render(t, AuthLayout(
		AuthLayoutProps{
			Muted: true,
			Attrs: templ.Attributes{"id": "sign-in"},
		},
		AuthCard(
			AuthCardProps{
				Title:       "Sign in",
				Description: "Use your email and password.",
				Footer:      ui.Text("Need an account?"),
			},
			ui.Text("Form body"),
		),
	))

	for _, want := range []string{
		`class="ui-block-auth ui-block-auth-muted"`,
		`id="sign-in"`,
		`class="ui-block-auth-panel"`,
		`class="ui-block-auth-card"`,
		`<h1 class="ui-h1">Sign in</h1>`,
		`Use your email and password.`,
		`Form body`,
		`class="ui-block-auth-footer"`,
		`Need an account?`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("AuthLayout output missing %q:\n%s", want, html)
		}
	}
}

func TestAuthLayoutMedia(t *testing.T) {
	placeholder := render(t, AuthLayout(AuthLayoutProps{Media: true}, ui.Text("Body")))
	if !strings.Contains(placeholder, `class="ui-block-auth-media"`) ||
		!strings.Contains(placeholder, `class="ui-block-auth-placeholder"`) {
		t.Errorf("Media without Image should render a placeholder:\n%s", placeholder)
	}

	image := render(t, AuthLayout(AuthLayoutProps{
		Image:    "/cover.jpg",
		ImageAlt: "A workspace",
	}, ui.Text("Body")))
	if !strings.Contains(image, `src="/cover.jpg"`) ||
		!strings.Contains(image, `alt="A workspace"`) {
		t.Errorf("Image should render an img with alt text:\n%s", image)
	}
	if strings.Contains(image, "ui-block-auth-placeholder") {
		t.Errorf("Image should not render a placeholder:\n%s", image)
	}
}

func TestAuthVariantsMapToOfficialBlocks(t *testing.T) {
	logins := map[LoginVariant]string{
		LoginSimple:    "login-01",
		LoginCover:     "login-02",
		LoginMuted:     "login-03",
		LoginSplit:     "login-04",
		LoginEmailOnly: "login-05",
	}
	for variant, want := range logins {
		if string(variant) != want {
			t.Errorf("login variant = %q, want %q", variant, want)
		}
	}
	signups := map[SignupVariant]string{
		SignupSimple: "signup-01",
		SignupCover:  "signup-02",
		SignupMuted:  "signup-03",
		SignupSplit:  "signup-04",
		SignupSocial: "signup-05",
	}
	for variant, want := range signups {
		if string(variant) != want {
			t.Errorf("signup variant = %q, want %q", variant, want)
		}
	}

	if render(t, Login(LoginProps{})) != render(t, Login(LoginProps{Variant: LoginSimple})) {
		t.Error("zero Login variant should render login-01")
	}
	if render(t, Signup(SignupProps{})) != render(t, Signup(SignupProps{Variant: SignupSimple})) {
		t.Error("zero Signup variant should render signup-01")
	}
}

func TestLoginVariants(t *testing.T) {
	tests := []struct {
		name    string
		props   LoginProps
		want    []string
		notWant []string
	}{
		{
			name:  "login-01 simple",
			props: LoginProps{Variant: LoginSimple, Action: "/login", Method: "post"},
			want: []string{
				`<h1 class="ui-h1">Login to your account</h1>`,
				`Enter your email below to login to your account`,
				`action="/login"`,
				`method="post"`,
				`name="email"`,
				`autocomplete="email"`,
				`name="password"`,
				`autocomplete="current-password"`,
				`Forgot your password?`,
				`>Login</button>`,
				`>Login with Google</button>`,
				`name="provider"`,
				`value="google"`,
				`>Sign up</a>`,
			},
			notWant: []string{
				`ui-block-auth-media`, `ui-block-auth-muted`, `ui-block-auth-terms`,
				`ui-block-auth-card-plain`, `Or continue with`,
			},
		},
		{
			name:  "login-02 cover",
			props: LoginProps{Variant: LoginCover},
			want: []string{
				`ui-block-auth-media`,
				`ui-block-auth-placeholder`,
				`ui-block-auth-cover`,
				`ui-block-auth-brand`,
				`Acme Inc.`,
				`ui-block-auth-card-plain`,
				`Login to your account`,
				`Or continue with`,
				`>Login with GitHub</button>`,
				`>Sign up</a>`,
			},
			notWant: []string{
				`ui-block-auth-muted`, `ui-block-auth-terms`,
				`ui-block-auth-providers-icons`, `ui-block-auth-providers-pair`,
			},
		},
		{
			name:  "login-03 muted",
			props: LoginProps{Variant: LoginMuted},
			want: []string{
				`ui-block-auth-muted`,
				`ui-block-auth-stack`,
				`ui-block-auth-brand`,
				`ui-block-auth-card-centered`,
				`Welcome back`,
				`Login with your Apple or Google account`,
				`Or continue with`,
				`>Login with Apple</button>`,
				`>Login with Google</button>`,
				`Forgot your password?`,
				`By clicking continue`,
				`>Terms of Service</a>`,
				`>Privacy Policy</a>`,
			},
			notWant: []string{
				`ui-block-auth-media`, `ui-block-auth-card-plain`,
				`ui-block-auth-providers-pair`, `ui-block-auth-providers-icons`,
			},
		},
		{
			name:  "login-04 split",
			props: LoginProps{Variant: LoginSplit},
			want: []string{
				`ui-block-auth-muted`,
				`ui-block-auth-media`,
				`ui-block-auth-placeholder`,
				`ui-block-auth-card-centered`,
				`ui-block-auth-providers-icons`,
				`aria-label="Login with Apple"`,
				`aria-label="Login with Google"`,
				`aria-label="Login with Meta"`,
				`ui-icon-button`,
				`Welcome back`,
				`Or continue with`,
				`By clicking continue`,
			},
			notWant: []string{
				`ui-block-auth-brand`, `ui-block-auth-card-plain`,
				`Login with Apple</button>`,
			},
		},
		{
			name:  "login-05 email only",
			props: LoginProps{Variant: LoginEmailOnly},
			want: []string{
				`<h1 class="ui-h1">Welcome to Acme Inc.</h1>`,
				`name="email"`,
				`>Login</button>`,
				`ui-block-auth-divider`,
				`<span>Or</span>`,
				`ui-block-auth-providers-pair`,
				`>Continue with Apple</button>`,
				`>Continue with Google</button>`,
				`ui-block-auth-card-plain`,
				`ui-block-auth-brand`,
				`By clicking continue`,
			},
			notWant: []string{
				`Acme Inc..`, `name="password"`, `Forgot your password?`,
				`ui-block-auth-muted`, `ui-block-auth-media`,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			html := render(t, Login(tt.props))
			for _, want := range tt.want {
				if !strings.Contains(html, want) {
					t.Errorf("Login output missing %q:\n%s", want, html)
				}
			}
			for _, no := range tt.notWant {
				if strings.Contains(html, no) {
					t.Errorf("Login output should not contain %q:\n%s", no, html)
				}
			}
		})
	}
}

func TestSignupVariants(t *testing.T) {
	tests := []struct {
		name    string
		props   SignupProps
		want    []string
		notWant []string
	}{
		{
			name:  "signup-01 simple",
			props: SignupProps{Variant: SignupSimple, Action: "/signup", Method: "post"},
			want: []string{
				`<h1 class="ui-h1">Create an account</h1>`,
				`Enter your information below to create your account`,
				`action="/signup"`,
				`method="post"`,
				`Full Name`,
				`name="name"`,
				`autocomplete="name"`,
				`name="email"`,
				`use this to contact you`,
				`name="password"`,
				`autocomplete="new-password"`,
				`Must be at least 8 characters long.`,
				`name="confirm_password"`,
				`Confirm Password`,
				`Please confirm your password.`,
				`>Create Account</button>`,
				`>Sign up with Google</button>`,
				`name="provider"`,
				`value="google"`,
				`>Sign in</a>`,
			},
			notWant: []string{
				`ui-block-auth-media`, `ui-block-auth-muted`, `ui-block-auth-terms`,
				`ui-block-auth-divider`, `ui-block-auth-card-plain`,
			},
		},
		{
			name:  "signup-02 cover",
			props: SignupProps{Variant: SignupCover},
			want: []string{
				`ui-block-auth-media`,
				`ui-block-auth-placeholder`,
				`ui-block-auth-cover`,
				`ui-block-auth-brand`,
				`ui-block-auth-card-plain`,
				`Create your account`,
				`Fill in the form below to create your account`,
				`Full Name`,
				`name="confirm_password"`,
				`Or continue with`,
				`>Sign up with GitHub</button>`,
				`>Sign in</a>`,
			},
			notWant: []string{
				`ui-block-auth-muted`, `ui-block-auth-terms`,
				`ui-block-auth-providers-icons`, `ui-block-auth-providers-pair`,
			},
		},
		{
			name:  "signup-03 muted",
			props: SignupProps{Variant: SignupMuted},
			want: []string{
				`ui-block-auth-muted`,
				`ui-block-auth-stack`,
				`ui-block-auth-brand`,
				`ui-block-auth-card-centered`,
				`Full Name`,
				`ui-block-auth-password-row`,
				`name="password"`,
				`name="confirm_password"`,
				`class="ui-block-auth-hint">Must be at least 8 characters long.`,
				`>Create Account</button>`,
				`By clicking continue`,
				`>Sign in</a>`,
			},
			notWant: []string{
				`ui-block-auth-media`, `ui-block-auth-providers`,
				`Or continue with`, `ui-block-auth-card-plain`,
			},
		},
		{
			name:  "signup-04 split",
			props: SignupProps{Variant: SignupSplit},
			want: []string{
				`ui-block-auth-muted`,
				`ui-block-auth-media`,
				`ui-block-auth-placeholder`,
				`ui-block-auth-card-centered`,
				`ui-block-auth-password-row`,
				`use this to contact you`,
				`ui-block-auth-providers-icons`,
				`aria-label="Sign up with Apple"`,
				`aria-label="Sign up with Google"`,
				`aria-label="Sign up with Meta"`,
				`ui-icon-button`,
				`Or continue with`,
				`By clicking continue`,
			},
			notWant: []string{
				`ui-block-auth-brand`, `name="name"`, `Full Name`,
				`ui-block-auth-card-plain`, `Sign up with Apple</button>`,
			},
		},
		{
			name:  "signup-05 social",
			props: SignupProps{Variant: SignupSocial},
			want: []string{
				`<h1 class="ui-h1">Welcome to Acme Inc.</h1>`,
				`ui-block-auth-brand`,
				`ui-block-auth-card-plain`,
				`ui-block-auth-card-centered`,
				`name="email"`,
				`>Create Account</button>`,
				`<span>Or</span>`,
				`ui-block-auth-providers-pair`,
				`>Continue with Apple</button>`,
				`>Continue with Google</button>`,
				`By clicking continue`,
				`>Sign in</a>`,
			},
			notWant: []string{
				`Acme Inc..`, `name="password"`, `name="name"`, `Full Name`,
				`ui-block-auth-media`, `ui-block-auth-muted`, `Or continue with`,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			html := render(t, Signup(tt.props))
			for _, want := range tt.want {
				if !strings.Contains(html, want) {
					t.Errorf("Signup output missing %q:\n%s", want, html)
				}
			}
			for _, no := range tt.notWant {
				if strings.Contains(html, no) {
					t.Errorf("Signup output should not contain %q:\n%s", no, html)
				}
			}
		})
	}
}

func TestAuthBlockOptions(t *testing.T) {
	html := render(t, Login(LoginProps{
		Variant:     LoginCover,
		Title:       "Welcome to Example",
		Description: "Use your account.",
		Brand:       "Example",
		BrandHref:   "/",
		Image:       "/cover.jpg",
		ImageAlt:    "A desk",
		EmailValue:  "ada@example.com",
		ForgotHref:  "/forgot",
		SignupHref:  "/signup",
		Action:      "/login",
		Method:      "post",
		Providers:   []AuthProvider{},
		FormAttrs:   templ.Attributes{"data-form": "login"},
		Attrs:       templ.Attributes{"id": "login-root"},
	}))
	for _, want := range []string{
		`Welcome to Example`,
		`Use your account.`,
		`<span>Example</span>`,
		`href="/"`,
		`src="/cover.jpg"`,
		`alt="A desk"`,
		`value="ada@example.com"`,
		`href="/forgot"`,
		`href="/signup"`,
		`action="/login"`,
		`method="post"`,
		`data-form="login"`,
		`id="login-root"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("Login options output missing %q:\n%s", want, html)
		}
	}
	for _, no := range []string{`ui-block-auth-placeholder`, `ui-block-auth-providers`} {
		if strings.Contains(html, no) {
			t.Errorf("Login options output should not contain %q:\n%s", no, html)
		}
	}

	custom := render(t, Login(LoginProps{
		Variant:   LoginSimple,
		Providers: []AuthProvider{{Name: "GitLab"}},
	}))
	for _, want := range []string{`>Login with GitLab</button>`, `name="provider"`, `value="gitlab"`} {
		if !strings.Contains(custom, want) {
			t.Errorf("Custom provider output missing %q:\n%s", want, custom)
		}
	}
	if strings.Contains(custom, `value="google"`) {
		t.Errorf("Custom provider list should replace the default:\n%s", custom)
	}

	iconOnly := render(t, Login(LoginProps{
		Variant:   LoginSplit,
		Providers: []AuthProvider{{Name: "GitLab"}},
	}))
	if !strings.Contains(iconOnly, `>Login with GitLab</button>`) ||
		strings.Contains(iconOnly, `ui-icon-button`) ||
		strings.Contains(iconOnly, `ui-block-auth-providers-icons`) {
		t.Errorf("Icon-only layout should fall back to labeled buttons without an icon grid:\n%s", iconOnly)
	}

	mutedCustom := render(t, Signup(SignupProps{
		Variant:   SignupMuted,
		Providers: []AuthProvider{{Name: "GitLab"}},
	}))
	for _, want := range []string{`ui-block-auth-divider`, `>Sign up with GitLab</button>`, `value="gitlab"`} {
		if !strings.Contains(mutedCustom, want) {
			t.Errorf("SignupMuted custom provider output missing %q:\n%s", want, mutedCustom)
		}
	}

	signup := render(t, Signup(SignupProps{
		FormAttrs: templ.Attributes{"data-form": "signup"},
		Attrs:     templ.Attributes{"id": "signup-root"},
	}))
	for _, want := range []string{`data-form="signup"`, `id="signup-root"`} {
		if !strings.Contains(signup, want) {
			t.Errorf("Signup root and form attrs missing %q:\n%s", want, signup)
		}
	}
}

func TestProviderIconsUseBrandLogos(t *testing.T) {
	logos := map[string][]string{
		"github": {`M12 .297c-6.63`},
		"apple":  {`M12.152 6.896`},
		"google": {`fill="#4285F4"`, `fill="#34A853"`, `fill="#FBBC05"`, `fill="#EA4335"`},
		"meta":   {`fill="#0081FB"`},
	}

	tests := []struct {
		name      string
		html      string
		providers []string
	}{
		{"login simple", render(t, Login(LoginProps{Variant: LoginSimple})), []string{"google"}},
		{"login cover", render(t, Login(LoginProps{Variant: LoginCover})), []string{"github"}},
		{"login muted", render(t, Login(LoginProps{Variant: LoginMuted})), []string{"apple", "google"}},
		{"login split", render(t, Login(LoginProps{Variant: LoginSplit})), []string{"apple", "google", "meta"}},
		{"login email only", render(t, Login(LoginProps{Variant: LoginEmailOnly})), []string{"apple", "google"}},
		{"signup simple", render(t, Signup(SignupProps{Variant: SignupSimple})), []string{"google"}},
		{"signup cover", render(t, Signup(SignupProps{Variant: SignupCover})), []string{"github"}},
		{"signup split", render(t, Signup(SignupProps{Variant: SignupSplit})), []string{"apple", "google", "meta"}},
		{"signup social", render(t, Signup(SignupProps{Variant: SignupSocial})), []string{"apple", "google"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, slug := range tt.providers {
				button := providerButton(t, tt.html, slug)
				for _, want := range logos[slug] {
					if !strings.Contains(button, want) {
						t.Errorf("%s provider button missing brand logo %q:\n%s", slug, want, button)
					}
				}
			}
			if got := strings.Count(tt.html, `name="provider"`); got != len(tt.providers) {
				t.Errorf("provider buttons = %d, want %d:\n%s", got, len(tt.providers), tt.html)
			}
		})
	}
}

func providerButton(t *testing.T, html, slug string) string {
	t.Helper()
	for _, button := range regexp.MustCompile(`(?s)<button\b[^>]*>.*?</button>`).FindAllString(html, -1) {
		if strings.Contains(button, `name="provider"`) && strings.Contains(button, `value="`+slug+`"`) {
			return button
		}
	}
	t.Fatalf("provider button %q not found:\n%s", slug, html)
	return ""
}

func TestProviderButtonsSubmitWithoutValidation(t *testing.T) {
	tests := []struct {
		name string
		html string
		want int
	}{
		{"login simple", render(t, Login(LoginProps{Variant: LoginSimple})), 1},
		{"login split", render(t, Login(LoginProps{Variant: LoginSplit})), 3},
		{"signup muted default", render(t, Signup(SignupProps{Variant: SignupMuted})), 0},
		{"signup muted custom", render(t, Signup(SignupProps{Variant: SignupMuted, Providers: []AuthProvider{{Name: "GitLab"}}})), 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := strings.Count(tt.html, "formnovalidate"); got != tt.want {
				t.Errorf("provider submit buttons with formnovalidate = %d, want %d:\n%s", got, tt.want, tt.html)
			}
			for _, button := range regexp.MustCompile(`(?s)<button\b[^>]*>`).FindAllString(tt.html, -1) {
				if strings.Contains(button, `name="provider"`) && !strings.Contains(button, "formnovalidate") {
					t.Errorf("provider button missing formnovalidate: %s", button)
				}
			}
		})
	}
}

func TestAuthErrorLinksFields(t *testing.T) {
	for _, tc := range []struct {
		name   string
		html   string
		prefix string
		fields int
	}{
		{"login", render(t, Login(LoginProps{Error: "Wrong email or password."})), "login-error-", 2},
		{"signup", render(t, Signup(SignupProps{Error: "Email is already in use."})), "signup-error-", 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if !strings.Contains(tc.html, "There was a problem") {
				t.Errorf("error callout missing:\n%s", tc.html)
			}
			if !strings.Contains(tc.html, `aria-live="assertive"`) {
				t.Errorf("error callout should be a live region:\n%s", tc.html)
			}
			re := regexp.MustCompile(`id="(` + tc.prefix + `[0-9]+)"`)
			match := re.FindStringSubmatch(tc.html)
			if len(match) != 2 {
				t.Fatalf("error id not found:\n%s", tc.html)
			}
			id := match[1]
			if got := strings.Count(tc.html, `aria-describedby="`+id+`"`); got != tc.fields {
				t.Errorf("aria-describedby linked to error id on %d fields, want %d:\n%s", got, tc.fields, tc.html)
			}
			if got := strings.Count(tc.html, `aria-invalid="true"`); got != tc.fields {
				t.Errorf("aria-invalid set on %d fields, want %d:\n%s", got, tc.fields, tc.html)
			}
		})
	}
}

func TestPageHeader(t *testing.T) {
	html := render(t, PageHeader(PageHeaderProps{
		Title:       "Dashboard",
		Description: "Workspace overview.",
		Actions: []templ.Component{
			ui.Button(ui.ButtonProps{Label: "Export"}),
		},
	}))

	for _, want := range []string{
		`<header class="ui-block-page-header"`,
		`<h1 class="ui-h1">Dashboard</h1>`,
		`Workspace overview.`,
		`class="ui-block-page-header-actions"`,
		`>Export</button>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("PageHeader output missing %q:\n%s", want, html)
		}
	}
}

func TestStatCard(t *testing.T) {
	html := render(t, StatCard(StatCardProps{
		Label:       "Revenue",
		Value:       "$12,430",
		Trend:       "+12% from last month",
		Description: "Visitors for the last 6 months",
		Icon:        ui.Text("icon"),
	}))

	for _, want := range []string{
		`<article class="ui-block-stat"`,
		`class="ui-block-stat-label">Revenue</p>`,
		`class="ui-block-stat-value">$12,430</p>`,
		`class="ui-block-stat-trend">+12% from last month</p>`,
		`class="ui-block-stat-description">Visitors for the last 6 months</p>`,
		`class="ui-block-stat-icon" aria-hidden="true"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("StatCard output missing %q:\n%s", want, html)
		}
	}
}

func TestEmptyState(t *testing.T) {
	html := render(t, EmptyState(EmptyStateProps{
		Title:       "No projects yet",
		Description: "Create a project to see it here.",
		Icon:        ui.Text("icon"),
		Actions: []templ.Component{
			ui.Button(ui.ButtonProps{Label: "New project"}),
		},
	}))

	for _, want := range []string{
		`<section class="ui-block-empty"`,
		`class="ui-block-empty-icon" aria-hidden="true"`,
		`<h2 class="ui-h2">No projects yet</h2>`,
		`Create a project to see it here.`,
		`class="ui-block-empty-actions"`,
		`>New project</button>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("EmptyState output missing %q:\n%s", want, html)
		}
	}
}

func TestSidebarVariantsMapToOfficialBlocks(t *testing.T) {
	variants := map[SidebarVariant]string{
		SidebarSimple:              "sidebar-01",
		SidebarCollapsible:         "sidebar-02",
		SidebarSubmenus:            "sidebar-03",
		SidebarFloating:            "sidebar-04",
		SidebarCollapsibleSubmenus: "sidebar-05",
		SidebarDropdownSubmenus:    "sidebar-06",
		SidebarIconRail:            "sidebar-07",
		SidebarInset:               "sidebar-08",
		SidebarNested:              "sidebar-09",
		SidebarPopover:             "sidebar-10",
		SidebarFileTree:            "sidebar-11",
		SidebarCalendar:            "sidebar-12",
		SidebarDialog:              "sidebar-13",
		SidebarRight:               "sidebar-14",
		SidebarSplit:               "sidebar-15",
		SidebarStickyHeader:        "sidebar-16",
	}
	for variant, want := range variants {
		if string(variant) != want {
			t.Errorf("sidebar variant = %q, want %q", variant, want)
		}
	}

	ids := regexp.MustCompile(`sidebar-[0-9]+`)
	zero := ids.ReplaceAllString(render(t, Sidebar(SidebarProps{})), "sidebar-ID")
	simple := ids.ReplaceAllString(render(t, Sidebar(SidebarProps{Variant: SidebarSimple})), "sidebar-ID")
	if zero != simple {
		t.Error("zero Sidebar variant should render sidebar-01")
	}
}

func TestSidebarVariants(t *testing.T) {
	tests := []struct {
		name    string
		props   SidebarProps
		want    []string
		notWant []string
	}{
		{
			name:  "sidebar-01 simple",
			props: SidebarProps{Variant: SidebarSimple},
			want: []string{
				`ui-block-shell`,
				`ui-block-sidebar`,
				`Documentation`,
				`v1.0.0`,
				`ui-block-sidebar-search`,
				`placeholder="Search the docs..."`,
				`autocomplete="off"`,
				`class="ui-block-sidebar-group-label">Getting Started</p>`,
				`ui-block-sidebar-link-active`,
				`aria-current="page"`,
				`Data Fetching`,
				`ui-block-shell-breadcrumb`,
				`ui-drawer`,
				`ui-block-shell-trigger`,
				`aria-label="Open navigation"`,
				`aria-haspopup="dialog"`,
				`command="show-modal"`,
			},
			notWant: []string{
				`ui-block-sidebar-submenu`, `ui-block-sidebar-summary`,
				`ui-block-sidebar-floating`, `<details`, `ui-block-sidebar-plus`,
			},
		},
		{
			name:  "sidebar-02 collapsible",
			props: SidebarProps{Variant: SidebarCollapsible},
			want: []string{
				`ui-block-sidebar-search`,
				`<details class="ui-block-sidebar-group" open>`,
				`summary class="ui-block-sidebar-group-label"`,
				`ui-block-sidebar-chevron`,
				`Getting Started`,
				`aria-current="page"`,
			},
			notWant: []string{
				`ui-block-sidebar-submenu`, `ui-block-sidebar-summary`,
				`ui-block-sidebar-floating`, `ui-block-sidebar-plus`,
			},
		},
		{
			name:  "sidebar-03 submenus",
			props: SidebarProps{Variant: SidebarSubmenus},
			want: []string{
				`ui-block-sidebar-submenu`,
				`ui-block-sidebar-sublink`,
				`ui-block-sidebar-sublink-active`,
				`aria-current="page"`,
				`Data Fetching`,
				`Getting Started`,
			},
			notWant: []string{
				`ui-block-sidebar-search`, `Search the docs...`,
				`ui-block-sidebar-summary`, `ui-block-sidebar-group-label`,
				`ui-block-sidebar-floating`,
			},
		},
		{
			name:  "sidebar-04 floating",
			props: SidebarProps{Variant: SidebarFloating},
			want: []string{
				`ui-block-sidebar-floating`,
				`ui-block-sidebar-submenu`,
				`ui-block-sidebar-sublink-active`,
				`aria-current="page"`,
			},
			notWant: []string{
				`ui-block-sidebar-search`, `ui-block-sidebar-summary`,
				`ui-block-sidebar-group-label`,
			},
		},
		{
			name:  "sidebar-05 collapsible submenus",
			props: SidebarProps{Variant: SidebarCollapsibleSubmenus},
			want: []string{
				`ui-block-sidebar-search`,
				`ui-block-sidebar-collapsible`,
				`<details class="ui-block-sidebar-collapsible" open>`,
				`ui-block-sidebar-summary`,
				`ui-block-sidebar-plus`,
				`ui-block-sidebar-minus`,
				`ui-block-sidebar-submenu`,
				`aria-current="page"`,
				`Data Fetching`,
			},
			notWant: []string{
				`ui-block-sidebar-floating`, `ui-block-sidebar-group-label`,
			},
		},
		{
			name:  "sidebar-06 dropdown submenus",
			props: SidebarProps{Variant: SidebarDropdownSubmenus},
			want: []string{
				`ui-block-shell-inset`,
				`Documentation`,
				`v1.0.0`,
				`ui-block-sidebar-dropdown-trigger`,
				`aria-expanded="false"`,
				`command="toggle-popover"`,
				`ui-block-sidebar-dropdown`,
				`ui-block-sidebar-dropdown-list`,
				`ui-block-sidebar-popover-item`,
				`ui-block-sidebar-popover-item-active`,
				`aria-current="page"`,
				`Build Your Application`,
				`Data Fetching`,
				`Subscribe to our newsletter`,
				`Opt-in to receive updates and news about the sidebar.`,
				`type="email"`,
				`name="email"`,
				`autocomplete="email"`,
				`placeholder="Email"`,
				`type="submit"`,
				`Subscribe`,
			},
			notWant: []string{
				`ui-block-sidebar-search`, `ui-block-sidebar-floating`,
				`ui-block-sidebar-summary`, `ui-block-sidebar-submenu`,
				`ui-block-sidebar-group-label`, `ui-block-sidebar-rail`,
			},
		},
		{
			name:  "sidebar-07 icon rail",
			props: SidebarProps{Variant: SidebarIconRail},
			want: []string{
				`ui-block-sidebar-rail`,
				`ui-block-sidebar-rail-toggle`,
				`ui-block-sidebar-rail-input`,
				`ui-block-sidebar-rail-icon`,
				`ui-block-sidebar-rail-label">Collapse sidebar</span>`,
				`type="checkbox"`,
				`Acme Inc`,
				`Enterprise`,
				`Platform`,
				`Playground`,
				`Models`,
				`Documentation`,
				`History`,
				`Genesis`,
				`ui-block-sidebar-icon`,
				`ui-block-sidebar-link-active`,
				`aria-current="page"`,
				`ui-block-sidebar-group-rail-hidden`,
				`Projects`,
				`Design Engineering`,
				`ui-block-sidebar-footer`,
				`ui-block-sidebar-user`,
				`shadcn`,
				`m@example.com`,
				`CN`,
				`ui-block-sidebar-user-toggle`,
			},
			notWant: []string{
				`ui-block-sidebar-search`, `ui-block-sidebar-floating`,
				`ui-block-shell-inset`, `ui-block-sidebar-group-bottom`,
			},
		},
		{
			name:  "sidebar-08 inset",
			props: SidebarProps{Variant: SidebarInset},
			want: []string{
				`ui-block-shell-inset`,
				`Acme Inc`,
				`Enterprise`,
				`Platform`,
				`Playground`,
				`ui-block-sidebar-collapsible`,
				`ui-block-sidebar-summary`,
				`ui-block-sidebar-link-active`,
				`ui-block-sidebar-icon`,
				`Projects`,
				`Sales &amp; Marketing`,
				`ui-block-sidebar-group-bottom`,
				`Support`,
				`Feedback`,
				`ui-block-sidebar-footer`,
				`shadcn`,
				`m@example.com`,
			},
			notWant: []string{
				`ui-block-sidebar-search`, `ui-block-sidebar-rail`,
				`ui-block-sidebar-group-rail-hidden`, `ui-block-sidebar-floating`,
			},
		},
		{
			name:  "sidebar-09 nested",
			props: SidebarProps{Variant: SidebarNested},
			want: []string{
				`ui-block-shell-sticky`,
				`ui-block-sidebar-nested`,
				`ui-block-sidebar-nested-icons`,
				`ui-block-sidebar-rail-toggle`,
				`ui-block-sidebar-rail-input`,
				`Acme Inc`,
				`Enterprise`,
				`Inbox`,
				`Drafts`,
				`Sent`,
				`Junk`,
				`Trash`,
				`ui-block-sidebar-link-active`,
				`aria-current="page"`,
				`ui-block-sidebar-icon`,
				`ui-block-sidebar-nested-pane`,
				`ui-block-sidebar-nested-title`,
				`role="switch"`,
				`Unreads`,
				`placeholder="Type to search..."`,
				`role="search"`,
				`William Smith`,
				`Meeting Tomorrow`,
				`09:34 AM`,
				`Sophia White`,
				`Team Dinner`,
				`ui-block-sidebar-mail`,
				`ui-block-sidebar-footer`,
				`shadcn`,
				`m@example.com`,
				`All Inboxes`,
				`<span class="ui-block-shell-breadcrumb-current" aria-current="page">Inbox</span>`,
				`ui-block-sidebar-mail-bar`,
			},
			notWant: []string{
				`ui-block-sidebar-floating`, `ui-block-sidebar-dropdown`,
				`ui-block-sidebar-submenu`, `ui-block-shell-inset`,
				`Build Your Application`, `Data Fetching`,
				`ui-block-sidebar-newsletter`,
			},
		},
		{
			name:  "sidebar-10 popover",
			props: SidebarProps{Variant: SidebarPopover},
			want: []string{
				`ui-block-shell`,
				`<aside class="ui-block-shell-sidebar">`,
				`ui-block-shell-placeholder-stack`,
				`ui-block-shell-placeholder-short`,
				`Acme Inc`,
				`Enterprise`,
				`Search`,
				`Ask AI`,
				`Home`,
				`Inbox`,
				`>10</span>`,
				`Favorites`,
				`Workspaces`,
				`<details class="ui-block-sidebar-collapsible">`,
				`Personal Life Management`,
				`<span class="ui-block-shell-breadcrumb-current" aria-current="page">Project Management &amp; Task Tracking</span>`,
				`ui-block-sidebar-group-bottom`,
				`Templates`,
				`Trash`,
				`Help`,
				`ui-block-sidebar-actions`,
				`ui-block-sidebar-edit">Edit Oct 08</span>`,
				`aria-label="Star page"`,
				`aria-label="Page actions"`,
				`command="toggle-popover"`,
				`aria-haspopup="dialog"`,
				`ui-block-sidebar-popover-anchor`,
				`--ui-block-sidebar-popover-anchor: --sidebar-popover-`,
				`class="ui-block-sidebar-popover" popover="auto" role="dialog" aria-label="Page actions"`,
				`ui-block-sidebar-popover-group`,
				`ui-block-sidebar-popover-item`,
				`command="hide-popover"`,
				`Customize Page`,
				`Turn into wiki`,
				`Copy Link`,
				`Duplicate`,
				`Move to`,
				`Move to Trash`,
				`Undo`,
				`View analytics`,
				`Version History`,
				`Show delete pages`,
				`Notifications`,
				`Import`,
				`Export`,
			},
			notWant: []string{
				`ui-block-sidebar-search`, `ui-block-sidebar-rail`,
				`ui-block-sidebar-floating`, `ui-block-shell-inset`,
				`ui-block-sidebar-footer`, `ui-block-shell-trigger-right`,
				`ui-block-shell-sticky`, `ui-block-shell-site-header`,
				`Build Your Application`, `ui-block-sidebar-date`,
				`type="date"`,
			},
		},
		{
			name:  "sidebar-11 file tree",
			props: SidebarProps{Variant: SidebarFileTree},
			want: []string{
				`ui-block-shell-inset`,
				`ui-block-sidebar-tree-link`,
				`ui-block-sidebar-tree-summary`,
				`button.tsx`,
				`README.md`,
				`ui-block-shell-breadcrumb`,
			},
			notWant: []string{
				`ui-block-sidebar-brand`, `ui-block-sidebar-search`,
				`ui-block-sidebar-footer`, `ui-block-sidebar-rail`,
				`ui-block-sidebar-floating`, `Build Your Application`,
				`Data Fetching`, `Messages &amp; media`,
			},
		},
		{
			name:  "sidebar-12 calendar",
			props: SidebarProps{Variant: SidebarCalendar},
			want: []string{
				`ui-block-shell-inset`,
				`ui-block-sidebar-header-user`,
				`ui-block-sidebar-date`,
				`ui-block-sidebar-calendar-box-active`,
				`October 2024`,
				`ui-block-shell-placeholder-grid-calendar`,
			},
			notWant: []string{
				`ui-block-sidebar-brand`, `ui-block-sidebar-search`,
				`ui-block-shell-split`, `ui-block-sidebar-tree-link`,
			},
		},
		{
			name:  "sidebar-13 dialog",
			props: SidebarProps{Variant: SidebarDialog},
			want: []string{
				`ui-block-sidebar-dialog`,
				`ui-block-sidebar-dialog-close`,
				`ui-dialog ui-card ui-elevated`,
				`closedby="any"`,
				`Open settings`,
				`command="show-modal"`,
				`aria-haspopup="dialog"`,
				`aria-controls="sidebar-dialog-`,
				`aria-labelledby="sidebar-dialog-`,
				`>Settings</h2>`,
				`Customize your settings here.`,
				`ui-block-sidebar`,
				`Notifications`,
				`Navigation`,
				`Home`,
				`Appearance`,
				`Messages &amp; media`,
				`Language &amp; region`,
				`Accessibility`,
				`Mark as read`,
				`Audio &amp; video`,
				`Connected accounts`,
				`Privacy &amp; visibility`,
				`Advanced`,
				`ui-block-sidebar-link-active`,
				`aria-current="page"`,
				`ui-block-sidebar-dialog-main`,
				`ui-block-sidebar-dialog-header`,
				`ui-block-sidebar-dialog-content`,
				`ui-block-shell-breadcrumb`,
				`Settings`,
				`ui-block-shell-placeholder`,
				`aria-label="Close"`,
				`command="close"`,
			},
			notWant: []string{
				`ui-block-shell-sidebar`, `ui-block-shell-trigger`,
				`ui-block-shell-header`, `ui-block-shell-main`,
				`ui-drawer`, `ui-block-sidebar-search`,
				`ui-block-sidebar-brand`, `ui-block-sidebar-footer`,
				`ui-block-sidebar-rail`, `ui-block-sidebar-floating`,
				`ui-block-sidebar-popover`, `ui-block-shell-placeholder-grid`,
				`Build Your Application`, `Data Fetching`,
			},
		},
		{
			name:  "sidebar-14 right",
			props: SidebarProps{Variant: SidebarRight},
			want: []string{
				`ui-block-shell-split`,
				`<aside class="ui-block-shell-sidebar-right">`,
				`ui-block-sidebar`,
				`ui-block-shell-trigger-right`,
				`Table of Contents`,
				`Getting Started`,
				`Installation`,
				`Build Your Application`,
				`Data Fetching`,
				`ui-block-sidebar-sublink-active`,
				`aria-current="page"`,
				`Edge Runtime`,
				`Contribution Guide`,
				`ui-drawer ui-inline-end`,
				`ui-block-shell-placeholder`,
			},
			notWant: []string{
				`<aside class="ui-block-shell-sidebar">`,
				`ui-block-sidebar-brand`, `ui-block-sidebar-header`,
				`ui-block-sidebar-search`, `ui-block-sidebar-footer`,
				`ui-block-sidebar-rail`, `ui-block-sidebar-floating`,
				`ui-block-shell-inset`,
			},
		},
		{
			name:  "sidebar-15 split",
			props: SidebarProps{Variant: SidebarSplit},
			want: []string{
				`ui-block-shell-split`,
				`ui-block-shell-sticky`,
				`<aside class="ui-block-shell-sidebar">`,
				`<aside class="ui-block-shell-sidebar-right">`,
				`ui-block-shell-placeholder-stack`,
				`ui-block-shell-placeholder-short`,
				`Acme Inc`,
				`Enterprise`,
				`Search`,
				`Ask AI`,
				`Home`,
				`Inbox`,
				`>10</span>`,
				`Favorites`,
				`<span class="ui-block-shell-breadcrumb-current" aria-current="page">Project Management &amp; Task Tracking</span>`,
				`Workspaces`,
				`Personal Life Management`,
				`Daily Journal &amp; Reflection`,
				`ui-block-sidebar-group-bottom`,
				`Templates`,
				`Trash`,
				`Help`,
				`ui-block-sidebar-header-user`,
				`shadcn`,
				`m@example.com`,
				`CN`,
				`ui-block-sidebar-date`,
				`<span class="ui-label">Date</span>`,
				`type="date"`,
				`name="date"`,
				`value="2026-12-18"`,
				`autocomplete="off"`,
				`ui-block-sidebar-calendar-box-active`,
				`ui-block-sidebar-separator`,
				`My Calendars`,
				`Personal`,
				`Favorites`,
				`Holidays`,
				`Other`,
				`Deadlines`,
				`New Calendar`,
			},
			notWant: []string{
				`ui-block-sidebar-search`, `ui-block-sidebar-rail`,
				`ui-block-sidebar-floating`, `ui-block-shell-inset`,
				`ui-block-shell-trigger-right`, `Build Your Application`,
				`December 2026`, `ui-block-sidebar-calendar-grid`,
				`ui-block-sidebar-calendar-day`, `<table`,
			},
		},
		{
			name:  "sidebar-16 sticky header",
			props: SidebarProps{Variant: SidebarStickyHeader},
			want: []string{
				`ui-block-shell-site-header`,
				`<header class="ui-block-shell-header">`,
				`Build Your Application`,
				`Data Fetching`,
				`ui-block-shell-site-search`,
				`role="search"`,
				`type="search"`,
				`name="search"`,
				`placeholder="Type to search..."`,
				`autocomplete="off"`,
				`ui-block-sidebar-search-label">Search</span>`,
				`Acme Inc`,
				`Enterprise`,
				`Platform`,
				`Playground`,
				`<details class="ui-block-sidebar-collapsible" open>`,
				`ui-block-sidebar-link-active`,
				`History`,
				`Models`,
				`Projects`,
				`Design Engineering`,
				`Support`,
				`Feedback`,
				`ui-block-sidebar-group-bottom`,
				`ui-block-sidebar-footer`,
				`shadcn`,
				`m@example.com`,
				`CN`,
			},
			notWant: []string{
				`ui-block-shell-inset`, `ui-block-shell-split`,
				`ui-block-sidebar-rail`, `ui-block-sidebar-floating`,
				`ui-block-shell-trigger-right`, `ui-block-shell-sticky`,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			html := render(t, Sidebar(tt.props))
			for _, want := range tt.want {
				if !strings.Contains(html, want) {
					t.Errorf("Sidebar output missing %q:\n%s", want, html)
				}
			}
			for _, no := range tt.notWant {
				if strings.Contains(html, no) {
					t.Errorf("Sidebar output should not contain %q:\n%s", no, html)
				}
			}
			if tt.props.Variant == SidebarDialog {
				return
			}
			trigger := regexp.MustCompile(`(?s)<button\b[^>]*aria-label="(Open navigation|Open right navigation)"[^>]*>`).FindString(html)
			if trigger == "" {
				t.Fatalf("mobile navigation trigger missing:\n%s", html)
			}
			match := regexp.MustCompile(`commandfor="(sidebar-[0-9]+)"`).FindStringSubmatch(trigger)
			if len(match) != 2 {
				t.Fatalf("mobile navigation trigger has no drawer target: %s", trigger)
			}
			drawerID := match[1]
			drawerTitle := "Navigation"
			if strings.Contains(trigger, `aria-label="Open right navigation"`) {
				drawerTitle = "Right navigation"
			}
			for _, want := range []string{`id="` + drawerID + `"`, `aria-labelledby="` + drawerID + `-title"`, `>` + drawerTitle + `</h2>`} {
				if !strings.Contains(html, want) {
					t.Errorf("mobile drawer missing %q:\n%s", want, html)
				}
			}
			if !strings.Contains(trigger, `aria-controls="`+drawerID+`"`) {
				t.Errorf("mobile navigation trigger missing aria-controls for %q: %s", drawerID, trigger)
			}
		})
	}
}

func TestSidebarOptions(t *testing.T) {
	html := render(t, Sidebar(SidebarProps{
		Variant:           SidebarSimple,
		Brand:             "Acme Inc.",
		BrandMeta:         "Workspace",
		BrandHref:         "/docs",
		SearchPlaceholder: "Search projects...",
		Groups: []NavGroup{
			{Title: "Workspace", Collapsible: true, Open: true, Items: []NavItem{
				{Title: "Overview", Href: "/overview", Active: true, Badge: "3"},
				{Title: "Projects", Href: "/projects", Icon: ui.Text("icon")},
			}},
			{Title: "Hidden", Items: []NavItem{{Title: "Secret", Href: "/secret"}}},
		},
		Breadcrumbs: []BreadcrumbItem{
			{Title: "Workspace", Href: "/workspace"},
			{Title: "Overview"},
		},
		Content: ui.Text("Custom workspace content"),
		Footer:  ui.Text("Custom footer content"),
		Attrs:   templ.Attributes{"id": "custom-sidebar"},
	}))
	for _, want := range []string{
		`id="custom-sidebar"`,
		`href="/docs"`,
		`Acme Inc.`,
		`Workspace`,
		`placeholder="Search projects..."`,
		`<details class="ui-block-sidebar-group" open>`,
		`href="/overview"`,
		`ui-block-sidebar-link-active`,
		`>3</span>`,
		`href="/projects"`,
		`icon`,
		`href="/secret"`,
		`href="/workspace"`,
		`aria-current="page"`,
		`Custom workspace content`,
		`ui-block-sidebar-footer`,
		`Custom footer content`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("Sidebar options output missing %q:\n%s", want, html)
		}
	}
	for _, no := range []string{
		`Getting Started`, `Data Fetching`, `Build Your Application`,
		`Search the docs...`, `ui-block-shell-placeholder`,
	} {
		if strings.Contains(html, no) {
			t.Errorf("Sidebar options output should not contain %q:\n%s", no, html)
		}
	}

	noSearch := render(t, Sidebar(SidebarProps{Variant: SidebarSimple, NoSearch: true}))
	if strings.Contains(noSearch, `ui-block-sidebar-search`) ||
		strings.Contains(noSearch, `Search the docs...`) {
		t.Errorf("NoSearch should hide the search form:\n%s", noSearch)
	}

	empty := render(t, Sidebar(SidebarProps{
		Variant:     SidebarSimple,
		Groups:      []NavGroup{},
		Breadcrumbs: []BreadcrumbItem{},
	}))
	for _, no := range []string{`ui-block-sidebar-group`, `ui-block-sidebar-list`, `ui-block-shell-breadcrumb`} {
		if strings.Contains(empty, no) {
			t.Errorf("Empty groups and breadcrumbs should hide %q:\n%s", no, empty)
		}
	}

	customFooter := render(t, Sidebar(SidebarProps{
		Variant: SidebarIconRail,
		Footer:  ui.Text("Custom rail footer"),
	}))
	if !strings.Contains(customFooter, `Custom rail footer`) ||
		strings.Contains(customFooter, `m@example.com`) {
		t.Errorf("Custom Footer should replace the default user footer:\n%s", customFooter)
	}

	customRight := render(t, Sidebar(SidebarProps{
		Variant: SidebarSplit,
		Right:   ui.Text("Custom split right"),
	}))
	if !strings.Contains(customRight, `Custom split right`) ||
		!strings.Contains(customRight, `<aside class="ui-block-shell-sidebar-right">`) ||
		strings.Contains(customRight, `ui-block-sidebar-date`) ||
		strings.Contains(customRight, `type="date"`) {
		t.Errorf("Right should replace the default split right panel:\n%s", customRight)
	}

	stickySearch := render(t, Sidebar(SidebarProps{
		Variant:           SidebarStickyHeader,
		SearchPlaceholder: "Search API...",
	}))
	if !strings.Contains(stickySearch, `placeholder="Search API..."`) ||
		strings.Contains(stickySearch, `Type to search...`) {
		t.Errorf("SearchPlaceholder should change the sticky site header search:\n%s", stickySearch)
	}
	stickyNoSearch := render(t, Sidebar(SidebarProps{Variant: SidebarStickyHeader, NoSearch: true}))
	if strings.Contains(stickyNoSearch, `ui-block-shell-site-search`) ||
		strings.Contains(stickyNoSearch, `Type to search...`) ||
		strings.Contains(stickyNoSearch, `role="search"`) {
		t.Errorf("NoSearch should hide the sticky site header search:\n%s", stickyNoSearch)
	}
}

func TestSidebarPopoverActions(t *testing.T) {
	html := render(t, Sidebar(SidebarProps{Variant: SidebarPopover}))
	trigger := regexp.MustCompile(`(?s)<button\b[^>]*aria-label="Page actions"[^>]*>`).FindString(html)
	if trigger == "" {
		t.Fatalf("popover trigger missing:\n%s", html)
	}
	match := regexp.MustCompile(`commandfor="([^"]+)"`).FindStringSubmatch(trigger)
	if len(match) != 2 {
		t.Fatalf("popover trigger has no target: %s", trigger)
	}
	id := match[1]
	if !strings.HasPrefix(id, "sidebar-popover-") {
		t.Errorf("popover target id = %q, want sidebar-popover-*", id)
	}
	for _, want := range []string{
		`id="` + id + `"`,
		`aria-controls="` + id + `"`,
		`--ui-block-sidebar-popover-anchor: --` + id,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("popover output missing %q:\n%s", want, html)
		}
	}
	if got := strings.Count(html, `command="hide-popover"`); got != 13 {
		t.Errorf("popover action buttons = %d, want 13", got)
	}
	if got := strings.Count(html, `commandfor="`+id+`"`); got != 14 {
		t.Errorf("controls targeting %q = %d, want 14 (trigger plus 13 actions)", id, got)
	}

	second := render(t, Sidebar(SidebarProps{Variant: SidebarPopover}))
	secondTrigger := regexp.MustCompile(`(?s)<button\b[^>]*aria-label="Page actions"[^>]*>`).FindString(second)
	secondMatch := regexp.MustCompile(`commandfor="([^"]+)"`).FindStringSubmatch(secondTrigger)
	if len(secondMatch) != 2 {
		t.Fatalf("second popover trigger has no target: %s", secondTrigger)
	}
	if secondMatch[1] == id {
		t.Fatalf("two popover sidebars should use distinct target ids, both got %q", id)
	}
	if !strings.Contains(second, `--ui-block-sidebar-popover-anchor: --`+secondMatch[1]) ||
		!strings.Contains(second, `id="`+secondMatch[1]+`"`) {
		t.Errorf("second popover should use its own anchor and id:\n%s", second)
	}
}

func TestSidebarDropdownSubmenus(t *testing.T) {
	html := render(t, Sidebar(SidebarProps{Variant: SidebarDropdownSubmenus}))
	aside := regexp.MustCompile(`(?s)<aside class="ui-block-shell-sidebar">.*?</aside>`).FindString(html)
	if aside == "" {
		t.Fatalf("dropdown desktop sidebar missing:\n%s", html)
	}
	if !strings.Contains(html, `ui-block-shell-inset`) {
		t.Errorf("dropdown shell should use the inset layout:\n%s", html)
	}
	for _, want := range []string{
		`ui-block-sidebar-dropdown-list`,
		`<span class="ui-block-sidebar-dropdown-icon" aria-hidden="true">`,
		`Installation`,
		`Project Structure`,
		`Examples`,
		`next.config.js Options`,
		`Turbopack`,
		`<form class="ui-block-sidebar-newsletter-form">`,
		`<span class="ui-label">Email</span>`,
	} {
		if !strings.Contains(aside, want) {
			t.Errorf("dropdown output missing %q:\n%s", want, aside)
		}
	}
	checkCount := func(html, name, text string, want int) {
		t.Helper()
		if got := strings.Count(html, text); got != want {
			t.Errorf("%s = %d, want %d", name, got, want)
		}
	}
	checkCount(aside, "dropdown triggers", `class="ui-block-sidebar-link ui-block-sidebar-dropdown-trigger"`, 4)
	checkCount(aside, "dropdown toggle commands", `command="toggle-popover"`, 4)
	checkCount(aside, "dropdown aria-expanded attributes", `aria-expanded="false"`, 4)
	checkCount(aside, "dropdown icons", `ui-block-sidebar-dropdown-icon`, 4)
	checkCount(aside, "dropdown active items", `ui-block-sidebar-popover-item-active`, 1)
	input := regexp.MustCompile(`<input\b[^>]*name="email"[^>]*>`).FindString(aside)
	if input == "" || !strings.Contains(input, `required`) || !strings.Contains(input, `autocomplete="email"`) {
		t.Errorf("newsletter email input should be required with autocomplete: %s", input)
	}
	if strings.Contains(aside, `<details`) || strings.Contains(aside, `ui-block-sidebar-group-label`) {
		t.Errorf("default dropdown sidebar should not use details or group labels:\n%s", aside)
	}

	wantTitles := []string{"Getting Started", "Build Your Application", "API Reference", "Architecture"}
	triggerRe := regexp.MustCompile(`(?s)<button\b[^>]*ui-block-sidebar-dropdown-trigger[^>]*>(.*?)</button>`)
	triggers := triggerRe.FindAllStringSubmatch(aside, -1)
	popoverRe := regexp.MustCompile(`(?s)<nav id="(sidebar-menu-[^"]+)"[^>]*class="ui-block-sidebar-popover ui-block-sidebar-dropdown"[^>]*popover="auto"[^>]*aria-label="([^"]+)">`)
	popovers := popoverRe.FindAllStringSubmatch(aside, -1)
	if len(triggers) != len(wantTitles) || len(popovers) != len(wantTitles) {
		t.Fatalf("dropdown triggers = %d, popovers = %d, want %d", len(triggers), len(popovers), len(wantTitles))
	}
	for i, title := range wantTitles {
		if !strings.Contains(triggers[i][1], title) {
			t.Errorf("dropdown trigger %d should contain %q: %s", i, title, triggers[i][0])
		}
		if popovers[i][2] != title {
			t.Errorf("dropdown popover %d label = %q, want %q", i, popovers[i][2], title)
		}
	}
	active := regexp.MustCompile(`(?s)<a\b[^>]*ui-block-sidebar-popover-item-active[^>]*>.*?</a>`).FindString(aside)
	if !strings.Contains(active, "Data Fetching") || !strings.Contains(active, `aria-current="page"`) {
		t.Errorf("dropdown active link should be Data Fetching with aria-current: %s", active)
	}

	allTriggers := regexp.MustCompile(`(?s)<button\b[^>]*ui-block-sidebar-dropdown-trigger[^>]*>`).FindAllString(html, -1)
	if len(allTriggers) != 8 {
		t.Fatalf("dropdown triggers in desktop and drawer sidebars = %d, want 8", len(allTriggers))
	}
	commandforRe := regexp.MustCompile(`commandfor="([^"]+)"`)
	seen := map[string]bool{}
	for _, trigger := range allTriggers {
		match := commandforRe.FindStringSubmatch(trigger)
		if len(match) != 2 || !strings.HasPrefix(match[1], "sidebar-menu-") {
			t.Fatalf("dropdown trigger has no popover target: %s", trigger)
		}
		id := match[1]
		if seen[id] {
			t.Errorf("dropdown popover id %q is reused across sidebar copies", id)
		}
		seen[id] = true
		if !strings.Contains(trigger, `aria-controls="`+id+`"`) {
			t.Errorf("dropdown trigger missing aria-controls for %q: %s", id, trigger)
		}
		if !strings.Contains(html, `--ui-block-sidebar-popover-anchor: --`+id) {
			t.Errorf("dropdown anchor style missing for %q", id)
		}
		if got := strings.Count(html, `id="`+id+`"`); got != 1 {
			t.Errorf("popover id %q rendered %d times, want 1", id, got)
		}
		if got := strings.Count(html, `commandfor="`+id+`"`); got != 1 {
			t.Errorf("commandfor %q rendered %d times, want 1", id, got)
		}
	}
	if len(seen) != 8 {
		t.Errorf("unique dropdown popover ids = %d, want 8", len(seen))
	}

	custom := render(t, Sidebar(SidebarProps{
		Variant:           SidebarDropdownSubmenus,
		Brand:             "Acme Inc.",
		BrandMeta:         "Workspace",
		BrandHref:         "/docs",
		SearchPlaceholder: "Search guides...",
		Groups: []NavGroup{
			{Title: "Guide", Collapsible: true, Open: true, Items: []NavItem{
				{Title: "Topics", Href: "/ignored", Children: []NavItem{
					{Title: "Overview", Href: "/overview", Active: true},
					{Title: "Details", Href: "/details", Icon: ui.Text("icon"), Badge: "2"},
				}},
				{Title: "Direct", Href: "/direct"},
			}},
			{Bottom: true, Items: []NavItem{
				{Title: "More", Children: []NavItem{{Title: "Help", Href: "/help"}}},
			}},
		},
		Breadcrumbs: []BreadcrumbItem{{Title: "Guide"}},
		Content:     ui.Text("Custom dropdown content"),
		Footer:      ui.Text("Custom newsletter footer"),
		Attrs:       templ.Attributes{"id": "custom-dropdown", "data-dropdown": "true"},
	}))
	for _, want := range []string{
		`id="custom-dropdown"`,
		`data-dropdown="true"`,
		`href="/docs"`,
		`Acme Inc.`,
		`Workspace`,
		`placeholder="Search guides..."`,
		`role="search"`,
		`<details class="ui-block-sidebar-group" open>`,
		`ui-block-sidebar-group-bottom`,
		`Topics`,
		`Direct`,
		`href="/direct"`,
		`Overview`,
		`href="/overview"`,
		`ui-block-sidebar-popover-item-active`,
		`Details`,
		`href="/details"`,
		`icon`,
		`ui-block-sidebar-badge">2</span>`,
		`More`,
		`Help`,
		`href="/help"`,
		`Custom dropdown content`,
		`Custom newsletter footer`,
		`ui-block-sidebar-footer`,
		`<span class="ui-block-shell-breadcrumb-current" aria-current="page">Guide</span>`,
	} {
		if !strings.Contains(custom, want) {
			t.Errorf("custom dropdown output missing %q:\n%s", want, custom)
		}
	}
	for _, no := range []string{
		`Documentation`, `Getting Started`, `Build Your Application`,
		`API Reference`, `Architecture`, `Data Fetching`,
		`Subscribe to our newsletter`, `Opt-in to receive`, `ui-block-sidebar-newsletter`,
		`href="/ignored"`, `ui-block-shell-placeholder`,
	} {
		if strings.Contains(custom, no) {
			t.Errorf("custom dropdown output should not contain %q:\n%s", no, custom)
		}
	}
	checkCount(custom, "custom dropdown triggers across desktop and drawer", `class="ui-block-sidebar-link ui-block-sidebar-dropdown-trigger"`, 4)
	checkCount(custom, "custom dropdown search forms across desktop and drawer", `role="search"`, 2)
}

func TestSidebarNested(t *testing.T) {
	html := render(t, Sidebar(SidebarProps{
		Variant: SidebarNested,
		Attrs:   templ.Attributes{"id": "nested-sidebar"},
	}))
	aside := regexp.MustCompile(`(?s)<aside class="ui-block-shell-sidebar">.*?</aside>`).FindString(html)
	if aside == "" {
		t.Fatalf("nested desktop sidebar missing:\n%s", html)
	}
	for _, want := range []string{
		`id="nested-sidebar"`,
		`ui-block-sidebar-nested-icons`,
		`ui-block-sidebar-rail-toggle`,
		`title="Toggle sidebar rail"`,
		`class="ui-block-sidebar-rail-input"`,
		`<span class="ui-block-sidebar-rail-label">Collapse sidebar</span>`,
		`ui-block-sidebar-nested-pane`,
		`<p class="ui-block-sidebar-nested-title">Inbox</p>`,
		`<span class="ui-label">Unreads</span>`,
		`placeholder="Type to search..."`,
		`aria-label="Messages"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("nested output missing %q:\n%s", want, html)
		}
	}
	for _, want := range []string{
		`<span class="ui-block-sidebar-mail-name">William Smith</span>`,
		`<span class="ui-block-sidebar-mail-date">09:34 AM</span>`,
		`<span class="ui-block-sidebar-mail-subject">Meeting Tomorrow</span>`,
		`just a reminder about our meeting tomorrow at 10 AM.`,
		`<span class="ui-block-sidebar-mail-name">Sophia White</span>`,
		`<span class="ui-block-sidebar-mail-subject">Team Dinner</span>`,
		`<a class="ui-block-shell-breadcrumb-link" href="#">All Inboxes</a>`,
		`<span class="ui-block-shell-breadcrumb-current" aria-current="page">Inbox</span>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("nested output missing %q:\n%s", want, html)
		}
	}
	switchInput := regexp.MustCompile(`<input\b[^>]*role="switch"[^>]*>`).FindString(aside)
	if !strings.Contains(switchInput, `name="unreads"`) {
		t.Errorf("nested Unreads switch input missing name: %s", switchInput)
	}
	active := regexp.MustCompile(`(?s)<a\b[^>]*ui-block-sidebar-link-active[^>]*>.*?</a>`).FindString(aside)
	if !strings.Contains(active, "Inbox") || !strings.Contains(active, `aria-current="page"`) {
		t.Errorf("nested active link should be Inbox with aria-current: %s", active)
	}
	checkCount := func(html, name, text string, want int) {
		t.Helper()
		if got := strings.Count(html, text); got != want {
			t.Errorf("%s = %d, want %d", name, got, want)
		}
	}
	checkCount(aside, "nested mail links in desktop sidebar", `class="ui-block-sidebar-mail"`, 10)
	checkCount(html, "nested mail links across desktop and drawer", `class="ui-block-sidebar-mail"`, 20)
	checkCount(html, "nested rail inputs", `class="ui-block-sidebar-rail-input"`, 2)
	checkCount(html, "nested search forms", `role="search"`, 2)
	checkCount(html, "nested placeholder bars", `class="ui-block-sidebar-mail-bar"`, 24)
	checkCount(aside, "nested active nav links", `class="ui-block-sidebar-link ui-block-sidebar-link-active"`, 1)
	checkCount(aside, "nested inactive nav links", `class="ui-block-sidebar-link"`, 4)

	custom := render(t, Sidebar(SidebarProps{
		Variant:           SidebarNested,
		Brand:             "Relay",
		BrandMeta:         "Mail",
		BrandHref:         "/mail",
		SearchPlaceholder: "Search mail...",
		Groups: []NavGroup{{Items: []NavItem{
			{Title: "Archive", Href: "/archive", Icon: ui.Text("icon"), Active: true},
			{Title: "Spam", Href: "/spam"},
		}}},
		Mails: []MailItem{
			{Name: "Ada Lovelace", Subject: "Notes", Date: "Now", Teaser: "First custom message."},
			{Name: "Grace Hopper", Subject: "Compiler", Date: "Yesterday", Teaser: "Second custom message."},
		},
		Breadcrumbs: []BreadcrumbItem{
			{Title: "Mail", Href: "/mail"},
			{Title: "Archive"},
		},
		Content: ui.Text("Custom nested content"),
		Footer:  ui.Text("Custom nested footer"),
		Attrs:   templ.Attributes{"id": "custom-nested", "data-nested": "true"},
	}))
	for _, want := range []string{
		`id="custom-nested"`,
		`data-nested="true"`,
		`href="/mail"`,
		`Relay`,
		`Mail`,
		`placeholder="Search mail..."`,
		`href="/archive"`,
		`ui-block-sidebar-link-active`,
		`<p class="ui-block-sidebar-nested-title">Archive</p>`,
		`href="/spam"`,
		`>icon</span>`,
		`Ada Lovelace`,
		`Notes`,
		`Now`,
		`First custom message.`,
		`Grace Hopper`,
		`Compiler`,
		`Yesterday`,
		`Second custom message.`,
		`Custom nested content`,
		`Custom nested footer`,
		`ui-block-sidebar-footer`,
		`<span class="ui-block-shell-breadcrumb-current" aria-current="page">Archive</span>`,
	} {
		if !strings.Contains(custom, want) {
			t.Errorf("custom nested output missing %q:\n%s", want, custom)
		}
	}
	for _, no := range []string{
		`William Smith`, `Acme Inc`, `Type to search...`, `shadcn`,
		`m@example.com`, `All Inboxes`, `ui-block-sidebar-mail-bar`,
	} {
		if strings.Contains(custom, no) {
			t.Errorf("custom nested output should not contain %q:\n%s", no, custom)
		}
	}

	noSearch := render(t, Sidebar(SidebarProps{
		Variant:           SidebarNested,
		SearchPlaceholder: "Search mail...",
		NoSearch:          true,
	}))
	for _, no := range []string{`role="search"`, `ui-block-sidebar-search`, `Search mail...`} {
		if strings.Contains(noSearch, no) {
			t.Errorf("nested NoSearch output should not contain %q:\n%s", no, noSearch)
		}
	}

	emptyMails := render(t, Sidebar(SidebarProps{Variant: SidebarNested, Mails: []MailItem{}}))
	for _, no := range []string{
		`class="ui-block-sidebar-mail"`, `ui-block-sidebar-mail-list`,
		`aria-label="Messages"`, `William Smith`,
	} {
		if strings.Contains(emptyMails, no) {
			t.Errorf("empty Mails output should not contain %q:\n%s", no, emptyMails)
		}
	}

	emptyGroups := render(t, Sidebar(SidebarProps{Variant: SidebarNested, Groups: []NavGroup{}}))
	for _, no := range []string{
		`class="ui-block-sidebar-link"`, `ui-block-sidebar-link-active`,
		`ui-block-sidebar-list`,
	} {
		if strings.Contains(emptyGroups, no) {
			t.Errorf("empty Groups output should not contain %q:\n%s", no, emptyGroups)
		}
	}
	if !strings.Contains(emptyGroups, `<p class="ui-block-sidebar-nested-title">Inbox</p>`) {
		t.Errorf("empty Groups should fall back to the Inbox title:\n%s", emptyGroups)
	}
}

func TestSidebarFileTree(t *testing.T) {
	html := render(t, Sidebar(SidebarProps{
		Variant: SidebarFileTree,
		Attrs:   templ.Attributes{"id": "file-tree-sidebar"},
	}))
	for _, want := range []string{
		`id="file-tree-sidebar"`,
		`<p class="ui-block-sidebar-group-label">Changes</p>`,
		`<p class="ui-block-sidebar-group-label">Files</p>`,
		`<details class="ui-block-sidebar-collapsible" open>`,
		`<details class="ui-block-sidebar-collapsible">`,
		`ui-block-sidebar-tree-summary`,
		`ui-block-sidebar-tree-link`,
		`href="#"`,
		`<span class="ui-block-sidebar-badge" aria-hidden="true">M</span>`,
		`<span class="ui-block-sidebar-sr-label">Modified</span>`,
		`<span class="ui-block-sidebar-badge" aria-hidden="true">U</span>`,
		`<span class="ui-block-sidebar-sr-label">Untracked</span>`,
		`<a class="ui-block-shell-breadcrumb-link" href="#">components</a>`,
		`<a class="ui-block-shell-breadcrumb-link" href="#">ui</a>`,
		`<span class="ui-block-shell-breadcrumb-current" aria-current="page">button.tsx</span>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("file tree output missing %q:\n%s", want, html)
		}
	}
	for _, no := range []string{
		`ui-block-sidebar-brand`, `ui-block-sidebar-header`,
		`ui-block-sidebar-search`, `ui-block-sidebar-footer`,
		`ui-block-sidebar-rail`, `ui-block-sidebar-floating`,
		`ui-block-sidebar-popover`, `Build Your Application`,
		`Data Fetching`, `Messages &amp; media`,
	} {
		if strings.Contains(html, no) {
			t.Errorf("file tree output should not contain %q:\n%s", no, html)
		}
	}

	aside := regexp.MustCompile(`(?s)<aside class="ui-block-shell-sidebar">.*?</aside>`).FindString(html)
	if aside == "" {
		t.Fatalf("file tree desktop sidebar missing:\n%s", html)
	}
	if got := strings.Count(aside, `<summary class="ui-block-sidebar-link ui-block-sidebar-summary ui-block-sidebar-tree-summary">`); got != 8 {
		t.Errorf("file tree folder summaries = %d, want 8", got)
	}
	if got := strings.Count(aside, `<details class="ui-block-sidebar-collapsible" open>`); got != 2 {
		t.Errorf("file tree open folders = %d, want 2 (components and ui)", got)
	}
	folder := regexp.MustCompile(`(?s)<summary class="ui-block-sidebar-link ui-block-sidebar-summary ui-block-sidebar-tree-summary">.*?</summary>`).FindString(aside)
	if !strings.Contains(folder, `M20 20a2`) || strings.Contains(folder, `M15 2H6`) {
		t.Errorf("folder summary should use the folder icon only: %s", folder)
	}
	file := regexp.MustCompile(`(?s)<a\b[^>]*ui-block-sidebar-tree-link[^>]*>.*?</a>`).FindString(aside)
	if !strings.Contains(file, `M15 2H6`) || strings.Contains(file, `M20 20a2`) {
		t.Errorf("file link should use the file icon only: %s", file)
	}
	active := regexp.MustCompile(`(?s)<a\b[^>]*ui-block-sidebar-tree-link[^>]*ui-block-sidebar-link-active[^>]*>.*?</a>`).FindString(aside)
	if !strings.Contains(active, "button.tsx") {
		t.Errorf("file tree active link should be button.tsx: %s", active)
	}

	custom := render(t, Sidebar(SidebarProps{
		Variant:     SidebarFileTree,
		Breadcrumbs: []BreadcrumbItem{{Title: "Files"}},
		Groups: []NavGroup{
			{Title: "Changes", Collapsible: true, Open: true, Items: []NavItem{
				{Title: "notes.txt", Badge: "A", BadgeLabel: "Added"},
			}},
			{Title: "Files", Bottom: true, Items: []NavItem{
				{Title: "src", Open: true, Badge: "R", BadgeLabel: "Renamed", Children: []NavItem{
					{Title: "main.go", Href: "/main.go", Active: true},
				}},
			}},
		},
		Content: ui.Text("Custom file content"),
	}))
	for _, want := range []string{
		`Custom file content`,
		`<details class="ui-block-sidebar-group" open>`,
		`<summary class="ui-block-sidebar-group-label">`,
		`<span class="ui-block-sidebar-label">Changes</span>`,
		`<p class="ui-block-sidebar-group-label">Files</p>`,
		`ui-block-sidebar-group-bottom`,
		`<span class="ui-block-shell-breadcrumb-current" aria-current="page">Files</span>`,
		`notes.txt`, `<span class="ui-block-sidebar-badge" aria-hidden="true">A</span>`,
		`<span class="ui-block-sidebar-sr-label">Added</span>`,
		`<span class="ui-block-sidebar-badge" aria-hidden="true">R</span>`,
		`<span class="ui-block-sidebar-sr-label">Renamed</span>`,
		`<details class="ui-block-sidebar-collapsible" open>`,
		`href="/main.go"`, `ui-block-sidebar-link-active`,
		`aria-current="page"`, `main.go`,
	} {
		if !strings.Contains(custom, want) {
			t.Errorf("custom file tree output missing %q:\n%s", want, custom)
		}
	}
	for _, no := range []string{
		`README.md`, `button.tsx`, `api/hello/route.ts`,
		`ui-block-shell-placeholder-grid`, `components`,
		`<p class="ui-block-sidebar-group-label">Changes</p>`,
	} {
		if strings.Contains(custom, no) {
			t.Errorf("custom file tree output should not contain %q:\n%s", no, custom)
		}
	}
}

func TestSidebarCalendar(t *testing.T) {
	html := render(t, Sidebar(SidebarProps{
		Variant: SidebarCalendar,
		Attrs:   templ.Attributes{"id": "calendar-sidebar"},
	}))
	aside := regexp.MustCompile(`(?s)<aside class="ui-block-shell-sidebar">.*?</aside>`).FindString(html)
	if aside == "" {
		t.Fatalf("calendar desktop sidebar missing:\n%s", html)
	}
	for _, want := range []string{
		`id="calendar-sidebar"`,
		`ui-block-sidebar-header-user`,
		`shadcn`,
		`m@example.com`,
		`CN`,
		`aria-label="Sidebar"`,
		`ui-block-sidebar-date`,
		`<span class="ui-label">Date</span>`,
		`type="date"`,
		`name="date"`,
		`value="2026-12-18"`,
		`autocomplete="off"`,
		`ui-block-sidebar-separator`,
		`My Calendars`,
		`Personal`,
		`Work`,
		`Family`,
		`Favorites`,
		`Holidays`,
		`Birthdays`,
		`Other`,
		`Travel`,
		`Reminders`,
		`Deadlines`,
		`ui-block-sidebar-calendar-box-active`,
		`<span class="ui-block-sidebar-sr-label">Selected</span>`,
		`ui-block-sidebar-footer`,
		`New Calendar`,
		`<span class="ui-block-shell-breadcrumb-current" aria-current="page">October 2024</span>`,
		`ui-block-shell-placeholder-grid-calendar`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("calendar output missing %q:\n%s", want, html)
		}
	}
	if got := strings.Count(aside, `ui-block-sidebar-calendar-box-active`); got != 2 {
		t.Errorf("calendar active boxes = %d, want 2 (Personal and Work)", got)
	}
	if got := strings.Count(aside, `<span class="ui-block-sidebar-sr-label">Selected</span>`); got != 2 {
		t.Errorf("calendar selected labels = %d, want 2", got)
	}
	if got := strings.Count(aside, `class="ui-block-sidebar-calendar-box"`); got != 6 {
		t.Errorf("calendar inactive boxes = %d, want 6", got)
	}
	if got := strings.Count(aside, `<details class="ui-block-sidebar-group" open>`); got != 1 {
		t.Errorf("calendar open groups = %d, want 1 (My Calendars)", got)
	}
	if got := strings.Count(html, `ui-block-shell-placeholder-square`); got != 20 {
		t.Errorf("calendar placeholder squares = %d, want 20", got)
	}
	for _, no := range []string{
		`ui-block-sidebar-brand`, `ui-block-sidebar-search`,
		`ui-block-sidebar-rail`, `ui-block-sidebar-floating`,
		`ui-block-shell-split`, `ui-block-shell-trigger-right`,
		`Build Your Application`, `Data Fetching`, `ui-block-sidebar-tree-link`,
	} {
		if strings.Contains(html, no) {
			t.Errorf("calendar output should not contain %q:\n%s", no, html)
		}
	}

	custom := render(t, Sidebar(SidebarProps{
		Variant:     SidebarCalendar,
		Brand:       "Ignored",
		Breadcrumbs: []BreadcrumbItem{{Title: "Calendar"}},
		Groups: []NavGroup{
			{Title: "Work", Collapsible: true, Open: true, HideWhenCollapsed: true, Items: []NavItem{
				{Title: "Meetings", Href: "/meetings", Active: true},
				{Title: "Deadlines"},
			}},
			{Title: "Shared", Bottom: true, Items: []NavItem{{Title: "Holidays"}}},
		},
		Content: ui.Text("Custom calendar content"),
		Footer:  ui.Text("Custom calendar footer"),
		Attrs:   templ.Attributes{"id": "custom-calendar", "data-calendar": "true"},
	}))
	for _, want := range []string{
		`id="custom-calendar"`,
		`data-calendar="true"`,
		`Custom calendar content`,
		`Custom calendar footer`,
		`ui-block-sidebar-footer`,
		`<span class="ui-block-shell-breadcrumb-current" aria-current="page">Calendar</span>`,
		`<details class="ui-block-sidebar-group" open>`,
		`ui-block-sidebar-group-bottom`,
		`Work`, `Meetings`, `href="/meetings"`, `ui-block-sidebar-calendar-box-active`,
		`<span class="ui-block-sidebar-sr-label">Selected</span>`,
		`Deadlines`, `Shared`, `Holidays`,
	} {
		if !strings.Contains(custom, want) {
			t.Errorf("custom calendar output missing %q:\n%s", want, custom)
		}
	}
	for _, no := range []string{
		`My Calendars`, `Personal`, `Family`, `Favorites`, `Other`,
		`New Calendar`, `October 2024`, `Ignored`,
		`ui-block-sidebar-group-rail-hidden`,
		`ui-block-shell-placeholder-grid`, `ui-block-shell-placeholder-square`,
	} {
		if strings.Contains(custom, no) {
			t.Errorf("custom calendar output should not contain %q:\n%s", no, custom)
		}
	}

	searched := render(t, Sidebar(SidebarProps{
		Variant:           SidebarCalendar,
		SearchPlaceholder: "Search calendars...",
	}))
	for _, want := range []string{
		`role="search"`, `ui-block-sidebar-search`,
		`placeholder="Search calendars..."`,
	} {
		if !strings.Contains(searched, want) {
			t.Errorf("calendar search output missing %q:\n%s", want, searched)
		}
	}
	noSearch := render(t, Sidebar(SidebarProps{
		Variant:           SidebarCalendar,
		SearchPlaceholder: "Search calendars...",
		NoSearch:          true,
	}))
	for _, no := range []string{
		`role="search"`, `ui-block-sidebar-search`, `Search calendars...`,
	} {
		if strings.Contains(noSearch, no) {
			t.Errorf("calendar NoSearch output should not contain %q:\n%s", no, noSearch)
		}
	}
}

func TestSidebarDialog(t *testing.T) {
	html := render(t, Sidebar(SidebarProps{Variant: SidebarDialog}))
	trigger := regexp.MustCompile(`(?s)<button\b[^>]*>Open settings</button>`).FindString(html)
	if trigger == "" {
		t.Fatalf("dialog trigger missing:\n%s", html)
	}
	match := regexp.MustCompile(`commandfor="([^"]+)"`).FindStringSubmatch(trigger)
	if len(match) != 2 || !strings.HasPrefix(match[1], "sidebar-dialog-") {
		t.Fatalf("dialog trigger has no dialog target: %s", trigger)
	}
	id := match[1]
	for _, want := range []string{
		`id="` + id + `"`,
		`aria-controls="` + id + `"`,
		`aria-labelledby="` + id + `-title"`,
		`aria-describedby="` + id + `-description"`,
		`id="` + id + `-title"`,
		`id="` + id + `-description"`,
		`closedby="any"`,
		`command="show-modal"`,
		`command="close"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("dialog output missing %q:\n%s", want, html)
		}
	}
	if got := strings.Count(html, `commandfor="`+id+`"`); got != 2 {
		t.Errorf("controls targeting %q = %d, want 2 (open and close)", id, got)
	}
	if got := strings.Count(html, `class="ui-block-shell-placeholder"`); got != 10 {
		t.Errorf("dialog default placeholder panels = %d, want 10", got)
	}
	active := regexp.MustCompile(`(?s)<a\b[^>]*ui-block-sidebar-link-active[^>]*>.*?</a>`).FindString(html)
	if !strings.Contains(active, "Messages &amp; media") {
		t.Errorf("dialog active link should be Messages & media: %s", active)
	}

	second := render(t, Sidebar(SidebarProps{Variant: SidebarDialog}))
	secondTrigger := regexp.MustCompile(`(?s)<button\b[^>]*>Open settings</button>`).FindString(second)
	secondMatch := regexp.MustCompile(`commandfor="([^"]+)"`).FindStringSubmatch(secondTrigger)
	if len(secondMatch) != 2 {
		t.Fatalf("second dialog trigger has no target: %s", secondTrigger)
	}
	if secondMatch[1] == id {
		t.Fatalf("two dialogs should use distinct ids, both got %q", id)
	}

	custom := render(t, Sidebar(SidebarProps{
		Variant:     SidebarDialog,
		Breadcrumbs: []BreadcrumbItem{{Title: "Preferences"}},
		Groups: []NavGroup{{Items: []NavItem{
			{Title: "Profile", Href: "#", Active: true},
		}}},
		Content: ui.Text("Custom settings content"),
		Attrs:   templ.Attributes{"data-dialog": "settings"},
	}))
	for _, want := range []string{
		`Custom settings content`, `Preferences`, `Profile`,
		`ui-block-sidebar-link-active`, `aria-current="page"`,
		`data-dialog="settings"`,
	} {
		if !strings.Contains(custom, want) {
			t.Errorf("custom dialog output missing %q:\n%s", want, custom)
		}
	}
	for _, no := range []string{`Notifications`, `Messages &amp; media`, `ui-block-shell-placeholder`} {
		if strings.Contains(custom, no) {
			t.Errorf("custom dialog output should not contain %q:\n%s", no, custom)
		}
	}
}

func TestAppShellPrimitive(t *testing.T) {
	html := render(t, AppShell(AppShellProps{
		Sidebar:      ui.Text("Left navigation"),
		SidebarRight: ui.Text("Right panel"),
		Breadcrumbs: []BreadcrumbItem{
			{Title: "Workspace", Href: "/workspace"},
			{Title: "Overview"},
		},
		HeaderActions: ui.Button(ui.ButtonProps{Label: "New project"}),
		Inset:         true,
		StickyHeader:  true,
		Attrs:         templ.Attributes{"id": "app-shell"},
	}, ui.Text("Main content")))

	for _, want := range []string{
		`ui-block-shell-inset`,
		`ui-block-shell-sticky`,
		`ui-block-shell-split`,
		`id="app-shell"`,
		`<aside class="ui-block-shell-sidebar">`,
		`<aside class="ui-block-shell-sidebar-right">`,
		`class="ui-block-shell-breadcrumb"`,
		`href="/workspace"`,
		`aria-current="page"`,
		`>Overview</span>`,
		`ui-block-shell-header-actions`,
		`>New project</button>`,
		`Main content`,
		`Right panel`,
		`ui-drawer`,
		`>Navigation</h2>`,
		`ui-block-shell-trigger`,
		`aria-label="Open navigation"`,
		`aria-haspopup="dialog"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("AppShell output missing %q:\n%s", want, html)
		}
	}
	if got := strings.Count(html, "Left navigation"); got != 2 {
		t.Errorf("sidebar slot rendered %d times, want 2 (desktop and drawer):\n%s", got, html)
	}
	trigger := regexp.MustCompile(`(?s)<button\b[^>]*aria-label="Open navigation"[^>]*>`).FindString(html)
	match := regexp.MustCompile(`commandfor="(sidebar-[0-9]+)"`).FindStringSubmatch(trigger)
	if len(match) != 2 || !strings.Contains(html, `id="`+match[1]+`"`) ||
		!strings.Contains(trigger, `aria-controls="`+match[1]+`"`) {
		t.Errorf("AppShell drawer trigger does not target its drawer: %s", trigger)
	}

	plain := render(t, AppShell(AppShellProps{}, ui.Text("Plain body")))
	for _, want := range []string{`ui-block-shell-main`, `Plain body`} {
		if !strings.Contains(plain, want) {
			t.Errorf("Plain AppShell output missing %q:\n%s", want, plain)
		}
	}
	for _, no := range []string{`Open navigation`, `ui-drawer`, `ui-block-shell-sidebar`, `ui-block-shell-split`} {
		if strings.Contains(plain, no) {
			t.Errorf("Plain AppShell output should not contain %q:\n%s", no, plain)
		}
	}
}

func TestBlockShellDrawerCSS(t *testing.T) {
	css := readFile(t, filepath.Join("..", "assets", "blocks.css"))
	if !strings.Contains(css, ".ui-block-shell dialog.ui-drawer:not([open])") {
		t.Error("blocks.css must hide closed drawers for every block shell, including custom Sidebar content")
	}
}

func TestAppShellSiteHeader(t *testing.T) {
	html := render(t, AppShell(AppShellProps{
		Sidebar:       ui.Text("Left navigation"),
		SiteHeader:    true,
		Breadcrumbs:   []BreadcrumbItem{{Title: "Workspace", Href: "/workspace"}, {Title: "Overview"}},
		HeaderActions: ui.Text("Header action"),
	}, ui.Text("Main content")))

	for _, want := range []string{
		`ui-block-shell-site-header`,
		`<header class="ui-block-shell-header">`,
		`ui-block-shell-header-actions`,
		`Header action`,
		`Main content`,
		`ui-block-shell-trigger`,
		`aria-label="Open navigation"`,
		`ui-drawer`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("AppShell site header output missing %q:\n%s", want, html)
		}
	}
	if got := strings.Count(html, `<header class="ui-block-shell-header">`); got != 1 {
		t.Errorf("site header rendered %d times, want 1:\n%s", got, html)
	}
	headerAt := strings.Index(html, `<header class="ui-block-shell-header">`)
	asideAt := strings.Index(html, `<aside class="ui-block-shell-sidebar">`)
	if headerAt < 0 || asideAt < 0 || headerAt > asideAt {
		t.Errorf("site header should render before the sidebar:\n%s", html)
	}
}

func TestAppShellRightDrawer(t *testing.T) {
	html := render(t, AppShell(AppShellProps{
		SidebarRight:       ui.Text("Right sidebar content"),
		SidebarRightDrawer: true,
		Breadcrumbs:        []BreadcrumbItem{{Title: "Workspace"}},
	}, ui.Text("Main content")))

	for _, want := range []string{
		`ui-block-shell-split`,
		`<aside class="ui-block-shell-sidebar-right">`,
		`ui-block-shell-trigger-right`,
		`ui-drawer ui-inline-end`,
		`aria-label="Open right navigation"`,
		`>Right navigation</h2>`,
		`Main content`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("AppShell right drawer output missing %q:\n%s", want, html)
		}
	}
	if got := strings.Count(html, "Right sidebar content"); got != 2 {
		t.Errorf("right sidebar slot rendered %d times, want 2 (desktop and drawer):\n%s", got, html)
	}
	if strings.Contains(html, `<aside class="ui-block-shell-sidebar">`) {
		t.Errorf("right-only AppShell should not render a left sidebar:\n%s", html)
	}
	trigger := regexp.MustCompile(`(?s)<button\b[^>]*aria-label="Open right navigation"[^>]*>`).FindString(html)
	match := regexp.MustCompile(`commandfor="(sidebar-[0-9]+)"`).FindStringSubmatch(trigger)
	if len(match) != 2 || !strings.Contains(html, `id="`+match[1]+`"`) ||
		!strings.Contains(trigger, `aria-controls="`+match[1]+`"`) {
		t.Errorf("right drawer trigger does not target its drawer: %s", trigger)
	}

	both := render(t, AppShell(AppShellProps{
		Sidebar:            ui.Text("Left sidebar content"),
		SidebarRight:       ui.Text("Right sidebar content"),
		SidebarRightDrawer: true,
	}, ui.Text("Main content")))
	for _, want := range []string{
		`aria-label="Open navigation"`,
		`aria-label="Open right navigation"`,
		`>Navigation</h2>`,
		`>Right navigation</h2>`,
	} {
		if !strings.Contains(both, want) {
			t.Errorf("AppShell with both drawers missing %q:\n%s", want, both)
		}
	}
}

func TestChartVariants(t *testing.T) {
	area := render(t, Chart(ChartProps{
		Labels: []string{"Jan", "Feb", "Mar"},
		Series: []ChartSeries{
			{Name: "Desktop", Values: []float64{10, 30, 20}},
			{Name: "Mobile", Values: []float64{5, 10, 15}},
		},
		Attrs: templ.Attributes{"id": "chart-1"},
	}))
	for _, want := range []string{
		`<figure class="ui-block-chart" id="chart-1">`,
		`ui-block-chart-plot`,
		`role="img"`,
		`aria-label="Chart"`,
		`ui-block-chart-legend`,
		`ui-block-chart-swatch ui-block-chart-tone-1`,
		`ui-block-chart-swatch ui-block-chart-tone-2`,
		`Desktop`,
		`Mobile`,
		`ui-block-chart-grid`,
		`ui-block-chart-axis`,
		`<span class="ui-block-chart-tick">Jan</span>`,
		`class="ui-block-chart-area ui-block-chart-tone-1"`,
		`class="ui-block-chart-area ui-block-chart-tone-2"`,
		`<td>Jan</td>`,
		`<td>Feb</td>`,
		`<td>Mar</td>`,
		`<td>10</td>`,
		`class="ui-block-chart-table"`,
		`<caption>Chart data</caption>`,
		`<th scope="col">Label</th>`,
		`<th scope="col">Desktop</th>`,
		`<th scope="col">Mobile</th>`,
	} {
		if !strings.Contains(area, want) {
			t.Errorf("Chart area output missing %q:\n%s", want, area)
		}
	}
	if got := strings.Count(area, `class="ui-block-chart-area `); got != 2 {
		t.Errorf("area paths = %d, want 2", got)
	}

	line := render(t, Chart(ChartProps{
		Variant:     ChartLine,
		Title:       "Visitors",
		Description: "Monthly visitors.",
		Labels:      []string{"Jan", "Feb"},
		Series:      []ChartSeries{{Name: "Desktop", Values: []float64{1, 2}}},
	}))
	for _, want := range []string{
		`ui-block-chart-caption`,
		`ui-block-chart-title`,
		`Visitors`,
		`ui-block-chart-description`,
		`Monthly visitors.`,
		`aria-label="Visitors: Monthly visitors."`,
		`class="ui-block-chart-line ui-block-chart-tone-1"`,
		`<caption>Visitors</caption>`,
	} {
		if !strings.Contains(line, want) {
			t.Errorf("Chart line output missing %q:\n%s", want, line)
		}
	}
	for _, no := range []string{`ui-block-chart-area`, `ui-block-chart-legend`, `ui-block-chart-bar`} {
		if strings.Contains(line, no) {
			t.Errorf("Chart line output should not contain %q:\n%s", no, line)
		}
	}

	bar := render(t, Chart(ChartProps{
		Variant: ChartBar,
		Labels:  []string{"Q1", "Q2"},
		Series:  []ChartSeries{{Name: "New", Values: []float64{3, 4}}},
	}))
	if got := strings.Count(bar, `class="ui-block-chart-bar `); got != 2 {
		t.Errorf("bar rects = %d, want 2", got)
	}
	if !strings.Contains(bar, `class="ui-block-chart-axis ui-block-chart-axis-bar"`) {
		t.Errorf("Chart bar output should center the axis labels:\n%s", bar)
	}
	for _, no := range []string{`ui-block-chart-line`, `ui-block-chart-area`} {
		if strings.Contains(bar, no) {
			t.Errorf("Chart bar output should not contain %q:\n%s", no, bar)
		}
	}

	empty := render(t, Chart(ChartProps{}))
	for _, want := range []string{`class="ui-block-chart-empty"`, `No chart data.`} {
		if !strings.Contains(empty, want) {
			t.Errorf("Empty Chart output missing %q:\n%s", want, empty)
		}
	}
}

func TestChartAccessibleTable(t *testing.T) {
	html := render(t, Chart(ChartProps{
		Caption:     "Quarterly visitors",
		LabelHeader: "Month",
		Labels:      []string{"Jan", "Feb"},
		Series: []ChartSeries{
			{Name: "Desktop", Values: []float64{12, 18}},
			{Name: "Mobile", Values: []float64{7, 9}},
		},
	}))
	for _, want := range []string{
		`class="ui-block-chart-table"`,
		`<caption>Quarterly visitors</caption>`,
		`<th scope="col">Month</th>`,
		`<th scope="col">Desktop</th>`,
		`<th scope="col">Mobile</th>`,
		`<td>Jan</td>`,
		`<td>12</td>`,
		`<td>7</td>`,
		`<td>Feb</td>`,
		`<td>18</td>`,
		`<td>9</td>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("Chart accessible table missing %q:\n%s", want, html)
		}
	}
}

func findHrefs(html string) []string {
	re := regexp.MustCompile(`href="([^"]+)"`)
	var out []string
	for _, match := range re.FindAllStringSubmatch(html, -1) {
		out = append(out, stdhtml.UnescapeString(match[1]))
	}
	return out
}

func tableHref(t *testing.T, html, contains string) *url.URL {
	t.Helper()
	for _, raw := range findHrefs(html) {
		if !strings.Contains(raw, contains) {
			continue
		}
		parsed, err := url.Parse(raw)
		if err != nil {
			t.Fatalf("parse href %q: %v", raw, err)
		}
		return parsed
	}
	t.Fatalf("no href containing %q in:\n%s", contains, html)
	return nil
}

func TestDataTableControls(t *testing.T) {
	rows := make([]DataRow, 5)
	for i := range rows {
		id := strconv.Itoa(i + 1)
		rows[i] = DataRow{
			ID: id,
			Cells: map[string]templ.Component{
				"name": ui.Text("Row " + id),
				"role": ui.Text("Role " + id),
			},
			Selected: i == 0 || i == 3,
		}
	}
	html := render(t, DataTable(DataTableProps{
		Caption: "Members",
		Columns: []DataColumn{
			{Key: "name", Label: "Name", Sortable: true},
			{Key: "role", Label: "Role", Sortable: true, AlignEnd: true},
		},
		Rows:              rows,
		Selectable:        true,
		Search:            true,
		SearchValue:       "ada",
		SearchPlaceholder: "Search members...",
		BaseURL:           "/docs?page=2&range=30d#table",
		Sort:              "name",
		SortDir:           "desc",
		Page:              2,
		PageSize:          2,
		PageSizes:         []int{2, 5},
		Attrs:             templ.Attributes{"id": "members-table"},
	}))

	for _, want := range []string{
		`class="ui-block-table" id="members-table"`,
		`ui-block-table-toolbar`,
		`ui-block-table-search`,
		`role="search"`,
		`action="/docs"`,
		`name="q"`,
		`type="search"`,
		`value="ada"`,
		`placeholder="Search members..."`,
		`<input type="hidden" name="range" value="30d">`,
		`<input type="hidden" name="sort" value="name">`,
		`<input type="hidden" name="dir" value="desc">`,
		`<input type="hidden" name="per_page" value="2">`,
		`ui-block-table-heading`,
		`ui-block-table-align-end`,
		`sorted descending`,
		`aria-label="Members"`,
		`ui-block-table-select`,
		`<td><span class="ui-block-table-select">`,
		`<td data-label="Name">`,
		`<td data-label="Role">`,
		`>Select all<`,
		`ui-block-table-summary">2 of 5 row(s) selected.`,
		`ui-block-table-pageinfo">Page 2 of 3`,
		`Rows per page`,
		`<option value="2" selected>2</option>`,
		`<option value="5">5</option>`,
		`>Apply</button>`,
		`aria-label="Pagination"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("DataTable output missing %q:\n%s", want, html)
		}
	}
	if got := strings.Count(html, `>Select row<`); got != 2 {
		t.Errorf("page row checkboxes = %d, want 2", got)
	}
	for _, want := range []string{"Row 3", "Row 4"} {
		if !strings.Contains(html, want) {
			t.Errorf("DataTable page 2 missing %q:\n%s", want, html)
		}
	}
	for _, no := range []string{"Row 1", "Row 2", "Row 5"} {
		if strings.Contains(html, no) {
			t.Errorf("DataTable page 2 should not contain %q:\n%s", no, html)
		}
	}
	searchForm := regexp.MustCompile(`(?s)<form class="ui-block-table-search".*?</form>`).FindString(html)
	if searchForm == "" {
		t.Fatal("search form missing")
	}
	for _, no := range []string{`<input type="hidden" name="q"`, `<input type="hidden" name="page"`} {
		if strings.Contains(searchForm, no) {
			t.Errorf("search form should not send %s: %s", no, searchForm)
		}
	}
	pageSizeForm := regexp.MustCompile(`(?s)<form class="ui-block-table-pagesize".*?</form>`).FindString(html)
	if pageSizeForm == "" {
		t.Fatal("rows-per-page form missing")
	}
	if strings.Contains(pageSizeForm, `<input type="hidden" name="page"`) {
		t.Errorf("rows-per-page form should reset the page: %s", pageSizeForm)
	}
	for _, want := range []string{
		`<input type="hidden" name="range" value="30d">`,
		`<input type="hidden" name="sort" value="name">`,
		`<input type="hidden" name="dir" value="desc">`,
		`<input type="hidden" name="q" value="ada">`,
	} {
		if !strings.Contains(pageSizeForm, want) {
			t.Errorf("rows-per-page form missing %q: %s", want, pageSizeForm)
		}
	}

	sortLink := tableHref(t, html, "sort=name")
	if sortLink.Path != "/docs" || sortLink.Fragment != "table" {
		t.Errorf("sort link path/fragment = %q/%q, want /docs/table", sortLink.Path, sortLink.Fragment)
	}
	query := sortLink.Query()
	for key, want := range map[string]string{
		"sort": "name", "dir": "asc", "per_page": "2", "q": "ada", "range": "30d",
	} {
		if got := query.Get(key); got != want {
			t.Errorf("sort link query %s = %q, want %q", key, got, want)
		}
	}
	if query.Has("page") {
		t.Errorf("sort link should reset the page: %s", sortLink.String())
	}

	next := tableHref(t, html, "page=3")
	nextQuery := next.Query()
	for key, want := range map[string]string{
		"page": "3", "sort": "name", "dir": "desc", "per_page": "2", "q": "ada", "range": "30d",
	} {
		if got := nextQuery.Get(key); got != want {
			t.Errorf("page link query %s = %q, want %q", key, got, want)
		}
	}
	if strings.Contains(html, `aria-disabled="true"`) {
		t.Errorf("page 2 of 3 should enable every page link:\n%s", html)
	}
}

func TestDataTableEmptyAndPrefix(t *testing.T) {
	empty := render(t, DataTable(DataTableProps{
		Caption:     "Members",
		Columns:     []DataColumn{{Key: "name", Label: "Name"}},
		Search:      true,
		BaseURL:     "/list",
		ParamPrefix: "t_",
	}))
	for _, want := range []string{
		`No results.`,
		`colspan="1"`,
		`0 of 0 row(s) selected.`,
		`Page 1 of 1`,
		`name="t_q"`,
		`<select name="t_per_page">`,
	} {
		if !strings.Contains(empty, want) {
			t.Errorf("Empty DataTable output missing %q:\n%s", want, empty)
		}
	}
	if got := strings.Count(empty, `aria-disabled="true"`); got != 4 {
		t.Errorf("disabled page links = %d, want 4", got)
	}
	if strings.Contains(empty, `name="q"`) {
		t.Errorf("prefixed search should not use the bare q name:\n%s", empty)
	}

	prefixed := render(t, DataTable(DataTableProps{
		Columns:     []DataColumn{{Key: "name", Label: "Name", Sortable: true}},
		Rows:        []DataRow{{ID: "1", Cells: map[string]templ.Component{"name": ui.Text("Ada")}}},
		BaseURL:     "/list",
		ParamPrefix: "t_",
	}))
	sortLink := tableHref(t, prefixed, "t_sort=name")
	if got := sortLink.Query().Get("t_dir"); got != "asc" {
		t.Errorf("prefixed sort dir = %q, want asc", got)
	}
	if got := sortLink.Query().Get("t_per_page"); got != "10" {
		t.Errorf("prefixed per page = %q, want 10", got)
	}
	for _, want := range []string{`<td data-label="Name">Ada</td>`, `<select name="t_per_page">`, `Page 1 of 1`} {
		if !strings.Contains(prefixed, want) {
			t.Errorf("Prefixed DataTable output missing %q:\n%s", want, prefixed)
		}
	}
	if strings.Contains(empty, `data-label=`) {
		t.Errorf("empty DataTable should not emit cell labels:\n%s", empty)
	}
}

func TestDataTableStackedCSS(t *testing.T) {
	css := readFile(t, filepath.Join("..", "assets", "blocks.css"))
	for _, want := range []string{
		"container-name: ui-block-table;",
		"container-type: inline-size;",
		"@container ui-block-table (max-width: 36rem)",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("blocks.css missing %q", want)
		}
	}
	start := strings.Index(css, "@container ui-block-table (max-width: 36rem)")
	if start < 0 {
		t.Fatal("blocks.css missing stacked table container query")
	}
	stacked := css[start:]
	for _, want := range []string{
		":where(.ui-block-table .ui-table td[data-label])::before",
		"content: attr(data-label);",
		":where(.ui-block-table .ui-table tbody tr)",
		"td:not([data-label])",
		"td[colspan]",
	} {
		if !strings.Contains(stacked, want) {
			t.Errorf("stacked table rules missing %q", want)
		}
	}
}

func TestDataTablePagesizeCSS(t *testing.T) {
	css := readFile(t, filepath.Join("..", "assets", "blocks.css"))
	for _, want := range []string{
		":where(.ui-block-table-pagesize .ui-select .ui-field) {\n    min-inline-size: 5.5rem;\n  }",
		":where(.ui-block-table-pagesize .ui-select .ui-field select) {\n    padding-inline-end: var(--size-7);\n  }",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("blocks.css missing rows-per-page select rule %q", want)
		}
	}
}

func chartTableHTML(html string) string {
	match := regexp.MustCompile(`(?s)<div class="ui-block-chart-table">(.*?)</div>`).FindStringSubmatch(html)
	if len(match) != 2 {
		return ""
	}
	return match[1]
}

func TestDashboardBlock(t *testing.T) {
	if string(Dashboard01) != "dashboard-01" {
		t.Errorf("Dashboard01 = %q, want dashboard-01", Dashboard01)
	}
	html := render(t, Dashboard(DashboardProps{BaseURL: "/blocks#blocks-dashboard"}))
	for _, want := range []string{
		`ui-block-shell-inset`,
		`ui-block-shell-sticky`,
		`Acme Inc.`,
		`Quick Create`,
		`aria-label="Inbox"`,
		`ui-block-sidebar-link ui-block-sidebar-link-active`,
		`aria-current="page"`,
		`Dashboard`,
		`Lifecycle`,
		`Analytics`,
		`Projects`,
		`Team`,
		`>Documents</p>`,
		`Data Library`,
		`Reports`,
		`Word Assistant`,
		`Settings`,
		`Get Help`,
		`Search`,
		`shadcn`,
		`m@example.com`,
		`<span class="ui-block-shell-breadcrumb-current" aria-current="page">Documents</span>`,
		`Total Revenue`,
		`$1,250.00`,
		`+12.5%`,
		`Visitors for the last 6 months`,
		`New Customers`,
		`1,234`,
		`-20%`,
		`Acquisition needs attention`,
		`Active Accounts`,
		`45,678`,
		`Growth Rate`,
		`4.5%`,
		`Total Visitors`,
		`Total for the last 3 months`,
		`aria-label="Chart range"`,
		`href="/blocks?range=90d#blocks-dashboard"`,
		`href="/blocks?range=30d#blocks-dashboard"`,
		`href="/blocks?range=7d#blocks-dashboard"`,
		`>Last 3 months</a>`,
		`>Last 30 days</a>`,
		`>Last 7 days</a>`,
		`<caption>Total visitors</caption>`,
		`<th scope="col">Date</th>`,
		`<th scope="col">Desktop</th>`,
		`<th scope="col">Mobile</th>`,
		`<td>Apr 1</td>`,
		`<td>Jun 30</td>`,
		`Outline`,
		`Past Performance`,
		`Key Personnel`,
		`Focus Documents`,
		`Search documents...`,
		`>Header</span>`,
		`>Section Type</span>`,
		`>Status</span>`,
		`>Target</span>`,
		`>Limit</span>`,
		`>Reviewer</span>`,
		`Cover page`,
		`Eddie Lake`,
		`In Process`,
		`name="target-1"`,
		`value="18"`,
		`name="limit-1"`,
		`value="5"`,
		`name="reviewer-8"`,
		`Assign reviewer`,
		`<td data-label="Header">`,
		`<td data-label="Section Type">`,
		`<td data-label="Status">`,
		`<td data-label="Target">`,
		`<td data-label="Limit">`,
		`<td data-label="Reviewer">`,
		`0 of 68 row(s) selected.`,
		`Page 1 of 7`,
		`Rows per page`,
		`aria-label="Documents"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("Dashboard output missing %q:\n%s", want, html)
		}
	}
	if got := strings.Count(html, `class="ui-block-stat"`); got != 4 {
		t.Errorf("dashboard stat cards = %d, want 4", got)
	}
	if got := strings.Count(html, `class="ui-block-dashboard-placeholder"`); got != 3 {
		t.Errorf("dashboard view placeholders = %d, want 3", got)
	}
	if got := strings.Count(html, `>Select row<`); got != 10 {
		t.Errorf("dashboard page 1 row checkboxes = %d, want 10", got)
	}
	if strings.Contains(html, `Adaptive Communication Protocols`) {
		t.Errorf("Dashboard page 1 should not include row 11:\n%s", html)
	}
	chartTable := chartTableHTML(html)
	if chartTable == "" {
		t.Fatalf("Dashboard chart table missing:\n%s", html)
	}
	if got := strings.Count(chartTable, `<tr>`); got != 92 {
		t.Errorf("dashboard 90d chart rows = %d, want 92 (header + 91 points)", got)
	}
	if !regexp.MustCompile(`(?s)<a[^>]*href="/blocks\?range=90d#blocks-dashboard"[^>]*aria-current="true"[^>]*>Last 3 months</a>`).MatchString(html) {
		t.Error("dashboard default range link should be marked current")
	}
}

func TestDashboardState(t *testing.T) {
	seven := render(t, Dashboard(DashboardProps{Range: "7d", BaseURL: "/dash"}))
	for _, want := range []string{
		`Total for the last 7 days`,
		`<td>Jun 24</td>`,
		`<td>Jun 30</td>`,
		`<td>132</td>`,
		`<td>180</td>`,
	} {
		if !strings.Contains(seven, want) {
			t.Errorf("Dashboard 7d output missing %q:\n%s", want, seven)
		}
	}
	for _, no := range []string{`<td>Apr 1</td>`, `<td>Jun 23</td>`} {
		if strings.Contains(seven, no) {
			t.Errorf("Dashboard 7d output should not contain %q:\n%s", no, seven)
		}
	}
	if got := strings.Count(chartTableHTML(seven), `<tr>`); got != 8 {
		t.Errorf("dashboard 7d chart rows = %d, want 8 (header + 7 points)", got)
	}
	if !regexp.MustCompile(`(?s)<a[^>]*href="/dash\?range=7d"[^>]*aria-current="true"[^>]*>Last 7 days</a>`).MatchString(seven) {
		t.Error("dashboard 7d range link should be marked current")
	}

	thirty := render(t, Dashboard(DashboardProps{Range: "30d"}))
	if got := strings.Count(chartTableHTML(thirty), `<tr>`); got != 31 {
		t.Errorf("dashboard 30d chart rows = %d, want 31 (header + 30 points)", got)
	}
	if !strings.Contains(thirty, `Total for the last 30 days`) || !strings.Contains(thirty, `<td>Jun 1</td>`) || strings.Contains(thirty, `<td>May 31</td>`) {
		t.Error("dashboard 30d chart should cover June 1 to June 30")
	}

	filtered := render(t, Dashboard(DashboardProps{
		SearchValue: "api",
		Sort:        "header",
		SortDir:     "desc",
		Page:        1,
		PageSize:    5,
		BaseURL:     "/dash",
	}))
	for _, want := range []string{
		`API Documentation`,
		`0 of 1 row(s) selected.`,
		`Page 1 of 1`,
		`sorted descending`,
	} {
		if !strings.Contains(filtered, want) {
			t.Errorf("Filtered dashboard output missing %q:\n%s", want, filtered)
		}
	}
	for _, no := range []string{`Cover page`, `Table of contents`} {
		if strings.Contains(filtered, no) {
			t.Errorf("Filtered dashboard should not contain %q:\n%s", no, filtered)
		}
	}

	second := render(t, Dashboard(DashboardProps{Page: 2, PageSize: 5, BaseURL: "/dash"}))
	for _, want := range []string{`Capabilities`, `Page 2 of 14`} {
		if !strings.Contains(second, want) {
			t.Errorf("Dashboard page 2 output missing %q:\n%s", want, second)
		}
	}
	if strings.Contains(second, `Cover page`) {
		t.Errorf("Dashboard page 2 should not include row 1:\n%s", second)
	}
}

func TestDashboardOverrides(t *testing.T) {
	html := render(t, Dashboard(DashboardProps{
		Variant:   Dashboard01,
		Brand:     "Example",
		BrandHref: "/home",
		Stats: []StatCardProps{{
			Label: "Widgets", Value: "12", Trend: "+1", Description: "Since yesterday",
		}},
		Tasks: []DashboardTask{{
			ID: 7, Header: "Only task", Type: "Narrative", Status: "Done", Target: "3", Limit: "4", Reviewer: "Eddie Lake",
		}},
		Chart: ChartProps{
			Variant: ChartBar,
			Labels:  []string{"A", "B"},
			Series:  []ChartSeries{{Name: "One", Values: []float64{1, 2}}},
		},
		Attrs: templ.Attributes{"id": "custom-dashboard"},
	}))
	for _, want := range []string{
		`id="custom-dashboard"`,
		`Example`,
		`href="/home"`,
		`Widgets`,
		`Since yesterday`,
		`Only task`,
		`ui-block-chart-bar`,
		`<th scope="col">One</th>`,
		`0 of 1 row(s) selected.`,
		`Page 1 of 1`,
		`Eddie Lake`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("Dashboard override output missing %q:\n%s", want, html)
		}
	}
	for _, no := range []string{`Total Revenue`, `Cover page`, `Desktop`, `Mobile`, `name="reviewer-7"`} {
		if strings.Contains(html, no) {
			t.Errorf("Dashboard override output should not contain %q:\n%s", no, html)
		}
	}

	empty := render(t, Dashboard(DashboardProps{Tasks: []DashboardTask{}}))
	for _, want := range []string{`No results.`, `0 of 0 row(s) selected.`, `Page 1 of 1`} {
		if !strings.Contains(empty, want) {
			t.Errorf("Dashboard empty output missing %q:\n%s", want, empty)
		}
	}
	if strings.Contains(empty, `Cover page`) {
		t.Errorf("Dashboard empty tasks should hide sample rows:\n%s", empty)
	}
}

var (
	cssClassRe      = regexp.MustCompile(`\.ui-block-[a-z0-9-]+`)
	templateClassRe = regexp.MustCompile(`ui-block-[a-z0-9-]+`)
	commentRe       = regexp.MustCompile(`(?s)/\*.*?\*/`)
	hexColorRe      = regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b`)
	colorFuncRe     = regexp.MustCompile(`(?i)\b(?:rgba?|hsla?|oklch|oklab|lab|lch)\(`)
	staticClassRe   = regexp.MustCompile(`class="([^"]*)"`)
)

// TestBlocksCSSContract checks that every ui-block-* class in the generated
// templates exists in blocks.css and every block class in blocks.css is used
// by a template. It catches stale rules and missing styles in one cheap test.
func TestBlocksCSSContract(t *testing.T) {
	css := readFile(t, filepath.Join("..", "assets", "blocks.css"))
	css = commentRe.ReplaceAllString(css, "")

	used := map[string]bool{}
	generated, err := filepath.Glob("*_templ.go")
	if err != nil || len(generated) == 0 {
		t.Fatalf("generated templates: %v", err)
	}
	for _, file := range generated {
		text := readFile(t, file)
		for _, match := range templateClassRe.FindAllString(text, -1) {
			used[match] = true
		}
	}

	styled := map[string]bool{}
	for _, match := range cssClassRe.FindAllString(css, -1) {
		styled[strings.TrimPrefix(match, ".")] = true
	}

	var missing []string
	for class := range used {
		if !styled[class] {
			missing = append(missing, class)
		}
	}
	var unused []string
	for class := range styled {
		if !used[class] {
			unused = append(unused, class)
		}
	}
	sort.Strings(missing)
	sort.Strings(unused)
	if len(missing) > 0 {
		t.Errorf("classes used in templates but missing from blocks.css: %v", missing)
	}
	if len(unused) > 0 {
		t.Errorf("classes in blocks.css but unused by templates: %v", unused)
	}
}

// TestBlocksGuard keeps Tailwind and raw colors out of the block templates and
// stylesheet. The library promises native CSS with OPUI tokens and no build
// step.
func TestBlocksGuard(t *testing.T) {
	css := readFile(t, filepath.Join("..", "assets", "blocks.css"))
	cleanCSS := commentRe.ReplaceAllString(css, "")

	for _, forbidden := range []string{"@apply", "@tailwind", "dark:", "tailwind"} {
		if strings.Contains(cleanCSS, forbidden) {
			t.Errorf("blocks.css contains forbidden Tailwind token %q", forbidden)
		}
	}
	if match := hexColorRe.FindString(cleanCSS); match != "" {
		t.Errorf("blocks.css contains raw hex color %q; use an OPUI token", match)
	}
	if match := colorFuncRe.FindString(cleanCSS); match != "" {
		t.Errorf("blocks.css contains raw color function %q; use an OPUI token", match)
	}
	if !insideUILayer(cleanCSS) {
		t.Error("blocks.css must keep every rule inside one @layer ui block")
	}

	templates, err := filepath.Glob("*.templ")
	if err != nil || len(templates) == 0 {
		t.Fatalf("templates: %v", err)
	}
	for _, file := range templates {
		text := readFile(t, file)
		for _, forbidden := range []string{"@apply", "@tailwind", "dark:", "className", "tailwind"} {
			if strings.Contains(text, forbidden) {
				t.Errorf("%s contains forbidden token %q", file, forbidden)
			}
		}
		for _, match := range staticClassRe.FindAllStringSubmatch(text, -1) {
			for _, class := range strings.Fields(match[1]) {
				if !strings.HasPrefix(class, "ui-") {
					t.Errorf("%s has non-library class %q; use a ui-block-* class", file, class)
				}
			}
		}
	}
}

// insideUILayer reports whether the whole stylesheet is one @layer ui block.
func insideUILayer(css string) bool {
	css = strings.TrimSpace(css)
	if !strings.HasPrefix(css, "@layer ui {") || !strings.HasSuffix(css, "}") {
		return false
	}
	depth := 0
	for i, r := range css {
		switch r {
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 && i != len(css)-1 {
				return false
			}
		}
	}
	return depth == 0
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

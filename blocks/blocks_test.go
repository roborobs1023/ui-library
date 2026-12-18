package blocks

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"regexp"
	"sort"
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
		Label: "Revenue",
		Value: "$12,430",
		Trend: "+12% from last month",
		Icon:  ui.Text("icon"),
	}))

	for _, want := range []string{
		`<article class="ui-block-stat"`,
		`class="ui-block-stat-label">Revenue</p>`,
		`class="ui-block-stat-value">$12,430</p>`,
		`class="ui-block-stat-trend">+12% from last month</p>`,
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

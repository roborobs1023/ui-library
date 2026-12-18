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

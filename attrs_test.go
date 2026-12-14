package ui

import (
	"context"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func renderComponent(t *testing.T, c templ.Component) string {
	t.Helper()
	var b strings.Builder
	if err := c.Render(context.Background(), &b); err != nil {
		t.Fatalf("render: %v", err)
	}
	return b.String()
}

// The trigger attributes must land in the props' own Attrs map, and the
// tooltip must refer to the same id.
func TestWithTooltipPutsTriggerInAttrs(t *testing.T) {
	tests := []struct {
		name string
		comp func(id string) templ.Component
	}{
		{"Button", func(id string) templ.Component {
			return WithTooltip(id, "Tip", ButtonProps{Label: "Save"})
		}},
		{"IconButton", func(id string) templ.Component {
			return WithTooltip(id, "Tip", IconButtonProps{Label: "Close"})
		}},
		{"Chip", func(id string) templ.Component {
			return WithTooltip(id, "Tip", ChipProps{Label: "Chip", Href: "/chip"})
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			const id = "tip-1"
			out := renderComponent(t, tt.comp(id))

			for _, want := range []string{
				`interestfor="` + id + `"`,
				`commandfor="` + id + `"`,
				`command="toggle-popover"`,
				`id="` + id + `"`,
				`popover="hint"`,
				"ui-anchor ui-tooltip",
			} {
				if !strings.Contains(out, want) {
					t.Errorf("output does not contain %q:\n%s", want, out)
				}
			}
		})
	}
}

// Attributes set by the caller survive and win over the ones WithTooltip adds,
// for every supported props type.
func TestWithTooltipKeepsCallerAttrs(t *testing.T) {
	tests := []struct {
		name string
		comp templ.Component
	}{
		{"Button", WithTooltip("tip-x", "Tip", ButtonProps{
			Label: "Save",
			Attrs: templ.Attributes{"interestfor": "mine", "data-test": "1"},
		})},
		{"IconButton", WithTooltip("tip-x", "Tip", IconButtonProps{
			Label: "Close",
			Attrs: templ.Attributes{"interestfor": "mine", "data-test": "1"},
		})},
		{"Chip", WithTooltip("tip-x", "Tip", ChipProps{
			Label: "Chip", Href: "/chip",
			Attrs: templ.Attributes{"interestfor": "mine", "data-test": "1"},
		})},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := renderComponent(t, tt.comp)

			if !strings.Contains(out, `interestfor="mine"`) {
				t.Errorf("caller interestfor did not win:\n%s", out)
			}
			if strings.Contains(out, `interestfor="tip-x"`) {
				t.Errorf("tooltip overwrote the caller interestfor:\n%s", out)
			}
			if !strings.Contains(out, `data-test="1"`) {
				t.Errorf("caller attribute was lost:\n%s", out)
			}
			if !strings.Contains(out, `commandfor="tip-x"`) {
				t.Errorf("trigger does not point at the tooltip:\n%s", out)
			}
		})
	}
}

// A component rendered with children is wrappable in the same call.
func TestWithTooltipWithChildren(t *testing.T) {
	out := renderComponent(t, WithTooltipChildren("tip-k", "Tip", ButtonProps{}, Text("Save")))

	if !strings.Contains(out, `<button class="ui-button" type="button"`) || !strings.Contains(out, ">Save<") {
		t.Errorf("children did not render inside the button:\n%s", out)
	}
	for _, want := range []string{`interestfor="tip-k"`, `commandfor="tip-k"`, `popover="hint"`} {
		if !strings.Contains(out, want) {
			t.Errorf("output does not contain %q:\n%s", want, out)
		}
	}
}

// A chip without Href is a div, which cannot be an invoker, so it stays plain.
func TestWithTooltipChipWithoutHref(t *testing.T) {
	out := renderComponent(t, WithTooltip("tip-c", "Tip", ChipProps{Label: "Chip"}))

	if !strings.Contains(out, `class="ui-chip"`) {
		t.Errorf("chip did not render:\n%s", out)
	}
	for _, no := range []string{"interestfor", "popover"} {
		if strings.Contains(out, no) {
			t.Errorf("plain chip contains %q:\n%s", no, out)
		}
	}
}

// The marker interfaces decide at compile time which props are accepted, and
// which of them can take children.
func TestWithTooltipCompileContract(t *testing.T) {
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go tool not found")
	}
	tests := []struct {
		dir     string
		wantErr bool
	}{
		{"accept", false},
		{"reject-props", true},
		{"reject-children", true},
	}
	for _, tt := range tests {
		t.Run(tt.dir, func(t *testing.T) {
			cmd := exec.Command(goBin, "build", ".")
			cmd.Dir = filepath.Join("testdata", "compile", tt.dir)
			out, err := cmd.CombinedOutput()
			if !tt.wantErr {
				if err != nil {
					t.Fatalf("build failed:\n%s", out)
				}
				return
			}
			if err == nil {
				t.Fatalf("build succeeded, want a compile error:\n%s", out)
			}
			if !strings.Contains(string(out), "does not satisfy") {
				t.Fatalf("build failed for the wrong reason:\n%s", out)
			}
		})
	}
}

// An empty id returns the component without a tooltip.
func TestWithTooltipEmptyID(t *testing.T) {
	out := renderComponent(t, WithTooltip("", "Tip", ButtonProps{Label: "Save"}))

	if !strings.Contains(out, "ui-button") {
		t.Errorf("button did not render:\n%s", out)
	}
	for _, no := range []string{"popover", "interestfor"} {
		if strings.Contains(out, no) {
			t.Errorf("output contains %q:\n%s", no, out)
		}
	}
}

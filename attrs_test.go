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
				`command="show-popover"`,
				`aria-describedby="` + id + `"`,
				`id="` + id + `"`,
				`popover="hint"`,
				`role="tooltip"`,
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
// except aria-describedby which combines both values, for every supported
// props type.
func TestWithTooltipKeepsCallerAttrs(t *testing.T) {
	tests := []struct {
		name string
		comp templ.Component
	}{
		{"Button", WithTooltip("tip-x", "Tip", ButtonProps{
			Label: "Save",
			Attrs: templ.Attributes{"interestfor": "mine", "data-test": "1", "aria-describedby": "mine"},
		})},
		{"IconButton", WithTooltip("tip-x", "Tip", IconButtonProps{
			Label: "Close",
			Attrs: templ.Attributes{"interestfor": "mine", "data-test": "1", "aria-describedby": "mine"},
		})},
		{"Chip", WithTooltip("tip-x", "Tip", ChipProps{
			Label: "Chip", Href: "/chip",
			Attrs: templ.Attributes{"interestfor": "mine", "data-test": "1", "aria-describedby": "mine"},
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
			if !strings.Contains(out, `command="show-popover"`) {
				t.Errorf("trigger does not keep the tooltip open on click:\n%s", out)
			}
			if !strings.Contains(out, `aria-describedby="mine tip-x"`) {
				t.Errorf("aria-describedby was not combined with the tooltip id:\n%s", out)
			}
		})
	}
}

// Caller aria-describedby ids stay before the tooltip id, and duplicates are
// not added twice.
func TestWithTooltipMergesDescribedBy(t *testing.T) {
	tests := []struct {
		name string
		comp templ.Component
		want string
	}{
		{"Button", WithTooltip("tip-1", "Tip", ButtonProps{
			Attrs: templ.Attributes{"aria-describedby": "help"},
		}), `aria-describedby="help tip-1"`},
		{"IconButton", WithTooltip("tip-1", "Tip", IconButtonProps{
			Label: "Close",
			Attrs: templ.Attributes{"aria-describedby": "help"},
		}), `aria-describedby="help tip-1"`},
		{"Chip", WithTooltip("tip-1", "Tip", ChipProps{
			Label: "Chip", Href: "/chip",
			Attrs: templ.Attributes{"aria-describedby": "help"},
		}), `aria-describedby="help tip-1"`},
		{"Children", WithTooltipChildren("tip-1", "Tip", ButtonProps{
			Attrs: templ.Attributes{"aria-describedby": "help"},
		}, Text("Save")), `aria-describedby="help tip-1"`},
		{"Duplicate", WithTooltip("tip-1", "Tip", ButtonProps{
			Attrs: templ.Attributes{"aria-describedby": "help tip-1"},
		}), `aria-describedby="help tip-1"`},
		{"Empty", WithTooltip("tip-1", "Tip", ButtonProps{
			Attrs: templ.Attributes{"aria-describedby": ""},
		}), `aria-describedby="tip-1"`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := renderComponent(t, tt.comp)
			if !strings.Contains(out, tt.want) {
				t.Errorf("output does not contain %q:\n%s", tt.want, out)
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
	for _, want := range []string{`interestfor="tip-k"`, `commandfor="tip-k"`, `command="show-popover"`, `popover="hint"`} {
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
	for _, no := range []string{"interestfor", "popover", "aria-describedby"} {
		if strings.Contains(out, no) {
			t.Errorf("plain chip contains %q:\n%s", no, out)
		}
	}
}

// The one-call helpers reject props of a component that cannot trigger at
// compile time. The accepted calls are covered by the tests above, which
// compile with the package.
func TestWithTooltipRejectsOtherProps(t *testing.T) {
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Skip("go tool not found")
	}
	cmd := exec.Command(goBin, "build", ".")
	cmd.Dir = filepath.Join("testdata", "compile", "reject-props")
	out, err := cmd.CombinedOutput()
	if err == nil {
		t.Fatalf("build succeeded, want a compile error:\n%s", out)
	}
	if !strings.Contains(string(out), "does not satisfy") {
		t.Fatalf("build failed for the wrong reason:\n%s", out)
	}
}

// An empty id returns the component without a tooltip, for the text, rich and
// disabled helpers.
func TestWithTooltipEmptyID(t *testing.T) {
	tests := []struct {
		name string
		comp templ.Component
	}{
		{"Text", WithTooltip("", "Tip", ButtonProps{Label: "Save"})},
		{"Rich", WithTooltipProps("", TooltipProps{Content: Text("Hint")}, ButtonProps{Label: "Save"})},
		{"Disabled", WithTooltip("", "Hint", ButtonProps{Label: "Save", Disabled: true})},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := renderComponent(t, tt.comp)

			if !strings.Contains(out, "ui-button") {
				t.Errorf("button did not render:\n%s", out)
			}
			for _, no := range []string{"popover", "interestfor", "aria-describedby", "ui-tooltip", "tabindex"} {
				if strings.Contains(out, no) {
					t.Errorf("output contains %q:\n%s", no, out)
				}
			}
		})
	}
}

// A disabled trigger stays disabled; the helpers wrap it in a focusable span
// and point the tooltip at it, without adding interest attributes to the
// button. Caller attrs stay on the button, and aria-describedby merges with
// the tooltip id there.
func TestWithTooltipDisabledTrigger(t *testing.T) {
	tests := []struct {
		name string
		comp templ.Component
		want []string
	}{
		{"Button", WithTooltip("tip-disabled", "Changes are not saved", ButtonProps{Label: "Save", Disabled: true}), nil},
		{"IconButton", WithTooltip("tip-disabled", "Notifications are off", IconButtonProps{Label: "Notifications", Disabled: true}), nil},
		{"Children", WithTooltipChildren("tip-disabled", "Changes are not saved", ButtonProps{Disabled: true}, Text("Save")), nil},
		{"Rich", WithTooltipProps("tip-disabled", TooltipProps{Content: Text("Changes are not saved"), Arrow: true}, ButtonProps{Label: "Save", Disabled: true}), nil},
		{"CallerAttrs", WithTooltip("tip-disabled", "Hint", ButtonProps{
			Label:    "Save",
			Disabled: true,
			Attrs:    templ.Attributes{"aria-describedby": "help", "data-test": "1"},
		}), []string{`aria-describedby="help tip-disabled"`, `data-test="1"`}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := renderComponent(t, tt.comp)

			want := []string{
				`data-ui-anchor-disabled="true"`,
				`class="ui-tooltip-disabled-trigger"`,
				`tabindex="0"`,
				`aria-describedby="tip-disabled"`,
				`type="button" disabled`,
				`id="tip-disabled"`,
				`popover="hint"`,
				`role="tooltip"`,
			}
			for _, want := range append(want, tt.want...) {
				if !strings.Contains(out, want) {
					t.Errorf("output does not contain %q:\n%s", want, out)
				}
			}
			for _, no := range []string{"interestfor", "commandfor"} {
				if strings.Contains(out, no) {
					t.Errorf("disabled trigger contains %q:\n%s", no, out)
				}
			}
		})
	}
}

// WithTooltipProps renders custom content and options in one call. It sets ID
// and Trigger from its arguments, so values in tip for those fields are
// ignored; WithTooltipChildrenProps adds children.
func TestWithTooltipProps(t *testing.T) {
	tests := []struct {
		name string
		comp templ.Component
		want []string
	}{
		{"Options", WithTooltipProps("tip-rich", TooltipProps{
			ID:       "ignored",
			Trigger:  Text("ignored"),
			Text:     "fallback",
			Content:  Text("Rich hint"),
			Arrow:    true,
			Position: "inline-start",
		}, ButtonProps{Label: "Save"}), []string{
			`id="tip-rich"`,
			`role="tooltip"`,
			`interestfor="tip-rich"`,
			`ui-with-arrow`,
			`ui-anchor-pinned`,
			`--anchor-position-area: inline-start`,
			`data-ui-anchor-block="center"`,
			`data-ui-anchor-inline="inline-start"`,
			`Rich hint`,
		}},
		{"Children", WithTooltipChildrenProps("tip-rich", TooltipProps{
			Content:  Text("Rich hint"),
			Arrow:    true,
			Position: "block-end",
		}, ButtonProps{Variant: VariantOutlined}, Text("Save")), []string{
			`interestfor="tip-rich"`,
			`ui-with-arrow`,
			`--anchor-position-area: block-end`,
			`data-ui-anchor-block="block-end"`,
			`Rich hint`,
			`>Save<`,
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := renderComponent(t, tt.comp)

			for _, want := range append([]string{`popover="hint"`}, tt.want...) {
				if !strings.Contains(out, want) {
					t.Errorf("output does not contain %q:\n%s", want, out)
				}
			}
			for _, no := range []string{"fallback", "ignored"} {
				if strings.Contains(out, no) {
					t.Errorf("output contains %q:\n%s", no, out)
				}
			}
		})
	}
}

// Manual Tooltip use can mark a disabled trigger so Tooltip adds the wrapper.
func TestTooltipDisabledTriggerManual(t *testing.T) {
	trigger := Button(ButtonProps{Label: "Save", Disabled: true})
	out := renderComponent(t, Tooltip(TooltipProps{
		ID:              "tip-manual",
		Text:            "Hint",
		DisabledTrigger: true,
		Trigger:         trigger,
	}))
	for _, want := range []string{
		`data-ui-anchor-disabled="true"`,
		`class="ui-tooltip-disabled-trigger"`,
		`tabindex="0"`,
		`aria-describedby="tip-manual"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("output does not contain %q:\n%s", want, out)
		}
	}

	plain := renderComponent(t, Tooltip(TooltipProps{ID: "tip-manual", Text: "Hint", Trigger: trigger}))
	for _, no := range []string{"data-ui-anchor-disabled", "ui-tooltip-disabled-trigger", "tabindex"} {
		if strings.Contains(plain, no) {
			t.Errorf("output contains %q:\n%s", no, plain)
		}
	}
}

// Tooltip timing sets open and close delay custom properties and combines them
// with an explicit Position in one style attribute.
func TestTooltipTiming(t *testing.T) {
	tests := []struct {
		name string
		comp templ.Component
		want []string
		no   []string
	}{
		{
			name: "Helper",
			comp: WithTooltipProps("tip-timed", TooltipProps{OpenDelay: "250ms", CloseDelay: "150ms"}, ButtonProps{Label: "Save"}),
			want: []string{`style="--ui-tooltip-open-delay: 250ms; --ui-tooltip-close-delay: 150ms;"`},
		},
		{
			name: "Manual",
			comp: Tooltip(TooltipProps{
				ID:         "tip-manual",
				Text:       "Hint",
				Position:   "block-end",
				OpenDelay:  "250ms",
				CloseDelay: "150ms",
				Trigger:    Text("x"),
			}),
			want: []string{`style="--anchor-position-area: block-end; --ui-tooltip-open-delay: 250ms; --ui-tooltip-close-delay: 150ms;"`},
		},
		{
			name: "Disabled",
			comp: WithTooltipProps("tip-disabled", TooltipProps{OpenDelay: "300ms"}, ButtonProps{Label: "Save", Disabled: true}),
			want: []string{`style="--ui-tooltip-open-delay: 300ms;"`, `data-ui-anchor-disabled="true"`},
		},
		{
			name: "Empty",
			comp: Tooltip(TooltipProps{ID: "tip-plain", Text: "Hint", Trigger: Text("x")}),
			no:   []string{"style=", "--ui-tooltip-open-delay", "--ui-tooltip-close-delay"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := renderComponent(t, tt.comp)
			for _, want := range tt.want {
				if !strings.Contains(out, want) {
					t.Errorf("output does not contain %q:\n%s", want, out)
				}
			}
			if strings.Count(out, "style=") > 1 {
				t.Errorf("output has more than one style attribute:\n%s", out)
			}
			for _, no := range tt.no {
				if strings.Contains(out, no) {
					t.Errorf("output contains %q:\n%s", no, out)
				}
			}
		})
	}
}

// The CSS fallback uses plain block and inline sides for an explicit Position.
func TestAnchorFallbackPosition(t *testing.T) {
	tests := []struct {
		position string
		block    string
		inline   string
	}{
		{"block-start", "block-start", "center"},
		{"block-end", "block-end", "center"},
		{"inline-start", "center", "inline-start"},
		{"inline-end", "center", "inline-end"},
		{"top", "top", "center"},
		{"bottom", "bottom", "center"},
		{"left", "center", "left"},
		{"right", "center", "right"},
		{"center", "center", "center"},
		{"top left", "top", "left"},
		{"left top", "top", "left"},
		{"inline-start block-end", "block-end", "inline-start"},
		{"block-end inline-start", "block-end", "inline-start"},
		{"center left", "center", "left"},
		{"start", "block-start", "inline-start"},
		{"start end", "block-start", "inline-end"},
		{"self-y-end self-x-start", "block-end", "inline-start"},
		{"span-top right", "", ""},
		{"var(--pos)", "", ""},
		{"", "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.position, func(t *testing.T) {
			block, inline := anchorFallbackPosition(tt.position)
			if block != tt.block || inline != tt.inline {
				t.Errorf("anchorFallbackPosition(%q) = (%q, %q), want (%q, %q)", tt.position, block, inline, tt.block, tt.inline)
			}
		})
	}
}

// Anchor and Tooltip put the fallback sides on the wrapper, and leave them off
// when Position is empty or unsupported.
func TestAnchorFallbackAttrs(t *testing.T) {
	tests := []struct {
		name string
		comp templ.Component
		want []string
		no   []string
	}{
		{
			name: "Anchor",
			comp: Anchor(AnchorProps{Position: "inline-start", Trigger: Text("x"), Floating: Text("y")}),
			want: []string{`--anchor-position-area: inline-start`, `ui-anchor-pinned`, `data-ui-anchor-block="center"`, `data-ui-anchor-inline="inline-start"`},
		},
		{
			name: "Tooltip",
			comp: Tooltip(TooltipProps{Position: "top left", Trigger: Text("x"), Text: "y"}),
			want: []string{`--anchor-position-area: top left`, `data-ui-anchor-block="top"`, `data-ui-anchor-inline="left"`},
		},
		{
			name: "Span",
			comp: Anchor(AnchorProps{Position: "span-top right", Trigger: Text("x"), Floating: Text("y")}),
			want: []string{`--anchor-position-area: span-top right`},
			no:   []string{"data-ui-anchor-"},
		},
		{
			name: "Empty",
			comp: Anchor(AnchorProps{Trigger: Text("x"), Floating: Text("y")}),
			no:   []string{"--anchor-position-area", "data-ui-anchor-", "ui-anchor-pinned"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := renderComponent(t, tt.comp)
			for _, want := range tt.want {
				if !strings.Contains(out, want) {
					t.Errorf("output does not contain %q:\n%s", want, out)
				}
			}
			for _, no := range tt.no {
				if strings.Contains(out, no) {
					t.Errorf("output contains %q:\n%s", no, out)
				}
			}
		})
	}
}

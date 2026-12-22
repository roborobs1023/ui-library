package ui

import (
	"math"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func TestBreadcrumb(t *testing.T) {
	out := renderComponent(t, Breadcrumb(BreadcrumbProps{
		Attrs: templ.Attributes{"id": "crumbs"},
		Items: []BreadcrumbItem{
			{Label: "Home", Href: "/"},
			{Ellipsis: true},
			{Label: "Docs", Href: "/docs", Icon: Text("*")},
			{Label: "Install", Current: true, Attrs: templ.Attributes{"data-test": "crumb"}},
		},
	}))

	for _, want := range []string{
		`<nav class="ui-breadcrumb" aria-label="Breadcrumb" id="crumbs">`,
		`<ol class="ui-breadcrumb-list">`,
		`<a class="ui-breadcrumb-link" href="/">`,
		`<span>Home</span>`,
		`class="ui-breadcrumb-ellipsis"`,
		`>More<`,
		`class="ui-breadcrumb-icon" aria-hidden="true"`,
		`<a class="ui-breadcrumb-link" href="/docs">`,
		`class="ui-breadcrumb-page"`,
		`aria-current="page"`,
		`data-test="crumb"`,
		`<span>Install</span>`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("Breadcrumb output missing %q:\n%s", want, out)
		}
	}
	if got := strings.Count(out, `class="ui-breadcrumb-separator"`); got != 3 {
		t.Errorf("Breadcrumb separators = %d, want 3:\n%s", got, out)
	}

	custom := renderComponent(t, Breadcrumb(BreadcrumbProps{
		Label:     "Path",
		Separator: "›",
		Items: []BreadcrumbItem{
			{Label: "Library", Href: "/library"},
			{Label: "Buttons", Href: "/library/buttons"},
		},
	}))
	for _, want := range []string{`aria-label="Path"`, `›`, `<a class="ui-breadcrumb-link" href="/library/buttons">`} {
		if !strings.Contains(custom, want) {
			t.Errorf("custom Breadcrumb output missing %q:\n%s", want, custom)
		}
	}
	if strings.Contains(custom, `aria-current="page"`) {
		t.Errorf("last item with Href and Current false should stay a link:\n%s", custom)
	}
}

func TestPagination(t *testing.T) {
	out := renderComponent(t, Pagination(PaginationProps{
		Label: "Results pages",
		Attrs: templ.Attributes{"id": "pager"},
		Items: []PaginationItem{
			{Kind: PaginationPrevious, Href: "/items?page=1", Disabled: true},
			{Label: "1", Href: "/items?page=1"},
			{Label: "2", Current: true},
			{Kind: PaginationEllipsis},
			{Label: "5", Href: "/items?page=5", Attrs: templ.Attributes{"hx-get": "/items?page=5"}},
			{Kind: PaginationNext, Href: "/items?page=3"},
			{Label: "Apply", Attrs: templ.Attributes{"data-action": "apply"}},
		},
	}))

	for _, want := range []string{
		`<nav class="ui-pagination" aria-label="Results pages" id="pager">`,
		`<ul class="ui-pagination-list">`,
		`ui-pagination-link ui-pagination-link-disabled`,
		`aria-disabled="true"`,
		`>Previous<`,
		`<a class="ui-pagination-link" href="/items?page=1">`,
		`<span class="ui-pagination-text">1</span>`,
		`ui-pagination-link ui-pagination-link-current`,
		`aria-current="page"`,
		`<span class="ui-pagination-text">2</span>`,
		`class="ui-pagination-ellipsis"`,
		`>More pages<`,
		`href="/items?page=5"`,
		`hx-get="/items?page=5"`,
		`>Next<`,
		`<a class="ui-pagination-link" href="/items?page=3">`,
		`<button type="button" class="ui-pagination-link" data-action="apply">`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("Pagination output missing %q:\n%s", want, out)
		}
	}
	if got := strings.Count(out, "<svg"); got != 2 {
		t.Errorf("Pagination chevron count = %d, want 2:\n%s", got, out)
	}

	plain := renderComponent(t, Pagination(PaginationProps{}))
	if !strings.Contains(plain, `aria-label="Pagination"`) {
		t.Errorf("Pagination default label missing:\n%s", plain)
	}
}

func TestKbd(t *testing.T) {
	text := renderComponent(t, Kbd(KbdProps{Text: "Ctrl", Attrs: templ.Attributes{"id": "key-ctrl"}}))
	for _, want := range []string{`<kbd class="ui-kbd" id="key-ctrl">`, `Ctrl`, `</kbd>`} {
		if !strings.Contains(text, want) {
			t.Errorf("Kbd text output missing %q:\n%s", want, text)
		}
	}

	children := renderComponent(t, Kbd(KbdProps{Text: "ignored"}, Text("K")))
	if !strings.Contains(children, `>K<`) {
		t.Errorf("Kbd children did not win over Text:\n%s", children)
	}
	if strings.Contains(children, "ignored") {
		t.Errorf("Kbd rendered Text beside children:\n%s", children)
	}
}

func TestSkeleton(t *testing.T) {
	out := renderComponent(t, Skeleton(SkeletonProps{
		Attrs: templ.Attributes{"style": "inline-size: 12rem; block-size: 1rem"},
	}))
	for _, want := range []string{`class="ui-skeleton"`, `aria-hidden="true"`, `inline-size: 12rem`} {
		if !strings.Contains(out, want) {
			t.Errorf("Skeleton output missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "ui-skeleton-circle") {
		t.Errorf("plain Skeleton contains the circle class:\n%s", out)
	}

	circle := renderComponent(t, Skeleton(SkeletonProps{Circle: true}))
	if !strings.Contains(circle, `class="ui-skeleton ui-skeleton-circle"`) {
		t.Errorf("circle Skeleton missing circle class:\n%s", circle)
	}
}

func TestPopover(t *testing.T) {
	out := renderComponent(t, Popover(PopoverProps{
		ID:       "share.popover",
		Label:    "Share options",
		AlignEnd: true,
		Trigger:  Button(ButtonProps{Label: "Share", Attrs: PopoverTrigger("share.popover")}),
		Attrs:    templ.Attributes{"data-test": "pop"},
	},
		Paragraph(ParagraphProps{Text: "Share this page."}),
		Button(ButtonProps{Label: "Close", Attrs: PopoverClose("share.popover")}),
	))

	for _, want := range []string{
		`class="ui-popover-anchor ui-popover-align-end"`,
		`--ui-popover-anchor: --ui-popover-share-popover`,
		`data-test="pop"`,
		`commandfor="share.popover"`,
		`command="toggle-popover"`,
		`aria-haspopup="dialog"`,
		`aria-controls="share.popover"`,
		`aria-expanded="false"`,
		`<div class="ui-popover"`,
		`id="share.popover"`,
		`popover="auto"`,
		`role="dialog"`,
		`aria-label="Share options"`,
		`Share this page.`,
		`command="hide-popover"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("Popover output missing %q:\n%s", want, out)
		}
	}

	custom := renderComponent(t, Popover(PopoverProps{Role: "region", Trigger: Button(ButtonProps{Label: "Open"})}))
	if !strings.Contains(custom, `role="region"`) {
		t.Errorf("Popover custom role missing:\n%s", custom)
	}
	for _, no := range []string{"--ui-popover-anchor", `id="`, `aria-label=`} {
		if strings.Contains(custom, no) {
			t.Errorf("Popover without ID contains %q:\n%s", no, custom)
		}
	}
}

func TestDropdownMenu(t *testing.T) {
	out := renderComponent(t, DropdownMenu(DropdownMenuProps{
		ID:       "row-menu",
		AlignEnd: true,
		Trigger:  Button(ButtonProps{Label: "Actions", Attrs: DropdownMenuTrigger("row-menu")}),
		Attrs:    templ.Attributes{"data-menu": "row"},
		Items: []DropdownMenuItem{
			{Label: "Edit", Href: "/edit", Icon: Text("*")},
			{Label: "Duplicate", Shortcut: "Ctrl+D", Attrs: templ.Attributes{"hx-post": "/duplicate"}},
			{Separator: true},
			{Label: "Delete", Danger: true, Disabled: true},
			{Label: "Archive"},
		},
	}))

	for _, want := range []string{
		`class="ui-dropdown-anchor ui-dropdown-align-end"`,
		`--ui-dropdown-anchor: --ui-dropdown-row-menu`,
		`data-menu="row"`,
		`aria-haspopup="menu"`,
		`command="toggle-popover"`,
		`<div class="ui-dropdown-menu"`,
		`id="row-menu"`,
		`popover="auto"`,
		`role="menu"`,
		`aria-label="Menu"`,
		`<a`,
		`class="ui-dropdown-item"`,
		`href="/edit"`,
		`class="ui-dropdown-item-icon"`,
		`>Edit<`,
		`class="ui-dropdown-shortcut">Ctrl+D</kbd>`,
		`hx-post="/duplicate"`,
		`<hr class="ui-dropdown-separator" role="separator">`,
		`class="ui-dropdown-item ui-dropdown-item-disabled ui-dropdown-item-danger"`,
		`aria-disabled="true"`,
		`>Delete<`,
		`<button type="button" class="ui-dropdown-item" role="menuitem">`,
		`>Archive<`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("DropdownMenu output missing %q:\n%s", want, out)
		}
	}

	labelled := renderComponent(t, DropdownMenu(DropdownMenuProps{Label: "Row actions", Trigger: Button(ButtonProps{Label: "Open"})}))
	if !strings.Contains(labelled, `aria-label="Row actions"`) {
		t.Errorf("DropdownMenu custom label missing:\n%s", labelled)
	}
}

func TestOverlayTriggerAttrs(t *testing.T) {
	if PopoverTrigger("") != nil || DropdownMenuTrigger("") != nil || PopoverClose("") != nil {
		t.Fatal("empty id should return nil trigger attributes")
	}

	popover := renderComponent(t, Button(ButtonProps{Label: "Open", Attrs: PopoverTrigger("pop-1")}))
	for _, want := range []string{
		`commandfor="pop-1"`,
		`command="toggle-popover"`,
		`aria-haspopup="dialog"`,
		`aria-controls="pop-1"`,
		`aria-expanded="false"`,
	} {
		if !strings.Contains(popover, want) {
			t.Errorf("PopoverTrigger output missing %q:\n%s", want, popover)
		}
	}

	menu := renderComponent(t, Button(ButtonProps{Label: "Open", Attrs: DropdownMenuTrigger("menu-1")}))
	for _, want := range []string{
		`commandfor="menu-1"`,
		`command="toggle-popover"`,
		`aria-haspopup="menu"`,
		`aria-controls="menu-1"`,
		`aria-expanded="false"`,
	} {
		if !strings.Contains(menu, want) {
			t.Errorf("DropdownMenuTrigger output missing %q:\n%s", want, menu)
		}
	}

	closeAttrs := renderComponent(t, Button(ButtonProps{Label: "Close", Attrs: PopoverClose("pop-1")}))
	for _, want := range []string{`commandfor="pop-1"`, `command="hide-popover"`} {
		if !strings.Contains(closeAttrs, want) {
			t.Errorf("PopoverClose output missing %q:\n%s", want, closeAttrs)
		}
	}
}

func TestCollapsible(t *testing.T) {
	out := renderComponent(t, Collapsible(CollapsibleProps{
		Summary: "Advanced settings",
		Open:    true,
		Attrs:   templ.Attributes{"id": "advanced", "data-test": "fold"},
	}, Paragraph(ParagraphProps{Text: "Inner content"})))

	for _, want := range []string{
		`<details class="ui-collapsible" open`,
		`id="advanced"`,
		`data-test="fold"`,
		`<summary class="ui-collapsible-trigger">Advanced settings</summary>`,
		`<div class="ui-collapsible-content">`,
		`Inner content`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("Collapsible output missing %q:\n%s", want, out)
		}
	}

	closed := renderComponent(t, Collapsible(CollapsibleProps{Summary: "More"}))
	if strings.Contains(closed, `<details class="ui-collapsible" open`) {
		t.Errorf("Collapsible without Open renders open:\n%s", closed)
	}
}

func TestCombobox(t *testing.T) {
	out := renderComponent(t, Combobox(ComboboxProps{
		ID:                "framework",
		Label:             "Framework",
		Name:              "framework",
		Selected:          "go",
		Placeholder:       "Pick one",
		SearchPlaceholder: "Search frameworks",
		EmptyText:         "Nothing found.",
		Required:          true,
		Options: []ComboboxOption{
			{Value: "go", Label: "Go"},
			{Value: "templ", Label: "templ"},
			{Value: "rust", Label: "Rust", Disabled: true},
		},
		InputAttrs: templ.Attributes{"data-input": "combo"},
		Attrs:      templ.Attributes{"id": "framework-root", "data-test": "combo"},
	}))

	for _, want := range []string{
		`class="ui-combobox"`,
		`data-ui-combobox="true"`,
		`--ui-combobox-anchor: --ui-combobox-framework`,
		`id="framework-root"`,
		`data-test="combo"`,
		`type="hidden"`,
		`class="ui-combobox-value"`,
		`name="framework"`,
		`value="go"`,
		`data-input="combo"`,
		`id="framework-trigger"`,
		`commandfor="framework-panel"`,
		`command="toggle-popover"`,
		`aria-haspopup="listbox"`,
		`aria-controls="framework-listbox"`,
		`aria-expanded="false"`,
		`aria-label="Framework"`,
		`aria-required="true"`,
		`class="ui-combobox-trigger-label"`,
		`>Go<`,
		`id="framework-panel"`,
		`popover="auto"`,
		`id="framework-search"`,
		`role="combobox"`,
		`aria-label="Search Framework"`,
		`placeholder="Search frameworks"`,
		`id="framework-listbox"`,
		`role="listbox"`,
		`aria-label="Framework"`,
		`id="framework-option-0"`,
		`data-value="go"`,
		`aria-selected="true"`,
		`aria-selected="false"`,
		`id="framework-option-2"`,
		`class="ui-combobox-option ui-combobox-option-disabled"`,
		`aria-disabled="true"`,
		`Nothing found.`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("Combobox output missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, `ui-combobox-placeholder`) {
		t.Errorf("Combobox with a selected option marks the label as placeholder:\n%s", out)
	}
	if strings.Count(out, `role="option"`) != 3 {
		t.Errorf("Combobox options = %d, want 3:\n%s", strings.Count(out, `role="option"`), out)
	}

	plain := renderComponent(t, Combobox(ComboboxProps{
		Label:       "Pick a colour",
		Selected:    "missing",
		Placeholder: "Choose a colour",
		Options:     []ComboboxOption{{Value: "red", Label: "Red"}},
	}))
	for _, want := range []string{
		`class="ui-combobox-trigger-label ui-combobox-placeholder"`,
		`>Choose a colour<`,
		`aria-label="Pick a colour"`,
	} {
		if !strings.Contains(plain, want) {
			t.Errorf("Combobox placeholder output missing %q:\n%s", want, plain)
		}
	}
	if strings.Count(plain, `aria-selected="false"`) != 1 {
		t.Errorf("Combobox without a selection should not select an option:\n%s", plain)
	}

	empty := renderComponent(t, Combobox(ComboboxProps{}))
	for _, want := range []string{`aria-label="Options"`, `Search Options`, `No results.`} {
		if !strings.Contains(empty, want) {
			t.Errorf("Combobox defaults missing %q:\n%s", want, empty)
		}
	}
}

func TestScrollArea(t *testing.T) {
	out := renderComponent(t, ScrollArea(ScrollAreaProps{
		Label:      "Activity",
		Horizontal: true,
		Attrs:      templ.Attributes{"id": "activity-scroll", "style": "block-size: 8rem"},
	}, Paragraph(ParagraphProps{Text: "Scrollable content"})))

	for _, want := range []string{
		`class="ui-scroll-area ui-scroll-area-horizontal"`,
		`tabindex="0"`,
		`role="region"`,
		`aria-label="Activity"`,
		`id="activity-scroll"`,
		`style="block-size: 8rem;"`,
		`Scrollable content`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("ScrollArea output missing %q:\n%s", want, out)
		}
	}

	plain := renderComponent(t, ScrollArea(ScrollAreaProps{}))
	if !strings.Contains(plain, `class="ui-scroll-area"`) || !strings.Contains(plain, `tabindex="0"`) {
		t.Errorf("plain ScrollArea missing base class or tabindex:\n%s", plain)
	}
	for _, no := range []string{`role="region"`, `aria-label=`, `ui-scroll-area-horizontal`} {
		if strings.Contains(plain, no) {
			t.Errorf("plain ScrollArea contains %q:\n%s", no, plain)
		}
	}
}

func TestResizable(t *testing.T) {
	out := renderComponent(t, Resizable(ResizableProps{
		Attrs: templ.Attributes{"id": "split"},
		Panels: []ResizablePanel{
			{Size: 30, MinSize: 20, MaxSize: 70, Attrs: templ.Attributes{"data-panel": "one"}, Content: Text("Left")},
			{Content: Text("Right")},
		},
	}))

	for _, want := range []string{
		`class="ui-resizable"`,
		`data-ui-resizable="true"`,
		`id="split"`,
		`class="ui-resizable-panel"`,
		`data-ui-resizable-min="20"`,
		`data-ui-resizable-max="70"`,
		`--ui-resizable-size: 30`,
		`--ui-resizable-size: 70`,
		`data-panel="one"`,
		`role="separator"`,
		`aria-orientation="horizontal"`,
		`aria-valuemin="0"`,
		`aria-valuemax="100"`,
		`aria-valuenow="30"`,
		`aria-label="Resize panel 1 and 2"`,
		`tabindex="0"`,
		`data-ui-resizable-handle="0"`,
		`class="ui-resizable-handle-grip"`,
		`>Left<`,
		`>Right<`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("Resizable output missing %q:\n%s", want, out)
		}
	}
	if got := strings.Count(out, `role="separator"`); got != 1 {
		t.Errorf("Resizable handles = %d, want 1:\n%s", got, out)
	}

	vertical := renderComponent(t, Resizable(ResizableProps{
		Vertical: true,
		Panels: []ResizablePanel{
			{Size: 25},
			{Size: 50},
			{Size: 25},
		},
	}))
	for _, want := range []string{
		`class="ui-resizable ui-resizable-vertical"`,
		`aria-orientation="vertical"`,
		`aria-label="Resize panel 1 and 2"`,
		`aria-valuenow="25"`,
		`aria-label="Resize panel 2 and 3"`,
		`aria-valuenow="75"`,
		`data-ui-resizable-handle="1"`,
	} {
		if !strings.Contains(vertical, want) {
			t.Errorf("vertical Resizable output missing %q:\n%s", want, vertical)
		}
	}
	if got := strings.Count(vertical, `role="separator"`); got != 2 {
		t.Errorf("vertical Resizable handles = %d, want 2:\n%s", got, vertical)
	}

	even := renderComponent(t, Resizable(ResizableProps{Panels: []ResizablePanel{{}, {}, {}}}))
	for _, want := range []string{`aria-valuenow="33"`, `aria-valuenow="67"`} {
		if !strings.Contains(even, want) {
			t.Errorf("equal Resizable output missing %q:\n%s", want, even)
		}
	}
}

func TestResizableSizes(t *testing.T) {
	tests := []struct {
		name   string
		panels []ResizablePanel
		want   []float64
	}{
		{"empty", nil, nil},
		{"equal", []ResizablePanel{{}, {}, {}}, []float64{100.0 / 3, 100.0 / 3, 100.0 / 3}},
		{"mixed", []ResizablePanel{{Size: 30}, {}, {}}, []float64{30, 35, 35}},
		{"normalized", []ResizablePanel{{Size: 20}, {Size: 80}}, []float64{20, 80}},
		{"oversum", []ResizablePanel{{Size: 80}, {Size: 80}, {}}, []float64{100.0 / 3, 100.0 / 3, 100.0 / 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := resizableSizes(tt.panels)
			if len(got) != len(tt.want) {
				t.Fatalf("resizableSizes(%v) = %v, want %v", tt.panels, got, tt.want)
			}
			for i := range got {
				if math.Abs(got[i]-tt.want[i]) > 1e-9 {
					t.Errorf("resizableSizes(%v)[%d] = %v, want %v", tt.panels, i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestPrimitiveAnchorNames(t *testing.T) {
	if got, want := popoverAnchorStyle("share.popover"), "--ui-popover-anchor: --ui-popover-share-popover"; got != want {
		t.Errorf("popoverAnchorStyle = %q, want %q", got, want)
	}
	if got, want := dropdownAnchorStyle("row menu"), "--ui-dropdown-anchor: --ui-dropdown-row-menu"; got != want {
		t.Errorf("dropdownAnchorStyle = %q, want %q", got, want)
	}
	if popoverAnchorStyle("") != "" || dropdownAnchorStyle("") != "" {
		t.Error("empty id should not set an anchor style")
	}
	if got := breadcrumbSeparator(""); got != "/" {
		t.Errorf("breadcrumbSeparator default = %q, want /", got)
	}
	if got := paginationItemLabel(PaginationItem{Kind: PaginationPrevious}); got != "Previous" {
		t.Errorf("Previous default label = %q", got)
	}
	if got := paginationItemLabel(PaginationItem{Kind: PaginationNext}); got != "Next" {
		t.Errorf("Next default label = %q", got)
	}
}

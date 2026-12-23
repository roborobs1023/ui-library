package ui

import (
	"bytes"
	"context"
	"io/fs"
	"strings"
	"testing"
)

func renderLinks(t *testing.T, opts AssetOptions) string {
	t.Helper()
	var buf bytes.Buffer
	if err := Links(opts).Render(context.Background(), &buf); err != nil {
		t.Fatal(err)
	}
	return buf.String()
}

func TestAssetsIncludesBlocksCSS(t *testing.T) {
	data, err := fs.ReadFile(Assets(), "blocks.css")
	if err != nil {
		t.Fatalf("blocks.css is not embedded: %v", err)
	}
	if !bytes.Contains(data, []byte("@layer ui")) {
		t.Error("blocks.css must declare the ui layer")
	}
}

func TestLinksIncludesBlocksCSS(t *testing.T) {
	html := renderLinks(t, AssetOptions{})
	if !strings.Contains(html, `href="/ui/blocks.css"`) {
		t.Errorf("Links should include blocks.css:\n%s", html)
	}
	if strings.Index(html, "ui.css") > strings.Index(html, "blocks.css") {
		t.Errorf("blocks.css should load after ui.css:\n%s", html)
	}
}

func TestLinksCanOmitOrOverrideBlocksCSS(t *testing.T) {
	omitted := renderLinks(t, AssetOptions{NoBlocksCSS: true})
	if strings.Contains(omitted, "blocks.css") {
		t.Errorf("NoBlocksCSS should omit blocks.css:\n%s", omitted)
	}

	override := renderLinks(t, AssetOptions{BlocksCSSURL: "https://cdn.example/blocks.css"})
	if !strings.Contains(override, `href="https://cdn.example/blocks.css"`) {
		t.Errorf("BlocksCSSURL should override the default URL:\n%s", override)
	}
}

func TestLinksCharts(t *testing.T) {
	plain := renderLinks(t, AssetOptions{})
	if strings.Contains(plain, "chart") {
		t.Errorf("Links without Charts should skip the chart scripts:\n%s", plain)
	}

	withCharts := renderLinks(t, AssetOptions{Charts: true})
	for _, want := range []string{
		`<script src="/ui/chart.umd.min.js"></script>`,
		`<script type="module" src="/ui/chartjs.js"></script>`,
	} {
		if !strings.Contains(withCharts, want) {
			t.Errorf("Links with Charts missing %q:\n%s", want, withCharts)
		}
	}
	if strings.Index(withCharts, "chart.umd.min.js") > strings.Index(withCharts, "chartjs.js") {
		t.Errorf("chartjs.js should load after chart.umd.min.js:\n%s", withCharts)
	}

	override := renderLinks(t, AssetOptions{
		Charts:     true,
		ChartURL:   "https://cdn.example/chart.umd.min.js",
		ChartJSURL: "https://cdn.example/chartjs.js",
	})
	for _, want := range []string{
		`src="https://cdn.example/chart.umd.min.js"`,
		`src="https://cdn.example/chartjs.js"`,
	} {
		if !strings.Contains(override, want) {
			t.Errorf("chart URL override missing %q:\n%s", want, override)
		}
	}

	noJS := renderLinks(t, AssetOptions{Charts: true, NoJS: true})
	if strings.Contains(noJS, "chart") {
		t.Errorf("NoJS should omit the chart scripts:\n%s", noJS)
	}
}

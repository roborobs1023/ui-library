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

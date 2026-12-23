package blocks

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func goFences(markdown string) []string {
	var fences []string
	var current []string
	inFence := false
	for _, line := range strings.Split(markdown, "\n") {
		if !inFence {
			if strings.TrimSpace(line) == "```go" {
				inFence = true
				current = nil
			}
			continue
		}
		if strings.TrimSpace(line) == "```" {
			fences = append(fences, strings.Join(current, "\n"))
			inFence = false
			continue
		}
		current = append(current, line)
	}
	return fences
}

// TestDocsGoExamplesCompile compiles every go fence in docs/blocks.md against
// the current API. Templ snippets are wrapped in components and generated with
// the pinned templ tool, so field names and types cannot drift from the docs.
func TestDocsGoExamplesCompile(t *testing.T) {
	fences := goFences(readFile(t, filepath.Join("..", "docs", "blocks.md")))
	if len(fences) == 0 {
		t.Fatal("docs/blocks.md has no go examples")
	}

	repoRoot, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}

	var templSnippets, goSnippets []string
	var importSnippet string
	for _, fence := range fences {
		snippet := strings.TrimSpace(fence)
		switch {
		case snippet == "":
		case strings.HasPrefix(snippet, "@"):
			templSnippets = append(templSnippets, fence)
		case strings.HasPrefix(snippet, "import "):
			importSnippet = snippet
		default:
			goSnippets = append(goSnippets, snippet)
		}
	}

	dir := t.TempDir()
	var templFile strings.Builder
	templFile.WriteString("package docscheck\n\nimport (\n\tui \"github.com/roborobs1023/ui-library\"\n\tblocks \"github.com/roborobs1023/ui-library/blocks\"\n)\n\n")
	for n, snippet := range templSnippets {
		templFile.WriteString("templ docsExample" + strconv.Itoa(n+1) + "() {\n")
		templFile.WriteString(snippet)
		templFile.WriteString("\n}\n\n")
	}
	writeTestFile(t, filepath.Join(dir, "examples.templ"), templFile.String())

	repoMod := readFile(t, filepath.Join(repoRoot, "go.mod"))
	modLines := strings.Split(repoMod, "\n")
	for n, line := range modLines {
		if strings.HasPrefix(line, "module ") {
			modLines[n] = "module docscheck"
			break
		}
	}
	mod := strings.Join(modLines, "\n") + "\nrequire github.com/roborobs1023/ui-library v0.0.0\nreplace github.com/roborobs1023/ui-library => " + strconv.Quote(filepath.ToSlash(repoRoot)) + "\n"
	writeTestFile(t, filepath.Join(dir, "go.mod"), mod)
	writeTestFile(t, filepath.Join(dir, "go.sum"), readFile(t, filepath.Join(repoRoot, "go.sum")))

	cmd := exec.Command("go", "tool", "templ", "generate", "-f", "examples.templ", "-stdout")
	cmd.Dir = dir
	generated, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("templ generate failed for docs examples: %v\n%s", err, generated)
	}
	writeTestFile(t, filepath.Join(dir, "examples_templ.go"), string(generated))

	var scaffold strings.Builder
	scaffold.WriteString(`package docscheck

import (
	"net/http"
	"net/url"

	"github.com/a-h/templ"
	ui "github.com/roborobs1023/ui-library"
	blocks "github.com/roborobs1023/ui-library/blocks"
)

func customSidebar() templ.Component {
	return ui.Text("Sidebar")
}

var (
	columns   = []blocks.DataColumn{{Key: "name", Label: "Name"}}
	rows      = []blocks.DataRow{{ID: "1"}}
	row       = blocks.DataRow{ID: "1"}
	i         int
	resources = []blocks.ResourceItem{{ID: "1", Name: "One"}}
	r         = &http.Request{URL: &url.URL{}}
)
`)
	for n, snippet := range goSnippets {
		scaffold.WriteString("\nfunc docsGoExample" + strconv.Itoa(n+1) + "() {\n" + snippet + "\n}\n")
	}
	writeTestFile(t, filepath.Join(dir, "scaffold.go"), scaffold.String())
	if importSnippet != "" {
		writeTestFile(t, filepath.Join(dir, "imports.go"), "package docscheck\n\n"+importSnippet+"\n\nvar _ = blocks.Chart\n")
	}

	build := exec.Command("go", "build", "./...")
	build.Dir = dir
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("docs examples do not compile: %v\n%s", err, output)
	}
}

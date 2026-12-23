package blocks

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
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

// Go struct literal fields that appear as one-line fragments in the README.
// An anonymous struct with an any field accepts any literal value, so the
// fragment keeps its exact text and only the field name must match.
var exampleFieldFragment = regexp.MustCompile(`^([A-Z][A-Za-z0-9_]*):`)

type docsExampleSet struct {
	// markdown is the documentation file, relative to the repository root.
	markdown string
	// scaffold holds extra package-level Go code used by the examples.
	scaffold string
	// templImports adds imports to the generated templ file.
	templImports []string
	// programs compiles fences that start with "package" as separate programs.
	programs bool
}

// TestDocsGoExamplesCompile compiles every go fence in docs/blocks.md against
// the current API. Templ snippets are wrapped in components and generated with
// the pinned templ tool, so field names and types cannot drift from the docs.
func TestDocsGoExamplesCompile(t *testing.T) {
	compileDocsExamples(t, docsExampleSet{
		markdown: filepath.Join("..", "docs", "blocks.md"),
		scaffold: `func customSidebar() templ.Component {
	return ui.Text("Sidebar")
}

var (
	columns   = []blocks.DataColumn{{Key: "name", Label: "Name"}}
	rows      = []blocks.DataRow{{ID: "1"}}
	row       = blocks.DataRow{ID: "1"}
	i         int
	resources = []blocks.ResourceItem{{ID: "1", Name: "One"}}
)`,
	})
}

// TestReadmeGoExamplesCompile compiles every go fence in README.md. Full
// programs build as their own packages, templ snippets generate with the pinned
// templ tool, field fragments build inside an anonymous struct, and other
// snippets build as Go functions or expressions.
func TestReadmeGoExamplesCompile(t *testing.T) {
	compileDocsExamples(t, docsExampleSet{
		markdown: filepath.Join("..", "README.md"),
		programs: true,
		scaffold: `func cardActions() []templ.Component { return []templ.Component{ui.Text("Actions")} }
func saveHint() templ.Component { return ui.Text("Hint") }
func activityList() templ.Component { return ui.Text("Activity") }
func xclick(expr string) templ.Attributes {
	return templ.Attributes{"@click": expr}
}

var v = "Ada"`,
	})
}

func compileDocsExamples(t *testing.T, set docsExampleSet) {
	t.Helper()
	fences := goFences(readFile(t, set.markdown))
	if len(fences) == 0 {
		t.Fatalf("%s has no go examples", set.markdown)
	}

	repoRoot, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}

	var templSnippets, goSnippets, programs []string
	var importSnippet string
	for _, fence := range fences {
		snippet := strings.TrimSpace(fence)
		switch {
		case snippet == "":
		case set.programs && strings.HasPrefix(snippet, "package "):
			programs = append(programs, snippet+"\n")
		case strings.HasPrefix(snippet, "@"), strings.HasPrefix(snippet, "<"):
			templSnippets = append(templSnippets, fence)
		case strings.HasPrefix(snippet, "import "):
			importSnippet = snippet
		case exampleFieldFragment.MatchString(snippet):
			field := exampleFieldFragment.FindStringSubmatch(snippet)[1]
			fragment := "var _ = struct{ " + field + " any }{\n" + snippet
			if !strings.HasSuffix(snippet, ",") {
				fragment += ","
			}
			goSnippets = append(goSnippets, fragment+"\n}")
		case isExampleExpression(snippet):
			goSnippets = append(goSnippets, "var _ = "+snippet)
		default:
			goSnippets = append(goSnippets, snippet)
		}
	}

	dir := t.TempDir()
	usesBlocks := false
	for _, snippet := range templSnippets {
		if strings.Contains(snippet, "blocks.") {
			usesBlocks = true
			break
		}
	}
	var templFile strings.Builder
	templFile.WriteString("package docscheck\n\nimport (\n\tui \"github.com/roborobs1023/ui-library\"\n")
	if usesBlocks {
		templFile.WriteString("\tblocks \"github.com/roborobs1023/ui-library/blocks\"\n")
	}
	for _, imp := range set.templImports {
		templFile.WriteString("\t" + imp + "\n")
	}
	templFile.WriteString(")\n\n")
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
		t.Fatalf("templ generate failed for docs examples in %s: %v\n%s", set.markdown, err, generated)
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

var r = &http.Request{URL: &url.URL{}}

var _ = blocks.Chart
`)
	if set.scaffold != "" {
		scaffold.WriteString("\n" + set.scaffold + "\n")
	}
	for n, snippet := range goSnippets {
		scaffold.WriteString("\nfunc docsGoExample" + strconv.Itoa(n+1) + "() {\n" + snippet + "\n}\n")
	}
	writeTestFile(t, filepath.Join(dir, "scaffold.go"), scaffold.String())
	if importSnippet != "" {
		writeTestFile(t, filepath.Join(dir, "imports.go"), "package docscheck\n\n"+importSnippet+"\n\nvar _ = blocks.Chart\n")
	}
	for n, program := range programs {
		programDir := filepath.Join(dir, "program"+strconv.Itoa(n+1))
		if err := os.MkdirAll(programDir, 0o700); err != nil {
			t.Fatal(err)
		}
		writeTestFile(t, filepath.Join(programDir, "main.go"), program)
	}

	build := exec.Command("go", "build", "./...")
	build.Dir = dir
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("docs examples in %s do not compile: %v\n%s", set.markdown, err, output)
	}
}

// isExampleExpression reports whether a snippet is one expression that is not
// a valid Go statement, such as a composite literal shown on its own.
func isExampleExpression(snippet string) bool {
	if strings.Contains(snippet, "\n") || strings.Contains(snippet, "=") {
		return false
	}
	return strings.Contains(snippet, "{") && strings.HasSuffix(snippet, "}")
}

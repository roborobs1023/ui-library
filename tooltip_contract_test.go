package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// TestWithTooltipDocs catches tooltip docs drift with four cheap checks. Each
// props struct is named once in the attrs.go contract and once in the README
// table; both agree on its status and its Attrs field; each element that
// receives Attrs in the generated code is named in both places.
func TestWithTooltipDocs(t *testing.T) {
	props := readProps(t)
	gen := readGeneratedAttrsTags(t, props)
	doc := fileLines(t, "attrs.go", "// WithTooltip adds", "func WithTooltip", func(line string) bool {
		return strings.HasPrefix(line, "//\tSupported") || strings.HasPrefix(line, "//\tExcluded")
	})
	rows := fileLines(t, "README.md", "| Props | `Attrs` on root", "## ", func(line string) bool {
		return strings.HasPrefix(line, "| `")
	})

	names := make([]string, 0, len(props))
	for name := range props {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		word := regexp.MustCompile(`\b` + name + `\b`)
		docLine, err := oneLine(doc, word.MatchString)
		if err != nil {
			t.Errorf("attrs.go: %s: %v", name, err)
			continue
		}
		row, err := oneLine(rows, func(line string) bool { return strings.Contains(line, "`"+name+"`") })
		if err != nil {
			t.Errorf("README.md: %v", err)
			continue
		}
		cells := strings.Split(row, "|")
		if len(cells) < 5 {
			t.Errorf("README.md: %s row has %d cells", name, len(cells)-2)
			continue
		}

		if got, want := docStatus(docLine), wantStatus(name); got != want {
			t.Errorf("attrs.go: %s is %q, want %q", name, got, want)
		}
		if got, want := readmeStatus(cells[4]), wantStatus(name); got != want {
			t.Errorf("README.md: %s is %q, want %q", name, got, want)
		}
		if got, want := !strings.Contains(docLine, "no Attrs"), props[name]; got != want {
			t.Errorf("attrs.go: %s documents Attrs=%v, props.go says %v", name, got, want)
		}
		if got, want := !strings.HasPrefix(strings.TrimSpace(cells[2]), "no"), props[name]; got != want {
			t.Errorf("README.md: %s documents Attrs=%v, props.go says %v", name, got, want)
		}
		if tags := gen[name]; len(tags) > 0 {
			if got := firstTag(docLine); got != tags[0] {
				t.Errorf("attrs.go: %s root is <%s>, generated code says <%s>", name, got, tags[0])
			}
			if got := firstTag(cells[3]); got != tags[0] {
				t.Errorf("README.md: %s root is <%s>, generated code says <%s>", name, got, tags[0])
			}
		}
	}
	if !t.Failed() {
		t.Logf("%d props structs, each listed once in attrs.go and README.md, 0 disagreements", len(names))
	}
}

func wantStatus(name string) string {
	switch name {
	case "ButtonProps", "IconButtonProps":
		return "supported"
	case "ChipProps":
		return "conditional"
	}
	return "excluded"
}

func docStatus(line string) string {
	line = strings.TrimSpace(strings.TrimPrefix(line, "//"))
	switch {
	case strings.HasPrefix(line, "Supported only with"):
		return "conditional"
	case strings.HasPrefix(line, "Supported"):
		return "supported"
	}
	return "excluded"
}

func readmeStatus(cell string) string {
	cell = strings.TrimSpace(cell)
	switch {
	case strings.HasPrefix(cell, "accepted only with"):
		return "conditional"
	case strings.HasPrefix(cell, "accepted"):
		return "supported"
	}
	return "excluded"
}

// oneLine returns the only line that matches.
func oneLine(lines []string, match func(string) bool) (string, error) {
	var found string
	n := 0
	for _, line := range lines {
		if match(line) {
			found, n = line, n+1
		}
	}
	switch n {
	case 0:
		return "", fmt.Errorf("is missing")
	case 1:
		return found, nil
	}
	return "", fmt.Errorf("is listed %d times", n)
}

var (
	propsStructRe = regexp.MustCompile(`^type (\w+) struct \{`)
	propsAttrsRe  = regexp.MustCompile(`^\tAttrs\s+templ\.Attributes$`)
	genFuncRe     = regexp.MustCompile(`(?m)^func \w+\(\w+ (\w+)`)
	genAttrsRe    = regexp.MustCompile(`RenderAttributes\([^)]*"([a-z0-9]+)", p\.Attrs\)`)
	tagRe         = regexp.MustCompile(`<([a-z0-9]+)>`)
)

// firstTag returns the first element named in text, or "" for none.
func firstTag(text string) string {
	if m := tagRe.FindStringSubmatch(text); m != nil {
		return m[1]
	}
	return ""
}

// readProps returns every props struct and whether it has an Attrs field.
func readProps(t *testing.T) map[string]bool {
	t.Helper()
	data, err := os.ReadFile("props.go")
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]bool{}
	current := ""
	for _, line := range strings.Split(string(data), "\n") {
		if m := propsStructRe.FindStringSubmatch(line); m != nil {
			current = m[1]
			out[current] = false
			continue
		}
		if strings.HasPrefix(line, "}") {
			current = ""
			continue
		}
		if current != "" && propsAttrsRe.MatchString(line) {
			out[current] = true
		}
	}
	return out
}

// readGeneratedAttrsTags maps a props struct to the elements that receive its
// Attrs in the committed generated code.
func readGeneratedAttrsTags(t *testing.T, props map[string]bool) map[string][]string {
	t.Helper()
	files, err := filepath.Glob("*_templ.go")
	if err != nil || len(files) == 0 {
		t.Fatalf("generated files: %v", err)
	}
	set := map[string]map[string]bool{}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		text := string(data)
		funcs := genFuncRe.FindAllStringSubmatchIndex(text, -1)
		for i, m := range funcs {
			name := text[m[2]:m[3]]
			if !props[name] {
				continue
			}
			end := len(text)
			if i+1 < len(funcs) {
				end = funcs[i+1][0]
			}
			for _, am := range genAttrsRe.FindAllStringSubmatch(text[m[0]:end], -1) {
				if set[name] == nil {
					set[name] = map[string]bool{}
				}
				set[name][am[1]] = true
			}
		}
	}
	out := map[string][]string{}
	for name, tags := range set {
		for tag := range tags {
			out[name] = append(out[name], tag)
		}
		sort.Strings(out[name])
	}
	return out
}

// fileLines returns the lines that keep between start and stop, excluding both.
func fileLines(t *testing.T, file, start, stop string, keep func(string) bool) []string {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	in := false
	for _, line := range strings.Split(string(data), "\n") {
		if !in {
			if strings.HasPrefix(line, start) {
				in = true
			}
			continue
		}
		if strings.HasPrefix(line, stop) {
			break
		}
		if keep(line) {
			out = append(out, line)
		}
	}
	if len(out) == 0 {
		t.Fatalf("%s: no contract lines between %q and %q", file, start, stop)
	}
	return out
}

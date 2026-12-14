package main

import (
	"github.com/a-h/templ"
	ui "github.com/roborobs1023/ui-library"
)

// idAttr is used where an attribute expression cannot be spread-held, e.g. on
// an element that also has a spread that templ evaluates only in code.
func idAttr(id string) templ.Attributes {
	return templ.Attributes{"id": id}
}

func tableRows() [][]templ.Component {
	return [][]templ.Component{
		{ui.Text("Ada Lovelace"), ui.Text("36"), ui.Text("London")},
		{ui.Text("Grace Hopper"), ui.Text("85"), ui.Text("New York")},
		{ui.Text("Katherine Johnson"), ui.Text("101"), ui.Text("White Sulphur Springs")},
	}
}

// xclick returns an Alpine event handler. templ treats on*/hx-on* as script
// attributes and replaces string values inside a templ.Attributes spread with
// a failed-sanitization comment, so a ComponentScript is required. Note that
// templ does not emit the <script> block for a ComponentScript held in a
// spread, so only JSFuncCall is usable there: it calls a function that must be
// defined by your page or by a loaded script. Script templates declared in
// .templ files are only emitted for constant on* attributes.
func xclick(fn templ.ComponentScript) templ.Attributes {
	return templ.Attributes{"@click": fn}
}

func dialogActions(id string) []templ.Component {
	return []templ.Component{
		ui.Button(ui.ButtonProps{Label: "Cancel", Attrs: ui.DialogClose(id)}),
		ui.Button(ui.ButtonProps{
			Label:   "Delete",
			Variant: ui.VariantFilled,
			Color:   ui.ColorCritical,
			Attrs:   ui.DialogClose(id),
		}),
	}
}

func drawerActions(id string) []templ.Component {
	return []templ.Component{
		ui.Button(ui.ButtonProps{Label: "Close", Variant: ui.VariantOutlined, Attrs: ui.DialogClose(id)}),
		ui.Button(ui.ButtonProps{Label: "Apply filters", Variant: ui.VariantFilled, Color: ui.ColorPrimary, Attrs: ui.DialogClose(id)}),
	}
}

func cardActions() []templ.Component {
	return []templ.Component{
		ui.Button(ui.ButtonProps{Label: "Share", Variant: ui.VariantOutlined}),
		ui.Button(ui.ButtonProps{Label: "Learn more", Variant: ui.VariantFilled}),
	}
}

func accordionActions() []templ.Component {
	return []templ.Component{
		ui.Button(ui.ButtonProps{Label: "Dismiss", Variant: ui.VariantTonal, Size: ui.SizeSmall}),
	}
}

func selectOptions() []ui.SelectOption {
	return []ui.SelectOption{
		{Value: "go", Label: "Go"},
		{Value: "templ", Label: "templ"},
		{Value: "css", Label: "Open Props UI"},
		{Value: "htmx", Label: "htmx 4", Disabled: true},
	}
}

func tabItems() []ui.TabItem {
	return []ui.TabItem{
		{Label: "templ", Content: ui.CodeBlock(`templ Page(title string) {
  @ui.Card(ui.CardProps{Title: title}) {
    @ui.Button(ui.ButtonProps{Label: "Save"})
  }
}`)},
		{Label: "htmx", Content: ui.Paragraph(ui.ParagraphProps{
			Text: "Attributes set in Attrs are rendered last, so hx-* wins over a component default.",
		})},
		{Label: "Alpine", Content: ui.Paragraph(ui.ParagraphProps{
			Text: "x-data, @click and :class pass through the same Attrs field.",
		})},
	}
}

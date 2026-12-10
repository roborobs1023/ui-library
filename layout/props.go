package layout

import (
	"github.com/a-h/templ"
)

type BaseProps struct {
	Title string
	HeadProps
}

type HeadProps struct {
	Scripts         []templ.ComponentScript
	IncludeHTMX     bool
	LocalHTMXPath   string
	IncludeAlpineJS bool
	LocalAlpinePath string
	BlockAllBots    *bool

	Metadata      []MetadataProps
	Description   string
	AppStyleSheet string
	AppJavascript string
}

type HeadOptFunc func(*HeadProps)

type MetadataProps struct {
	Charset   string
	Name      string
	Content   string
	Property  string
	Httpequiv HttpEquiv
}

type HttpEquiv string

const (
	HTTPREFRESH HttpEquiv = "refresh"
)

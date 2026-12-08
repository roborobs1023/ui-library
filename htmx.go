package ui

import (
	"strconv"
	"strings"

	"github.com/a-h/templ"
)

// DefaultHTMXURL is the htmx 4 build used by HTMX when no URL is given.
const DefaultHTMXURL = "https://cdn.jsdelivr.net/npm/htmx.org@4.0.0/dist/htmx.min.js"

// Swap is an htmx swap style. The value is written to hx-swap unchanged.
//
// SwapInnerMorph and SwapOuterMorph need htmx 4. TextContent, Delete, Before,
// After, Prepend and Append are the htmx 4 names; the older spellings
// (beforebegin, afterend, afterbegin, beforeend) still work in htmx 4 but are
// not emitted by this library.
type Swap string

const (
	SwapInnerHTML   Swap = "innerHTML"
	SwapOuterHTML   Swap = "outerHTML"
	SwapInnerMorph  Swap = "innerMorph"
	SwapOuterMorph  Swap = "outerMorph"
	SwapTextContent Swap = "textContent"
	SwapDelete      Swap = "delete"
	SwapNone        Swap = "none"
	SwapBefore      Swap = "before"
	SwapAfter       Swap = "after"
	SwapPrepend     Swap = "prepend"
	SwapAppend      Swap = "append"
)

// HX builds htmx request attributes for a component's Attrs field. The zero
// value is usable and renders no attributes:
//
//	Attrs: ui.HXPost("/save").Target("#panel").Swap(ui.SwapInnerMorph).Attrs()
//
// The builder methods are value receivers: each returns a new HX, so chained
// expressions can be shared safely.
type HX struct {
	kv      map[string]string
	inherit bool
}

// HXGet issues a GET request.
func HXGet(url string) HX { return HX{kv: map[string]string{"hx-get": url}} }

// HXPost issues a POST request.
func HXPost(url string) HX { return HX{kv: map[string]string{"hx-post": url}} }

// HXPut issues a PUT request.
func HXPut(url string) HX { return HX{kv: map[string]string{"hx-put": url}} }

// HXPatch issues a PATCH request.
func HXPatch(url string) HX { return HX{kv: map[string]string{"hx-patch": url}} }

// HXDelete issues a DELETE request. In htmx 4 hx-delete does not include the
// enclosing form's fields; add Include("closest form") when you need them.
func HXDelete(url string) HX { return HX{kv: map[string]string{"hx-delete": url}} }

// HXAction sets hx-action, the htmx 4 attribute that keeps a native form
// action as its progressive-enhancement fallback. Pair it with Method.
func HXAction(url string) HX { return HX{kv: map[string]string{"hx-action": url}} }

func (h HX) set(key, value string) HX {
	kv := make(map[string]string, len(h.kv)+1)
	for k, v := range h.kv {
		kv[k] = v
	}
	if value == "" {
		delete(kv, key)
	} else {
		kv[key] = value
	}
	return HX{kv: kv, inherit: h.inherit}
}

// Target sets hx-target.
func (h HX) Target(selector string) HX { return h.set("hx-target", selector) }

// Swap sets hx-swap.
func (h HX) Swap(style Swap) HX { return h.set("hx-swap", string(style)) }

// Trigger sets hx-trigger.
func (h HX) Trigger(spec string) HX { return h.set("hx-trigger", spec) }

// Select sets hx-select.
func (h HX) Select(selector string) HX { return h.set("hx-select", selector) }

// Include sets hx-include.
func (h HX) Include(selector string) HX { return h.set("hx-include", selector) }

// Indicator sets hx-indicator.
func (h HX) Indicator(selector string) HX { return h.set("hx-indicator", selector) }

// Confirm sets hx-confirm.
func (h HX) Confirm(message string) HX { return h.set("hx-confirm", message) }

// Method sets hx-method, which overrides the native method for hx-action.
func (h HX) Method(method string) HX { return h.set("hx-method", method) }

// Vals sets hx-vals. Values that start with "js:" are evaluated by htmx;
// never build them from untrusted input.
func (h HX) Vals(json string) HX { return h.set("hx-vals", json) }

// PushURL sets hx-push-url to "true" or "false".
func (h HX) PushURL(push bool) HX { return h.set("hx-push-url", strconv.FormatBool(push)) }

// ReplaceURL sets hx-replace-url to "true" or "false".
func (h HX) ReplaceURL(replace bool) HX {
	return h.set("hx-replace-url", strconv.FormatBool(replace))
}

// Status sets hx-status:<code>, htmx 4's per-status swap configuration, for
// example Status(422, "swap:innerHTML target:#errors"). Codes may also be
// patterns such as "5xx".
func (h HX) Status(code string, spec string) HX {
	return h.set("hx-status:"+code, spec)
}

// Inherit emits every attribute except hx-status with the :inherited
// modifier, which is how htmx 4 shares behaviour with descendants. htmx 2
// inherited implicitly; htmx 4 does not.
func (h HX) Inherit() HX {
	return HX{kv: h.kv, inherit: true}
}

// Attrs returns the htmx attributes, or nil when none were set.
func (h HX) Attrs() templ.Attributes {
	if len(h.kv) == 0 {
		return nil
	}
	out := make(templ.Attributes, len(h.kv))
	for k, v := range h.kv {
		if h.inherit && !strings.HasPrefix(k, "hx-status:") {
			k += ":inherited"
		}
		out[k] = v
	}
	return out
}

// HXStatus returns an hx-status:<code> attribute on its own.
func HXStatus(code string, spec string) templ.Attributes {
	return templ.Attributes{"hx-status:" + code: spec}
}

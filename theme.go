package ui

import "net/http"

// ThemeCookieName is the cookie ThemeToggle writes and ThemeFromCookie reads.
// It matches the key used by the component's inline script.
const ThemeCookieName = "ui-theme"

// Theme values returned by ThemeFromCookie and accepted by ThemeClass.
const (
	ThemeDark  = "dark"
	ThemeLight = "light"
)

// ThemeFromCookie returns the theme stored in ThemeCookieName, or "" when the
// request carries no such cookie or an unknown value.
//
// Read it on the server so the first paint already has the right theme: pass
// the result to ThemeClass and put that class on <html>, which is where OPUI
// reads --color-scheme.
//
//	@ui.Document(ui.DocumentProps{
//		HTMLAttrs: templ.Attributes{"class": ui.ThemeClass(ui.ThemeFromCookie(r))},
//	})
//
// With no cookie the class is empty and OPUI follows the OS preference through
// color-scheme: light dark, so the page is themed without JavaScript.
func ThemeFromCookie(r *http.Request) string {
	if r == nil {
		return ""
	}
	cookie, err := r.Cookie(ThemeCookieName)
	if err != nil {
		return ""
	}
	if cookie.Value == ThemeDark || cookie.Value == ThemeLight {
		return cookie.Value
	}
	return ""
}

// ThemeClass maps a theme to OPUI's class on <html>: "ui-dark" or "ui-light".
// Any other value returns "", which leaves OPUI following the OS preference.
func ThemeClass(theme string) string {
	switch theme {
	case ThemeDark:
		return "ui-dark"
	case ThemeLight:
		return "ui-light"
	}
	return ""
}

func themeToggleLabel(p ThemeToggleProps) string {
	if p.Label != "" {
		return p.Label
	}
	return "Dark mode"
}

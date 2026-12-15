package render

import (
	"strings"
	"text/template"
	"unicode"
	"unicode/utf8"
)

var Funcs = template.FuncMap{
	"upper": strings.ToUpper,
	"lower": strings.ToLower,
	"capitalize": func(s string) string {
		if s == "" {
			return ""
		}
		r, size := utf8.DecodeRuneInString(s)
		return string(unicode.ToUpper(r)) + strings.ToLower(s[size:])
	},
	"truncate": func(limit int, s string) string {
		if limit <= 0 {
			return ""
		}
		runes := []rune(s)
		if len(runes) <= limit {
			return s
		}
		return string(runes[:limit]) + "..."
	},
}

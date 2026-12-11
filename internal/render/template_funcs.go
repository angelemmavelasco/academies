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
}

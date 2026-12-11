package render

import (
	"embed"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"strings"
)

// map of strings which contains needed data to pass to the template and reder it
type Context map[string]any

type Engine struct {
	fsys  fs.FS
	pages map[string]*template.Template
}

func New(fsys fs.FS, funcs template.FuncMap) (*Engine, error) {
	// isolated cop for each content and layout to avoid overwritting
	base := template.New("base").Funcs(funcs)

	//gather file paths together for parent folders
	shredPatterns := []string{"layouts/*.html", "layouts/*/*.html", "partials/*.html", "partials/*/*.html"}

	//generate list of paths
	for _, pattern := range shredPatterns {
		matches, err := fs.Glob(fsys, pattern)
		if err != nil {
			return nil, err
		}

		if len(matches) > 0 {
			if _, err := base.ParseFS(fsys, matches...); err != nil {
				return nil, fmt.Errorf("error while parsing %s: %w", pattern, err)
			}
		}
	}

	//clone and isolate define clauses
	pages := make(map[string]*template.Template)

	err := fs.WalkDir(fsys, "pages", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".html") {
			return err
		}

		clone, err := base.Clone()
		if err != nil {
			return err
		}

		if _, err := clone.ParseFS(fsys, path); err != nil {
			return fmt.Errorf("error parseando página %s: %w", path, err)
		}

		key := strings.TrimPrefix(path, "pages/")
		pages[key] = clone
		return nil
	})

	if err != nil {
		return nil, err
	}

	return &Engine{fsys: fsys, pages: pages}, nil

}


Render takes te response writer and request in order to pass context and data to a given template name
func (e *Engine) Render(w http.ResponseWriter, r *http.Request, template string, ctx Context) {
	tmpl, ok := e.pages[template]
	if !ok {
		http.Error(w, "template does not exist at given directory: "+template, http.StatusInternalServerError)
		return
	}

	data := e.withRequestContext(r, ctx)

	//render on buffer to avoid corrupted responses if something went wroong on the html
	var buf bytes.Buffer
	if err := tmpl.ExecuteTemplate(&buf, "base", data); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = buf.WriteTo(w)

}



// withRequestContext handles global variables and context which are passed in any response no matter whats the template to render
func (e *Engine) withRequestContext(r *http.Request, ctx context.Context) Context {
	merged := make(Context, len(ctx)+2)
	for k, v := range ctx {
		merged[k] = v
	}

	merged["CurrentPath"] = r.URL.Path
	if user := r.Context().Value("user"); user != nil {
		merged["user"] = user
	}

	return merged
}

//go:embed *
var files embed.FS

// group of parsed files
var (
	IndexTmpl = parse("index.html")
)

// implements gloabl functions into templates
var funcs map[string]any = template.FuncMap{
	"uppercase": func(v string) string {
		return strings.ToUpper(v)
	},
}

func parse(file string) *template.Template {
	return template.Must(template.New("layout.html").Funcs(funcs).ParseFS(files, "layout.html", file))
}

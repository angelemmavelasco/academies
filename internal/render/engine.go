package render

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"maps"
	"net/http"
	"strings"

	"github.com/angelemmavelasco/academies/internal/config"
)

// map of strings which contains needed data to pass to the template and reder it
type Context map[string]any

type Engine struct {
	fsys  fs.FS
	pages map[string]*template.Template
	brand *config.Brandconfig
}


// New 
func New(fsys fs.FS, funcs template.FuncMap, brand *config.Brandconfig) (*Engine, error) {
	// isolated copy for each content and layout to avoid overwriting
	base := template.New("base").Funcs(funcs)

	sharedDirs := []string{"layouts", "partials"}
	var sharedFiles []string

	for _, dir := range sharedDirs {
		err := fs.WalkDir(fsys, dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() && strings.HasSuffix(path, ".html") {
				sharedFiles = append(sharedFiles, path)
			}
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("error walking %s: %w", dir, err)
		}
	}

	if len(sharedFiles) > 0 {
		if _, err := base.ParseFS(fsys, sharedFiles...); err != nil {
			return nil, fmt.Errorf("error parsing shared templates: %w", err)
		}
	}

	// clone and isolate define clauses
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
			return fmt.Errorf("error parsing page %s: %w", path, err)
		}

		key := strings.TrimPrefix(path, "pages/")
		pages[key] = clone
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &Engine{fsys: fsys, pages: pages, brand: brand}, nil
}



// Render takes te response writer and request in order to pass context and data to a given template name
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
func (e *Engine) withRequestContext(r *http.Request, ctx Context) Context {
	merged := make(Context, len(ctx)+3)
	
	// for k, v := range ctx {
	// 	merged[k] = v
	// }

	maps.Copy(merged, ctx)


	merged["Brand"] = e.brand
	merged["CurrentPath"] = r.URL.Path
	if user := r.Context().Value("user"); user != nil {
		merged["User"] = user
	}

	return merged
}
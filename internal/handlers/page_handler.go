package handlers

import (
	"net/http"

	"github.com/angelemmavelasco/academies/internal/render"
)

var (
	landingPageTmpl = "index.html"
)

type PageHandler struct {
	render *render.Engine
}

func NewPageHandler(renderEngine *render.Engine) *PageHandler {
	return &PageHandler{render: renderEngine}
}

// LandingPage shows the home page for new / current users
func (ph *PageHandler) LandingPage(w http.ResponseWriter, r *http.Request) {
	ph.render.Render(w, r, landingPageTmpl, render.Context{
		"Title": "Hola hola hola",
		"Actions": map[string]any{
			"Inicio":                         "/home",
			"VetBlog":                        "/home",
			"Alimento ideal para mi mascota": "/home",
			"Cursos y certificaciones":       "/home",
			"Preguntas":                      "/home",
		},
	})
}

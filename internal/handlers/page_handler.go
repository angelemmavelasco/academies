package handlers

import (
	"net/http"

	"github.com/angelemmavelasco/academies/internal/dtos"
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
		"Title":   "Hola hola hola",
		"Actions": []dtos.NavActions{
			{Label: "Academies", URL: "/home"},
			{Label: "Organizaciones", URL: "/home"},
			{Label: "Registrarse", URL: "/home"},
			{Label: "Iniciar sesión", URL: "/home"},
		},
	})
}

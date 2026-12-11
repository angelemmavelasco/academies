package handlers



import (
	"net/http"
	"datall3/internal/render"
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


func (ph *PageHandler) LandingPage(w http.ResponseWriter, r *http.Request) {
	ph.render.Render(w, r, landingPageTmpl, render.Context{
		"Title": "Hola hola hola",
	})
}
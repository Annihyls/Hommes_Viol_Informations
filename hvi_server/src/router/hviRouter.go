package hvi_router

import (
	"hvi_server/controllers"
	"hvi_server/middleware"
	"net/http"
	"strings"
)

type HVIRouter struct {
	mux *http.ServeMux
}

func CreateHVIRouter() HVIRouter {
	return HVIRouter{
		mux: http.NewServeMux(),
	}
}

func (router HVIRouter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	middleware.HTTPMethodOverride(router.mux).ServeHTTP(w, r)
}

func (router HVIRouter) Get(uri string, handlerfunc func(w http.ResponseWriter, r *http.Request)) {
	var sb strings.Builder
	sb.WriteString("GET ")
	sb.WriteString(uri)
	router.mux.HandleFunc(sb.String(), handlerfunc)
}

func (router HVIRouter) Post(uri string, handlerfunc func(w http.ResponseWriter, r *http.Request)) {
	var sb strings.Builder
	sb.WriteString("POST ")
	sb.WriteString(uri)
	router.mux.HandleFunc(sb.String(), handlerfunc)
}

func (router HVIRouter) Put(uri string, handlerfunc func(w http.ResponseWriter, r *http.Request)) {
	var sb strings.Builder
	sb.WriteString("PUT ")
	sb.WriteString(uri)
	router.mux.HandleFunc(sb.String(), handlerfunc)
}

func (router HVIRouter) Patch(uri string, handlerfunc func(w http.ResponseWriter, r *http.Request)) {
	var sb strings.Builder
	sb.WriteString("PATCH ")
	sb.WriteString(uri)
	router.mux.HandleFunc(sb.String(), handlerfunc)
}

func (router HVIRouter) Delete(uri string, handlerfunc func(w http.ResponseWriter, r *http.Request)) {
	var sb strings.Builder
	sb.WriteString("DELETE ")
	sb.WriteString(uri)
	router.mux.HandleFunc(sb.String(), handlerfunc)
}

func Init(routable Routable, cm controllers.Manager) {
	routable.Get("/", cm.GetHomeController().GetPage())
	routable.Get("/login", cm.GetLoginController().GetPage())
	routable.Post("/login", cm.GetLoginController().Authenticate())
	routable.Get("/person", cm.GetPersonController().GetPage())

	/*
	   ---------------- Only for tests -------------------------
	*/
	routable.Put("/person", cm.GetPersonController().Put())
	routable.Patch("/person", cm.GetPersonController().Patch())
	routable.Delete("/person", cm.GetPersonController().Delete())
	/*
	   ---------------------------------------------------------
	*/

	routable.Get("/css/", cm.GetStaticController().GetCSSFile())
	routable.Get("/favicon.png", cm.GetStaticController().GetFavicon())
}

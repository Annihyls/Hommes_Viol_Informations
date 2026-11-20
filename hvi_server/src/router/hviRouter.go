package hvi_router

import (
	"hvi_server/controllers"
	"hvi_server/serverconfig"
	"net/http"
	"strings"
)

type Router struct {
	handler http.Handler
	mux     *http.ServeMux
}

func NewRouter() *Router {
	return &Router{
		mux: http.NewServeMux(),
	}
}

func (router *Router) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	router.mux.ServeHTTP(w, r)
}

func (router *Router) Get(uri string, handlerfunc func(w http.ResponseWriter, r *http.Request)) {
	var sb strings.Builder
	sb.WriteString("GET ")
	sb.WriteString(uri)
	router.mux.HandleFunc(sb.String(), handlerfunc)
}

func (router *Router) Post(uri string, handlerfunc func(w http.ResponseWriter, r *http.Request)) {
	var sb strings.Builder
	sb.WriteString("POST ")
	sb.WriteString(uri)
	router.mux.HandleFunc(sb.String(), handlerfunc)
}

func (router *Router) Put(uri string, handlerfunc func(w http.ResponseWriter, r *http.Request)) {
	var sb strings.Builder
	sb.WriteString("PUT ")
	sb.WriteString(uri)
	router.mux.HandleFunc(sb.String(), handlerfunc)
}

func (router *Router) Patch(uri string, handlerfunc func(w http.ResponseWriter, r *http.Request)) {
	var sb strings.Builder
	sb.WriteString("PATCH ")
	sb.WriteString(uri)
	router.mux.HandleFunc(sb.String(), handlerfunc)
}

func (router *Router) Delete(uri string, handlerfunc func(w http.ResponseWriter, r *http.Request)) {
	var sb strings.Builder
	sb.WriteString("DELETE ")
	sb.WriteString(uri)
	router.mux.HandleFunc(sb.String(), handlerfunc)
}

func Init(router *Router, confmap config.ConfMappable) {
	tmplDirPath := confmap.Get(config.TemplateDirPath)
	router.Get("/", controllers.GetHomePage(tmplDirPath))
	router.Get("/login", controllers.GetLoginPage(tmplDirPath))

	staticDirPath := confmap.Get(config.StaticDirPath)
	router.Get("/css/", controllers.GetCSSFile(staticDirPath))
	router.Get("/favicon.png", controllers.GetFavicon(staticDirPath))
}

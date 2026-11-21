package hvi_router

import (
	"hvi_server/controllers"
	"hvi_server/serverconfig"
	"hvi_server/services"
	"net/http"
	"strings"
)

type HVIRouter struct {
	mux *http.ServeMux
}

func NewHVIRouter() *HVIRouter {
	return &HVIRouter{
		mux: http.NewServeMux(),
	}
}

func (router *HVIRouter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	router.mux.ServeHTTP(w, r)
}

func (router *HVIRouter) Get(uri string, handlerfunc func(w http.ResponseWriter, r *http.Request)) {
	var sb strings.Builder
	sb.WriteString("GET ")
	sb.WriteString(uri)
	router.mux.HandleFunc(sb.String(), handlerfunc)
}

func (router *HVIRouter) Post(uri string, handlerfunc func(w http.ResponseWriter, r *http.Request)) {
	var sb strings.Builder
	sb.WriteString("POST ")
	sb.WriteString(uri)
	router.mux.HandleFunc(sb.String(), handlerfunc)
}

func (router *HVIRouter) Put(uri string, handlerfunc func(w http.ResponseWriter, r *http.Request)) {
	var sb strings.Builder
	sb.WriteString("PUT ")
	sb.WriteString(uri)
	router.mux.HandleFunc(sb.String(), handlerfunc)
}

func (router *HVIRouter) Patch(uri string, handlerfunc func(w http.ResponseWriter, r *http.Request)) {
	var sb strings.Builder
	sb.WriteString("PATCH ")
	sb.WriteString(uri)
	router.mux.HandleFunc(sb.String(), handlerfunc)
}

func (router *HVIRouter) Delete(uri string, handlerfunc func(w http.ResponseWriter, r *http.Request)) {
	var sb strings.Builder
	sb.WriteString("DELETE ")
	sb.WriteString(uri)
	router.mux.HandleFunc(sb.String(), handlerfunc)
}

func Init(routable Routable, confmap config.ConfMappable, serviceManager services.Manager) {
	tmplDirPath := confmap.Get(config.TemplateDirPath)
	routable.Get("/", controllers.GetHomePage(tmplDirPath))
	routable.Get("/login", controllers.GetLoginPage(tmplDirPath))
	routable.Post("/login", controllers.Authenticate(serviceManager.GetAuthService()))
	routable.Get("/person", controllers.GetPersonPage(tmplDirPath, serviceManager.GetPersonService()))

	staticDirPath := confmap.Get(config.StaticDirPath)
	routable.Get("/css/", controllers.GetCSSFile(staticDirPath))
	routable.Get("/favicon.png", controllers.GetFavicon(staticDirPath))
}

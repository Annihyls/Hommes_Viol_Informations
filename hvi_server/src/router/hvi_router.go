package hvi_router

import (
	"hvi_server/controllers"
	"hvi_server/middleware"
	"hvi_server/security"
	"net/http"
	"strings"
)

type HVIRouter struct {
	mux            *http.ServeMux
	tokenGenerator security.TokenGenerable
}

func CreateHVIRouter(cm controllers.Manager, tokenGenerator security.TokenGenerable) HVIRouter {
	hviRouter := HVIRouter{
		mux:            http.NewServeMux(),
		tokenGenerator: tokenGenerator,
	}
	hviRouter.Get("/{$}", cm.GetHomeController().GetPage())
	hviRouter.Get("/", cm.GetStaticController().Get404Page())
	hviRouter.Get("/login", cm.GetAuthController().GetLoginPage())
	hviRouter.Post("/login", cm.GetAuthController().Authenticate(tokenGenerator))
	hviRouter.Post("/logout", cm.GetAuthController().Logout())
	hviRouter.Get("/account", cm.GetAccountController().GetProfilePage())
	hviRouter.Get("/create-account", cm.GetAccountController().GetAccountCreationPage())
	hviRouter.Post("/account", cm.GetAccountController().CreateAccount())

	/*
	   ---------------- Only for tests -------------------------
	*/
	hviRouter.Put("/account", cm.GetAccountController().Put())
	hviRouter.Patch("/account", cm.GetAccountController().Patch())
	hviRouter.Delete("/account", cm.GetAccountController().Delete())
	/*
	   ---------------------------------------------------------
	*/

	hviRouter.Get("/css/", cm.GetStaticController().GetCSSFile())
	hviRouter.Get("/favicon", cm.GetStaticController().GetFavicon())
	hviRouter.Get("/logo/{color}", cm.GetStaticController().GetLogo())
	return hviRouter
}

func (router HVIRouter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	handler := middleware.TokenIntrospecter(
		middleware.HTTPMethodOverride(router.mux),
		router.tokenGenerator,
	)
	handler.ServeHTTP(w, r)
}

func (router HVIRouter) Get(uri string, handlerfunc func(response http.ResponseWriter, request *http.Request)) {
	var sb strings.Builder
	sb.WriteString("GET ")
	sb.WriteString(uri)
	router.mux.HandleFunc(sb.String(), handlerfunc)
}

func (router HVIRouter) Post(uri string, handlerfunc func(response http.ResponseWriter, request *http.Request)) {
	var sb strings.Builder
	sb.WriteString("POST ")
	sb.WriteString(uri)
	router.mux.HandleFunc(sb.String(), handlerfunc)
}

func (router HVIRouter) Put(uri string, handlerfunc func(response http.ResponseWriter, request *http.Request)) {
	var sb strings.Builder
	sb.WriteString("PUT ")
	sb.WriteString(uri)
	router.mux.HandleFunc(sb.String(), handlerfunc)
}

func (router HVIRouter) Patch(uri string, handlerfunc func(response http.ResponseWriter, request *http.Request)) {
	var sb strings.Builder
	sb.WriteString("PATCH ")
	sb.WriteString(uri)
	router.mux.HandleFunc(sb.String(), handlerfunc)
}

func (router HVIRouter) Delete(uri string, handlerfunc func(response http.ResponseWriter, request *http.Request)) {
	var sb strings.Builder
	sb.WriteString("DELETE ")
	sb.WriteString(uri)
	router.mux.HandleFunc(sb.String(), handlerfunc)
}

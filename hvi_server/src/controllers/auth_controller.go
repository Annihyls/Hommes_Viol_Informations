package controllers

import (
	"bytes"
	"errors"
	"hvi_server/httputils"
	"hvi_server/models"
	"hvi_server/security"
	"hvi_server/services"
	"hvi_server/utils/logger"
	"io/fs"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
)

const maxAgeAuth int = 24 * 60 * 60

type Auth struct {
	tmplFS        fs.FS
	layoutPath    string
	headerPath    string
	loginPagePath string
	authService   services.Auth
}

func createAuthController(tmplFS fs.FS, layoutPath string, headerPath string, authService services.Auth) Auth {
	return Auth{
		tmplFS:        tmplFS,
		layoutPath:    layoutPath,
		headerPath:    headerPath,
		loginPagePath: filepath.Join("login", "login.html"),
		authService:   authService,
	}
}

func (ac Auth) getPaths() (fs.FS, []string) {
	paths := []string{
		ac.layoutPath,
		ac.headerPath,
		ac.loginPagePath,
	}
	return ac.tmplFS, paths
}

type ErrorDisplay struct {
	AuthFailed bool
}

func (ac Auth) GetLoginPage() func(response http.ResponseWriter, request *http.Request) {
	return func(response http.ResponseWriter, request *http.Request) {
		personFromToken := getPersonFromToken(request)
		var htmlPage HTMLPage
		if personFromToken != nil {
			htmlPage.HeaderData.IsLogged = true
		}
		htmlPage.ContentData = ErrorDisplay{
			AuthFailed: false,
		}
		cookie, err := request.Cookie(string(httputils.LoginAuthFail))
		if err == nil && cookie.Value == "fail" {
			htmlPage.ContentData = ErrorDisplay{
				AuthFailed: true,
			}
			headerDeleteCookie(response, cookie)
		}
		var buf bytes.Buffer
		errTmplRender := htmlPage.Render(&buf, ac)
		if errTmplRender != nil {
			logger.Error("on get login page: %v", errTmplRender)
			http.Error(response, internalErrMsg, http.StatusInternalServerError)
			return
		}

		datas := buf.Bytes()
		etag := httputils.CreateEtag(datas)

		if etag.EqualsTo(headerGetEtag(request)) {
			response.WriteHeader(http.StatusNotModified)
			return
		}
		headerWriteEtag(response, etag)
		headerWriteContentType(response, HTML)
		headerWriteCacheControl(response, HTML)
		_, _ = response.Write(datas)
	}
}

func (ac Auth) Logout() func(response http.ResponseWriter, request *http.Request) {
	return func(response http.ResponseWriter, request *http.Request) {
		cookie, err := request.Cookie(string(httputils.AuthCookieName))
		if err == nil {
			headerDeleteCookie(response, cookie)
		}
		http.Redirect(response, request, "/", http.StatusSeeOther)
	}
}

func forgeAndSetAuthTokenCookie(response http.ResponseWriter, tokenGenerator security.TokenGenerable, person *models.Person) error {
	token, errForge := tokenGenerator.Forge(person, maxAgeAuth)
	if errForge != nil {
		return errForge
	}
	authCookie := httputils.CreateAuthorizationCookie(token, maxAgeAuth)
	headerSetCookie(response, authCookie)
	return nil
}

func getValidURI(raw string) string {
	fallback := "/"
	if raw == "" ||
		raw[0] != '/' ||
		strings.HasPrefix(raw, "//") ||
		strings.HasPrefix(raw, "/\\") ||
		strings.ContainsAny(raw, "\\\t\r\n") {
		return fallback
	}
	rawParsed, err := url.Parse(raw)
	if err != nil ||
		rawParsed.Scheme != "" ||
		rawParsed.Host != "" ||
		rawParsed.User != nil {
		return fallback
	}
	return rawParsed.RequestURI()
}

func getNextURI(response http.ResponseWriter, request *http.Request) string {
	followCookie, errCookie := request.Cookie(string(httputils.LinkBeforeAskLogin))
	if errCookie != nil || followCookie == nil {
		return "/"
	}
	nextURI := getValidURI(followCookie.Value)
	headerDeleteCookie(response, followCookie)
	return nextURI
}

func (ac Auth) Authenticate(tokenGenerator security.TokenGenerable) func(response http.ResponseWriter, request *http.Request) {
	return func(response http.ResponseWriter, request *http.Request) {
		email := request.FormValue("email")
		password := security.NewSecureString(request.FormValue("password"))
		person, errAuth := ac.authService.Authenticate(email, password)
		if person == nil || errors.Is(errAuth, &services.ErrDatasNotFound{}) {
			flashCookie := httputils.CreateFlashCookie(httputils.LoginAuthFail, "fail")
			headerSetCookie(response, flashCookie)
			http.Redirect(response, request, "/login", http.StatusSeeOther)
			return
		}
		if errAuth != nil {
			logger.Error("autentificate: %v", errAuth)
			http.Error(response, internalErrMsg, http.StatusInternalServerError)
			return
		}

		errForge := forgeAndSetAuthTokenCookie(response, tokenGenerator, person)
		if errForge != nil {
			logger.Error("authentificate: %v", errForge)
			http.Error(response, internalErrMsg, http.StatusInternalServerError)
			return
		}
		nextURI := getNextURI(response, request)
		http.Redirect(response, request, nextURI, http.StatusSeeOther)
	}
}

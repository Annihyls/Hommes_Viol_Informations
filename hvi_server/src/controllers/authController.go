package controllers

import (
	"bytes"
	"errors"
	"html/template"
	"hvi_server/httputils"
	"hvi_server/security"
	"hvi_server/services"
	"hvi_server/utils/logger"
	"net/http"
	"path/filepath"
)

const maxAgeAuth int = 24 * 60 * 60

type Auth struct {
	layoutPath      string
	mainContentPath string
	authService     services.Auth
}

func createAuthController(layoutPath string, tmplDirPath string, authService services.Auth) Auth {
	return Auth{
		layoutPath:      layoutPath,
		mainContentPath: filepath.Join(tmplDirPath, "login", "login.html"),
		authService:     authService,
	}
}

func (ac Auth) GetLoginPage() func(response http.ResponseWriter, request *http.Request) {
	return func(response http.ResponseWriter, request *http.Request) {
		tmpl, errParse := template.ParseFiles(ac.layoutPath, ac.mainContentPath)
		if errParse != nil {
			logger.Error("on get login page: %v", errParse)
			http.Error(response, internalErrMsg, http.StatusInternalServerError)
			return
		}

		var toto struct {
			AuthFailed bool
		}
		toto.AuthFailed = false

		cookie, err := request.Cookie(string(httputils.LoginAuthFail))
		if err == nil && cookie.Value == "fail" {
			toto.AuthFailed = true
			headerDeleteCookie(response, cookie)
		}

		var buf bytes.Buffer
		errTmplExec := tmpl.Execute(&buf, toto)
		if errTmplExec != nil {
			logger.Error("on get login page: %v", errTmplExec)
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
		token, errForge := tokenGenerator.Forge(person, maxAgeAuth)
		if errForge != nil {
			logger.Error("authentificate: %v", errForge)
			http.Error(response, internalErrMsg, http.StatusInternalServerError)
			return
		}
		cookie := httputils.CreateAuthorizationCookie(token, maxAgeAuth)
		headerSetCookie(response, cookie)
		http.Redirect(response, request, "/", http.StatusSeeOther)
	}
}

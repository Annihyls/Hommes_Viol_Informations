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

type Login struct {
	layoutPath      string
	mainContentPath string
	authService     services.Auth
}

func createLoginController(layoutPath string, tmplDirPath string, authService services.Auth) Login {
	return Login{
		layoutPath:      layoutPath,
		mainContentPath: filepath.Join(tmplDirPath, "login", "login.html"),
		authService:     authService,
	}
}

func (lc Login) GetPage() func(response http.ResponseWriter, request *http.Request) {
	return func(response http.ResponseWriter, request *http.Request) {
		tmpl, errParse := template.ParseFiles(lc.layoutPath, lc.mainContentPath)
		if errParse != nil {
			logger.Error("on get login page: %v", errParse)
			http.Error(response, internalErrMsg, http.StatusInternalServerError)
			return
		}

		var buf bytes.Buffer
		errTmplExec := tmpl.Execute(&buf, nil)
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

func (lc Login) Authenticate(tokenGenerator security.TokenGenerable) func(response http.ResponseWriter, request *http.Request) {
	return func(response http.ResponseWriter, request *http.Request) {
		email := request.FormValue("email")
		password := security.NewSecureString(request.FormValue("password"))
		person, errAuth := lc.authService.Authenticate(email, password)
		if person == nil || errors.Is(errAuth, &services.ErrDatasNotFound{}) {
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

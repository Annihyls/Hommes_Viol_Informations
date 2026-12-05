package controllers

import (
	"bytes"
	"errors"
	"html/template"
	"hvi_server/security"
	"hvi_server/services"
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

func (lc Login) GetPage() func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles(lc.layoutPath, lc.mainContentPath)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		var buf bytes.Buffer
		err = tmpl.Execute(&buf, nil)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		datas := buf.Bytes()
		etag := CalculateEtag(datas)

		if r.Header.Get("If-None-Match") == etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		headerWriteEtag(w, etag)
		headerWriteContentType(w, HTML)
		headerWriteCacheControl(w, HTML)
		_, _ = w.Write(datas)
	}
}

func (lc Login) Authenticate(tokenGenerator security.TokenGenerable) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		email := r.FormValue("email")
		password := security.NewSecureString(r.FormValue("password"))
		person, errAuth := lc.authService.Authenticate(email, password)
		if errAuth != nil {
			http.Error(w, errAuth.Error(), http.StatusInternalServerError)
			return
		}
		if person == nil || errors.Is(errAuth, &services.ErrDatasNotFound{}) {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		token, errForge := tokenGenerator.Forge(person, maxAgeAuth)
		if errForge != nil {
			http.Error(w, errForge.Error(), http.StatusInternalServerError)
		}
		setCookie(w, token, maxAgeAuth)
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

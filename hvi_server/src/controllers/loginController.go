package controllers

import (
	"bytes"
	"html/template"
	"hvi_server/security"
	"hvi_server/services"
	"net/http"
	"path/filepath"
)

func GetLoginPage(tmplDirPath string) func(w http.ResponseWriter, r *http.Request) {
	tmplLoginPath := filepath.Join(tmplDirPath, "login.html")
	return func(w http.ResponseWriter, r *http.Request) {
		tmpl := template.Must(template.ParseFiles(tmplLoginPath))
		var buf bytes.Buffer
		err := tmpl.Execute(&buf, nil)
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
		writeEtagInHeader(w, etag, HTML)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(datas)
	}
}

func Authenticate(authService services.Auth) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		email := r.FormValue("email")
		password := security.CreateSecureString(r.FormValue("password"))
		exists, errAuth := authService.Authenticate(email, &password)
		if errAuth != nil {
			http.Error(w, errAuth.Error(), http.StatusInternalServerError)
			return
		}
		if exists {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	}
}

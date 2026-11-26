package controllers

import (
	"bytes"
	"html/template"
	"hvi_server/security"
	"hvi_server/services"
	"net/http"
	"path/filepath"
)

const maxAgeAuth int = 24 * 60 * 60

type Login struct {
	tmplDirPath string
	authService services.Auth
}

func createLoginController(tmplDirPath string, authService services.Auth) Login {
	return Login{
		tmplDirPath: tmplDirPath,
		authService: authService,
	}
}

func (lc Login) GetPage() func(w http.ResponseWriter, r *http.Request) {
	tmplLoginPath := filepath.Join(lc.tmplDirPath, "login.html")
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

func (lc Login) Authenticate() func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		email := r.FormValue("email")
		password := security.NewSecureString(r.FormValue("password"))
		person, errAuth := lc.authService.Authenticate(email, password)
		if errAuth != nil {
			http.Error(w, errAuth.Error(), http.StatusInternalServerError)
			return
		}
		if person != nil {
			/* TODO: change way to do cookies */
			tg := security.CreateTokenGenerator()
			http.SetCookie(w, &http.Cookie{
				Name:     "authorization",
				Value:    "Bearer " + tg.Forge(person, maxAgeAuth),
				Path:     "/",
				MaxAge:   maxAgeAuth,
				HttpOnly: true,
				Secure:   true,
				SameSite: http.SameSiteStrictMode,
			})
			/* TODO  */
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	}
}

package controllers

import (
	"bytes"
	"html/template"
	"hvi_server/security"
	"net/http"
	"path/filepath"
	"strings"
)

type Home struct {
	tmplDirPath string
}

func createHomeController(tmplDirPath string) Home {
	return Home{
		tmplDirPath: tmplDirPath,
	}
}

func (hc Home) GetPage() func(w http.ResponseWriter, r *http.Request) {
	tmplHomePage := filepath.Join(hc.tmplDirPath, "home.html")
	return func(w http.ResponseWriter, r *http.Request) {

		/* TODO: resolution authenticate in middleware */
		var titi struct{ Print bool }
		cookies, err := r.Cookie("authorization")
		if err == nil {
			token, found := strings.CutPrefix(cookies.Value, "Bearer ")
			if found {
				tg := security.CreateTokenGenerator()
				_, errIntrospect := tg.Introspect(token)
				if errIntrospect == nil {
					titi.Print = true
				}
			}
		}
		/* End authenticate test */
		tmpl := template.Must(template.ParseFiles(tmplHomePage))
		var buf bytes.Buffer
		err = tmpl.Execute(&buf, titi)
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

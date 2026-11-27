package controllers

import (
	"bytes"
	"html/template"
	"hvi_server/middleware"
	"hvi_server/models"
	"net/http"
	"path/filepath"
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
		var titi struct {
			Print bool
			Name  string
		}
		person, ok := r.Context().Value(middleware.Person).(*models.Person)
		if ok && person != nil {
			titi.Print = true
			titi.Name = person.Name
		}
		tmpl := template.Must(template.ParseFiles(tmplHomePage))
		var buf bytes.Buffer
		err := tmpl.Execute(&buf, titi)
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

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
	layoutPath      string
	mainContentPath string
}

type PersonDisplay struct {
	Print bool
	Name  string
}

func createHomeController(layoutPath string, tmplDirPath string) Home {
	return Home{
		layoutPath:      layoutPath,
		mainContentPath: filepath.Join(tmplDirPath, "home", "home.html"),
	}
}

func (hc Home) GetPage() func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		var pd PersonDisplay
		person, ok := r.Context().Value(middleware.Person).(*models.Person)
		if ok && person != nil {
			pd.Print = true
			pd.Name = person.Name
		}
		tmpl, err := template.ParseFiles(hc.layoutPath, hc.mainContentPath)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		var buf bytes.Buffer
		err = tmpl.Execute(&buf, pd)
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

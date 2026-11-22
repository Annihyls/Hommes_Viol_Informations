package controllers

import (
	"bytes"
	"html/template"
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
		tmpl := template.Must(template.ParseFiles(tmplHomePage))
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

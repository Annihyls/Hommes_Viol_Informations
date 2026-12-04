package controllers

import (
	"html/template"
	"net/http"
	"os"
	"path/filepath"
)

type Static struct {
	layoutPath    string
	tmplDirPath   string
	staticDirPath string
}

func createStaticController(layoutPath string, tmplDirPath string, staticDirPath string) Static {
	return Static{
		layoutPath:    layoutPath,
		tmplDirPath:   tmplDirPath,
		staticDirPath: staticDirPath,
	}
}

func (sc Static) GetCSSFile() func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		cssFilePath := filepath.Join(sc.staticDirPath, filepath.Clean(r.URL.Path))
		datas, err := os.ReadFile(cssFilePath)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		etag := CalculateEtag(datas)

		if r.Header.Get("If-None-Match") == etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		writeEtagInHeader(w, etag, CSS)
		writeContentTypeHeader(w, CSS)
		http.ServeFile(w, r, cssFilePath)
	}
}

func (sc Static) GetFavicon() func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		iconFilePath := filepath.Join(sc.staticDirPath, "favicon.png")
		datas, err := os.ReadFile(iconFilePath)
		if err != nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}

		etag := CalculateEtag(datas)

		if r.Header.Get("If-None-Match") == etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		writeEtagInHeader(w, etag, Image)
		writeContentTypeHeader(w, Image)
		http.ServeFile(w, r, iconFilePath)
	}
}

func (sc Static) Get404Page() func(w http.ResponseWriter, r *http.Request) {
	page404 := filepath.Join(sc.tmplDirPath, "404.html")
	return func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles(sc.layoutPath, page404)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNotFound)
		err = tmpl.Execute(w, nil)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
}

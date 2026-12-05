package controllers

import (
	"html/template"
	"net/http"
	"os"
	"path/filepath"
)

type Static struct {
	staticDirPath string
}

func createStaticController(staticDirPath string) Static {
	return Static{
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
		headerWriteEtag(w, etag)
		headerWriteContentType(w, CSS)
		headerWriteCacheControl(w, CSS)
		_, _ = w.Write(datas)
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
		headerWriteEtag(w, etag)
		headerWriteContentType(w, Image)
		headerWriteCacheControl(w, Image)
		_, _ = w.Write(datas)
	}
}

func (sc Static) Get404Page() func(w http.ResponseWriter, r *http.Request) {
	page404 := filepath.Join(sc.staticDirPath, "html", "404.html")
	return func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles(page404)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		headerWriteCacheControl(w, StaticHTML)
		w.WriteHeader(http.StatusNotFound)
		err = tmpl.Execute(w, nil)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
}

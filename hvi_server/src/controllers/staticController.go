package controllers

import (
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
		writeEtagInHeader(w, etag, CSS)
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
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
		w.Header().Set("Content-Type", "image/png")
		http.ServeFile(w, r, iconFilePath)
	}
}

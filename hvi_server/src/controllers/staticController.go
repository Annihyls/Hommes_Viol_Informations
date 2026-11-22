package controllers

import (
	"net/http"
	"os"
	"path/filepath"
)

func GetCSSFile(staticDirPath string) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		cssFilePath := filepath.Join(staticDirPath, filepath.Clean(r.URL.Path))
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

func GetFavicon(staticDirPath string) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		iconFilePath := filepath.Join(staticDirPath, "favicon.png")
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

package controllers

import (
	"bytes"
	"html/template"
	"hvi_server/utils/logger"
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
	page404Path := filepath.Join(sc.staticDirPath, "html", "404.html")
	tmpl, err := template.ParseFiles(page404Path)
	if err != nil {
		logger.Fatal("fail to parse [%s], is the file exists ? %v", page404Path, err)
	}
	return func(w http.ResponseWriter, r *http.Request) {
		var buf bytes.Buffer
		errTmplExec := tmpl.Execute(&buf, nil)
		if errTmplExec != nil {
			logger.Error("%v", errTmplExec)
			http.Error(w, internalErrMsg, http.StatusInternalServerError)
			return
		}
		headerWriteCacheControl(w, StaticHTML)
		w.WriteHeader(http.StatusNotFound)
		_, _ = buf.WriteTo(w)
	}
}

package controllers

import (
	"bytes"
	"html/template"
	"hvi_server/httputils"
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

func (sc Static) GetCSSFile() func(response http.ResponseWriter, request *http.Request) {
	return func(response http.ResponseWriter, request *http.Request) {
		cssFilePath := filepath.Join(sc.staticDirPath, filepath.Clean(request.URL.Path))
		datas, err := os.ReadFile(cssFilePath)
		if err != nil {
			response.WriteHeader(http.StatusNotFound)
			return
		}

		etag := httputils.CreateEtag(datas)

		if etag.EqualsTo(headerGetEtag(request)) {
			response.WriteHeader(http.StatusNotModified)
			return
		}
		headerWriteEtag(response, etag)
		headerWriteContentType(response, CSS)
		headerWriteCacheControl(response, CSS)
		_, _ = response.Write(datas)
	}
}

func (sc Static) GetFavicon() func(response http.ResponseWriter, request *http.Request) {
	return func(response http.ResponseWriter, request *http.Request) {
		iconFilePath := filepath.Join(sc.staticDirPath, "favicon.png")
		datas, err := os.ReadFile(iconFilePath)
		if err != nil {
			response.WriteHeader(http.StatusNotFound)
			return
		}
		/*
		   No need to set etag, because favicon is cached
		   with a specific mecanism for most of browser.
		*/
		headerWriteContentType(response, Favicon)
		headerWriteCacheControl(response, Favicon)
		_, _ = response.Write(datas)
	}
}

func (sc Static) Get404Page() func(response http.ResponseWriter, request *http.Request) {
	page404Path := filepath.Join(sc.staticDirPath, "html", "404.html")
	tmpl, err := template.ParseFiles(page404Path)
	if err != nil {
		logger.Fatal("fail to parse [%s], is the file exists ? %v", page404Path, err)
	}
	return func(response http.ResponseWriter, r *http.Request) {
		var buf bytes.Buffer
		errTmplExec := tmpl.Execute(&buf, nil)
		if errTmplExec != nil {
			logger.Error("on get 404 page: %v", errTmplExec)
			http.Error(response, internalErrMsg, http.StatusInternalServerError)
			return
		}
		headerWriteCacheControl(response, StaticHTML)
		response.WriteHeader(http.StatusNotFound)
		_, _ = buf.WriteTo(response)
	}
}

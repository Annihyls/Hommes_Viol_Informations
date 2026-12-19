package controllers

import (
	"bytes"
	"html/template"
	"hvi_server/httputils"
	"hvi_server/utils/logger"
	"io/fs"
	"net/http"
	"path/filepath"
	"strings"
)

type Static struct {
	staticFS   fs.FS
	err404Page string
}

func createStaticController(staticFS fs.FS) Static {
	return Static{
		staticFS:   staticFS,
		err404Page: filepath.Join("html", "404.html"),
	}
}

func (sc Static) GetCSSFile() func(response http.ResponseWriter, request *http.Request) {
	return func(response http.ResponseWriter, request *http.Request) {
		// fs.ReadFile need relative paths, so we suppress the "/" at start
		filePath := strings.TrimPrefix(filepath.Clean(request.URL.Path), "/")
		datas, err := fs.ReadFile(sc.staticFS, filePath)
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
		datas, err := fs.ReadFile(sc.staticFS, "favicon.png")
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

func (sc Static) GetLogo() func(response http.ResponseWriter, request *http.Request) {
	return func(response http.ResponseWriter, request *http.Request) {
		logoRequested := strings.TrimPrefix(filepath.Clean(request.URL.Path), "/logo/")
		filePath := filepath.Join("images", "logo1.png")
		if logoRequested == "white" {
			filePath = filepath.Join("images", "logo2.png")
		}
		datas, err := fs.ReadFile(sc.staticFS, filePath)
		if err != nil {
			response.WriteHeader(http.StatusNotFound)
			return
		}
		headerWriteContentType(response, Logo)
		headerWriteCacheControl(response, Logo)
		_, _ = response.Write(datas)
	}
}

func (sc Static) Get404Page() func(response http.ResponseWriter, request *http.Request) {
	tmpl, err := template.ParseFS(sc.staticFS, sc.err404Page)
	if err != nil {
		logger.Fatal("%v", err)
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

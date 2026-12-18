package controllers

import (
	"bytes"
	"html/template"
	"hvi_server/assert"
	"hvi_server/httputils"
	"hvi_server/utils/logger"
	"io/fs"
	"net/http"
	"path/filepath"
)

type Home struct {
	tmplFS              fs.FS
	layoutPath          string
	homePageContentPath string
}

type PersonDisplay struct {
	Print bool
	Name  string
}

func createHomeController(tmplFS fs.FS, layoutPath string) Home {
	assert.That(tmplFS != nil, "tmplFS must never be nil")
	return Home{
		tmplFS:              tmplFS,
		layoutPath:          layoutPath,
		homePageContentPath: filepath.Join("home", "home.html"),
	}
}

func (hc Home) GetPage() func(response http.ResponseWriter, request *http.Request) {
	return func(response http.ResponseWriter, request *http.Request) {
		var pd PersonDisplay
		personFromToken := getPersonFromToken(request)
		if personFromToken != nil {
			pd.Print = true
			pd.Name = personFromToken.Name
		}
		tmpl, errParse := template.ParseFS(hc.tmplFS, hc.layoutPath, hc.homePageContentPath)
		if errParse != nil {
			logger.Error("on get home page: %v", errParse)
			http.Error(response, internalErrMsg, http.StatusInternalServerError)
			return
		}
		var buf bytes.Buffer
		errTmplExec := tmpl.Execute(&buf, pd)
		if errTmplExec != nil {
			logger.Error("on get home page: %v", errTmplExec)
			http.Error(response, internalErrMsg, http.StatusInternalServerError)
			return
		}

		datas := buf.Bytes()
		etag := httputils.CreateEtag(datas)
		if etag.EqualsTo(headerGetEtag(request)) {
			response.WriteHeader(http.StatusNotModified)
			return
		}
		headerWriteEtag(response, etag)
		headerWriteContentType(response, HTML)
		headerWriteCacheControl(response, HTML)
		_, _ = response.Write(datas)
	}
}

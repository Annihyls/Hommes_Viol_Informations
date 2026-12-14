package controllers

import (
	"bytes"
	"html/template"
	"hvi_server/httputils"
	"hvi_server/middleware"
	"hvi_server/models"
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

func createHomeController(tmplDirFS fs.FS, layoutPath string) Home {

	return Home{
		tmplFS:              tmplDirFS,
		layoutPath:          layoutPath,
		homePageContentPath: filepath.Join("home", "home.html"),
	}
}

func (hc Home) GetPage() func(response http.ResponseWriter, request *http.Request) {
	return func(response http.ResponseWriter, request *http.Request) {
		var pd PersonDisplay
		person, ok := request.Context().Value(middleware.Person).(*models.Person)
		if ok && person != nil {
			pd.Print = true
			pd.Name = person.Name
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

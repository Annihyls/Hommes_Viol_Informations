package controllers

import (
	"bytes"
	"html/template"
	"hvi_server/httputils"
	"hvi_server/middleware"
	"hvi_server/models"
	"hvi_server/utils/logger"
	"net/http"
	"path/filepath"
)

type Home struct {
	layoutPath      string
	mainContentPath string
}

type PersonDisplay struct {
	Print bool
	Name  string
}

func createHomeController(layoutPath string, tmplDirPath string) Home {
	return Home{
		layoutPath:      layoutPath,
		mainContentPath: filepath.Join(tmplDirPath, "home", "home.html"),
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
		tmpl, errParse := template.ParseFiles(hc.layoutPath, hc.mainContentPath)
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

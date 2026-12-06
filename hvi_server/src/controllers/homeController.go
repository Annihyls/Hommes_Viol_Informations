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

func (hc Home) GetPage() func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		var pd PersonDisplay
		person, ok := r.Context().Value(middleware.Person).(*models.Person)
		if ok && person != nil {
			pd.Print = true
			pd.Name = person.Name
		}
		tmpl, errParse := template.ParseFiles(hc.layoutPath, hc.mainContentPath)
		if errParse != nil {
			logger.Error("on get home page: %v", errParse)
			http.Error(w, internalErrMsg, http.StatusInternalServerError)
			return
		}
		var buf bytes.Buffer
		errTmplExec := tmpl.Execute(&buf, pd)
		if errTmplExec != nil {
			logger.Error("on get home page: %v", errTmplExec)
			http.Error(w, internalErrMsg, http.StatusInternalServerError)
			return
		}

		datas := buf.Bytes()
		etag := httputils.CreateEtag(datas)
		if etag.EqualsTo(r.Header.Get("If-None-Match")) {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		headerWriteEtag(w, etag)
		headerWriteContentType(w, HTML)
		headerWriteCacheControl(w, HTML)
		_, _ = w.Write(datas)
	}
}

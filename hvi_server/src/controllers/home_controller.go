package controllers

import (
	"bytes"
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
	navigationPath      string
	homePageContentPath string
}

func createHomeController(tmplFS fs.FS, layoutPath string, headerPath string) Home {
	assert.That(tmplFS != nil, "tmplFS must never be nil")
	return Home{
		tmplFS:              tmplFS,
		layoutPath:          layoutPath,
		navigationPath:      headerPath,
		homePageContentPath: filepath.Join("home", "home.html"),
	}
}

type HomeHello struct {
	Print bool
	Name  string
}

func (hc Home) GetPage() func(response http.ResponseWriter, request *http.Request) {
	return func(response http.ResponseWriter, request *http.Request) {
		authInfosFromToken := getAuthInfosFromToken(request)
		var htmlPage HTMLPage
		if authInfosFromToken != nil {
			htmlPage.ContentData = HomeHello{
				Print: true,
				Name:  authInfosFromToken.Username,
			}
			htmlPage.Navigation.IsLogged = true
		}
		var buf bytes.Buffer
		errTmplRender := htmlPage.Render(
			&buf,
			hc.tmplFS,
			hc.layoutPath,
			hc.navigationPath,
			hc.homePageContentPath)
		if errTmplRender != nil {
			logger.Error("on get home page: %v", errTmplRender)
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

package controllers

import (
	"context"
	"hvi_server/httputils"
	"hvi_server/middleware"
	"hvi_server/models"
	"hvi_server/services"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
	"uuid"
)

type mockServicesPerson struct {
	personModel        models.Person
	errorGetPersonByID error
}

func (sp mockServicesPerson) GetPersonByID(id uuid.UUID) (*models.Person, error) {
	return &sp.personModel, sp.errorGetPersonByID
}

type TMPLMode int

const (
	Normal TMPLMode = iota
	WithUnknownField
	WithNoTemplateFile
)

func getTMPLFS(mode TMPLMode) fstest.MapFS {
	var tmplFS fstest.MapFS = nil
	switch mode {
	case Normal:
		tmplFS = fstest.MapFS{
			"person.html": {
				Data: []byte(`<html><body>{{ .Name }}</body></html>`),
			},
		}
	case WithUnknownField:
		tmplFS = fstest.MapFS{
			"person.html": {
				Data: []byte(`<html><body>{{ .KAPO }}</body></html>`),
			},
		}
	default:
		tmplFS = fstest.MapFS{}

	}
	return tmplFS
}

func httpRecord(pc Person, personContext *models.Person, haveEtag bool) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodGet, "/person", nil)
	if haveEtag {
		request.Header.Set("If-None-Match", "\"13357834147385232775\"")
	}
	response := httptest.NewRecorder()
	handler := http.HandlerFunc(pc.GetProfilePage())
	if personContext != nil {
		ctx := context.WithValue(request.Context(), middleware.Person, personContext)
		handler.ServeHTTP(response, request.WithContext(ctx))
		return response
	}
	handler.ServeHTTP(response, request)
	return response
}

func TestGetProfilePage(t *testing.T) {
	t.Run("must redirect and set remember cookie if not authentified", func(t *testing.T) {
		ps := mockServicesPerson{}
		pc := createPersonController(getTMPLFS(Normal), ps)

		response := httpRecord(pc, nil, false)
		result := response.Result()
		defer result.Body.Close()
		if result.StatusCode != http.StatusSeeOther {
			t.Errorf("expected status %d, got %d",
				http.StatusSeeOther, result.StatusCode)
		}
		urlRedirect := result.Header.Get("Location")
		if urlRedirect != "/login" {
			t.Errorf("expected url: {/login}, have url:{%s}", urlRedirect)
		}

		cookies := result.Cookies()
		var rememberURICookie *http.Cookie
		for _, cookie := range cookies {
			if cookie.Name == string(httputils.LinkBeforeAskLogin) {
				rememberURICookie = cookie
			}
		}
		if rememberURICookie == nil {
			t.Error("expected a rememberURI cookie, got nothing")
		}
		if rememberURICookie.Value != "/person" {
			t.Errorf("expected expected url: {/person}, have url:{%s}",
				rememberURICookie.Value)
		}
	})
	t.Run("must get an error if person does not exists in database", func(t *testing.T) {
		pm := models.Person{
			Name:  "titi",
			Email: "toto",
			ID:    uuid.New(),
		}
		ps := mockServicesPerson{personModel: pm, errorGetPersonByID: &services.ErrDatasNotFound{}}
		pc := createPersonController(getTMPLFS(Normal), ps)

		response := httpRecord(pc, &pm, false)
		result := response.Result()
		defer result.Body.Close()
		if result.StatusCode != http.StatusInternalServerError {
			t.Errorf("expected status %d, got %d",
				http.StatusInternalServerError, result.StatusCode)
		}
	})
	t.Run("must get an error if fail to read filesystem", func(t *testing.T) {
		pm := models.Person{
			Name:  "titi",
			Email: "toto",
			ID:    uuid.New(),
		}
		ps := mockServicesPerson{personModel: pm}
		pc := createPersonController(getTMPLFS(WithNoTemplateFile), ps)

		response := httpRecord(pc, &pm, false)
		result := response.Result()
		defer result.Body.Close()
		if result.StatusCode != http.StatusInternalServerError {
			t.Errorf("expected status %d, got %d",
				http.StatusInternalServerError, result.StatusCode)
		}
	})
	t.Run("must fail to execute if template contains unknown field", func(t *testing.T) {
		pm := models.Person{
			Name:  "titi",
			Email: "toto",
			ID:    uuid.New(),
		}
		ps := mockServicesPerson{personModel: pm}
		pc := createPersonController(getTMPLFS(WithUnknownField), ps)

		response := httpRecord(pc, &pm, false)
		result := response.Result()
		defer result.Body.Close()
		if result.StatusCode != http.StatusInternalServerError {
			t.Errorf("expected status %d, got %d",
				http.StatusInternalServerError, result.StatusCode)
		}
	})
	t.Run("must return seeother if correct etag defined", func(t *testing.T) {
		pm := models.Person{
			Name:  "titi",
			Email: "toto",
			ID:    uuid.New(),
		}
		ps := mockServicesPerson{personModel: pm}
		pc := createPersonController(getTMPLFS(Normal), ps)

		response := httpRecord(pc, &pm, true)
		result := response.Result()
		defer result.Body.Close()
		if result.StatusCode != http.StatusNotModified {
			t.Errorf("expected status %d, got %d",
				http.StatusNotModified, result.StatusCode)
		}
	})
	t.Run("must work fine", func(t *testing.T) {
		pm := models.Person{
			Name:  "titi",
			Email: "toto",
			ID:    uuid.New(),
		}
		ps := mockServicesPerson{personModel: pm}
		pc := createPersonController(getTMPLFS(Normal), ps)

		response := httpRecord(pc, &pm, false)
		result := response.Result()
		defer result.Body.Close()

		if result.StatusCode != http.StatusOK {
			t.Errorf("expected status %d, got %d",
				http.StatusOK, result.StatusCode)
		}

		contentType := result.Header.Get("Content-Type")
		expectedContentType := "text/html; charset=utf-8"
		if contentType != expectedContentType {
			t.Errorf("expected content-type %q, got %q",
				expectedContentType, contentType)
		}

		cacheControl := result.Header.Get("Cache-Control")
		expectedCacheControl := "private, no-cache"
		if cacheControl != expectedCacheControl {
			t.Errorf("expected cache-control %q, got %q",
				expectedCacheControl, cacheControl)
		}

		etag := result.Header.Get("ETag")
		expectedEtag := "\"13357834147385232775\""
		if etag != expectedEtag {
			t.Errorf("expected ETag %q, got %q",
				expectedEtag, etag)
		}

	})
}

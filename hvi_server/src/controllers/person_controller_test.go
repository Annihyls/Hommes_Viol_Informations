package controllers

import (
	"hvi_server/httputils"
	"hvi_server/models"
	"net/http"
	"net/http/httptest"
	"testing"
	"uuid"
)

type servicePerson struct {
	personModel        models.Person
	errorGetPersonByID error
}

func (sp servicePerson) GetPersonByID(id uuid.UUID) (*models.Person, error) {
	return &sp.personModel, sp.errorGetPersonByID
}

func httpRecord(pc Person, authCookie *http.Cookie) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodGet, "/person", nil)
	if authCookie != nil {
		request.AddCookie(authCookie)
	}
	response := httptest.NewRecorder()
	handler := http.HandlerFunc(pc.GetPage())
	handler.ServeHTTP(response, request)
	return response
}

func TestGetPage(t *testing.T) {
	t.Run("must redirect and set remember cookie", func(t *testing.T) {
		ps := servicePerson{}
		pc := createPersonController("", ps)

		response := httpRecord(pc, nil)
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
}

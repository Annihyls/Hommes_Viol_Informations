package controllers

import (
	"context"
	"hvi_server/httputils"
	"hvi_server/middleware"
	"hvi_server/models"
	"hvi_server/security"
	"hvi_server/services"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
	"uuid"
)

type mockServicesAccount struct {
	accountModel        models.Account
	errorGetAccountByID error
}

func (msp mockServicesAccount) GetAccountByID(id uuid.UUID) (*models.Account, error) {
	return &msp.accountModel, msp.errorGetAccountByID
}

func (msp mockServicesAccount) CreateAccount(account *models.Account, password *security.SecureString) error {
	return nil
}

type TMPLMode int

const (
	Normal TMPLMode = iota
	WithNoTemplateFile
)

func getTMPLFS(mode TMPLMode) fstest.MapFS {
	var tmplFS fstest.MapFS = nil
	switch mode {
	case Normal:
		tmplFS = fstest.MapFS{
			"layout.html": {
				Data: []byte(`somedatas`),
			},
			"navigation.html": {
				Data: []byte(`somedatas`),
			},
			"account/profil_page.html": {
				Data: []byte(`somedatas`),
			},
		}
	default:
		tmplFS = fstest.MapFS{}

	}
	return tmplFS
}

func httpRecord(accountController Account, accountContext *models.Account, haveEtag bool) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodGet, "/account", nil)
	if haveEtag {
		request.Header.Set("If-None-Match", "\"9302749004293980310\"")
	}
	response := httptest.NewRecorder()
	handler := http.HandlerFunc(accountController.GetProfilePage())
	if accountContext != nil {
		ctx := context.WithValue(request.Context(), middleware.Account, &security.AuthInfos{
			ID:       accountContext.ID,
			Username: accountContext.Username,
			Role:     accountContext.Role,
		})
		handler.ServeHTTP(response, request.WithContext(ctx))
		return response
	}
	handler.ServeHTTP(response, request)
	return response
}

func TestGetProfilePage(t *testing.T) {
	t.Run("must redirect and set remember cookie if not authentified", func(t *testing.T) {
		mockServiceAccount := mockServicesAccount{}
		accountController := createAccountController(getTMPLFS(Normal), "layout.html", "navigation.html", mockServiceAccount)

		response := httpRecord(accountController, nil, false)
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
		if rememberURICookie.Value != "/account" {
			t.Errorf("expected expected url: {/account}, have url:{%s}",
				rememberURICookie.Value)
		}
	})
	t.Run("must get an error if account does not exists in database", func(t *testing.T) {
		fakeAccount := models.Account{
			Username: "titi",
			Email:    "toto",
			ID:       uuid.New(),
		}
		mockServiceAccount := mockServicesAccount{accountModel: fakeAccount, errorGetAccountByID: &services.ErrDatasNotFound{}}
		accountController := createAccountController(getTMPLFS(Normal), "layout.html", "navigation.html", mockServiceAccount)

		response := httpRecord(accountController, &fakeAccount, false)
		result := response.Result()
		defer result.Body.Close()
		if result.StatusCode != http.StatusInternalServerError {
			t.Errorf("expected status %d, got %d",
				http.StatusInternalServerError, result.StatusCode)
		}
	})
	t.Run("must get an error if fail to read filesystem", func(t *testing.T) {
		fakeAccount := models.Account{
			Username: "titi",
			Email:    "toto",
			ID:       uuid.New(),
		}
		mockServiceAccount := mockServicesAccount{accountModel: fakeAccount}
		accountController := createAccountController(getTMPLFS(WithNoTemplateFile), "layout.html", "navigation.html", mockServiceAccount)

		response := httpRecord(accountController, &fakeAccount, false)
		result := response.Result()
		defer result.Body.Close()
		if result.StatusCode != http.StatusInternalServerError {
			t.Errorf("expected status %d, got %d",
				http.StatusInternalServerError, result.StatusCode)
		}
	})
	t.Run("must return seeother if correct etag defined", func(t *testing.T) {
		fakeAccount := models.Account{
			Username: "titi",
			Email:    "toto",
			ID:       uuid.New(),
		}
		mockServiceAccount := mockServicesAccount{accountModel: fakeAccount}
		accountController := createAccountController(getTMPLFS(Normal), "layout.html", "navigation.html", mockServiceAccount)

		response := httpRecord(accountController, &fakeAccount, true)
		result := response.Result()
		defer result.Body.Close()
		if result.StatusCode != http.StatusNotModified {
			t.Errorf("expected status %d, got %d",
				http.StatusNotModified, result.StatusCode)
		}
	})
	t.Run("must work fine", func(t *testing.T) {
		fakeAccount := models.Account{
			Username: "titi",
			Email:    "toto",
			ID:       uuid.New(),
		}
		mockServiceAccount := mockServicesAccount{accountModel: fakeAccount}
		accountController := createAccountController(getTMPLFS(Normal), "layout.html", "navigation.html", mockServiceAccount)

		response := httpRecord(accountController, &fakeAccount, false)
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
		expectedEtag := "\"9302749004293980310\""
		if etag != expectedEtag {
			t.Errorf("expected ETag %q, got %q",
				expectedEtag, etag)
		}

	})
}

package controllers

import (
	"bytes"
	"hvi_server/assert"
	"hvi_server/httputils"
	"hvi_server/models"
	"hvi_server/security"
	"hvi_server/services"
	"hvi_server/utils/logger"
	"io/fs"
	"net/http"
	"path/filepath"
)

type Account struct {
	tmplFS                fs.FS
	layoutPath            string
	navigationPath        string
	profilePagePath       string
	accountCreatePagePath string
	accountService        services.Account
}

func createAccountController(tmplFS fs.FS, layoutPath string, navigationPath string, accountService services.Account) Account {
	assert.That(tmplFS != nil, "tmplFS must never be nil")
	return Account{
		tmplFS:                tmplFS,
		layoutPath:            layoutPath,
		navigationPath:        navigationPath,
		profilePagePath:       filepath.Join("account", "profil_page.html"),
		accountCreatePagePath: filepath.Join("account", "create_account_form.html"),
		accountService:        accountService,
	}
}

type AccountView struct {
	Name  string
	Email string
	ID    string
}

func (pc Account) GetProfilePage() func(response http.ResponseWriter, request *http.Request) {
	return func(response http.ResponseWriter, request *http.Request) {
		authInfosFromToken := getAuthInfosFromToken(request)
		if authInfosFromToken == nil {
			rememberURI(response, "/account")
			http.Redirect(response, request, "/login", http.StatusSeeOther)
			return
		}
		accountModel, err := pc.accountService.GetAccountByID(authInfosFromToken.ID)
		if err != nil || accountModel == nil {
			logger.Error("%v", err)
			http.Error(response, internalErrMsg, http.StatusInternalServerError)
			return
		}

		var htmlPage HTMLPage
		htmlPage.ContentData = AccountView{
			Name:  accountModel.Username,
			Email: accountModel.Email,
			ID:    accountModel.ID.String(),
		}
		htmlPage.Navigation.IsLogged = true

		var buf bytes.Buffer
		errTmplRender := htmlPage.Render(
			&buf,
			pc.tmplFS,
			pc.layoutPath,
			pc.navigationPath,
			pc.profilePagePath)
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

func (pc Account) GetAccountCreationPage() func(response http.ResponseWriter, request *http.Request) {
	return func(response http.ResponseWriter, request *http.Request) {
		accountFromToken := getAuthInfosFromToken(request)
		var htmlPage HTMLPage
		if accountFromToken != nil {
			htmlPage.Navigation.IsLogged = true
		}
		var buf bytes.Buffer
		errTmplRender := htmlPage.Render(
			&buf,
			pc.tmplFS,
			pc.layoutPath,
			pc.navigationPath,
			pc.accountCreatePagePath)
		if errTmplRender != nil {
			logger.Error("on get account creation page: %v", errTmplRender)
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

func (pc Account) CreateAccount() func(response http.ResponseWriter, request *http.Request) {
	return func(response http.ResponseWriter, request *http.Request) {
		name := request.FormValue("name")
		email := request.FormValue("email")
		password := security.NewSecureString(request.FormValue("password"))
		account := models.CreateModelAccount(name, email, false)
		err := pc.accountService.CreateAccount(account, password)
		if err != nil {
			logger.Error("on account creation: %v", err)
			http.Error(response, internalErrMsg, http.StatusInternalServerError)
			return
		}
		http.Redirect(response, request, "/", http.StatusSeeOther)
	}
}

/*
   HACK: only to test http verbs
*/

func (pc Account) Put() func(response http.ResponseWriter, request *http.Request) {
	return func(response http.ResponseWriter, request *http.Request) {
		toto := []byte{
			'p', 'u', 't',
		}
		response.Write(toto)
	}
}

func (pc Account) Patch() func(response http.ResponseWriter, request *http.Request) {
	return func(response http.ResponseWriter, request *http.Request) {
		toto := []byte{
			'p', 'a', 't', 'c', 'h',
		}
		response.Write(toto)
	}
}

func (pc Account) Delete() func(response http.ResponseWriter, request *http.Request) {
	return func(response http.ResponseWriter, request *http.Request) {
		toto := []byte{
			'd', 'e', 'l', 'e', 't', 'e',
		}
		response.Write(toto)
	}
}

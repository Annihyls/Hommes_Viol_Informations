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
	"uuid"
)

type Person struct {
	tmplFS                fs.FS
	layoutPath            string
	navigationPath        string
	profilePagePath       string
	accountCreatePagePath string
	personService         services.Person
}

func createPersonController(tmplFS fs.FS, layoutPath string, navigationPath string, personService services.Person) Person {
	assert.That(tmplFS != nil, "tmplFS must never be nil")
	return Person{
		tmplFS:                tmplFS,
		layoutPath:            layoutPath,
		navigationPath:        navigationPath,
		profilePagePath:       filepath.Join("person", "profil_page.html"),
		accountCreatePagePath: filepath.Join("person", "create_person_form.html"),
		personService:         personService,
	}
}

type PersonView struct {
	Name  string
	Email string
	ID    string
}

func (pc Person) GetProfilePage() func(response http.ResponseWriter, request *http.Request) {
	return func(response http.ResponseWriter, request *http.Request) {
		personFromToken := getPersonFromToken(request)
		if personFromToken == nil {
			rememberURI(response, "/person")
			http.Redirect(response, request, "/login", http.StatusSeeOther)
			return
		}
		personModel, err := pc.personService.GetPersonByID(personFromToken.ID)
		if err != nil || personModel == nil {
			logger.Error("%v", err)
			http.Error(response, internalErrMsg, http.StatusInternalServerError)
			return
		}

		var htmlPage HTMLPage
		htmlPage.ContentData = PersonView{
			Name:  personModel.Name,
			Email: personModel.Email,
			ID:    personModel.ID.String(),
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

func (pc Person) GetAccountCreationPage() func(response http.ResponseWriter, request *http.Request) {
	return func(response http.ResponseWriter, request *http.Request) {
		personFromToken := getPersonFromToken(request)
		var htmlPage HTMLPage
		if personFromToken != nil {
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

func (pc Person) CreateAccount() func(response http.ResponseWriter, request *http.Request) {
	return func(response http.ResponseWriter, request *http.Request) {
		name := request.FormValue("name")
		email := request.FormValue("email")
		password := security.NewSecureString(request.FormValue("password"))
		personDatas := &models.Person{
			ID:    uuid.New(),
			Name:  name,
			Email: email,
			Role:  models.New,
		}
		err := pc.personService.CreatePerson(personDatas, password)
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

func (pc Person) Put() func(response http.ResponseWriter, request *http.Request) {
	return func(response http.ResponseWriter, request *http.Request) {
		toto := []byte{
			'p', 'u', 't',
		}
		response.Write(toto)
	}
}

func (pc Person) Patch() func(response http.ResponseWriter, request *http.Request) {
	return func(response http.ResponseWriter, request *http.Request) {
		toto := []byte{
			'p', 'a', 't', 'c', 'h',
		}
		response.Write(toto)
	}
}

func (pc Person) Delete() func(response http.ResponseWriter, request *http.Request) {
	return func(response http.ResponseWriter, request *http.Request) {
		toto := []byte{
			'd', 'e', 'l', 'e', 't', 'e',
		}
		response.Write(toto)
	}
}

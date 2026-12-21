package controllers

import (
	"bytes"
	"hvi_server/assert"
	"hvi_server/httputils"
	"hvi_server/services"
	"hvi_server/utils/logger"
	"io/fs"
	"net/http"
	"path/filepath"
)

type Person struct {
	tmplFS          fs.FS
	layoutPath      string
	navigationPath  string
	profilePagePath string
	personService   services.Person
}

func createPersonController(tmplFS fs.FS, layoutPath string, navigationPath string, personService services.Person) Person {
	assert.That(tmplFS != nil, "tmplFS must never be nil")
	return Person{
		tmplFS:          tmplFS,
		layoutPath:      layoutPath,
		navigationPath:  navigationPath,
		profilePagePath: filepath.Join("person", "profil_page.html"),
		personService:   personService,
	}
}

func (pc Person) getPaths() (fs.FS, []string) {
	paths := []string{
		pc.layoutPath,
		pc.navigationPath,
		pc.profilePagePath,
	}
	return pc.tmplFS, paths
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
		errTmplRender := htmlPage.Render(&buf, pc)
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

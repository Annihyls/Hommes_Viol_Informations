package controllers

import (
	"bytes"
	"html/template"
	"hvi_server/assert"
	"hvi_server/httputils"
	"hvi_server/services"
	"hvi_server/utils/logger"
	"io/fs"
	"net/http"
)

type Person struct {
	tmplFS        fs.FS
	personService services.Person
}

func createPersonController(tmplFS fs.FS, personService services.Person) Person {
	assert.That(tmplFS != nil, "tmplFS must never be nil")
	return Person{
		tmplFS:        tmplFS,
		personService: personService,
	}
}

/*
   HACK: only to test getPerson
*/

func (pc Person) GetPage() func(response http.ResponseWriter, request *http.Request) {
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
		tmpl, errParse := template.ParseFS(pc.tmplFS, "person.html")
		if errParse != nil {
			logger.Error("%v", errParse)
			http.Error(response, internalErrMsg, http.StatusInternalServerError)
			return
		}
		var buf bytes.Buffer
		errTmplExec := tmpl.Execute(&buf, personModel)
		if errTmplExec != nil {
			logger.Error("%v", errTmplExec)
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

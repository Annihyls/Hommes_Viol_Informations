package controllers

import (
	"bytes"
	"html/template"
	"hvi_server/httputils"
	"hvi_server/services"
	"hvi_server/utils/logger"
	"net/http"
	"path/filepath"
	"uuid"
)

type Person struct {
	tmplDirPath   string
	personService services.Person
}

func createPersonController(tmplDirPath string, personService services.Person) Person {
	return Person{
		tmplDirPath:   tmplDirPath,
		personService: personService,
	}
}

/*
   HACK: only to test getPerson
*/

func (pc Person) GetPage() func(response http.ResponseWriter, request *http.Request) {
	tmplLoginPath := filepath.Join(pc.tmplDirPath, "person.html")
	return func(response http.ResponseWriter, request *http.Request) {
		id, _ := uuid.Parse("f02b5c6c-4e0f-4b3f-82ce-84ff4ea23aec")
		personModel, err := pc.personService.GetPersonByID(id)
		if err != nil {
			logger.Error("%v", err)
			http.Error(response, internalErrMsg, http.StatusInternalServerError)
			return
		}
		tmpl := template.Must(template.ParseFiles(tmplLoginPath))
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

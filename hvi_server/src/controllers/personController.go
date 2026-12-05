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

func (pc Person) GetPage() func(w http.ResponseWriter, r *http.Request) {
	tmplLoginPath := filepath.Join(pc.tmplDirPath, "person.html")
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := uuid.Parse("f02b5c6c-4e0f-4b3f-82ce-84ff4ea23aec")
		personModel, err := pc.personService.GetPersonByID(id)
		if err != nil {
			logger.Error("%v", err)
			http.Error(w, internalErrMsg, http.StatusInternalServerError)
			return
		}
		tmpl := template.Must(template.ParseFiles(tmplLoginPath))
		var buf bytes.Buffer
		errTmplExec := tmpl.Execute(&buf, personModel)
		if errTmplExec != nil {
			logger.Error("%v", errTmplExec)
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

/*
   HACK: only to test http verbs
*/

func (pc Person) Put() func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		toto := []byte{
			'p', 'u', 't',
		}
		w.Write(toto)
	}
}

func (pc Person) Patch() func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		toto := []byte{
			'p', 'a', 't', 'c', 'h',
		}
		w.Write(toto)
	}
}

func (pc Person) Delete() func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		toto := []byte{
			'd', 'e', 'l', 'e', 't', 'e',
		}
		w.Write(toto)
	}
}

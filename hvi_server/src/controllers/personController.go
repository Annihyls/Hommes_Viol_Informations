package controllers

import (
	"bytes"
	"html/template"
	"hvi_server/services"
	"net/http"
	"path/filepath"
	"uuid"
)

func GetPersonPage(tmplDirPath string, personService services.Person) func(w http.ResponseWriter, r *http.Request) {
	tmplLoginPath := filepath.Join(tmplDirPath, "person.html")
	return func(w http.ResponseWriter, r *http.Request) {
		id, _ := uuid.Parse("f02b5c6c-4e0f-4b3f-82ce-84ff4ea23aec")
		personModel, err := personService.GetPersonByID(id)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		tmpl := template.Must(template.ParseFiles(tmplLoginPath))
		var buf bytes.Buffer
		err = tmpl.Execute(&buf, personModel)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		datas := buf.Bytes()
		etag := CalculateEtag(datas)

		if r.Header.Get("If-None-Match") == etag {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		writeEtagInHeader(w, etag, HTML)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(datas)
	}
}

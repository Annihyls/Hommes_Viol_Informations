package routes

import (
	"html/template"
	config "hvi_server/serverconfig"
	"net/http"
	"path/filepath"
)

func setLoginPage(confmap config.ConfMappable) {
	url := "/login"
	tmplPath := filepath.Join(confmap.Get(config.TemplateDirPath), "login.html")
	http.HandleFunc(url, func(w http.ResponseWriter, req *http.Request) {
		tmpl := template.Must(template.ParseFiles(tmplPath))
		err := tmpl.Execute(w, nil)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	})
}

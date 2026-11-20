package routes

import (
	"hvi_server/controllers"
	"hvi_server/serverconfig"
	"net/http"
)

func Init(confmap config.ConfMappable) {
	tmplDirPath := confmap.Get(config.TemplateDirPath)
	http.HandleFunc("/", controllers.GetHomePage(tmplDirPath))
	http.HandleFunc("/login", controllers.GetLoginPage(tmplDirPath))

	staticDirPath := confmap.Get(config.StaticDirPath)
	http.HandleFunc("/css/", controllers.GetCSSFile(staticDirPath))
	http.HandleFunc("/favicon.png", controllers.GetFavicon(staticDirPath))
}

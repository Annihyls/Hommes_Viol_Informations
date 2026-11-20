package routes

import (
	"hvi_server/controllers"
	config "hvi_server/serverconfig"
	"net/http"
)

func staticFilesInit(confmap config.ConfMappable) {
	staticDirPath := confmap.Get(config.StaticDirPath)
	http.HandleFunc("/css/", controllers.GetCSSFile(staticDirPath))
	http.HandleFunc("/favicon.png", controllers.GetFavicon(staticDirPath))
}

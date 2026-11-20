package routes

import (
	"hvi_server/controllers"
	config "hvi_server/serverconfig"
	"net/http"
)

func setHomePage(confmap config.ConfMappable) {
	http.HandleFunc("/", controllers.GetHomePage(confmap))
}

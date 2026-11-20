package routes

import (
	"hvi_server/controllers"
	config "hvi_server/serverconfig"
	"net/http"
)

func setLoginPage(confmap config.ConfMappable) {
	http.HandleFunc("/login", controllers.GetLoginPage(confmap))
}

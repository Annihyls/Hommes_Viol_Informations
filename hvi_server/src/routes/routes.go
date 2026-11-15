package routes

import "hvi_server/serverconfig"

func Init(serverconf config.ConfMap) {
	staticFilesInit(serverconf)
	setHomePage(serverconf)
	setLoginPage(serverconf)
}

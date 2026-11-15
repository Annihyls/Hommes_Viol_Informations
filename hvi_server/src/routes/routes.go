package routes

import "hvi_server/serverconfig"

func Init(confmap config.ConfMappable) {
	staticFilesInit(confmap)
	setHomePage(confmap)
	setLoginPage(confmap)
}

package routes

import (
	config "hvi_server/serverconfig"
	"net/http"
)

func staticFilesInit(confmap config.ConfMappable) {
	fileServer := http.FileServer(http.Dir(confmap.Get(config.StaticDirPath)))
	http.Handle("/css/", fileServer)
}

package controllers

import "net/http"

func writeContentTypeHeader(w http.ResponseWriter, rt ResourceType) {
	switch rt {
	case Image:
		w.Header().Set("Content-Type", "image/png")
	case CSS:
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
	default:
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
	}

}

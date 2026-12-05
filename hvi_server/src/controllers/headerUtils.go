package controllers

import "net/http"

type ResourceType int

const (
	CSS ResourceType = iota
	HTML
	StaticHTML
	Image
)

func headerWriteContentType(w http.ResponseWriter, rt ResourceType) {
	switch rt {
	case Image:
		w.Header().Set("Content-Type", "image/png")
	case CSS:
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
	default:
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
	}

}

func headerWriteCacheControl(w http.ResponseWriter, rt ResourceType) {
	switch rt {
	case HTML:
		w.Header().Set("Cache-Control", "private, no-cache")
	default:
		// 7 days for max-age, because we don't update too much static resources
		w.Header().Set("Cache-Control", "public, max-age=604800, must-revalidate")
	}
}

func headerWriteEtag(w http.ResponseWriter, etag string) {
	w.Header().Set("ETag", etag)
}

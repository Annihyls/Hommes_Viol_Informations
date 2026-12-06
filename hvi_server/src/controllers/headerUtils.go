package controllers

import (
	"hvi_server/httputils"
	"net/http"
)

type ResourceType int

const (
	CSS ResourceType = iota
	HTML
	StaticHTML
	Favicon
)

func headerSetCookie(w http.ResponseWriter, c httputils.AuthCookie) {
	w.Header().Set("Set-Cookie", c.ToHeaderString())
}

func headerWriteContentType(w http.ResponseWriter, rt ResourceType) {
	switch rt {
	case Favicon:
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
	case Favicon:
		// 7 days of max age, recommended for PNG favicons
		w.Header().Set("Cache-Control", "public, max-age=604800, immutable")
	default:
		// 1 day of max age
		w.Header().Set("Cache-Control", "public, max-age=86400, must-revalidate")
	}
}

func headerWriteEtag(w http.ResponseWriter, etag httputils.Etag) {
	w.Header().Set("ETag", etag.ToString())
}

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
	Logo
)

func headerGetEtag(request *http.Request) string {
	return request.Header.Get("If-None-Match")
}

func headerSetCookie(response http.ResponseWriter, c *http.Cookie) {
	http.SetCookie(response, c)
}

func headerDeleteCookie(response http.ResponseWriter, c *http.Cookie) {
	c.MaxAge = -1
	http.SetCookie(response, c)
}

func headerWriteContentType(response http.ResponseWriter, rt ResourceType) {
	switch rt {
	case Favicon, Logo:
		response.Header().Set("Content-Type", "image/png")
	case CSS:
		response.Header().Set("Content-Type", "text/css; charset=utf-8")
	default:
		response.Header().Set("Content-Type", "text/html; charset=utf-8")
	}
}

func headerWriteCacheControl(response http.ResponseWriter, rt ResourceType) {
	switch rt {
	case HTML:
		response.Header().Set("Cache-Control", "private, no-cache")
	case Favicon:
		// 7 days of max age, recommended for PNG favicons
		response.Header().Set("Cache-Control", "public, max-age=604800, immutable")
	case Logo:
		response.Header().Set("Cache-Control", "public, max-age=86400, immutable")
	default:
		// 1 day of max age
		response.Header().Set("Cache-Control", "public, max-age=86400, must-revalidate")
	}
}

func headerWriteEtag(response http.ResponseWriter, etag httputils.Etag) {
	response.Header().Set("ETag", etag.ToString())
}

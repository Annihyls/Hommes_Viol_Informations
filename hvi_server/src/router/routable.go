package hvi_router

import "net/http"

type Routable interface {
	Get(uri string, handlerfunc func(w http.ResponseWriter, r *http.Request))
	Post(uri string, handlerfunc func(w http.ResponseWriter, r *http.Request))
	Put(uri string, handlerfunc func(w http.ResponseWriter, r *http.Request))
	Patch(uri string, handlerfunc func(w http.ResponseWriter, r *http.Request))
	Delete(uri string, handlerfunc func(w http.ResponseWriter, r *http.Request))
}

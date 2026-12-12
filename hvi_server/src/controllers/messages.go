package controllers

import (
	"hvi_server/httputils"
	"hvi_server/middleware"
	"hvi_server/models"
	"net/http"
)

const internalErrMsg = "Une erreur s'est produite coté serveur. Veuillez quitter et recommencer plus tard."

func getPersonFromToken(request *http.Request) *models.Person {
	personFromToken, ok := request.Context().Value(middleware.Person).(*models.Person)
	if !ok {
		personFromToken = nil
	}
	return personFromToken
}

func rememberURI(response http.ResponseWriter, uri string) {
	flashCookie := httputils.CreateFlashCookie(httputils.LinkBeforeAskLogin, uri)
	headerSetCookie(response, flashCookie)
}

package controllers

import (
	"hvi_server/httputils"
	"hvi_server/middleware"
	"hvi_server/models"
	"net/http"
)

const internalErrMsg = "Une erreur s'est produite coté serveur. Veuillez quitter et recommencer plus tard."

func getAuthInfosFromToken(request *http.Request) *models.AuthInfos {
	authInfosFromToken, ok := request.Context().Value(middleware.Account).(*models.AuthInfos)
	if !ok {
		return nil
	}
	return authInfosFromToken
}

func rememberURI(response http.ResponseWriter, uri string) {
	flashCookie := httputils.CreateFlashCookie(httputils.LinkBeforeAskLogin, uri)
	headerSetCookie(response, flashCookie)
}

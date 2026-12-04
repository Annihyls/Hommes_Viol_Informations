package controllers

import (
	"net/http"
	"strings"
)

func setCookie(w http.ResponseWriter, token string, maxAgeAuth int) {

	var sb strings.Builder
	sb.WriteString("Bearer ")
	sb.WriteString(token)
	http.SetCookie(w, &http.Cookie{
		Name:     "authorization",
		Value:    sb.String(),
		Path:     "/",
		MaxAge:   maxAgeAuth,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
	})
}

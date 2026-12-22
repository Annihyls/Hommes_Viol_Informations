package middleware

import (
	"context"
	"hvi_server/httputils"
	"hvi_server/security"
	"net/http"
	"strings"
)

func HTTPMethodOverride(next http.Handler) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		if request.Method == http.MethodPost {
			if err := request.ParseForm(); err == nil {
				method := strings.ToUpper(request.FormValue("_method"))

				switch method {
				case http.MethodPut, http.MethodPatch, http.MethodDelete:
					request.Method = method
				}
			}
		}
		next.ServeHTTP(response, request)
	})
}

type AuthKey int

const (
	Account AuthKey = iota
)

func TokenIntrospecter(next http.Handler, tokenGenerator security.TokenGenerable) http.Handler {
	return http.HandlerFunc(func(response http.ResponseWriter, request *http.Request) {
		cookies, err := request.Cookie(httputils.AuthCookieName)
		if err == nil {
			authInfos, errIntrospect := tokenGenerator.Introspect(cookies.Value)
			if errIntrospect == nil {
				ctx := context.WithValue(request.Context(), Account, authInfos)
				next.ServeHTTP(response, request.WithContext(ctx))
				return
			}
		}
		next.ServeHTTP(response, request)
	})
}

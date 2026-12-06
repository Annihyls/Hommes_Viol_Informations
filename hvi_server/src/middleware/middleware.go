package middleware

import (
	"context"
	"hvi_server/httputils"
	"hvi_server/security"
	"net/http"
	"strings"
)

func HTTPMethodOverride(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			if err := r.ParseForm(); err == nil {
				method := strings.ToUpper(r.FormValue("_method"))

				switch method {
				case http.MethodPut, http.MethodPatch, http.MethodDelete:
					r.Method = method
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}

type AuthKey int

const (
	Person AuthKey = iota
)

func TokenIntrospecter(next http.Handler, tokenGenerator security.TokenGenerable) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookies, err := r.Cookie(httputils.AuthCookieName)
		if err == nil {
			personInfos, errIntrospect := tokenGenerator.Introspect(cookies.Value)
			if errIntrospect == nil {
				ctx := context.WithValue(r.Context(), Person, personInfos)
				next.ServeHTTP(w, r.WithContext(ctx))
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

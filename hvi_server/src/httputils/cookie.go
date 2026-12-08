package httputils

import "net/http"

const AuthCookieName = "auth_token"

func CreateAuthorizationCookie(token string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     AuthCookieName,
		Value:    token,
		MaxAge:   maxAge,
		Path:     "/",
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	}
}

type FlashCookieName string

const (
	LinkBeforeAskLogin FlashCookieName = "next_follow"
	LoginAuthFail      FlashCookieName = "log_auth_fail"
)

func CreateFlashCookie(name FlashCookieName, value string) *http.Cookie {
	return &http.Cookie{
		Name:     string(name),
		Value:    value,
		MaxAge:   86400,
		Path:     "/",
		Secure:   true,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	}
}

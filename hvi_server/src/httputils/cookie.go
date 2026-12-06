package httputils

import "fmt"

const AuthCookieName = "auth_token"

type AuthCookie struct {
	name   string
	value  string
	maxAge int
}

func CreateAuthorizationCookie(token string, maxAge int) AuthCookie {
	return AuthCookie{
		name:   AuthCookieName,
		value:  token,
		maxAge: maxAge,
	}
}

func (c AuthCookie) ToHeaderString() string {
	return fmt.Sprintf("%s=%s; Max-Age=%d; Path=/; Secure; HttpOnly; SameSite=Strict;", c.name, c.value, c.maxAge)
}

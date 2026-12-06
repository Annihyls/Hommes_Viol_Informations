package httputils

import "fmt"

type AuthCookie struct {
	name   string
	value  string
	maxAge int
}

func CreateAuthorizationCookie(token string, maxAge int) AuthCookie {
	return AuthCookie{
		name:   "authorization",
		value:  fmt.Sprintf("Bearer %s", token),
		maxAge: maxAge,
	}
}

func (c AuthCookie) ToHeaderString() string {
	return fmt.Sprintf("%s=%s; Max-Age=%d; Path=/; Secure; HttpOnly; SameSite=Strict;", c.name, c.value, c.maxAge)
}

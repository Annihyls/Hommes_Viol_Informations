package env

import "hvi_server/security"

type VarMappable interface {
	Get(key Key) string
	SecureGet(key SecureKey) *security.SecureString
}

package security

import (
	"crypto/hmac"
	"crypto/sha512"
)

type HashGenerable interface {
	HashPassword(*SecureString) []byte
	Hash([]byte) []byte
	HashString(string) []byte
}

type HashSHA512 struct {
	secretKey *SecureString
}

func CreateSHA512Generator(secretKey *SecureString) *HashSHA512 {
	return &HashSHA512{
		secretKey: secretKey,
	}
}

func (h *HashSHA512) HashPassword(password *SecureString) []byte {
	hashedPassword := h.Hash(password.GetContent())
	password.Destroy()
	return hashedPassword
}

func (h *HashSHA512) Hash(datas []byte) []byte {
	mac := hmac.New(sha512.New, h.secretKey.GetContent())
	mac.Write(datas)
	return mac.Sum(nil)
}

func (h *HashSHA512) HashString(datas string) []byte {
	return h.Hash([]byte(datas))
}

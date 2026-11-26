package security

import (
	"crypto/hmac"
	"crypto/sha512"
	"encoding/base64"
	"fmt"
	"hash"
	"hvi_server/models"
	"strings"
	"uuid"
)

const Separator string = ".HVI."

type TokenGenerable interface {
	Forge(person *models.Person) string
	Introspect(token string) (*models.Person, error)
}

type TokenGenerator struct {
	hashFunc hash.Hash
}

type TokenInformations struct {
	id         uuid.UUID
	name       string
	role       models.Role
	expiration int
}

func (t TokenInformations) toBase64() []byte {
	var tokenInfosBytes []byte
	tokenInfosBytes = fmt.Appendf(tokenInfosBytes, "id:%v,name:%v,role:%v,expiration:%v", t.id, t.name, t.role, t.expiration)
	tokenInfosBase64 := make([]byte, base64.StdEncoding.EncodedLen(len(tokenInfosBytes)))
	base64.StdEncoding.Encode(tokenInfosBase64, tokenInfosBytes)
	return tokenInfosBase64
}

func CreateTokenGenerator() TokenGenerator {
	return TokenGenerator{
		hashFunc: hmac.New(sha512.New, []byte("my secrete key")),
	}
}

func (tg TokenGenerator) Forge(person *models.Person, maxAge int) string {
	ti := TokenInformations{
		id:         person.ID,
		name:       person.Name,
		role:       person.Role,
		expiration: maxAge,
	}
	hash := tg.hashFunc.Sum(ti.toBase64())
	var sb strings.Builder
	sb.Write(ti.toBase64())
	sb.WriteString(Separator)
	b64Hash := make([]byte, base64.StdEncoding.EncodedLen(len(hash)))
	base64.StdEncoding.Encode(b64Hash, hash[:])
	sb.Write(b64Hash)
	return sb.String()
}

func (tg TokenGenerator) Introspect(token string) (*models.Person, error) {
	body, signature, found := strings.Cut(token, Separator)
	if !found {
		return nil, fmt.Errorf("error during spliting")
	}
	hashVerif := tg.hashFunc.Sum([]byte(body))
	if base64.StdEncoding.EncodeToString(hashVerif[:]) != signature {
		return nil, fmt.Errorf("body and signature are different")
	}
	/*
	   TODO: Parse the body in models.Person
	*/
	return &models.Person{
		Name: "Vincent",
	}, nil
}

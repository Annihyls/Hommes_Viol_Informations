package controllers

import (
	"crypto/sha512"
	"encoding/base64"
	"fmt"
	"hvi_server/models"
	"strings"
	"time"
	"uuid"
)

const Separator string = ".HVI."

type TokenInformations struct {
	id         uuid.UUID
	name       string
	role       models.Role
	expiration int64
}

func (t TokenInformations) ToBytes() []byte {
	return []byte(fmt.Sprintf("id:%v,name:%v,role:%v,expiration:%v", t.id, t.name, t.role, t.expiration))
}

func ForgeToken(person *models.Person) string {
	t := TokenInformations{
		id:         person.ID,
		name:       person.Name,
		role:       person.Role,
		expiration: time.Now().Add(24 * time.Hour).Unix(),
	}
	hash := sha512.Sum512([]byte(base64.StdEncoding.EncodeToString(t.ToBytes())))
	return base64.StdEncoding.EncodeToString(t.ToBytes()) + Separator + base64.StdEncoding.EncodeToString(hash[:])
}

func IntrospectToken(token string) (*models.Person, error) {
	body, signature, found := strings.Cut(token, Separator)
	if !found {
		return nil, fmt.Errorf("error during spliting")
	}
	hashVerif := sha512.Sum512([]byte(body))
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

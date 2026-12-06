package security

import (
	"crypto/hmac"
	"crypto/sha512"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"hash"
	"hvi_server/models"
	"strings"
	"uuid"
)

const Separator string = ".HVI."

type TokenGenerable interface {
	Forge(person *models.Person, maxAge int) (string, error)
	Introspect(token string) (*models.Person, error)
}

type TokenGenerator struct {
	hashFunc   hash.Hash
	expiration int
}

type PersonInfos struct {
	ID         uuid.UUID
	Name       string
	Role       models.Role
	Expiration int
}

func toBase64(object any) (string, error) {
	tokenInfosBytes, err := json.Marshal(object)
	if err != nil {
		return "", fmt.Errorf("fail to marshal type in json: %w", err)
	}
	return base64.StdEncoding.EncodeToString(tokenInfosBytes), nil
}

func CreateTokenGenerator(secreteKey *SecureString) TokenGenerator {
	tg := TokenGenerator{
		hashFunc: hmac.New(sha512.New, secreteKey.GetContent()),
	}
	secreteKey.Destroy()
	return tg
}

func (tg TokenGenerator) Forge(person *models.Person, maxAge int) (string, error) {
	pi := PersonInfos{
		ID:         person.ID,
		Name:       person.Name,
		Role:       person.Role,
		Expiration: maxAge,
	}
	b64PI, err := toBase64(pi)
	if err != nil {
		return "", fmt.Errorf("fail to convert in base64: %w", err)
	}
	hash := tg.hashFunc.Sum([]byte(b64PI))
	var sb strings.Builder
	sb.WriteString(b64PI)
	sb.WriteString(Separator)
	sb.WriteString(base64.StdEncoding.EncodeToString(hash[:]))
	return sb.String(), nil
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
	datas, errB64 := base64.StdEncoding.DecodeString(body)
	if errB64 != nil {
		return nil, fmt.Errorf("fail to process base64 decoding: %w", errB64)
	}
	pi := PersonInfos{}
	errJSON := json.Unmarshal(datas, &pi)
	if errJSON != nil {
		return nil, fmt.Errorf("fail to unmarshall json: %w", errJSON)
	}
	// TODO: check the expiration
	return &models.Person{
		ID:   pi.ID,
		Name: pi.Name,
		Role: pi.Role,
	}, nil
}

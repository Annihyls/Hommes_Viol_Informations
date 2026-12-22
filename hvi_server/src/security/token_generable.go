package security

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"hvi_server/models"
	"strings"
	"uuid"
)

const Separator string = ".HVI."

type TokenGenerable interface {
	Forge(account *models.Account, maxAge int) (string, error)
	Introspect(token string) (*AuthInfos, error)
}

type TokenGenerator struct {
	hashGenerator HashGenerable
	expiration    int
}

type AuthInfos struct {
	ID         uuid.UUID
	Username   string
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

func CreateTokenGenerator(hashGenerator HashGenerable) TokenGenerator {
	tg := TokenGenerator{
		hashGenerator: hashGenerator,
	}
	return tg
}

func (tg TokenGenerator) Forge(account *models.Account, maxAge int) (string, error) {
	authInfos := AuthInfos{
		ID:         account.ID,
		Username:   account.Username,
		Role:       account.Role,
		Expiration: maxAge,
	}
	b64PI, err := toBase64(authInfos)
	if err != nil {
		return "", fmt.Errorf("fail to convert in base64: %w", err)
	}
	hash := tg.hashGenerator.HashString(b64PI)
	var sb strings.Builder
	sb.WriteString(b64PI)
	sb.WriteString(Separator)
	sb.WriteString(base64.StdEncoding.EncodeToString(hash[:]))
	return sb.String(), nil
}

func (tg TokenGenerator) Introspect(token string) (*AuthInfos, error) {
	body, signature, found := strings.Cut(token, Separator)
	if !found {
		return nil, fmt.Errorf("error during spliting")
	}
	hashVerif := tg.hashGenerator.HashString(body)
	if base64.StdEncoding.EncodeToString(hashVerif[:]) != signature {
		return nil, fmt.Errorf("body and signature are different")
	}
	datas, errB64 := base64.StdEncoding.DecodeString(body)
	if errB64 != nil {
		return nil, fmt.Errorf("fail to process base64 decoding: %w", errB64)
	}
	authInfos := AuthInfos{}
	errJSON := json.Unmarshal(datas, &authInfos)
	if errJSON != nil {
		return nil, fmt.Errorf("fail to unmarshall json: %w", errJSON)
	}
	// TODO: check the expiration
	return &authInfos, nil
}

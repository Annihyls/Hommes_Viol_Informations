package security

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"hvi_server/models"
	"strings"
	"time"
)

const Separator string = ".HVI."

type TokenGenerable interface {
	Forge(account *models.Account, maxAge int) (string, error)
	Introspect(token string) (*models.AuthInfos, error)
}

type TokenGenerator struct {
	hashGenerator HashGenerable
	expiration    int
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
	authInfos := models.AuthInfos{
		ID:             account.ID,
		Username:       account.Username,
		Role:           account.Role,
		ExpirationDate: time.Now().Add(time.Duration(time.Duration(maxAge) * time.Second)),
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

func (tg TokenGenerator) Introspect(token string) (*models.AuthInfos, error) {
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
	var authInfos models.AuthInfos
	errJSON := json.Unmarshal(datas, &authInfos)
	if errJSON != nil {
		return nil, fmt.Errorf("fail to unmarshall json: %w", errJSON)
	}
	if authInfos.ExpirationDate.Before(time.Now()) {
		return nil, fmt.Errorf("token expired")
	}
	return &authInfos, nil
}

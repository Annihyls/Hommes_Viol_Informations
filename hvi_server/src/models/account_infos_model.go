package models

import (
	"time"
	"uuid"
)

type AuthInfos struct {
	ID             uuid.UUID
	Username       string
	Role           Role
	ExpirationDate time.Time
}

package models

import (
	"time"
	"uuid"
)

type Role int

const (
	RoleNew Role = iota
	RoleAdvanced
	RoleModerator
	RoleAdministrator
)

type Account struct {
	ID                 uuid.UUID
	Username           string
	Email              string
	IsEmailVerified    bool
	DateCreation       time.Time
	DateLastConnection time.Time
	Role               Role
}

func CreateModelAccount(username string, email string, isEmailVerified bool) *Account {
	return &Account{
		ID:                 uuid.New(),
		Username:           username,
		Email:              email,
		IsEmailVerified:    isEmailVerified,
		DateCreation:       time.Now(),
		DateLastConnection: time.Now(),
		Role:               RoleNew,
	}
}

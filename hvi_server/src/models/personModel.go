package models

import "uuid"

type Role int

const (
	Lambda Role = iota
	Moderator
	Administrator
)

type Person struct {
	ID    uuid.UUID
	Name  string
	Email string
	Role  Role
}

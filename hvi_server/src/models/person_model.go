package models

import "uuid"

type Role int

const (
	New Role = iota
	Advanced
	Moderator
	Administrator
)

type Person struct {
	ID    uuid.UUID
	Name  string
	Email string
	Role  Role
}

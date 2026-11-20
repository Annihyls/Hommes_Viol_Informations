package models

import "uuid"

type Person struct {
	Name  string
	Email string
	UUID  uuid.UUID
}

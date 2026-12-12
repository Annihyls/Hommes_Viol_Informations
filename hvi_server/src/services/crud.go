package services

import "uuid"

type Gettable interface {
	GetByID(id uuid.UUID) (any, error)
}

type Creatable interface {
	Create(concept any) error
}

type Updatable interface {
	UpdateByID(id uuid.UUID, model any) error
}

type Deletable interface {
	DeleteByID(id uuid.UUID) error
}
